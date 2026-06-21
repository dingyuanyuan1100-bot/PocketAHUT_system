package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
)

// bodyWriter 捕获响应体的 ResponseWriter 包装
type bodyWriter struct {
	gin.ResponseWriter
	body bytes.Buffer
}

func (w *bodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// StatsMiddleware 全量请求自动采集中间件
// 自动记录每个 API 请求到 OperationLog，无需各控制器手动埋点
func StatsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		bw := &bodyWriter{ResponseWriter: c.Writer}
		c.Writer = bw

		c.Next()

		duration := time.Since(start).Milliseconds()
		userID := GetUserID(c)
		username := ""
		if u, exists := c.Get(ContextKeyUsername); exists {
			username = u.(string)
		}
		clientIP := c.ClientIP()
		path := c.Request.URL.Path
		method := c.Request.Method

		// 跳过文档等非业务路径
		// 跳过文档等非业务路径
		if strings.HasPrefix(path, "/docs") {
			return
		}

		// 从响应体中提取业务状态码和错误信息
		respBody := bw.body.Bytes()
		success, errMsg := parseResponse(respBody)

		// 记录查询参数
		queryParams := c.Request.URL.RawQuery
		detail := fmt.Sprintf(`{"path":"%s","method":"%s"}`, path, method)
		if queryParams != "" {
			detail = fmt.Sprintf(`{"path":"%s","method":"%s","query":"%s"}`, path, method, queryParams)
		}

		// 解析操作类型和动作
		opType := pathToOpType(path)
		action := pathToAction(method, path)

		// 异步写入 OperationLog + Redis 计数
		go recordRequest(userID, username, clientIP, path, method, detail, opType, action, success, duration, errMsg)
	}
}

// ---------- OperationLog 写入 ----------

func recordRequest(userID, username, ip, path, method, detail string, opType service.OpType, action string, success int, duration int64, errMsg string) {
	// 写入 OperationLog
	_ = model.CreateOperationLog(&model.OperationLog{
		UserID:       userID,
		Username:     username,
		IP:           ip,
		Type:         int(opType),
		Action:       action,
		Detail:       detail,
		Success:      success,
		ErrorMessage: errMsg,
		Duration:     duration,
		CreatedAt:    time.Now(),
	})

	// Redis 实时计数
	rdb := common.RDB
	if rdb == nil || !common.RedisEnabled {
		return
	}
	now := time.Now()
	date := now.Format("20060102")
	hour := now.Format("15")
	ctx := context.Background()

	_ = rdb.Incr(ctx, fmt.Sprintf("stats:%s:count", date))
	_ = rdb.Incr(ctx, fmt.Sprintf("stats:%s:pv:hour:%s", date, hour))
	if userID != "" {
		_ = rdb.Incr(ctx, fmt.Sprintf("stats:%s:user:%s", date, userID))
	}
	_ = rdb.Incr(ctx, fmt.Sprintf("stats:%s:ip:%s", date, ip))
	_ = rdb.Incr(ctx, fmt.Sprintf("stats:%s:path:%s", date, path))
	_ = rdb.ZIncrBy(ctx, "stats:top:path", 1, path)
	_ = rdb.ZIncrBy(ctx, "stats:top:ip", 1, ip)
}

// ---------- URL → 操作映射 ----------

func pathToOpType(path string) service.OpType {
	if strings.HasPrefix(path, "/user") {
		return service.OpTypeUser
	}
	if strings.HasPrefix(path, "/dorm") {
		return service.OpTypeDorm
	}
	if strings.HasPrefix(path, "/jwxt") {
		return service.OpTypeJwxt
	}
	if strings.HasPrefix(path, "/vpn") || strings.HasPrefix(path, "/vpncas") {
		return service.OpTypeVpnCas
	}
	if strings.HasPrefix(path, "/electricity") {
		return service.OpTypeElectricity
	}
	if strings.HasPrefix(path, "/classroom") {
		return service.OpTypeClassroom
	}
	if strings.HasPrefix(path, "/laundry") {
		return service.OpTypeLaundry
	}
	if strings.HasPrefix(path, "/news") {
		return service.OpTypeNews
	}
	if strings.HasPrefix(path, "/stats") {
		return service.OpTypeUser
	}
	return service.OpTypeUser
}

func pathToAction(method, path string) string {
	// 去掉末尾的 /
	path = strings.TrimSuffix(path, "/")
	// 取最后两级路径作为动作名
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) <= 1 {
		return method + "_" + path
	}
	// 取最后两级：user/login → user_login, jwxt/grades → jwxt_grades
	lastTwo := strings.Join(parts[len(parts)-2:], "_")
	return method + "_" + lastTwo
}

// ---------- 工具函数 ----------

// parseResponse 从响应体中提取业务成功状态和错误信息
// 返回 success(1/0) 和 errorMessage
func parseResponse(body []byte) (int, string) {
	if len(body) == 0 {
		return 1, ""
	}
	var resp common.Response
	if err := json.Unmarshal(body, &resp); err != nil {
		return 1, ""
	}
	if resp.Code == 200 {
		return 1, ""
	}
	return 0, resp.Message
}
