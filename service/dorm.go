package service

import (
	"fmt"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/dao"
	"github.com/domye/campus/model"
)

// BindDorm 绑定晚寝系统
func BindDorm(userID int, username, password string) (*model.DormBindResponse, error) {
	loginResp, err := client.DormLogin(username, password)
	if err != nil {
		return nil, err
	}

	sysUser := &model.SysUser{
		UserID:   userID,
		SysCode:  common.DormSysCode,
		Username: username,
		Password: password,
	}
	if existing, _ := dao.GetSysUserByUserID(userID, common.DormSysCode); existing != nil {
		existing.Username = username
		existing.Password = password
		if err := dao.UpdateSysUser(existing); err != nil {
			return nil, fmt.Errorf("更新密码失败: %w", err)
		}
	} else {
		if err := dao.CreateSysUser(sysUser); err != nil {
			return nil, fmt.Errorf("保存密码失败: %w", err)
		}
	}

	if err := common.SetSysCredential(userID, common.DormSysCode, loginResp.RefreshToken); err != nil {
		return nil, fmt.Errorf("存储凭证失败: %w", err)
	}

	return &model.DormBindResponse{
		SysCode:  common.DormSysCode,
		Username: loginResp.Username,
		NickName: loginResp.NickName,
		BindTime: int64(loginResp.ExpiresIn),
	}, nil
}

// GetDormTaskInfo 获取宿舍任务信息
func GetDormTaskInfo(userID int, taskID, signDate string) (*model.DormTaskResponse, error) {
	var result model.DormTaskResponse
	err := client.DormRequest(userID, "GET", "/api/flySource-yxgl/dormSignTask/getTaskByIdForApp", map[string]string{
		"taskId":   taskID,
		"signDate": signDate,
	}, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}