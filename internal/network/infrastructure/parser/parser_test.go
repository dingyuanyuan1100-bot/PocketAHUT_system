package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseAccountStatusExtractsSsrFields(t *testing.T) {
	body := []byte(`<html><script>window.user = {"useFlow":"12.34MB","useTime":"567分钟","userName":"u1"}</script></html>`)

	status := ParseAccountStatus(body)

	require.Equal(t, "12.34MB", status.UsedTraffic)
	require.Equal(t, "567分钟", status.UsedMinutes)
}

func TestParseLoginHistoryParsesPositionalArray(t *testing.T) {
	body := []byte(`[[1700000000000,1700003600000,"10.0.0.1","AA:BB:CC:DD:EE:FF",60,1024.5,"包月",0.5,null,"#PC","PC",1]]`)

	items, err := ParseLoginHistory(body)

	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "1700000000000", items[0].OnlineTime)
	require.Equal(t, "10.0.0.1", items[0].IP)
	require.Equal(t, "AA:BB:CC:DD:EE:FF", items[0].MAC)
	require.Equal(t, 60, items[0].Duration)
	require.Equal(t, "PC", items[0].Terminal)
}

func TestParseOnlineListParsesDevices(t *testing.T) {
	body := []byte(`[["2026-08-03 10:00","10.0.0.2","11:22:33:44:55:66",120,"2GB","PC-01","PC"]]`)

	devices, err := ParseOnlineList(body)

	require.NoError(t, err)
	require.Len(t, devices, 1)
	require.Equal(t, "10.0.0.2", devices[0].IP)
	require.Equal(t, "11:22:33:44:55:66", devices[0].MAC)
	require.Equal(t, "PC-01", devices[0].HostName)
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

// TestParseBoundDevicesMultipleCards 多设备卡片场景：验证 goquery 按卡片容器隔离，字段不跨卡片串位。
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
