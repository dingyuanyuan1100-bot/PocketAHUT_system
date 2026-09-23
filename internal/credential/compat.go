package credential

// EncryptSysPassword 已废弃（密码不再落库）。
// 保留签名以兼容测试中的 encryptPwd helper，直接返回明文。
func EncryptSysPassword(password string) (string, error) {
	return password, nil
}
