package service

import (
	"fmt"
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
		existing.Username = username
		existing.Password = password
		if err := model.UpdateSysUser(existing); err != nil {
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

// GetJwxtExamSchedule 查询考试安排
func GetJwxtExamSchedule(userID string, params types.JwxtExamScheduleRequest) ([]types.JwxtExamScheduleResponse, error) {
	CGradehtml, err := client.GetJwxtCExamSchedule(userID, params)
	if err != nil {
		return nil, err
	}
	dGradehtml, err := client.GetJwxtDExamSchedule(userID, params)
	if err != nil {
		return nil, err
	}

	// 2. 分别解析
	list1 := common.ParseExamSchedule(CGradehtml, common.CExamSchedule)
	list2 := common.ParseExamSchedule(dGradehtml, common.DExamSchedule)

	// 3. 合并两个列表（核心代码）
	allList := append(list1, list2...)
	return allList, nil
}

// GetJwxtExamSchedule 查询考试安排
func GetJwxtClassSchedule(userID string, params types.JwxtClassScheduleRequest) (string, error) {
	html, err := client.GetJwxtClassSchedule(userID, params)
	if err != nil {
		return "", err
	}

	return html, nil
}
