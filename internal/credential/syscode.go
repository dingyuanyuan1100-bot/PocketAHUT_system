package credential

// 子系统代码（sysCode）。本命名空间是唯一来源：它是前端 X-System-Creds 的 key、
// Redis 凭证哈希的字段名，也是绑定注册表（di.Context.ProvideBinder）的 key。
// 新增子系统只在此处加常量，不要在其它包另建一套。
const (
	JwxtSysCode        = "jwxt"
	DormSysCode        = "dorm"
	VpnCasSysCode      = "vpncas"
	ChaoxingSysCode    = "chaoxing"
	DrComSysCode       = "drcom"
	WiseSysCode        = "wise"
	ElectricitySysCode = "electricity"
)

// allSysCodes 已登记的子系统代码列表，与上方常量一一对应。
var allSysCodes = []string{
	JwxtSysCode,
	DormSysCode,
	VpnCasSysCode,
	ChaoxingSysCode,
	DrComSysCode,
	WiseSysCode,
	ElectricitySysCode,
}

// notBoundMsg 子系统凭证缺失时的提示文案，随 sysCode 派生。
//
// 未绑定错误只在 Require 一处构造，但文案内容曾由各调用方自行拼写，
// 同一个子系统出现四种写法（且响应层只认 NOT_BOUND 错误码，漂移无人察觉），
// 故文案与 sysCode 一起收敛到本注册表。
var notBoundMsg = map[string]string{
	VpnCasSysCode:   "智慧校园未绑定，请先绑定智慧校园账号",
	JwxtSysCode:     "未绑定教务系统",
	ChaoxingSysCode: "请先绑定学习通账号",
	DormSysCode:     "未绑定晚寝系统",
}

// NotBoundMsg 返回 sysCode 对应的未绑定提示文案。
// 未登记文案的 sysCode 会把自身代号写进提示，避免用一句通用文案掩盖漏登记。
func NotBoundMsg(sysCode string) string {
	if msg, ok := notBoundMsg[sysCode]; ok {
		return msg
	}
	return "未绑定相关系统（" + sysCode + "），请先绑定"
}
