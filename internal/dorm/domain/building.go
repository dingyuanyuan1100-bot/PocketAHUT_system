package domain

// 校区代码常量
const (
	CampusOldS = "OldS" // 本部
	CampusNewS = "NewS" // 东区
)

// BuildingItem 楼栋信息
type BuildingItem struct {
	LdId      string `json:"id"`
	LdName    string `json:"name"`
	ShortCode string `json:"-"` // 洗衣系统简编码（不暴露给前端）
}

// buildingsIndex 楼栋索引：校区 → 楼栋ID → BuildingItem
// 只读静态映射，支持并发调用
var buildingsIndex = map[string]map[string]BuildingItem{
	CampusNewS: {
		"01": {LdId: "01", LdName: "1号宿舍楼", ShortCode: "1"},
		"02": {LdId: "02", LdName: "2号宿舍楼", ShortCode: "2"},
		"03": {LdId: "03", LdName: "3号宿舍楼", ShortCode: "3"},
		"04": {LdId: "04", LdName: "4号宿舍楼", ShortCode: "4"},
		"05": {LdId: "05", LdName: "5号宿舍楼", ShortCode: "5"},
		"06": {LdId: "06", LdName: "6号宿舍楼", ShortCode: "6"},
		"07": {LdId: "07", LdName: "7号宿舍楼", ShortCode: "7"},
		"08": {LdId: "08", LdName: "8号宿舍楼", ShortCode: "8"},
		"09": {LdId: "09", LdName: "9号宿舍楼", ShortCode: "9"},
		"10": {LdId: "10", LdName: "A号宿舍楼", ShortCode: "A"},
		"11": {LdId: "11", LdName: "B号宿舍楼", ShortCode: "B"},
		"13": {LdId: "13", LdName: "C号宿舍楼", ShortCode: "C"},
		"14": {LdId: "14", LdName: "D号宿舍楼", ShortCode: "D"},
		"15": {LdId: "15", LdName: "E号宿舍楼", ShortCode: "E"},
		"16": {LdId: "16", LdName: "F号宿舍楼", ShortCode: "F"},
		"17": {LdId: "17", LdName: "H1号宿舍楼", ShortCode: "H1"},
		"18": {LdId: "18", LdName: "H2号宿舍楼", ShortCode: "H2"},
		"19": {LdId: "19", LdName: "H3号宿舍楼", ShortCode: "H3"},
		"20": {LdId: "20", LdName: "G1号宿舍楼", ShortCode: "G1"},
		"21": {LdId: "21", LdName: "G2号宿舍楼", ShortCode: "G2"},
		"22": {LdId: "22", LdName: "G3号宿舍楼", ShortCode: "G3"},
		"23": {LdId: "23", LdName: "J1号宿舍楼", ShortCode: "J1"},
		"24": {LdId: "24", LdName: "J2号宿舍楼", ShortCode: "J2"},
		"25": {LdId: "25", LdName: "J3号宿舍楼", ShortCode: "J3"},
		"26": {LdId: "26", LdName: "K1号宿舍楼", ShortCode: "K1"},
		"27": {LdId: "27", LdName: "K2号宿舍楼", ShortCode: "K2"},
		"28": {LdId: "28", LdName: "K3号宿舍楼", ShortCode: "K3"},
		"29": {LdId: "29", LdName: "L1号宿舍楼", ShortCode: "L1"},
		"30": {LdId: "30", LdName: "L2号宿舍楼", ShortCode: "L2"},
		"31": {LdId: "31", LdName: "G4号宿舍楼", ShortCode: "G4"},
		"32": {LdId: "32", LdName: "研5号宿舍楼", ShortCode: "研5"},
		"33": {LdId: "33", LdName: "研6号宿舍楼", ShortCode: "研6"},
		"34": {LdId: "34", LdName: "研7号宿舍楼", ShortCode: "研7"},
		"35": {LdId: "35", LdName: "研8号宿舍楼", ShortCode: "研8"},
		"36": {LdId: "36", LdName: "研1号宿舍楼", ShortCode: "研1"},
		"37": {LdId: "37", LdName: "研2号宿舍楼", ShortCode: "研2"},
		"38": {LdId: "38", LdName: "研3号宿舍楼", ShortCode: "研3"},
		"39": {LdId: "39", LdName: "研4号宿舍楼", ShortCode: "研4"},
		"40": {LdId: "40", LdName: "M栋南楼宿舍", ShortCode: "M栋南"},
		"41": {LdId: "41", LdName: "M栋北楼宿舍", ShortCode: "M栋北"},
		"42": {LdId: "42", LdName: "N栋南楼宿舍", ShortCode: "N栋南"},
		"43": {LdId: "43", LdName: "N栋北楼宿舍", ShortCode: "N栋北"},
	},
	CampusOldS: {
		"01": {LdId: "01", LdName: "01栋宿舍", ShortCode: "一号楼"},
		"02": {LdId: "02", LdName: "02栋宿舍", ShortCode: "二号楼"},
		"03": {LdId: "03", LdName: "03栋宿舍", ShortCode: "三号楼"},
		"04": {LdId: "04", LdName: "04栋宿舍", ShortCode: "四号楼"},
		"05": {LdId: "05", LdName: "05A栋宿舍", ShortCode: "5A"},
		"06": {LdId: "06", LdName: "05B栋宿舍", ShortCode: "5B"},
		"07": {LdId: "07", LdName: "矿东栋宿舍", ShortCode: "矿东"},
		"08": {LdId: "08", LdName: "矿西栋宿舍", ShortCode: "矿西"},
		"09": {LdId: "09", LdName: "研A栋宿舍"},
		"10": {LdId: "10", LdName: "研B栋宿舍"},
		"11": {LdId: "11", LdName: "8号公寓"},
		"12": {LdId: "12", LdName: "7号公寓"},
	},
}

// buildingOrder 保持楼栋列表返回顺序
// 只读静态映射，支持并发调用
var buildingOrder = map[string][]string{
	CampusNewS: {
		"01", "02", "03", "04", "05", "06", "07", "08", "09",
		"10", "11", "13", "14", "15", "16",
		"17", "18", "19",
		"20", "21", "22", "31",
		"23", "24", "25",
		"26", "27", "28",
		"29", "30",
		"40", "41", "42", "43",
		"36", "37", "38", "39",
		"32", "33", "34", "35",
	},
	CampusOldS: {
		"01", "02", "03", "04", "05", "06", "07", "08",
		"09", "10", "11", "12",
	},
}

// GetBuildings 根据校区代码获取楼栋列表（保持稳定顺序）。
func GetBuildings(xiaoqu string) []BuildingItem {
	index, ok := buildingsIndex[xiaoqu]
	if !ok {
		return nil
	}
	order := buildingOrder[xiaoqu]
	items := make([]BuildingItem, len(order))
	for i, id := range order {
		items[i] = index[id]
	}
	return items
}

// ValidCampus 检查校区代码是否有效。
func ValidCampus(xiaoqu string) bool {
	_, ok := buildingsIndex[xiaoqu]
	return ok
}

// ValidBuilding 检查某校区下是否有该楼栋。
func ValidBuilding(xiaoqu, ldId string) bool {
	_, ok := buildingsIndex[xiaoqu][ldId]
	return ok
}

// GetBuildingShortCode 获取楼栋的洗衣系统简编码。
func GetBuildingShortCode(xiaoqu, ldId string) (string, bool) {
	b, ok := buildingsIndex[xiaoqu][ldId]
	if !ok || b.ShortCode == "" {
		return "", false
	}
	return b.ShortCode, true
}

// GetBuildingName 获取楼栋名称。
func GetBuildingName(xiaoqu, ldId string) (string, bool) {
	b, ok := buildingsIndex[xiaoqu][ldId]
	if !ok {
		return "", false
	}
	return b.LdName, true
}
