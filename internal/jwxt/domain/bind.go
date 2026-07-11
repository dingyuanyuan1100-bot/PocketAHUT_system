package domain

// JwxtBindResponse 教务系统绑定响应
type JwxtBindResponse struct {
	SysCode  string `json:"sys_code"`
	Username string `json:"username"`
	Message  string `json:"message"`
	BindTime int64  `json:"bind_time"`
}

// JwxtBindStatus 教务系统绑定状态
type JwxtBindStatus struct {
	Bound      bool   `json:"bound"`
	SysCode    string `json:"sys_code"`
	Username   string `json:"username"`
	CreatedAt  int    `json:"created_at"`
	LastUsedAt int    `json:"last_used_at"`
}
