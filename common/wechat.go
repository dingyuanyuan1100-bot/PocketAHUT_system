package common

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/domye/campus/config"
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
	cfg := config.GetConfig()
	weChatConfig = WeChatMiniConfig{
		AppID:     cfg.WeChat.AppID,
		AppSecret: cfg.WeChat.AppSecret,
	}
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
		return nil, fmt.Errorf("请求微信接口失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result WeChatSessionResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("微信接口错误: %s (code: %d)", result.ErrMsg, result.ErrCode)
	}

	return &result, nil
}
