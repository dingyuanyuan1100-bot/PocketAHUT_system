package parser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/network/domain"
)

// ---------- ParseAccountStatus SSR 解析 ----------

// accountStatusRe 从 dashboard HTML 的 <dl> 结构中提取账户状态。
// 匹配模式：<dd>已用时长</dd>\n<dt>\n  13\n  <small...>分钟</small>
var accountStatusRe = regexp.MustCompile(`(?s)<dd>(已用时长|已用流量|账户余额)</dd>\s*<dt>\s*([\d.]+)\s*<small`)

// ParseAccountStatus 从 dashboard HTML 解析账户状态（SSR 直出，非 API）。
func ParseAccountStatus(body []byte) *domain.AccountStatus {
	status := &domain.AccountStatus{}
	for _, m := range accountStatusRe.FindAllSubmatch(body, -1) {
		label := string(m[1])
		value := string(m[2])
		switch label {
		case "已用时长":
			status.UsedMinutes = value
		case "已用流量":
			status.UsedTraffic = value
		}
	}
	return status
}

// ---------- getLoginHistory JSON 解析 ----------

// ParseLoginHistory 解析上网记录（位置数组格式）。
// 实际响应：[[timestampMs,timestampMs,"ip","macNoColon",durationMin,trafficMB,billingType,billingAmt,null,"#terminal","terminal",id],...]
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
			item.MAC = formatMAC(trimQuotes(string(row[3])))
		}
		if len(row) > 4 {
			_ = json.Unmarshal(row[4], &item.Duration)
		}
		if len(row) > 5 {
			_ = json.Unmarshal(row[5], &item.Traffic)
		}
		if len(row) > 10 {
			item.Terminal = cleanTerminal(trimQuotes(string(row[10])))
		}
		items = append(items, item)
	}
	return items, nil
}

// ---------- getOnlineList JSON 解析 ----------

// onlineDeviceJSON API 返回的在线设备对象格式。
type onlineDeviceJSON struct {
	Brasid       string `json:"brasid"`
	DownFlow     string `json:"downFlow"`
	HostName     string `json:"hostName"`
	IP           string `json:"ip"`
	LoginTime    string `json:"loginTime"`
	MAC          string `json:"mac"`
	SessionID    string `json:"sessionId"`
	TerminalType string `json:"terminalType"`
	UpFlow       string `json:"upFlow"`
	UseTime      string `json:"useTime"`
	UserID       int64  `json:"userId"`
}

// ParseOfflineResult 解析强制离线响应。
func ParseOfflineResult(body []byte) (*domain.OfflineResult, error) {
	var result domain.OfflineResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("离线响应解析失败: %w: %.128s", err, body)
	}
	return &result, nil
}

// ParseOnlineList 解析在线设备列表（对象数组格式）。
func ParseOnlineList(body []byte) ([]domain.OnlineDevice, error) {
	var devicesJSON []onlineDeviceJSON
	if err := json.Unmarshal(body, &devicesJSON); err != nil {
		return nil, fmt.Errorf("在线设备响应解析失败: %w: %.128s", err, body)
	}
	devices := make([]domain.OnlineDevice, 0, len(devicesJSON))
	for _, d := range devicesJSON {
		device := domain.OnlineDevice{
			OnlineTime: d.LoginTime,
			IP:         d.IP,
			MAC:        formatMAC(d.MAC),
			HostName:   d.HostName,
			Terminal:   cleanTerminal(d.TerminalType),
			SessionID:  d.SessionID,
		}
		// useTime 是秒数字符串，转分钟
		if sec := parseInt(d.UseTime); sec > 0 {
			device.Duration = sec / 60
			if device.Duration == 0 {
				device.Duration = 1 // 至少 1 分钟
			}
		}
		// downFlow + upFlow 是 KB，转 MB
		down := parseInt(d.DownFlow)
		up := parseInt(d.UpFlow)
		if mb := float64(down+up) / 1024.0; mb > 0 {
			device.Traffic = fmt.Sprintf("%.3f", mb)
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

func cardContainer(labelSpan *goquery.Selection) *goquery.Selection {
	for p := labelSpan.Parent(); p.Length() > 0 && !p.Is("html"); p = p.Parent() {
		if p.Find("span.value").Length() >= deviceFieldCount {
			return p
		}
	}
	return nil
}

const deviceFieldCount = 4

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

// formatMAC 将无冒号 MAC（如 "8299EE7E7962"）转为冒号分隔格式（"82:99:EE:7E:79:62"）。
func formatMAC(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return ""
	}
	// 已有冒号分隔，原样返回
	if strings.Contains(raw, ":") || strings.Contains(raw, "-") {
		return raw
	}
	// 无分隔：每两位插入冒号
	if len(raw) == 12 {
		var b strings.Builder
		for i := 0; i < 12; i += 2 {
			if i > 0 {
				b.WriteByte(':')
			}
			b.WriteString(raw[i : i+2])
		}
		return b.String()
	}
	return raw
}

// cleanTerminal 去除终端类型前缀 "#"。
func cleanTerminal(s string) string {
	return strings.TrimPrefix(s, "#")
}

// parseInt 安全解析字符串为 int，失败返回 0。
func parseInt(s string) int {
	s = strings.TrimSpace(s)
	if s == "" || s == "null" {
		return 0
	}
	var v int
	if _, err := fmt.Sscanf(s, "%d", &v); err != nil {
		return 0
	}
	return v
}

// trimQuotes 去除 JSON 字符串值的引号和空白。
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
