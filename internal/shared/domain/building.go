package domain

// 校区代码常量
const (
	CampusOldS = "OldS" // 本部
	CampusNewS = "NewS" // 东区
)

// BuildingItem 楼栋信息
type BuildingItem struct {
	LdID      string `json:"id"`
	LdName    string `json:"name"`
	ShortCode string `json:"-"` // 洗衣系统简编码（不暴露给前端）
}

// buildingsIndex 楼栋索引：校区 → 楼栋ID → BuildingItem
// 只读静态映射，支持并发调用
var buildingsIndex = map[string]map[string]BuildingItem{
	CampusNewS: {
		"01": {LdID: "01", LdName: "1号宿舍楼", ShortCode: "1"},
		"02": {LdID: "02", LdName: "2号宿舍楼", ShortCode: "2"},
		"03": {LdID: "03", LdName: "3号宿舍楼", ShortCode: "3"},
		"04": {LdID: "04", LdName: "4号宿舍楼", ShortCode: "4"},
		"05": {LdID: "05", LdName: "5号宿舍楼", ShortCode: "5"},
		"06": {LdID: "06", LdName: "6号宿舍楼", ShortCode: "6"},
		"07": {LdID: "07", LdName: "7号宿舍楼", ShortCode: "7"},
		"08": {LdID: "08", LdName: "8号宿舍楼", ShortCode: "8"},
		"09": {LdID: "09", LdName: "9号宿舍楼", ShortCode: "9"},
		"10": {LdID: "10", LdName: "A号宿舍楼", ShortCode: "A"},
		"11": {LdID: "11", LdName: "B号宿舍楼", ShortCode: "B"},
		"13": {LdID: "13", LdName: "C号宿舍楼", ShortCode: "C"},
		"14": {LdID: "14", LdName: "D号宿舍楼", ShortCode: "D"},
		"15": {LdID: "15", LdName: "E号宿舍楼", ShortCode: "E"},
		"16": {LdID: "16", LdName: "F号宿舍楼", ShortCode: "F"},
		"17": {LdID: "17", LdName: "H1号宿舍楼", ShortCode: "H1"},
		"18": {LdID: "18", LdName: "H2号宿舍楼", ShortCode: "H2"},
		"19": {LdID: "19", LdName: "H3号宿舍楼", ShortCode: "H3"},
		"20": {LdID: "20", LdName: "G1号宿舍楼", ShortCode: "G1"},
		"21": {LdID: "21", LdName: "G2号宿舍楼", ShortCode: "G2"},
		"22": {LdID: "22", LdName: "G3号宿舍楼", ShortCode: "G3"},
		"23": {LdID: "23", LdName: "J1号宿舍楼", ShortCode: "J1"},
		"24": {LdID: "24", LdName: "J2号宿舍楼", ShortCode: "J2"},
		"25": {LdID: "25", LdName: "J3号宿舍楼", ShortCode: "J3"},
		"26": {LdID: "26", LdName: "K1号宿舍楼", ShortCode: "K1"},
		"27": {LdID: "27", LdName: "K2号宿舍楼", ShortCode: "K2"},
		"28": {LdID: "28", LdName: "K3号宿舍楼", ShortCode: "K3"},
		"29": {LdID: "29", LdName: "L1号宿舍楼", ShortCode: "L1"},
		"30": {LdID: "30", LdName: "L2号宿舍楼", ShortCode: "L2"},
		"31": {LdID: "31", LdName: "G4号宿舍楼", ShortCode: "G4"},
		"32": {LdID: "32", LdName: "研5号宿舍楼", ShortCode: "研5"},
		"33": {LdID: "33", LdName: "研6号宿舍楼", ShortCode: "研6"},
		"34": {LdID: "34", LdName: "研7号宿舍楼", ShortCode: "研7"},
		"35": {LdID: "35", LdName: "研8号宿舍楼", ShortCode: "研8"},
		"36": {LdID: "36", LdName: "研1号宿舍楼", ShortCode: "研1"},
		"37": {LdID: "37", LdName: "研2号宿舍楼", ShortCode: "研2"},
		"38": {LdID: "38", LdName: "研3号宿舍楼", ShortCode: "研3"},
		"39": {LdID: "39", LdName: "研4号宿舍楼", ShortCode: "研4"},
		"40": {LdID: "40", LdName: "M栋南楼宿舍", ShortCode: "M栋南"},
		"41": {LdID: "41", LdName: "M栋北楼宿舍", ShortCode: "M栋北"},
		"42": {LdID: "42", LdName: "N栋南楼宿舍", ShortCode: "N栋南"},
		"43": {LdID: "43", LdName: "N栋北楼宿舍", ShortCode: "N栋北"},
	},
	CampusOldS: {
		"01": {LdID: "01", LdName: "01栋宿舍", ShortCode: "一号楼"},
		"02": {LdID: "02", LdName: "02栋宿舍", ShortCode: "二号楼"},
		"03": {LdID: "03", LdName: "03栋宿舍", ShortCode: "三号楼"},
		"04": {LdID: "04", LdName: "04栋宿舍", ShortCode: "四号楼"},
		"05": {LdID: "05", LdName: "05A栋宿舍", ShortCode: "5A"},
		"06": {LdID: "06", LdName: "05B栋宿舍", ShortCode: "5B"},
		"07": {LdID: "07", LdName: "矿东栋宿舍", ShortCode: "矿东"},
		"08": {LdID: "08", LdName: "矿西栋宿舍", ShortCode: "矿西"},
		"09": {LdID: "09", LdName: "研A栋宿舍"},
		"10": {LdID: "10", LdName: "研B栋宿舍"},
		"11": {LdID: "11", LdName: "8号公寓"},
		"12": {LdID: "12", LdName: "7号公寓"},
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
func ValidBuilding(xiaoqu, ldID string) bool {
	_, ok := buildingsIndex[xiaoqu][ldID]
	return ok
}

// GetBuildingShortCode 获取楼栋的洗衣系统简编码。
func GetBuildingShortCode(xiaoqu, ldID string) (string, bool) {
	b, ok := buildingsIndex[xiaoqu][ldID]
	if !ok || b.ShortCode == "" {
		return "", false
	}
	return b.ShortCode, true
}

// GetBuildingName 获取楼栋名称。
func GetBuildingName(xiaoqu, ldID string) (string, bool) {
	b, ok := buildingsIndex[xiaoqu][ldID]
	if !ok {
		return "", false
	}
	return b.LdName, true
}
