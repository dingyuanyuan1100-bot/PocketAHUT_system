package ext_sys_user

// SysUser 用户子系统绑定
type SysUser struct {
	UserID      string `gorm:"primaryKey;size:32" json:"user_id"`
	SysCode     string `gorm:"primaryKey;size:32" json:"sys_code"`
	Username    string `json:"username" gorm:"size:64;not null"`
	Password    string `json:"password" gorm:"not null" validate:"min=6,max=20"`
	VpnEnabled  *bool  `json:"vpn_enabled,omitempty" gorm:"comment:教务系统是否走VPN代理，NULL=直连"`
	CreatedAt   int    `json:"created_at" gorm:"autoCreateTime"`
	LastLoginAt int    `json:"last_login_at" gorm:"default:0"`
}
