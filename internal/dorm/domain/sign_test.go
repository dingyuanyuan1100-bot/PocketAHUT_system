package domain

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/domye/campus/pkg/password"
)

// TestGenerateStuTaskId_JSONOrder 验证 JSON 字段顺序与 JavaScript 一致
func TestGenerateStuTaskId_JSONOrder(t *testing.T) {
	// JS 对象写入顺序: latitude, longitude, locationAccuracy, signDate, taskId, fileId
	// Go map 用字母序: fileId, latitude, locationAccuracy, longitude, signDate, taskId
	// 必须使用 struct 保持 JS 顺序
	type stuTaskIDFields struct {
		Latitude         string `json:"latitude"`
		Longitude        string `json:"longitude"`
		LocationAccuracy string `json:"locationAccuracy"`
		SignDate         string `json:"signDate"`
		TaskId           string `json:"taskId"`
		FileId           string `json:"fileId"`
	}
	data := stuTaskIDFields{
		Latitude:         "31.68216",
		Longitude:        "118.49853",
		LocationAccuracy: "5068.6",
		SignDate:         "2026-07-14",
		TaskId:           "4a9c58bcf419eb9b0b48b947733a47b7",
		FileId:           "",
	}
	jsonBytes, _ := json.Marshal(data)
	jsonStr := string(jsonBytes)

	// JS 预期: JSON.stringify({latitude:"31.68216", longitude:"118.49853", locationAccuracy:"5068.6", signDate:"2026-07-14", taskId:"4a9c58bcf419eb9b0b48b947733a47b7", fileId:""})
	expected := `{"latitude":"31.68216","longitude":"118.49853","locationAccuracy":"5068.6","signDate":"2026-07-14","taskId":"4a9c58bcf419eb9b0b48b947733a47b7","fileId":""}`
	if jsonStr != expected {
		t.Fatalf("JSON 字段顺序不匹配\n  got:      %s\n  expected: %s", jsonStr, expected)
	}
	t.Logf("JSON: %s", jsonStr)
	t.Logf("MD5: %s", password.MD5Hash(jsonStr))
}

// TestGenerateStuTaskId 验证 GenerateStuTaskId 生成结果与前端一致
func TestGenerateStuTaskId(t *testing.T) {
	result := GenerateStuTaskId("31.68216", "118.49853", "5068.6", "2026-07-14", "4a9c58bcf419eb9b0b48b947733a47b7")
	t.Logf("GenerateStuTaskId result: %s", result)

	// 验证内部 JSON 顺序正确
	expectedJSON := `{"latitude":"31.68216","longitude":"118.49853","locationAccuracy":"5068.6","signDate":"2026-07-14","taskId":"4a9c58bcf419eb9b0b48b947733a47b7","fileId":""}`
	expectedHash := password.MD5Hash(expectedJSON)
	if result != expectedHash {
		t.Fatalf("stuTaskId 不匹配\n  got:      %s\n  expected: %s\n  json:     %s", result, expectedHash, expectedJSON)
	}
}

// TestMapJSONOrder 验证 map 和 struct JSON 输出的差异
func TestMapJSONOrder(t *testing.T) {
	mapData := map[string]string{
		"latitude":         "31.68216",
		"longitude":        "118.49853",
		"locationAccuracy": "5068.6",
		"signDate":         "2026-07-14",
		"taskId":           "4a9c58bcf419eb9b0b48b947733a47b7",
		"fileId":           "",
	}
	mapBytes, _ := json.Marshal(mapData)
	mapStr := string(mapBytes)

	fmt.Printf("DEBUG map:    %s\n", mapStr)

	// map 应该是字母序: fileId, latitude, locationAccuracy, longitude, signDate, taskId
	expectedMap := `{"fileId":"","latitude":"31.68216","locationAccuracy":"5068.6","longitude":"118.49853","signDate":"2026-07-14","taskId":"4a9c58bcf419eb9b0b48b947733a47b7"}`
	if mapStr != expectedMap {
		t.Errorf("Map JSON order unexpected:\n  got:      %s\n  expected: %s", mapStr, expectedMap)
	}
}
