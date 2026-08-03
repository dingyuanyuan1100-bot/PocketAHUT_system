package parser

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/network/domain"
)

// userJSON 键值对正则（预编译，避免每次调用重复编译）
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

// ParseAccountStatus 从 dashboard HTML 解析账户状态
func ParseAccountStatus(body []byte) *domain.AccountStatus {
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

// ParseLoginHistory 解析上网记录数组
func ParseLoginHistory(body []byte) ([]domain.LoginHistoryItem, error) {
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

// ParseOnlineList 解析在线设备列表
func ParseOnlineList(body []byte) ([]domain.OnlineDevice, error) {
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

// ParseBoundDevices 从 myMac HTML 解析绑定设备列表。
func ParseBoundDevices(body []byte) []domain.BoundDevice {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil
	}

	var devices []domain.BoundDevice
	doc.Find("span").Each(func(_ int, s *goquery.Selection) {
		if strings.TrimSpace(s.Text()) != "MAC 地址" {
			return
		}
		container := cardContainer(s)
		if container == nil {
			return
		}
		devices = append(devices, domain.BoundDevice{
			MAC:         valueAfterLabel(container, "MAC 地址"),
			Terminal:    valueAfterLabel(container, "终端信息"),
			LastLoginAt: valueAfterLabel(container, "最近登录时间"),
			LastLoginIP: valueAfterLabel(container, "最近登录 IP"),
		})
	})
	return devices
}

// cardContainer 从 MAC 地址 label 向上定位包含 minValues 个 .value 的最近祖先（即设备卡片）。
// 返回 nil 表示未找到，说明该文本不构成设备卡片。
func cardContainer(labelSpan *goquery.Selection) *goquery.Selection {
	for p := labelSpan.Parent(); p.Length() > 0 && !p.Is("html"); p = p.Parent() {
		if p.Find("span.value").Length() >= deviceFieldCount {
			return p
		}
	}
	return nil
}

// deviceFieldCount 每个设备卡片的 value 字段数：MAC、终端、最近登录时间、最近登录 IP。
const deviceFieldCount = 4

// valueAfterLabel 在容器内查找文本为 labelText 的 span，返回其相邻兄弟 span.value 的文本。
func valueAfterLabel(container *goquery.Selection, labelText string) string {
	var value string
	container.Find("span").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		if strings.TrimSpace(s.Text()) != labelText {
			return true
		}
		if next := s.NextFiltered("span.value"); next.Length() > 0 {
			value = strings.TrimSpace(next.Text())
			return false
		}
		return true
	})
	return value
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
