package common

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// WeChatMiniConfig 微信小程序配置
type WeChatMiniConfig struct {
	AppID     string
	AppSecret string
}

// WeChatSessionResponse 微信登录响应
type WeChatSessionResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

var weChatConfig WeChatMiniConfig

// InitWeChatConfig 初始化微信配置
func InitWeChatConfig() {
	weChatConfig = WeChatMiniConfig{
		AppID:     os.Getenv("WECHAT_APPID"),
		AppSecret: os.Getenv("WECHAT_APPSECRET"),
	}
}

// GetWeChatConfig 获取微信配置
func GetWeChatConfig() WeChatMiniConfig {
	return weChatConfig
}

// GetWeChatOpenID 通过 code 获取微信 openid
func GetWeChatOpenID(code string) (*WeChatSessionResponse, error) {
	if weChatConfig.AppID == "" || weChatConfig.AppSecret == "" {
		return nil, errors.New("微信小程序配置未设置")
	}

	url := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		weChatConfig.AppID,
		weChatConfig.AppSecret,
		code,
	)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求微信接口失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	var result WeChatSessionResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("微信接口错误: %s (code: %d)", result.ErrMsg, result.ErrCode)
	}

	return &result, nil
}