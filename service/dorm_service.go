package service

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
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

const (
	// DormSysCode 晚寝系统代码
	DormSysCode = "dorm"
	// DormLoginURL 晚寝系统登录地址
	DormLoginURL = "https://xskq.ahut.edu.cn/api/flySource-auth/oauth/token"
	// DormBasicAuth 固定 Basic 认证头
	DormBasicAuth = "Basic Zmx5c291cmNlX3dpc2VfYXBwOkRBNzg4YXNkVURqbmFzZF9mbHlzb3VyY2VfZHNkYWREQUlVaXV3cWU="
)

// DormLoginRequest 晚寝系统登录请求
type DormLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"` // 原始密码，服务端会 MD5 加密
}

// DormLoginResponse 晚寝系统登录响应
type DormLoginResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
	UserId       int    `json:"user_id"`
	Username     string `json:"username"`
	NickName     string `json:"nick_name"`
}

// DormBindResponse 绑定结果响应
type DormBindResponse struct {
	SysCode   string `json:"sys_code"`
	Username  string `json:"username"`
	NickName  string `json:"nick_name"`
	BindTime  int64  `json:"bind_time"`
	IsNewBind bool   `json:"is_new_bind"`
}

// MD5Hash 计算 MD5 哈希值
func MD5Hash(text string) string {
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}

// DormLogin 登录晚寝系统
func DormLogin(username, password string) (*DormLoginResponse, error) {
	// MD5 加密密码
	md5Password := MD5Hash(password)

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
	req, err := http.NewRequest("POST", DormLoginURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Mobile Safari/537.36 MicroMessenger/8.0.38.2401(0x28002658) ProcessChannel/tools WeChat/arm64 Weixin NetType/WIFI Language/zh_CN ABI/arm64")
	req.Header.Set("Authorization", DormBasicAuth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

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
	var loginResp DormLoginResponse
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

	// innerHash = md5(timestamp + token)
	innerHash := MD5Hash(fmt.Sprintf("%d%s", timestamp, token))

	// finalHash = md5(apiUrl + innerHash)
	finalHash := MD5Hash(apiURL + innerHash)

	// return finalHash + "1." + base64(timestamp)
	return finalHash + "1." + base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%d", timestamp)))
}

// DormRequest 带认证的请求
func DormRequest(method, fullURL, token string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequest(method, fullURL, body)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Mobile Safari/537.36 MicroMessenger/8.0.38.2401(0x28002658) ProcessChannel/tools WeChat/arm64 Weixin NetType/WIFI Language/zh_CN ABI/arm64")
	req.Header.Set("FlySource-Auth", "bearer "+token)
	req.Header.Set("FlySource-sign", GenerateDormSign(fullURL, token))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	return respBody, nil
}

// BindDorm 绑定晚寝系统
func BindDorm(userID int, username, password string) (*DormBindResponse, error) {
	// 1. 登录晚寝系统
	loginResp, err := DormLogin(username, password)
	if err != nil {
		return nil, err
	}

	// 2. 存储密码到数据库（用于静默重新登录）
	var isNewBind bool
	existingSysUser, err := dao.GetSysUserByUserID(userID, DormSysCode)
	if err != nil {
		// 不存在，创建新记录
		sysUser := &model.SysUser{
			UserID:   userID,
			SysCode:  DormSysCode,
			Username: username,
			Password: password, // TODO: 考虑加密存储
		}
		if err := dao.CreateSysUser(sysUser); err != nil {
			return nil, fmt.Errorf("保存密码失败: %w", err)
		}
		isNewBind = true
	} else {
		// 已存在，更新密码
		existingSysUser.Username = username
		existingSysUser.Password = password
		if err := dao.UpdateSysUser(existingSysUser); err != nil {
			return nil, fmt.Errorf("更新密码失败: %w", err)
		}
		isNewBind = false
	}

	// 3. 存储 token 到 Redis
	if err := common.SetSysCredential(userID, DormSysCode, loginResp.RefreshToken); err != nil {
		return nil, fmt.Errorf("存储凭证失败: %w", err)
	}

	return &DormBindResponse{
		SysCode:   DormSysCode,
		Username:  loginResp.Username,
		NickName:  loginResp.NickName,
		BindTime:  time.Now().Unix(),
		IsNewBind: isNewBind,
	}, nil
}

// GetDormCredential 获取晚寝系统凭证（用于业务请求）
func GetDormCredential(userID int) (string, error) {
	cred, err := common.GetSysCredential(userID, DormSysCode)
	if err != nil || cred == nil {
		return "", errors.New("未绑定晚寝系统")
	}
	return cred.Token, nil
}

// RefreshDormToken 刷新晚寝系统 Token（如果过期）
func RefreshDormToken(userID int) (string, error) {
	// 从数据库获取用户名和密码
	sysUser, err := dao.GetSysUserByUserID(userID, DormSysCode)
	if err != nil {
		return "", errors.New("未绑定晚寝系统")
	}

	// 重新登录
	loginResp, err := DormLogin(sysUser.Username, sysUser.Password)
	if err != nil {
		return "", fmt.Errorf("重新登录失败: %w", err)
	}

	// 更新 Redis 中的 token
	if err := common.SetSysCredential(userID, DormSysCode, loginResp.RefreshToken); err != nil {
		return "", fmt.Errorf("更新凭证失败: %w", err)
	}

	return loginResp.RefreshToken, nil
}

// DeleteDormBind 删除晚寝系统绑定
func DeleteDormBind(userID int) error {
	return dao.DeleteSysUser(userID, DormSysCode)
}