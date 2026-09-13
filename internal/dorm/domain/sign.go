package domain

import (
	"encoding/json"

	"github.com/domye/campus/pkg/password"
)

// stuTaskIDFields 签到任务ID字段，保持字段顺序与前端 JS 一致
// JS 顺序: latitude, longitude, locationAccuracy, signDate, taskId, fileId
type stuTaskIDFields struct {
	Latitude         string `json:"latitude"`
	Longitude        string `json:"longitude"`
	LocationAccuracy string `json:"locationAccuracy"`
	SignDate         string `json:"signDate"`
	TaskID           string `json:"taskId"`
	FileID           string `json:"fileId"`
}

// GenerateStuTaskID 生成签到任务ID，与前端 JS 的 stuTaskID 计算方式保持一致
// 前端: stuTaskID = MD5(JSON.stringify({latitude, longitude, locationAccuracy, signDate, taskId, fileId}))
func GenerateStuTaskID(lat, lng, accuracyStr, date, taskID string) string {
	data := stuTaskIDFields{
		Latitude:         lat,
		Longitude:        lng,
		LocationAccuracy: accuracyStr,
		SignDate:         date,
		TaskID:           taskID,
		FileID:           "",
	}
	jsonBytes, _ := json.Marshal(data)
	return password.MD5Hash(string(jsonBytes))
}
