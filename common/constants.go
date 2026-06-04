package common

import "time"

type contextKey string

// RequestIdContextKey 是一种自定义上下文键类型，用于避免冲突
var RequestIdContextKey contextKey = "request-id"

const (
	RequestIdKey         = "X-Oneapi-Request-Id"
	UpstreamRequestIdKey = "X-Upstream-Request-Id"
)

var StartTime = time.Now().Unix() // 单位：秒
var Version = "v0.0.0"            // 这个硬编码在构建时会自动被替换，无需手动更改
var SystemName = "ahut"

var DebugEnabled bool

var SyncFrequency int // unit is second

const (
	DormCode = "dorm"
)
