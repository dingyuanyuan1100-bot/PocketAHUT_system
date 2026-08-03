package application

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/domye/campus/internal/network/domain"
)

// userJSON 键值对正则（预编译，避免每次调用重复编译）
// 字符串值: "key":"value"；数字值: "key":value
var (
	userJSONStrRe = regexp.MustCompile(`"([^"]+)":"([^"]*)"`)
	userJSONNumRe = regexp.MustCompile(`"([^"]+)":([^,"}\]\s]+)`)
)

// userJSONField 从 window.user JSON 对象中提取字段值（兼容字符串与数字）
func userJSONField(s, key string) string {
	for _, m := range userJSONStrRe.FindAllStringSubmatch(s, -1) {
		if len(m) > 2 && m[1] == key {
			return m[2]
		}
	}
	for _, m := range userJSONNumRe.FindAllStringSubmatch(s, -1) {
		if len(m) > 2 && m[1] == key {
			return m[2]
		}
	}
	return ""
}

// parseAccountStatus 从 dashboard HTML 解析账户状态
// 数据源：window.user SSR 对象（useFlow/useTime/userName/userRealName）+ label 行（状态/计费方式/计费周期）
func parseAccountStatus(body []byte) *domain.AccountStatus {
	s := string(body)
	status := &domain.AccountStatus{}
	if v := userJSONField(s, "useFlow"); v != "" {
		status.UsedTraffic = v
	}
	if v := userJSONField(s, "useTime"); v != "" {
		status.UsedMinutes = v
	}
	return status
}

// ---------- getLoginHistory JSON 解析 ----------

// parseLoginHistory 解析上网记录数组
// 每项按位置: [上线ms, 注销ms, IP, MAC, 时长min, 流量MB, 计费方式, 金额, null, "#类型", 类型, 序号]
func parseLoginHistory(body []byte) ([]domain.LoginHistoryItem, error) {
	var raw [][]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	items := make([]domain.LoginHistoryItem, 0, len(raw))
	for _, row := range raw {
		item := domain.LoginHistoryItem{}
		if len(row) > 0 {
			item.OnlineTime = trimQuotes(string(row[0]))
		}
		if len(row) > 1 {
			item.OfflineTime = trimQuotes(string(row[1]))
		}
		if len(row) > 2 {
			item.IP = trimQuotes(string(row[2]))
		}
		if len(row) > 3 {
			item.MAC = trimQuotes(string(row[3]))
		}
		if len(row) > 4 {
			_ = json.Unmarshal(row[4], &item.Duration)
		}
		if len(row) > 5 {
			_ = json.Unmarshal(row[5], &item.Traffic)
		}
		if len(row) > 10 {
			item.Terminal = trimQuotes(string(row[10]))
		}
		items = append(items, item)
	}
	return items, nil
}

// ---------- getOnlineList JSON 解析 ----------

// parseOnlineList 解析在线设备列表
func parseOnlineList(body []byte) ([]domain.OnlineDevice, error) {
	var raw [][]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	devices := make([]domain.OnlineDevice, 0, len(raw))
	for _, row := range raw {
		device := domain.OnlineDevice{}
		if len(row) > 0 {
			device.OnlineTime = trimQuotes(string(row[0]))
		}
		if len(row) > 1 {
			device.IP = trimQuotes(string(row[1]))
		}
		if len(row) > 2 {
			device.MAC = trimQuotes(string(row[2]))
		}
		if len(row) > 3 {
			_ = json.Unmarshal(row[3], &device.Duration)
		}
		if len(row) > 4 {
			device.Traffic = trimQuotes(string(row[4]))
		}
		if len(row) > 5 {
			device.HostName = trimQuotes(string(row[5]))
		}
		if len(row) > 6 {
			device.Terminal = trimQuotes(string(row[6]))
		}
		devices = append(devices, device)
	}
	return devices, nil
}

// ---------- myMac SSR 解析 ----------

// macRowRegex 匹配 myMac 页设备卡片: MAC 地址值 + 终端 + 最近登录时间 + IP
// 注意：HTML 中 span 之间有换行/缩进，用 [\s\S] 跨行匹配
var macRowRegex = regexp.MustCompile(`MAC 地址</span><span class="value">([^<]+)</span>[\s\S]*?终端信息</span><span class="value">([^<]+)</span>[\s\S]*?最近登录时间</span><span class="value">([^<]+)</span>[\s\S]*?最近登录 IP</span><span class="value">([^<]+)</span>`)

// parseBoundDevices 从 myMac HTML 解析绑定设备列表
func parseBoundDevices(body []byte) []domain.BoundDevice {
	s := string(body)
	var devices []domain.BoundDevice
	for _, match := range macRowRegex.FindAllStringSubmatch(s, -1) {
		if len(match) < 5 {
			continue
		}
		devices = append(devices, domain.BoundDevice{
			MAC:         strings.TrimSpace(match[1]),
			Terminal:    strings.TrimSpace(match[2]),
			LastLoginAt: strings.TrimSpace(match[3]),
			LastLoginIP: strings.TrimSpace(match[4]),
		})
	}
	return devices
}

// ---------- 工具 ----------

func trimQuotes(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	if s == "null" {
		return ""
	}
	return s
}
