package domain

// AccountStatus 校园网账户状态（来自 Dr.COM dashboard SSR）
type AccountStatus struct {
	UsedMinutes string `json:"used_minutes"` // 已用时长（分钟）
	UsedTraffic string `json:"used_traffic"` // 已用流量（M）
}

// LoginHistoryItem 上网记录（getLoginHistory JSON 按位置映射）
type LoginHistoryItem struct {
	OnlineTime  string  `json:"online_time"`  // 上线时间（毫秒时间戳）
	OfflineTime string  `json:"offline_time"` // 注销时间（毫秒时间戳）
	IP          string  `json:"ip"`           // IP 地址
	MAC         string  `json:"mac"`          // MAC 信息
	Duration    int     `json:"duration"`     // 使用时长（分钟）
	Traffic     float64 `json:"traffic"`      // 使用流量（M）
	Terminal    string  `json:"terminal"`     // 终端类型
}

// OnlineDevice 在线设备（getOnlineList JSON）
type OnlineDevice struct {
	OnlineTime string `json:"online_time"`  // 上线时间
	IP         string `json:"ip"`           // IP 地址
	MAC        string `json:"mac"`          // MAC 信息
	Duration   int    `json:"duration"`     // 使用时长
	Traffic    string `json:"traffic"`      // 使用流量
	HostName   string `json:"host_name"`    // 主机名
	Terminal   string `json:"terminal"`     // 终端类型
	SessionID  string `json:"session_id"`   // 会话 ID（注销用）
}

// OfflineResult 强制离线结果
type OfflineResult struct {
	Success bool `json:"success"`
}

// BoundDevice 绑定设备（myMac SSR HTML）
type BoundDevice struct {
	Online      string `json:"online"`       // 在线状态
	MAC         string `json:"mac"`          // MAC 地址
	Terminal    string `json:"terminal"`     // 终端信息
	LastLoginAt string `json:"last_login_at"` // 最近登录时间
	LastLoginIP string `json:"last_login_ip"` // 最近登录 IP
}
