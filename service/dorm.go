package service

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/dao"
	"github.com/domye/campus/model"
)

// DormLogin 登录晚寝系统
func DormLogin(username, password string) (*model.DormLoginResponse, error) {
	// MD5 加密密码
	md5Password := common.MD5Hash(password)

	// 构建表单数据
	formData := url.Values{
		"tenantId":   {"000000"},
		"username":   {username},
		"password":   {md5Password},
		"type":       {"account"},
		"grant_type": {"password"},
		"scope":      {"all"},
	}

	// 创建请求
	req, err := http.NewRequest("POST", common.DormLoginURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	common.SetDormRequestHeaders(req)
	// 发送请求
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var loginResp model.DormLoginResponse
	if err := json.Unmarshal(body, &loginResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w, body: %s", err, string(body))
	}

	// 检查是否登录成功
	if loginResp.RefreshToken == "" {
		// 尝试解析错误信息
		var errResp map[string]interface{}
		if err := json.Unmarshal(body, &errResp); err == nil {
			if msg, ok := errResp["msg"].(string); ok {
				return nil, errors.New(msg)
			}
		}
		return nil, errors.New("登录失败，未获取到 token")
	}

	return &loginResp, nil
}

// GenerateDormSign 生成晚寝系统签名
func GenerateDormSign(fullURL, token string) string {
	timestamp := time.Now().UnixMilli()

	// 解析 URL 获取 path
	parsedURL, err := url.Parse(fullURL)
	if err != nil {
		parsedURL = &url.URL{Path: fullURL}
	}
	apiPath := parsedURL.Path
	apiURL := apiPath + "?sign="

	innerHash := common.MD5Hash(fmt.Sprintf("%d%s", timestamp, token))

	finalHash := common.MD5Hash(apiURL + innerHash)

	return finalHash + "1." + base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%d", timestamp)))
}

// BindDorm 绑定晚寝系统
func BindDorm(userID int, username, password string) (*model.DormBindResponse, error) {
	// 1. 登录晚寝系统
	loginResp, err := DormLogin(username, password)
	if err != nil {
		return nil, err
	}

	// 2. 存储密码到数据库（用于静默重新登录）
	existingSysUser, err := dao.GetSysUserByUserID(userID, common.DormSysCode)
	if err != nil {
		// 不存在，创建新记录
		sysUser := &model.SysUser{
			UserID:   userID,
			SysCode:  common.DormSysCode,
			Username: username,
			Password: password,
		}
		if err := dao.CreateSysUser(sysUser); err != nil {
			return nil, fmt.Errorf("保存密码失败: %w", err)
		}
	} else {
		// 已存在，更新密码
		existingSysUser.Username = username
		existingSysUser.Password = password
		if err := dao.UpdateSysUser(existingSysUser); err != nil {
			return nil, fmt.Errorf("更新密码失败: %w", err)
		}
	}

	// 3. 存储 token 到 Redis
	if err := common.SetSysCredential(userID, common.DormSysCode, loginResp.RefreshToken); err != nil {
		return nil, fmt.Errorf("存储凭证失败: %w", err)
	}

	return &model.DormBindResponse{
		SysCode:  common.DormSysCode,
		Username: loginResp.Username,
		NickName: loginResp.NickName,
		BindTime: time.Now().Unix(),
	}, nil
}

// GetDormCredential 获取晚寝系统凭证（用于业务请求）
func GetDormCredential(userID int) (string, error) {
	cred, err := common.GetSysCredential(userID, common.DormSysCode)
	if err != nil || cred == nil {
		return "", errors.New("未绑定晚寝系统")
	}
	return cred.Token, nil
}

// RefreshDormToken 刷新晚寝系统 Token（如果过期）
func RefreshDormToken(userID int) (string, error) {
	// 从数据库获取用户名和密码
	sysUser, err := dao.GetSysUserByUserID(userID, common.DormSysCode)
	if err != nil {
		return "", errors.New("未绑定晚寝系统")
	}

	// 重新登录
	loginResp, err := DormLogin(sysUser.Username, sysUser.Password)
	if err != nil {
		return "", fmt.Errorf("重新登录失败: %w", err)
	}

	// 更新 Redis 中的 token
	if err := common.SetSysCredential(userID, common.DormSysCode, loginResp.RefreshToken); err != nil {
		return "", fmt.Errorf("更新凭证失败: %w", err)
	}

	return loginResp.RefreshToken, nil
}

// GetDormTaskInfo 获取宿舍任务信息
func GetDormTaskInfo(userID int, taskID, signDate string) (*model.DormTaskResponse, error) {
	// 获取 token
	token, err := GetDormCredential(userID)
	if err != nil {
		return nil, err
	}

	// 构建请求 URL
	baseURL := "https://xskq.ahut.edu.cn/api/flySource-yxgl/dormSignTask/getTaskByIdForApp"
	fullURL := fmt.Sprintf("%s?taskId=%s&signDate=%s", baseURL, taskID, signDate)

	// 创建请求
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("User-Agent", common.UA)
	req.Header.Set("FlySource-Auth", "bearer "+token)
	req.Header.Set("FlySource-sign", GenerateDormSign(fullURL, token))

	// 发送请求
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var taskResp model.DormTaskResponse
	if err := json.Unmarshal(body, &taskResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w, body: %s", err, string(body))
	}

	return &taskResp, nil
}
