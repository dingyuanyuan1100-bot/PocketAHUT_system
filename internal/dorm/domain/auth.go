package domain

// DormLoginRequest 晚寝系统登录请求
type DormLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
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
	SysCode  string `json:"sys_code"`
	Username string `json:"username"`
	NickName string `json:"nick_name"`
	BindTime int64  `json:"bind_time"`
}
