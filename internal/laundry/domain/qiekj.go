package domain

import (
	"strings"

	"github.com/domye/campus/internal/shared/campus"
)

// ---------- qiekj 洗衣机数据源 ----------

// QiekjMachineQueryRequest qiekj 机器查询请求
type QiekjMachineQueryRequest struct {
	ShopID        string `form:"shopId"`
	MachineTypeID string `form:"machineTypeId"`
	OrgID         int    `form:"orgId"`
	GoodsPage     int    `form:"goodsPage"`
	PageSize      int    `form:"pageSize"`
}

// QiekjMachineItem qiekj 机器项
type QiekjMachineItem struct {
	GoodsID          int64  `json:"goodsId"`
	GoodsName        string `json:"goodsName"`
	DeviceWorkStatus int    `json:"deviceWorkStatus"`
	IsReserve        int    `json:"isReserve"`
	// EndUseTimeValue 胖乖侧-剩余使用时间文案，空闲时为空
	EndUseTimeValue string `json:"endUseTimeValue"`
}

// QiekjMachineListData qiekj 机器列表数据
type QiekjMachineListData struct {
	Items []QiekjMachineItem `json:"items"`
}

// QiekjMachineQueryResponse qiekj 机器查询响应
type QiekjMachineQueryResponse struct {
	Code int                   `json:"code"`
	Msg  string                `json:"msg"`
	Data *QiekjMachineListData `json:"data"`
}

// qiekj 机器查询接口 /appointNew/near/newMachines 的固定请求参数
const (
	// QiekjMachineTypeID 机型过滤值
	QiekjMachineTypeID = "00"
	// QiekjOrgID 组织 ID 目前不知道为啥 固定成0了，0能用
	QiekjOrgID = 0
	// QiekjMachinePageSize 一页拉取的洗衣机总数，直接全部拉取
	QiekjMachinePageSize = 500
)

// qiekjShopScopes qiekj 片区 shopID → 覆盖楼栋 ID（从 reqable 实抓数据整理）。
// 一个 shopID 是"片区"，覆盖多栋楼；一栋楼可同时属于多个片区（如 K 栋既有新机也有窗户侧机器）。
var qiekjShopScopes = map[string]map[string][]string{
	campus.CampusNewS: {
		// G1 栋
		"202605040008490000013837919062": {"20"},
		// 新洗衣机大片区：K2/G2/H2/J1/J2/山上6/7号楼/G3/G4/L1/L2/K1/K3/A/B/C/D/F 栋
		"S201811061210180000000158": {
			"06", "07", "10", "11", "13", "14", "16",
			"18", "21", "22", "23", "24", "26", "27", "28", "29", "30", "31",
		},
		// K 栋窗户侧机器
		"202509022348260000037767288466": {"26", "27", "28"},
		// 研楼
		"S201811111518320000094337": {"32", "33", "34"},
	},
	campus.CampusOldS: {
		// 本部二号楼/三号楼
		"202110311031530000044454824023": {"02", "03"},
	},
}

// QiekjShopIDs 返回楼栋对应的 qiekj shopID 列表（可能多个片区）。
func QiekjShopIDs(xiaoqu, ldID string) []string {
	scopes, ok := qiekjShopScopes[xiaoqu]
	if !ok {
		return nil
	}
	var ids []string
	for shopID, buildings := range scopes {
		if slicesContains(buildings, ldID) {
			ids = append(ids, shopID)
		}
	}
	return ids
}

// slicesContains 判断切片是否包含目标字符串
func slicesContains(ss []string, target string) bool {
	for _, s := range ss {
		if s == target {
			return true
		}
	}
	return false
}

// ---------- qiekj 楼栋匹配 ----------

// isShanShang 是否为山上楼（NewS 06/07 栋）
func isShanShang(xiaoqu, ldID string) bool {
	return xiaoqu == campus.CampusNewS && (ldID == "06" || ldID == "07")
}

// isResearch 是否为研楼（NewS 32-39 栋）
func isResearch(xiaoqu, ldID string) bool {
	return xiaoqu == campus.CampusNewS && researchNoOf(ldID) != ""
}

// researchNoOf 返回研楼编号（32→研5, 33→研6, ... 39→研4）
func researchNoOf(ldID string) string {
	switch ldID {
	case "32":
		return "5"
	case "33":
		return "6"
	case "34":
		return "7"
	case "35":
		return "8"
	case "36":
		return "1"
	case "37":
		return "2"
	case "38":
		return "3"
	case "39":
		return "4"
	}
	return ""
}

// extractBuildingNoAfter 提取 name 中 prefix 之后第一个楼栋编号字符（支持中文/阿拉伯数字）。
// 设计原因：山上楼（6/7）与研楼（1-8）楼栋号均为单字符，后续字符可能是楼层号，不能继续拼接。
func extractBuildingNoAfter(prefix, name string) string {
	idx := strings.Index(name, prefix)
	if idx < 0 {
		return ""
	}
	runes := []rune(name)[idx+len([]rune(prefix)):]
	if len(runes) == 0 {
		return ""
	}
	c := runes[0]
	if v, ok := chineseNum[c]; ok {
		return v
	}
	if c >= '0' && c <= '9' {
		return string(c)
	}
	return ""
}

// qiekj deviceWorkStatus 取值：10 空闲，20 使用中
const (
	qiekjWorkStatusIdle = 10
	qiekjWorkStatusBusy = 20
)

// QiekjWorkStatusToState 将 deviceWorkStatus 映射为系统统一的
func QiekjWorkStatusToState(workStatus int) int {
	switch workStatus {
	case qiekjWorkStatusIdle:
		return StateIdle
	case qiekjWorkStatusBusy:
		return StateBusy
	default:
		return StateUnknown
	}
}

// MatchQiekjBuilding 判断 qiekj 设备名是否属于该楼栋。
// 山上楼按"山上X号楼"（中文/数字）匹配，研楼按"研X"（中文/数字）匹配，其余按简码前缀匹配。
func MatchQiekjBuilding(name, xiaoqu, ldID string) bool {
	switch {
	case isShanShang(xiaoqu, ldID):
		no := extractBuildingNoAfter("山上", name)
		return no == strings.TrimPrefix(ldID, "0")
	case isResearch(xiaoqu, ldID):
		no := extractBuildingNoAfter("研", name)
		return no == researchNoOf(ldID)
	default:
		code, ok := campus.GetBuildingShortCode(xiaoqu, ldID)
		if !ok {
			return false
		}
		return MatchDeviceBuilding(name, code)
	}
}

// ExtractQiekjFloor 从 qiekj 设备名提取楼层号。
// 只识别 "X楼"/"X层" 的明确楼层标识（X 为楼层，前一个字符不是"号"）；
// "X号楼" 后的数字是机器编号（如"山上6号楼2号机"），不是楼层，须排除。
// 无明确楼层标识返回空串，调用方据此不做楼层过滤（返回全部）。
func ExtractQiekjFloor(name string) string {
	runes := []rune(name)
	for i := range runes {
		if !isFloorMarker(runes, i) {
			continue
		}
		if floor := digitsBefore(runes, i); floor != "" {
			return floor
		}
		if v, ok := chineseNum[runes[i-1]]; ok {
			return v
		}
	}
	return ""
}

// isFloorMarker 判断 runes[i] 是否为有效楼层标识（'楼' 或 '层'），
// 且其前一个字符非 '号'："X号楼" 中的数字是机器编号而非楼层，须排除。
func isFloorMarker(runes []rune, i int) bool {
	if i == 0 || (runes[i] != '楼' && runes[i] != '层') {
		return false
	}
	return runes[i-1] != '号'
}

// digitsBefore 取 runes[i] 之前连续十进制数字组成的楼层号（去前导零）；无数字时返回空串。
func digitsBefore(runes []rune, i int) string {
	j := i - 1
	for j >= 0 && runes[j] >= '0' && runes[j] <= '9' {
		j--
	}
	digits := string(runes[j+1 : i])
	if digits == "" {
		return ""
	}
	return strings.TrimLeft(digits, "0")
}
