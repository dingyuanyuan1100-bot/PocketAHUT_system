package dorm

// DormBaseURL 晚寝系统基础地址
const DormBaseURL = "https://xskq.ahut.edu.cn"

const (
	// DormWechatConfigURL 获取微信签名配置地址
	DormWechatConfigURL = DormBaseURL + "/api/flySource-base/wechat/getWechatMpConfig"
	// DormSignURL 签到地址
	DormSignURL = DormBaseURL + "/api/flySource-yxgl/dormSignRecord/stuSign"
)
