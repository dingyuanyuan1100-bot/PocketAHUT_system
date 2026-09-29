package campus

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

// buildingEntry 楼栋单一数据源条目：所属校区 + 楼栋信息，按返回顺序排列。
type buildingEntry struct {
	Campus    string
	LdID      string
	LdName    string
	ShortCode string
}

// buildings 楼栋表（唯一数据源，顺序即 GetBuildings 返回顺序）。
// 只读静态表，支持并发调用。
var buildings = []buildingEntry{
	// 东区（NewS）
	{CampusNewS, "01", "1号宿舍楼", "1"},
	{CampusNewS, "02", "2号宿舍楼", "2"},
	{CampusNewS, "03", "3号宿舍楼", "3"},
	{CampusNewS, "04", "4号宿舍楼", "4"},
	{CampusNewS, "05", "5号宿舍楼", "5"},
	{CampusNewS, "06", "6号宿舍楼", "6"},
	{CampusNewS, "07", "7号宿舍楼", "7"},
	{CampusNewS, "08", "8号宿舍楼", "8"},
	{CampusNewS, "09", "9号宿舍楼", "9"},
	{CampusNewS, "10", "A号宿舍楼", "A"},
	{CampusNewS, "11", "B号宿舍楼", "B"},
	{CampusNewS, "13", "C号宿舍楼", "C"},
	{CampusNewS, "14", "D号宿舍楼", "D"},
	{CampusNewS, "15", "E号宿舍楼", "E"},
	{CampusNewS, "16", "F号宿舍楼", "F"},
	{CampusNewS, "17", "H1号宿舍楼", "H1"},
	{CampusNewS, "18", "H2号宿舍楼", "H2"},
	{CampusNewS, "19", "H3号宿舍楼", "H3"},
	{CampusNewS, "20", "G1号宿舍楼", "G1"},
	{CampusNewS, "21", "G2号宿舍楼", "G2"},
	{CampusNewS, "22", "G3号宿舍楼", "G3"},
	{CampusNewS, "31", "G4号宿舍楼", "G4"},
	{CampusNewS, "23", "J1号宿舍楼", "J1"},
	{CampusNewS, "24", "J2号宿舍楼", "J2"},
	{CampusNewS, "25", "J3号宿舍楼", "J3"},
	{CampusNewS, "26", "K1号宿舍楼", "K1"},
	{CampusNewS, "27", "K2号宿舍楼", "K2"},
	{CampusNewS, "28", "K3号宿舍楼", "K3"},
	{CampusNewS, "29", "L1号宿舍楼", "L1"},
	{CampusNewS, "30", "L2号宿舍楼", "L2"},
	{CampusNewS, "40", "M栋南楼宿舍", "M栋南"},
	{CampusNewS, "41", "M栋北楼宿舍", "M栋北"},
	{CampusNewS, "42", "N栋南楼宿舍", "N栋南"},
	{CampusNewS, "43", "N栋北楼宿舍", "N栋北"},
	{CampusNewS, "36", "研1号宿舍楼", "研1"},
	{CampusNewS, "37", "研2号宿舍楼", "研2"},
	{CampusNewS, "38", "研3号宿舍楼", "研3"},
	{CampusNewS, "39", "研4号宿舍楼", "研4"},
	{CampusNewS, "32", "研5号宿舍楼", "研5"},
	{CampusNewS, "33", "研6号宿舍楼", "研6"},
	{CampusNewS, "34", "研7号宿舍楼", "研7"},
	{CampusNewS, "35", "研8号宿舍楼", "研8"},
	// 本部（OldS）
	{CampusOldS, "01", "01栋宿舍", "一号楼"},
	{CampusOldS, "02", "02栋宿舍", "二号楼"},
	{CampusOldS, "03", "03栋宿舍", "三号楼"},
	{CampusOldS, "04", "04栋宿舍", "四号楼"},
	{CampusOldS, "05", "05A栋宿舍", "5A"},
	{CampusOldS, "06", "05B栋宿舍", "5B"},
	{CampusOldS, "07", "矿东栋宿舍", "矿东"},
	{CampusOldS, "08", "矿西栋宿舍", "矿西"},
	{CampusOldS, "09", "研A栋宿舍", ""},
	{CampusOldS, "10", "研B栋宿舍", ""},
	{CampusOldS, "11", "8号公寓", ""},
	{CampusOldS, "12", "7号公寓", ""},
}

// buildingsIndex 按校区 + 楼栋ID 索引 buildings，供简编码查询使用。
// init 期一次性构建，运行期只读，支持并发调用。
var buildingsIndex map[string]map[string]BuildingItem

func init() {
	buildingsIndex = make(map[string]map[string]BuildingItem, 2)
	for _, b := range buildings {
		index := buildingsIndex[b.Campus]
		if index == nil {
			index = make(map[string]BuildingItem)
			buildingsIndex[b.Campus] = index
		}
		index[b.LdID] = BuildingItem{LdID: b.LdID, LdName: b.LdName, ShortCode: b.ShortCode}
	}
}

// GetBuildings 根据校区代码获取楼栋列表（保持稳定顺序）。未知校区返回 nil。
func GetBuildings(xiaoqu string) []BuildingItem {
	var items []BuildingItem
	for _, b := range buildings {
		if b.Campus == xiaoqu {
			items = append(items, BuildingItem{LdID: b.LdID, LdName: b.LdName, ShortCode: b.ShortCode})
		}
	}
	return items
}

// GetBuildingShortCode 获取楼栋的洗衣系统简编码。
func GetBuildingShortCode(xiaoqu, ldID string) (string, bool) {
	b, ok := buildingsIndex[xiaoqu][ldID]
	if !ok || b.ShortCode == "" {
		return "", false
	}
	return b.ShortCode, true
}
