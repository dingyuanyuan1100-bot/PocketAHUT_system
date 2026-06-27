package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/domye/campus/types"

	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
)

// JwxtGateway 教务系统查询接口
type JwxtGateway interface {
	JwxtLogin(sysUserAccount, password string) error
	GetJwxtGrades(sysUserAccount, password string, request types.JwxtGradeQueryRequest) (string, error)
	GetJwxtGradeDetail(sysUserAccount, password string, request types.JwxtGradeDetailRequest) (string, error)
	GetJwxtCExamSchedule(sysUserAccount, password string, request types.JwxtExamScheduleRequest) (string, error)
	GetJwxtDExamSchedule(sysUserAccount, password string, request types.JwxtExamScheduleRequest) (string, error)
	GetJwxtClassSchedule(sysUserAccount, password string, request types.JwxtClassScheduleRequest) (string, error)
	GetJwxtWeeklySchedule(sysUserAccount, password string, request types.JwxtWeeklyScheduleRequest) (string, error)
}

// JwxtService 教务系统服务
type JwxtService struct {
	jwxt_client JwxtGateway
}

// resolveJwxtCreds 根据用户ID获取教务系统绑定账号并解密密码
func (s JwxtService) resolveJwxtCreds(ctx context.Context, userID string) (sysUserAccount, password string, err error) {
	sysUser, err := model.GetSysUserByUserID(ctx, userID, common.JwxtSysCode)
	if err != nil {
		return "", "", errors.New("未绑定教务系统")
	}
	plainPwd, err := decryptSysPassword(sysUser.Password)
	if err != nil {
		return "", "", fmt.Errorf("密码解密失败: %w", err)
	}
	return sysUser.Username, plainPwd, nil
}

// NewJwxtService 新建教务系统服务
func NewJwxtService(jwxt_client JwxtGateway) JwxtService {
	return JwxtService{jwxt_client: jwxt_client}
}

// BindJwxt 绑定教务系统
func (s JwxtService) BindJwxt(ctx context.Context, userID, sysUserAccount, password string) (*types.JwxtBindResponse, error) {
	// 先检查上下文是否已取消
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("请求已取消: %w", err)
	}

	if err := s.jwxt_client.JwxtLogin(sysUserAccount, password); err != nil {
		return nil, fmt.Errorf("登录失败: %w", err)
	}

	encryptedPwd, err := encryptSysPassword(password)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}
	if err := model.UpsertSysUser(ctx, userID, common.JwxtSysCode, sysUserAccount, encryptedPwd); err != nil {
		return nil, fmt.Errorf("保存绑定信息失败: %w", err)
	}

	return &types.JwxtBindResponse{
		SysCode:  common.JwxtSysCode,
		Username: sysUserAccount,
		Message:  "登录成功",
		BindTime: time.Now().Unix(),
	}, nil
}

// GetJwxtGrades 查询成绩
func (s JwxtService) GetJwxtGrades(userID string, params types.JwxtGradeQueryRequest) (string, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(context.Background(), userID)
	if err != nil {
		return "", err
	}
	return s.jwxt_client.GetJwxtGrades(sysUserAccount, password, params)
}

// GetJwxtGradeDetail 查询成绩明细
func (s JwxtService) GetJwxtGradeDetail(
	userID string,
	params types.JwxtGradeDetailRequest,
) (*types.JwxtGradeDetailResponse, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(context.Background(), userID)
	if err != nil {
		return nil, err
	}
	html, err := s.jwxt_client.GetJwxtGradeDetail(sysUserAccount, password, params)
	if err != nil {
		return nil, fmt.Errorf("查询成绩明细失败: %w", err)
	}

	detail, err := common.ParserJwxtGradeDetail(html)
	if err != nil {
		return nil, fmt.Errorf("解析成绩明细失败: %w", err)
	}

	return detail, nil
}

// GetJwxtExamSchedule 查询考试安排（缓存 3 小时左右）
func (s JwxtService) GetJwxtExamSchedule(ctx context.Context, userID string, params types.JwxtExamScheduleRequest) ([]types.JwxtExamScheduleResponse, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 尝试从缓存获取
	cacheKey := common.CacheKeyJwxtExam(userID, params.Semester)
	var cached []types.JwxtExamScheduleResponse
	if err := common.RedisGetJSON(ctx, cacheKey, &cached); err == nil && cached != nil {
		return cached, nil
	}

	// 并行请求两个考试安排接口，减少总等待时间
	// 使用 context.WithCancel 确保任一请求失败时另一个协程及时退出
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type examResp struct {
		html string
		err  error
	}
	chC := make(chan examResp, 1)
	chD := make(chan examResp, 1)
	go func() {
		html, err := s.jwxt_client.GetJwxtCExamSchedule(sysUserAccount, password, params)
		select {
		case chC <- examResp{html, err}:
		case <-ctx.Done():
		}
	}()
	go func() {
		html, err := s.jwxt_client.GetJwxtDExamSchedule(sysUserAccount, password, params)
		select {
		case chD <- examResp{html, err}:
		case <-ctx.Done():
		}
	}()

	rC := <-chC
	if rC.err != nil {
		cancel()
		return nil, rC.err
	}
	rD := <-chD
	if rD.err != nil {
		cancel()
		return nil, rD.err
	}

	// 分别解析
	list1 := common.ParseExamSchedule(rC.html, common.CExamSchedule)
	list2 := common.ParseExamSchedule(rD.html, common.DExamSchedule)

	// 合并两个列表
	allList := append(list1, list2...)

	// 按考试时间先后排序（解析 ExamTime 中的起始时间）
	sort.Slice(allList, func(i, j int) bool {
		tI, errI := parseExamTime(allList[i].ExamTime)
		tJ, errJ := parseExamTime(allList[j].ExamTime)
		if errI != nil || errJ != nil {
			return errI == nil && errJ != nil // 能解析的排在前面
		}
		return tI.Before(tJ)
	})

	// 写入缓存（3 小时过期）
	if err := common.RedisSetJSON(
		ctx,
		cacheKey,
		allList,
		3*time.Hour+common.AddRandomTimeShift(-30*time.Minute, 30*time.Minute),
	); err != nil {
		common.SysError("写入考试安排缓存失败: " + err.Error())
	}

	return allList, nil
}

// parseExamTime 解析考试时间字符串中的起始时间
// ExamTime 格式示例："2026-06-30 08:00-10:00" 或 "2026-06-22 13:20~14:20"
func parseExamTime(s string) (time.Time, error) {
	// 前 16 个字符固定为 "YYYY-MM-DD HH:MM"
	if len(s) >= 16 {
		return time.Parse("2006-01-02 15:04", s[:16])
	}
	return time.Time{}, fmt.Errorf("无法解析考试时间: %s", s)
}

// GetJwxtClassSchedule 查询课程表
func (s JwxtService) GetJwxtClassSchedule(userID string, params types.JwxtClassScheduleRequest) (string, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(context.Background(), userID)
	if err != nil {
		return "", err
	}
	html, err := s.jwxt_client.GetJwxtClassSchedule(sysUserAccount, password, params)
	if err != nil {
		return "", err
	}

	return html, nil
}

// GetJwxtWeeklySchedule 按日期查询周课表（缓存 3 天左右）
func (s JwxtService) GetJwxtWeeklySchedule(ctx context.Context, userID string, params types.JwxtWeeklyScheduleRequest) ([]types.JwxtCourseItem, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 尝试从缓存获取
	cacheKey := common.CacheKeyJwxtWeekly(userID, params.Rq)
	var cached []types.JwxtCourseItem
	if err := common.RedisGetJSON(ctx, cacheKey, &cached); err == nil && cached != nil {
		return cached, nil
	}

	html, err := s.jwxt_client.GetJwxtWeeklySchedule(sysUserAccount, password, params)
	if err != nil {
		return nil, err
	}

	courses := common.ParseJwxtWeeklySchedule(html)

	// 写入缓存（3 天过期）
	if err := common.RedisSetJSON(
		ctx,
		cacheKey,
		courses,
		72*time.Hour+common.AddRandomTimeShift(-4*time.Hour, 4*time.Hour),
	); err != nil {
		common.SysError("写入周课表缓存失败: " + err.Error())
	}

	return courses, nil
}

// GetJwxtDailySchedule 按日期查询当日课表（缓存 3 小时）
func (s JwxtService) GetJwxtDailySchedule(ctx context.Context, userID string, params types.JwxtWeeklyScheduleRequest) ([]types.JwxtCourseItem, error) {
	// 尝试从缓存获取
	cacheKey := common.CacheKeyJwxtDaily(userID, params.Rq)
	var cached []types.JwxtCourseItem
	if err := common.RedisGetJSON(ctx, cacheKey, &cached); err == nil && cached != nil {
		return cached, nil
	}

	// 先获取整周课表
	courses, err := s.GetJwxtWeeklySchedule(ctx, userID, params)
	if err != nil {
		return nil, err
	}

	// 解析日期，确定星期几
	var dayOfWeek int
	if params.Rq != "" {
		t, err := time.Parse("2006-01-02", params.Rq)
		if err == nil {
			// time.Weekday: Sunday=0, Monday=1, ..., Saturday=6
			// day_of_week: 1=星期一 ... 7=星期日
			dayOfWeek = int(t.Weekday())
			if dayOfWeek == 0 {
				dayOfWeek = 7 // Sunday -> 7
			}
		}
	}

	if dayOfWeek == 0 {
		return nil, fmt.Errorf("无效日期: %s", params.Rq)
	}

	// 过滤出当天的课程
	var daily []types.JwxtCourseItem
	for _, c := range courses {
		if c.DayOfWeek == dayOfWeek {
			daily = append(daily, c)
		}
	}

	// 写入缓存（3 小时过期）
	if err := common.RedisSetJSON(
		ctx,
		cacheKey,
		daily,
		3*time.Hour + common.AddRandomTimeShift(-30*time.Minute, 30*time.Minute),
	); err != nil {
		common.SysError("写入当日课表缓存失败: " + err.Error())
	}

	return daily, nil
}
