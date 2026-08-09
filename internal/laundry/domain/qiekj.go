package domain

import (
	"strings"

	sharedDomain "github.com/domye/campus/internal/shared/domain"
)

// ---------- qiekj 洗衣机数据源 ----------

// QiekjMachineQueryRequest qiekj 机器查询请求（表单编码，无需 token）
type QiekjMachineQueryRequest struct {
	ShopId        string `form:"shopId"`
	MachineTypeId string `form:"machineTypeId"`
	PageSize      int    `form:"pageSize"`
	Page          int    `form:"page"`
}

// QiekjMachineItem qiekj 机器项
type QiekjMachineItem struct {
	Id     string `json:"id"`
	Type   int    `json:"type"`
	Name   string `json:"name"`
	Status int    `json:"status"`
}

// QiekjMachineListData qiekj 机器列表数据
type QiekjMachineListData struct {
	Items     []QiekjMachineItem `json:"items"`
	GoodsPage int                `json:"goodsPage"`
}

// QiekjMachineQueryResponse qiekj 机器查询响应
type QiekjMachineQueryResponse struct {
	Code int                   `json:"code"`
	Msg  string                `json:"msg"`
	Data *QiekjMachineListData `json:"data"`
}

// QiekjMachineTypeID 洗衣机型号 ID（全部片区共用）
const QiekjMachineTypeID = "c9892cb4-bd78-40f6-83c2-ba73383b090a"

// qiekjShopScopes qiekj 片区 shopId → 覆盖楼栋 ID（从 reqable 实抓数据整理）。
// 一个 shopId 是"片区"，覆盖多栋楼；一栋楼可同时属于多个片区（如 K 栋既有新机也有窗户侧机器）。
var qiekjShopScopes = map[string]map[string][]string{
	sharedDomain.CampusNewS: {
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
	sharedDomain.CampusOldS: {
		// 本部二号楼/三号楼
		"202110311031530000044454824023": {"02", "03"},
	},
}

// QiekjShopIDs 返回楼栋对应的 qiekj shopId 列表（可能多个片区）。
func QiekjShopIDs(xiaoqu, ldId string) []string {
	scopes, ok := qiekjShopScopes[xiaoqu]
	if !ok {
		return nil
	}
	var ids []string
	for shopId, buildings := range scopes {
		if slicesContains(buildings, ldId) {
			ids = append(ids, shopId)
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
func isShanShang(xiaoqu, ldId string) bool {
	return xiaoqu == sharedDomain.CampusNewS && (ldId == "06" || ldId == "07")
}

// isResearch 是否为研楼（NewS 32-39 栋）
func isResearch(xiaoqu, ldId string) bool {
	return xiaoqu == sharedDomain.CampusNewS && researchNoOf(ldId) != ""
}

// researchNoOf 返回研楼编号（32→研5, 33→研6, ... 39→研4）
func researchNoOf(ldId string) string {
	switch ldId {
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
func extractBuildingNoAfter(prefix, name string) (string, bool) {
	idx := strings.Index(name, prefix)
	if idx < 0 {
		return "", false
	}
	runes := []rune(name)[idx+len([]rune(prefix)):]
	if len(runes) == 0 {
		return "", false
	}
	c := runes[0]
	if v, ok := chineseNum[c]; ok {
		return v, true
	}
	if c >= '0' && c <= '9' {
		return string(c), true
	}
	return "", false
}

// QiekjStatusToState 将 qiekj status 转换为统一的设备 state 枚举。
// qiekj 语义与海尔不同：status=1 为空闲，其余值均为使用中（前端 state 2）。
func QiekjStatusToState(status int) int {
	if status == 1 {
		return 1
	}
	return 2
}

// MatchQiekjBuilding 判断 qiekj 设备名是否属于该楼栋。
// 山上楼按"山上X号楼"（中文/数字）匹配，研楼按"研X"（中文/数字）匹配，其余按简码前缀匹配。
func MatchQiekjBuilding(name, xiaoqu, ldId string) bool {
	switch {
	case isShanShang(xiaoqu, ldId):
		no, _ := extractBuildingNoAfter("山上", name)
		return no == strings.TrimPrefix(ldId, "0")
	case isResearch(xiaoqu, ldId):
		no, _ := extractBuildingNoAfter("研", name)
		return no == researchNoOf(ldId)
	default:
		code, ok := sharedDomain.GetBuildingShortCode(xiaoqu, ldId)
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
	for i, c := range runes {
		if (c != '楼' && c != '层') || i == 0 || runes[i-1] == '号' {
			continue
		}
		j := i - 1
		for j >= 0 && runes[j] >= '0' && runes[j] <= '9' {
			j--
		}
		if digits := string(runes[j+1 : i]); digits != "" {
			return strings.TrimLeft(digits, "0")
		}
		if v, ok := chineseNum[runes[i-1]]; ok {
			return v
		}
	}
	return ""
}
