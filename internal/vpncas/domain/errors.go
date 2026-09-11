package domain

import "errors"

// ErrCaptchaRequired 验证码已启用，需要在浏览器中完成登录
var ErrCaptchaRequired = errors.New("验证码已启用，请在浏览器中完成登录")
