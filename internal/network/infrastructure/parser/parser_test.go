package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseAccountStatusExtractsFromHTML(t *testing.T) {
	body := []byte(`<html><body>
		<dl><dd>已用时长</dd><dt>13 <small class="unit">分钟</small></dt></dl>
		<dl><dd>已用流量</dd><dt>22 <small class="unit">M</small></dt></dl>
		<dl><dd>账户余额</dd><dt>0.00 <small class="unit">元</small></dt></dl>
	</body></html>`)

	status := ParseAccountStatus(body)

	require.Equal(t, "13", status.UsedMinutes)
	require.Equal(t, "22", status.UsedTraffic)
}

func TestParseAccountStatusPartial(t *testing.T) {
	body := []byte(`<dl><dd>已用时长</dd><dt>5 <small>分钟</small></dt></dl>`)

	status := ParseAccountStatus(body)

	require.Equal(t, "5", status.UsedMinutes)
	require.Empty(t, status.UsedTraffic)
}

func TestParseLoginHistoryParsesPositionalArray(t *testing.T) {
	body := []byte(`[[1700000000000,1700003600000,"10.0.0.1","90F052CC3B21",60,1024.5,2,0,null,"#PC","PC",1]]`)

	items, err := ParseLoginHistory(body)

	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "1700000000000", items[0].OnlineTime)
	require.Equal(t, "10.0.0.1", items[0].IP)
	require.Equal(t, "90:F0:52:CC:3B:21", items[0].MAC) // MAC 格式化
	require.Equal(t, 60, items[0].Duration)
	require.Equal(t, "PC", items[0].Terminal) // "#" 前缀已去除
}

func TestParseOnlineListParsesObjectArray(t *testing.T) {
	body := []byte(`[{"brasid":"2","downFlow":"22276","hostName":"","ip":"10.68.59.219","loginTime":"2026-08-28 11:12:28","mac":"8299EE7E7962","sessionId":"15732","terminalType":"#移动终端","upFlow":"476","useTime":"30","userId":999196051}]`)

	devices, err := ParseOnlineList(body)

	require.NoError(t, err)
	require.Len(t, devices, 1)
	require.Equal(t, "2026-08-28 11:12:28", devices[0].OnlineTime)
	require.Equal(t, "10.68.59.219", devices[0].IP)
	require.Equal(t, "82:99:EE:7E:79:62", devices[0].MAC)
	require.Equal(t, 1, devices[0].Duration) // 30s < 60s -> 最少 1 分钟
	require.Equal(t, "移动终端", devices[0].Terminal)
}

func TestParseOnlineListMultipleDevices(t *testing.T) {
	body := []byte(`[
		{"brasid":"2","downFlow":"1000","hostName":"PC-01","ip":"10.0.0.1","loginTime":"2026-08-28 10:00:00","mac":"AABBCCDDEEFF","sessionId":"1","terminalType":"#PC","upFlow":"500","useTime":"3600","userId":1},
		{"brasid":"2","downFlow":"2000","hostName":"","ip":"10.0.0.2","loginTime":"2026-08-28 11:00:00","mac":"112233445566","sessionId":"2","terminalType":"#Android","upFlow":"1000","useTime":"1800","userId":2}
	]`)

	devices, err := ParseOnlineList(body)

	require.NoError(t, err)
	require.Len(t, devices, 2)

	require.Equal(t, "AA:BB:CC:DD:EE:FF", devices[0].MAC)
	require.Equal(t, "PC-01", devices[0].HostName)
	require.Equal(t, 60, devices[0].Duration) // 3600s / 60 = 60 min
	require.Equal(t, "1.465", devices[0].Traffic)

	require.Equal(t, "11:22:33:44:55:66", devices[1].MAC)
	require.Equal(t, "Android", devices[1].Terminal)
	require.Equal(t, 30, devices[1].Duration) // 1800s / 60 = 30 min
}

func TestParseOnlineListEmpty(t *testing.T) {
	devices, err := ParseOnlineList([]byte(`[]`))

	require.NoError(t, err)
	require.Empty(t, devices)
}

func TestParseBoundDevicesExtractsDeviceCardFields(t *testing.T) {
	body := []byte(`<html><body>
		<span class="label">MAC 地址</span><span class="value">AA:BB:CC:DD:EE:FF</span>
		<span class="label">终端信息</span><span class="value">Windows 11</span>
		<span class="label">最近登录时间</span><span class="value">2026-08-03 10:30</span>
		<span class="label">最近登录 IP</span><span class="value">10.0.0.9</span>
	</body></html>`)

	devices := ParseBoundDevices(body)

	require.Len(t, devices, 1)
	require.Equal(t, "AA:BB:CC:DD:EE:FF", devices[0].MAC)
	require.Equal(t, "Windows 11", devices[0].Terminal)
	require.Equal(t, "2026-08-03 10:30", devices[0].LastLoginAt)
	require.Equal(t, "10.0.0.9", devices[0].LastLoginIP)
}

func TestParseBoundDevicesMultipleCards(t *testing.T) {
	body := []byte(`<html><body>
		<div class="card">
			<span class="label">MAC 地址</span><span class="value">AA:BB:CC:DD:EE:FF</span>
			<span class="label">终端信息</span><span class="value">Windows 11</span>
			<span class="label">最近登录时间</span><span class="value">2026-08-03 10:30</span>
			<span class="label">最近登录 IP</span><span class="value">10.0.0.9</span>
		</div>
		<div class="card">
			<span class="label">MAC 地址</span><span class="value">11:22:33:44:55:66</span>
			<span class="label">终端信息</span><span class="value">Android</span>
			<span class="label">最近登录时间</span><span class="value">2026-08-03 09:00</span>
			<span class="label">最近登录 IP</span><span class="value">10.0.0.10</span>
		</div>
	</body></html>`)

	devices := ParseBoundDevices(body)

	require.Len(t, devices, 2)
	require.Equal(t, "AA:BB:CC:DD:EE:FF", devices[0].MAC)
	require.Equal(t, "Windows 11", devices[0].Terminal)
	require.Equal(t, "10.0.0.9", devices[0].LastLoginIP)
	require.Equal(t, "11:22:33:44:55:66", devices[1].MAC)
	require.Equal(t, "Android", devices[1].Terminal)
	require.Equal(t, "10.0.0.10", devices[1].LastLoginIP)
}

// TestParseBoundDevicesLabelNotDirectSibling 真实页面 label/value 间可能夹杂换行缩进等文本节点，验证兼容。
func TestParseBoundDevicesLabelNotDirectSibling(t *testing.T) {
	body := []byte(`<html><body>
		<div class="card">
			<span class="label">MAC 地址</span>
			<span class="value">AA:BB:CC:DD:EE:FF</span>
			<span class="label">终端信息</span>
			<span class="value">Windows 11</span>
			<span class="label">最近登录时间</span>
			<span class="value">2026-08-03 10:30</span>
			<span class="label">最近登录 IP</span>
			<span class="value">10.0.0.9</span>
		</div>
	</body></html>`)

	devices := ParseBoundDevices(body)

	require.Len(t, devices, 1)
	require.Equal(t, "AA:BB:CC:DD:EE:FF", devices[0].MAC)
	require.Equal(t, "Windows 11", devices[0].Terminal)
	require.Equal(t, "10.0.0.9", devices[0].LastLoginIP)
}

func TestFormatMAC(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"8299EE7E7962", "82:99:EE:7E:79:62"},
		{"82:99:EE:7E:79:62", "82:99:EE:7E:79:62"},
		{"82-99-EE-7E-79-62", "82-99-EE-7E-79-62"},
		{"", ""},
		{"null", ""},
		{"ABC", "ABC"}, // 非标准长度，原样返回
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			require.Equal(t, tt.want, formatMAC(tt.input))
		})
	}
}

func TestCleanTerminal(t *testing.T) {
	require.Equal(t, "移动终端", cleanTerminal("#移动终端"))
	require.Equal(t, "PC", cleanTerminal("PC"))
	require.Equal(t, "", cleanTerminal(""))
}

func TestParseOfflineResult(t *testing.T) {
	result, err := ParseOfflineResult([]byte(`{"success":true}`))
	require.NoError(t, err)
	require.True(t, result.Success)
}

func TestParseOfflineResultFailed(t *testing.T) {
	result, err := ParseOfflineResult([]byte(`{"success":false}`))
	require.NoError(t, err)
	require.False(t, result.Success)
}
