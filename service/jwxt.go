package service

import (
	"fmt"
	"sort"
	"time"

	"github.com/domye/campus/types"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
)

// BindJwxt 绑定教务系统
func BindJwxt(userID, username, password string) (*types.JwxtBindResponse, error) {
	// 尝试登录验证账号
	loginResp, err := client.JwxtLogin(username, password)
	if err != nil {
		return nil, fmt.Errorf("登录失败: %w", err)
	}

	// 保存绑定信息
	sysUser := &model.SysUser{
		UserID:   userID,
		SysCode:  common.JwxtSysCode,
		Username: username,
		Password: password,
	}

	// 检查是否已绑定
	if existing, _ := model.GetSysUserByUserID(userID, common.JwxtSysCode); existing != nil {
		// 更新绑定
		if err := model.DB.Model(&model.SysUser{}).
			Where("user_id = ? AND sys_code = ?", userID, common.JwxtSysCode).
			Updates(map[string]any{
				"username": username,
				"password": password,
			}).Error; err != nil {
			return nil, fmt.Errorf("更新绑定失败: %w", err)
		}
	} else {
		// 新建绑定
		if err := model.CreateSysUser(sysUser); err != nil {
			return nil, fmt.Errorf("保存绑定失败: %w", err)
		}
	}

	return &types.JwxtBindResponse{
		SysCode:  common.JwxtSysCode,
		Username: loginResp.Username,
		Message:  loginResp.Message,
		BindTime: time.Now().Unix(),
	}, nil
}

// GetJwxtGrades 查询成绩
func GetJwxtGrades(userID string, params types.JwxtGradeQueryRequest) (string, error) {
	return client.GetJwxtGrades(userID, params)
}

// GetJwxtExamSchedule 查询考试安排（缓存 3 小时）
func GetJwxtExamSchedule(userID string, params types.JwxtExamScheduleRequest) ([]types.JwxtExamScheduleResponse, error) {
	sysUser, err := model.GetSysUserByUserID(userID, common.JwxtSysCode)
	if err != nil {
		return nil, fmt.Errorf("未绑定教务系统: %w", err)
	}
	cacheKey := common.CacheKeyJwxtExam(sysUser.Username, params.Semester)

	// 尝试从缓存获取
	var cached []types.JwxtExamScheduleResponse
	if err := common.RedisGetJSON(cacheKey, &cached); err == nil && cached != nil {
		return cached, nil
	}

	CGradehtml, err := client.GetJwxtCExamSchedule(userID, params)
	if err != nil {
		return nil, err
	}
	dGradehtml, err := client.GetJwxtDExamSchedule(userID, params)
	if err != nil {
		return nil, err
	}

	// 分别解析
	list1 := common.ParseExamSchedule(CGradehtml, common.CExamSchedule)
	list2 := common.ParseExamSchedule(dGradehtml, common.DExamSchedule)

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
	if err := common.RedisSetJSON(cacheKey, allList, 3*time.Hour); err != nil {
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

// GetJwxtExamSchedule 查询考试安排
func GetJwxtClassSchedule(userID string, params types.JwxtClassScheduleRequest) (string, error) {
	html, err := client.GetJwxtClassSchedule(userID, params)
	if err != nil {
		return "", err
	}

	return html, nil
}

// GetJwxtWeeklySchedule 按日期查询周课表（缓存 3 天）
func GetJwxtWeeklySchedule(userID string, params types.JwxtWeeklyScheduleRequest) ([]types.JwxtCourseItem, error) {
	sysUser, err := model.GetSysUserByUserID(userID, common.JwxtSysCode)
	if err != nil {
		return nil, fmt.Errorf("未绑定教务系统: %w", err)
	}
	cacheKey := common.CacheKeyJwxtWeekly(sysUser.Username, params.Rq)

	// 尝试从缓存获取
	var cached []types.JwxtCourseItem
	if err := common.RedisGetJSON(cacheKey, &cached); err == nil && cached != nil {
		return cached, nil
	}

	html, err := client.GetJwxtWeeklySchedule(userID, params)
	if err != nil {
		return nil, err
	}

	courses := common.ParseJwxtWeeklySchedule(html)

	// 写入缓存（3 天过期）
	if err := common.RedisSetJSON(cacheKey, courses, 72*time.Hour); err != nil {
		common.SysError("写入周课表缓存失败: " + err.Error())
	}

	return courses, nil
}

// GetJwxtDailySchedule 按日期查询当日课表（缓存 3 小时）
func GetJwxtDailySchedule(userID string, params types.JwxtWeeklyScheduleRequest) ([]types.JwxtCourseItem, error) {
	sysUser, err := model.GetSysUserByUserID(userID, common.JwxtSysCode)
	if err != nil {
		return nil, fmt.Errorf("未绑定教务系统: %w", err)
	}
	cacheKey := common.CacheKeyJwxtDaily(sysUser.Username, params.Rq)

	// 尝试从缓存获取
	var cached []types.JwxtCourseItem
	if err := common.RedisGetJSON(cacheKey, &cached); err == nil && cached != nil {
		return cached, nil
	}

	// 先获取整周课表
	courses, err := GetJwxtWeeklySchedule(userID, params)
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
	if err := common.RedisSetJSON(cacheKey, daily, 3*time.Hour); err != nil {
		common.SysError("写入当日课表缓存失败: " + err.Error())
	}

	return daily, nil
}
