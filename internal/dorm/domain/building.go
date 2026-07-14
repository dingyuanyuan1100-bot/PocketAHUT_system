package domain

// 校区代码常量
const (
	CampusOldS = "OldS" // 本部
	CampusNewS = "NewS" // 东区
)

// BuildingItem 楼栋信息（返回前端用的格式）
type BuildingItem struct {
	LdId   string `json:"id"`
	LdName string `json:"name"`
}

// buildingsData 硬编码楼栋数据，十年不改。
var buildingsData = map[string][]BuildingItem{
	CampusNewS: {
		{LdId: "01", LdName: "1号宿舍楼"},
		{LdId: "02", LdName: "2号宿舍楼"},
		{LdId: "03", LdName: "3号宿舍楼"},
		{LdId: "04", LdName: "4号宿舍楼"},
		{LdId: "05", LdName: "5号宿舍楼"},
		{LdId: "06", LdName: "6号宿舍楼"},
		{LdId: "07", LdName: "7号宿舍楼"},
		{LdId: "08", LdName: "8号宿舍楼"},
		{LdId: "09", LdName: "9号宿舍楼"},
		{LdId: "10", LdName: "A号宿舍楼"},
		{LdId: "11", LdName: "B号宿舍楼"},
		{LdId: "13", LdName: "C号宿舍楼"},
		{LdId: "14", LdName: "D号宿舍楼"},
		{LdId: "15", LdName: "E号宿舍楼"},
		{LdId: "16", LdName: "F号宿舍楼"},
		{LdId: "17", LdName: "H1号宿舍楼"},
		{LdId: "18", LdName: "H2号宿舍楼"},
		{LdId: "19", LdName: "H3号宿舍楼"},
		{LdId: "20", LdName: "G1号宿舍楼"},
		{LdId: "21", LdName: "G2号宿舍楼"},
		{LdId: "22", LdName: "G3号宿舍楼"},
		{LdId: "23", LdName: "J1号宿舍楼"},
		{LdId: "24", LdName: "J2号宿舍楼"},
		{LdId: "25", LdName: "J3号宿舍楼"},
		{LdId: "26", LdName: "K1号宿舍楼"},
		{LdId: "27", LdName: "K2号宿舍楼"},
		{LdId: "28", LdName: "K3号宿舍楼"},
		{LdId: "29", LdName: "L1号宿舍楼"},
		{LdId: "30", LdName: "L2号宿舍楼"},
		{LdId: "31", LdName: "G4号宿舍楼"},
		{LdId: "32", LdName: "研5号宿舍楼"},
		{LdId: "33", LdName: "研6号宿舍楼"},
		{LdId: "34", LdName: "研7号宿舍楼"},
		{LdId: "35", LdName: "研8号宿舍楼"},
		{LdId: "36", LdName: "研1号宿舍楼"},
		{LdId: "37", LdName: "研2号宿舍楼"},
		{LdId: "38", LdName: "研3号宿舍楼"},
		{LdId: "39", LdName: "研4号宿舍楼"},
		{LdId: "40", LdName: "M栋南楼宿舍"},
		{LdId: "41", LdName: "M栋北楼宿舍"},
		{LdId: "42", LdName: "N栋南楼宿舍"},
		{LdId: "43", LdName: "N栋北楼宿舍"},
	},
	CampusOldS: {
		{LdId: "01", LdName: "01栋宿舍"},
		{LdId: "02", LdName: "02栋宿舍"},
		{LdId: "03", LdName: "03栋宿舍"},
		{LdId: "04", LdName: "04栋宿舍"},
		{LdId: "05", LdName: "05A栋宿舍"},
		{LdId: "06", LdName: "05B栋宿舍"},
		{LdId: "07", LdName: "矿东栋宿舍"},
		{LdId: "08", LdName: "矿西栋宿舍"},
		{LdId: "09", LdName: "研A栋宿舍"},
		{LdId: "10", LdName: "研B栋宿舍"},
		{LdId: "11", LdName: "8号公寓"},
		{LdId: "12", LdName: "7号公寓"},
	},
}

// GetBuildings 根据校区代码获取楼栋列表，校区代码不存在时返回 nil。
func GetBuildings(xiaoqu string) []BuildingItem {
	return buildingsData[xiaoqu]
}

// ValidCampus 检查校区代码是否有效。
func ValidCampus(xiaoqu string) bool {
	_, ok := buildingsData[xiaoqu]
	return ok
}
