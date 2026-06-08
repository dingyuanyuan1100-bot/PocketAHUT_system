package service

import (
	"fmt"
	"github.com/domye/campus/types"
	"time"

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
