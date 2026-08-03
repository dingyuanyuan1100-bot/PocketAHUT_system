package application

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/httputil"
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

// wechatHTTPClient 微信接口 resty 客户端（包级单例）。
// 统一走 httputil.NewRestyClient 的默认超时/重试策略。
var wechatHTTPClient = httputil.NewRestyClient("https://api.weixin.qq.com", nil, "", nil)

// InitWeChatConfig 初始化微信配置
// 由 cmd/server 启动时调用；GetWeChatOpenID 前必须已初始化。
func InitWeChatConfig() {
	cfg := config.GetConfig()
	weChatConfig = WeChatMiniConfig{
		AppID:     cfg.WeChat.AppID,
		AppSecret: cfg.WeChat.AppSecret,
	}
}

// GetWeChatOpenID 通过 code 获取微信 openid
// 支持并发调用；依赖 InitWeChatConfig 先行初始化（配置只读）。
func GetWeChatOpenID(code string) (*WeChatSessionResponse, error) {
	if weChatConfig.AppID == "" || weChatConfig.AppSecret == "" {
		return nil, errors.New("微信小程序配置未设置")
	}

	var result WeChatSessionResponse
	resp, err := wechatHTTPClient.R().
		SetQueryParams(map[string]string{
			"appid":      weChatConfig.AppID,
			"secret":     weChatConfig.AppSecret,
			"js_code":    code,
			"grant_type": "authorization_code",
		}).
		Get("/sns/jscode2session")
	if err != nil {
		return nil, fmt.Errorf("请求微信接口失败: %w", err)
	}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("解析微信响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("微信接口错误: %s (code: %d)", result.ErrMsg, result.ErrCode)
	}

	return &result, nil
}
