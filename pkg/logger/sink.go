package logger

// PersistSink 日志批量持久化接口，由 storage 层实现。
// 依赖方向：storage → pkg/logger（合法）；pkg/logger 不感知具体实现。
type PersistSink interface {
	BatchCreateOperationLogs(entries []OperationLogEntry) error
	BatchCreateLoginLogs(entries []LoginLogEntry) error
}
