package domain

import (
	"encoding/json"

	"github.com/domye/campus/pkg/password"
)

// GenerateStuTaskId 生成签到任务ID
func GenerateStuTaskId(lat, lng, accuracyStr, date, taskId string) string {
	data := map[string]string{
		"latitude":         lat,
		"longitude":        lng,
		"locationAccuracy": accuracyStr,
		"signDate":         date,
		"taskId":           taskId,
		"fileId":           "",
	}
	jsonBytes, _ := json.Marshal(data)
	return password.MD5Hash(string(jsonBytes))
}
