package log

// ---------- 包级便捷函数（委托到 Default） ----------

func CreateLoginLog(log *LoginLog) error {
	return Default.CreateLoginLog(log)
}

func BatchCreateLoginLogs(logs []LoginLog) error {
	return Default.BatchCreateLoginLogs(logs)
}

func CreateOperationLog(log *OperationLog) error {
	return Default.CreateOperationLog(log)
}

func BatchCreateOperationLogs(logs []OperationLog) error {
	return Default.BatchCreateOperationLogs(logs)
}
