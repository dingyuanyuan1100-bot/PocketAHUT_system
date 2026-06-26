package service

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
	"gorm.io/gorm"
)

const (
	priorMean     = 5.0  // 全局平均分
	priorCount    = 5    // 先验样本数
	voteTasksPerDay = 10 // 每日任务数
)

type VoteService struct {
	db *gorm.DB
}

func NewVoteService() *VoteService {
	return &VoteService{db: model.GetDB()}
}

// ---------- 任务生成 / 获取 ----------

// GetOrCreateTasks 获取当日任务（首次调用自动生成）
func (s *VoteService) GetOrCreateTasks(userID string) ([]types.VoteTaskVO, error) {
	today := time.Now().Format("2006-01-02")

	var existing []model.VoteTask
	s.db.Where("user_id = ? AND date = ?", userID, today).Find(&existing)

	if len(existing) > 0 {
		return s.toTaskVO(existing), nil
	}

	// 根据宿舍绑定确定用户所属校区
	userIDInt, _ := strconv.Atoi(userID)
	campusID := 0
	if binding, err := model.GetDormBindingByUserID(context.Background(), userIDInt); err == nil && binding != nil {
		switch binding.Xiaoqu {
		case "OldS":
			campusID = model.CampusMain
		case "NewS":
			campusID = model.CampusEast
		}
	}

	// 生成新任务：查询对应校区的营业窗口
	query := s.db.Where("status = 1")
	if campusID > 0 {
		query = query.Where("campus_id = ?", campusID)
	}
	var windows []model.Window
	if err := query.Find(&windows).Error; err != nil {
		return nil, err
	}
	if len(windows) < 2 {
		return nil, fmt.Errorf("营业窗口不足，无法生成配对任务")
	}

	// 随机打乱后两两配对
	rand.Shuffle(len(windows), func(i, j int) {
		windows[i], windows[j] = windows[j], windows[i]
	})

	count := len(windows)
	if count%2 != 0 {
		count-- // 奇数则丢弃最后一个
	}
	taskCount := count / 2
	if taskCount > voteTasksPerDay {
		taskCount = voteTasksPerDay
	}

	tasks := make([]model.VoteTask, 0, taskCount)
	for i := 0; i < taskCount*2 && i+1 < count; i += 2 {
		tasks = append(tasks, model.VoteTask{
			UserID:        userID,
			Date:          today,
			LeftWindowID:  windows[i].ID,
			RightWindowID: windows[i+1].ID,
			ScoreLeft:     -1,
			ScoreRight:    -1,
			Status:        0,
		})
	}

	if err := s.db.Create(&tasks).Error; err != nil {
		return nil, err
	}

	return s.toTaskVO(tasks), nil
}

// ---------- 提交打分 ----------

func (s *VoteService) SubmitVotes(userID string, req *types.VoteSubmitRequest) error {
	today := time.Now().Format("2006-01-02")

	for _, item := range req.Tasks {
		// 校验分值范围
		if item.ScoreLeft < 0 || item.ScoreLeft > 10 || item.ScoreRight < 0 || item.ScoreRight > 10 {
			return fmt.Errorf("task %d: 分值必须在 0-10 之间", item.TaskID)
		}
		if item.ScoreLeft+item.ScoreRight != 10 {
			return fmt.Errorf("task %d: 左右分数之和必须等于 10", item.TaskID)
		}

		// 查询并校验任务归属
		var task model.VoteTask
		if err := s.db.Where("id = ? AND user_id = ? AND date = ?", item.TaskID, userID, today).First(&task).Error; err != nil {
			return fmt.Errorf("task %d: 任务不存在或不属于当前用户", item.TaskID)
		}
		if task.Status == 1 {
			continue // 已提交的跳过
		}

		// 写入记录
		record := model.VoteRecord{
			UserID:        userID,
			TaskID:        item.TaskID,
			LeftWindowID:  task.LeftWindowID,
			RightWindowID: task.RightWindowID,
			ScoreLeft:     item.ScoreLeft,
			ScoreRight:    item.ScoreRight,
			IsValid:       1,
			CreatedAt:     time.Now(),
		}

		// 更新任务状态
		if err := s.db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(&record).Error; err != nil {
				return err
			}
			return tx.Model(&model.VoteTask{}).Where("id = ?", item.TaskID).
				Updates(map[string]any{
					"score_left":  item.ScoreLeft,
					"score_right": item.ScoreRight,
					"status":      1,
				}).Error
		}); err != nil {
			return err
		}
	}

	// 同质化检测
	s.detectAndMarkInvalid(userID, today)

	return nil
}

// ---------- 同质化检测 ----------

func (s *VoteService) detectAndMarkInvalid(userID, date string) {
	var records []model.VoteRecord
	s.db.Where("user_id = ? AND created_at >= ? AND created_at < ?",
		userID, date+" 00:00:00", date+" 23:59:59").
		Order("id asc").Find(&records)

	if len(records) < 3 {
		return // 样本太少，不判定
	}

	allEven := true
	allExtreme := true
	for _, r := range records {
		if r.ScoreLeft != 5 || r.ScoreRight != 5 {
			allEven = false
		}
		if r.ScoreLeft != 10 && r.ScoreLeft != 0 {
			allExtreme = false
		}
	}

	var reason string
	switch {
	case allEven:
		reason = "all_even"
	case allExtreme:
		reason = "all_extreme"
	}

	if reason != "" {
		ids := make([]int, len(records))
		for i, r := range records {
			ids[i] = r.ID
		}
		s.db.Model(&model.VoteRecord{}).Where("id IN ?", ids).Updates(map[string]any{
			"is_valid":       0,
			"invalid_reason": reason,
		})
	}
}

// ---------- 排行榜 ----------

func (s *VoteService) GetRankings(q *types.VoteRankingQuery) (*types.PaginatedRows, error) {
	ctx := context.Background()
	cacheKeyStr := common.CacheKeyVoteRankings(cacheKey("rankings", q))
	var cached types.PaginatedRows
	if cacheGetJSON(ctx, cacheKeyStr, &cached) {
		return &cached, nil
	}

	query := s.db.Table("window_rankings").
		Select(`window_rankings.*, windows.name as window_name,
			windows.cafeteria_id`).
		Joins("LEFT JOIN windows ON windows.id = window_rankings.window_id")

	if q.CampusID > 0 {
		query = query.Where("windows.campus_id = ?", q.CampusID)
	}
	if q.CafeteriaID > 0 {
		query = query.Where("windows.cafeteria_id = ?", q.CafeteriaID)
	}

	var total int64
	query.Count(&total)

	type rankingRow struct {
		model.WindowRanking
		WindowName  string `json:"window_name"`
		CafeteriaID int    `json:"cafeteria_id"`
	}
	var tmp []rankingRow
	query.Order("window_rankings.bayesian_score desc").
		Offset((q.Page - 1) * q.Size).Limit(q.Size).Scan(&tmp)

	rows := make([]types.RankingVO, 0, len(tmp))
	for i, r := range tmp {
		rows = append(rows, types.RankingVO{
			Rank:          (q.Page-1)*q.Size + i + 1,
			WindowID:      r.WindowID,
			WindowName:    r.WindowName,
			CafeteriaName: model.CafeteriaNames[r.CafeteriaID],
			AvgScore:      r.AvgScore,
			BayesianScore: r.BayesianScore,
			TotalVotes:    r.TotalVotes,
		})
	}
	result := &types.PaginatedRows{Total: total, Rows: rows}
	cacheSetJSON(ctx, cacheKeyStr, result, 5*time.Minute)
	return result, nil
}

// ---------- 定时聚合 ----------

func (s *VoteService) StartAggregator(shutdown <-chan struct{}) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	// 启动后延迟执行（避免刚启动就立即执行）
	select {
	case <-shutdown:
		return
	case <-time.After(1 * time.Hour):
	}

	for {
		select {
		case <-ticker.C:
			now := time.Now()
			if now.Hour() == 3 {
				s.aggregateRankings()
			}
		case <-shutdown:
			common.SysLog("评分聚合协程已退出")
			return
		}
	}
}

func (s *VoteService) aggregateRankings() {
	common.SysLog("开始聚合窗口评分...")

	// 统计每个窗口的有效打分
	type windowScore struct {
		WindowID int
		Total    float64
		Count    int
	}

	var scores []windowScore
	s.db.Model(&model.VoteRecord{}).
		Select("left_window_id as window_id, sum(score_left) as total, count(*) as count").
		Where("is_valid = 1").
		Group("left_window_id").
		Scan(&scores)

	var rightScores []windowScore
	s.db.Model(&model.VoteRecord{}).
		Select("right_window_id as window_id, sum(score_right) as total, count(*) as count").
		Where("is_valid = 1").
		Group("right_window_id").
		Scan(&rightScores)

	// 合并左右窗口的分数
	scoreMap := make(map[int]*windowScore)
	for _, s := range scores {
		scoreMap[s.WindowID] = &windowScore{WindowID: s.WindowID, Total: s.Total, Count: s.Count}
	}
	for _, s := range rightScores {
		if existing, ok := scoreMap[s.WindowID]; ok {
			existing.Total += s.Total
			existing.Count += s.Count
		} else {
			scoreMap[s.WindowID] = &windowScore{WindowID: s.WindowID, Total: s.Total, Count: s.Count}
		}
	}

	// 计算贝叶斯平滑评分
	now := time.Now()
	var rankings []model.WindowRanking
	for _, ws := range scoreMap {
		avgScore := 0.0
		if ws.Count > 0 {
			avgScore = math.Round(ws.Total/float64(ws.Count)*100) / 100
		}
		bayesian := math.Round((priorMean*priorCount+ws.Total)/(priorCount+float64(ws.Count))*100) / 100

		rankings = append(rankings, model.WindowRanking{
			WindowID:      ws.WindowID,
			AvgScore:      avgScore,
			BayesianScore: bayesian,
			TotalVotes:    ws.Count,
			TotalScore:    ws.Total,
			CalculatedAt:  now,
		})
	}

	if len(rankings) == 0 {
		common.SysLog("无有效评分数据，跳过聚合")
		return
	}

	// 全量替换
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM window_rankings").Error; err != nil {
			return err
		}
		return tx.CreateInBatches(rankings, 100).Error
	})
	if err != nil {
		common.SysError(fmt.Sprintf("聚合评分写入失败: %v", err))
		return
	}
	common.SysLog(fmt.Sprintf("窗口评分聚合完成，共 %d 个窗口", len(rankings)))
}

// RefreshRankings 对外暴露的手动刷新接口
func (s *VoteService) RefreshRankings() error {
	s.aggregateRankings()
	return nil
}

// ---------- 辅助方法 ----------

func (s *VoteService) toTaskVO(tasks []model.VoteTask) []types.VoteTaskVO {
	// 收集所有窗口ID
	winIDs := make(map[int]bool)
	for _, t := range tasks {
		winIDs[t.LeftWindowID] = true
		winIDs[t.RightWindowID] = true
	}
	ids := make([]int, 0, len(winIDs))
	for id := range winIDs {
		ids = append(ids, id)
	}

	// 批量查询窗口名和食堂ID
	var windows []model.Window
	s.db.Where("id IN ?", ids).Find(&windows)
	winInfo := make(map[int]struct {
		Name        string
		CafeteriaID int
	})
	for _, w := range windows {
		winInfo[w.ID] = struct {
			Name        string
			CafeteriaID int
		}{Name: w.Name, CafeteriaID: w.CafeteriaID}
	}

	// 按创建时间排序（与原始顺序一致）
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID < tasks[j].ID
	})

	vo := make([]types.VoteTaskVO, len(tasks))
	for i, t := range tasks {
		left := winInfo[t.LeftWindowID]
		right := winInfo[t.RightWindowID]
		vo[i] = types.VoteTaskVO{
			ID:            t.ID,
			LeftWindowID:  t.LeftWindowID,
			RightWindowID: t.RightWindowID,
			LeftName:      model.CafeteriaNames[left.CafeteriaID] + "·" + left.Name,
			RightName:     model.CafeteriaNames[right.CafeteriaID] + "·" + right.Name,
			ScoreLeft:     t.ScoreLeft,
			ScoreRight:    t.ScoreRight,
			Status:        t.Status,
		}
	}
	return vo
}
