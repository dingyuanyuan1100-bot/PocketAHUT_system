package service

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/domye/campus/client"
	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
)

// ==================== 楼栋编码映射 ====================

// newSBuildingCode 东区校区 ld_id → 设备名中的楼栋代号
var newSBuildingCode = map[string]string{
	"01": "1", "02": "2", "03": "3", "04": "4", "05": "5",
	"06": "6", "07": "7", "08": "8", "09": "9",
	"10": "A", "11": "B", "13": "C", "14": "D", "15": "E", "16": "F",
	"20": "G1", "21": "G2", "22": "G3", "31": "G4",
	"17": "H1", "18": "H2", "19": "H3",
	"23": "J1", "24": "J2", "25": "J3",
	"26": "K1", "27": "K2", "28": "K3",
	"29": "L1", "30": "L2",
	"40": "M栋南", "41": "M栋北",
	"42": "N栋南", "43": "N栋北",
	"36": "研1", "37": "研2", "38": "研3", "39": "研4",
	"32": "研5", "33": "研6", "34": "研7", "35": "研8",
}

// oldSBuildingCode 本部校区 ld_id → 设备名中的楼栋代号
var oldSBuildingCode = map[string]string{
	"01": "一号楼", "02": "二号楼", "03": "三号楼", "04": "四号楼",
	"05": "5A", "06": "5B",
	"07": "矿东", "08": "矿西",
}

func getBuildingCode(xiaoqu, ldId string) (string, error) {
	var codeMap map[string]string
	switch xiaoqu {
	case "NewS":
		codeMap = newSBuildingCode
	case "OldS":
		codeMap = oldSBuildingCode
	default:
		return "", fmt.Errorf("校区 %s 暂不支持洗衣机查询", xiaoqu)
	}
	code, ok := codeMap[ldId]
	if !ok {
		return "", fmt.Errorf("楼栋 %s 暂不支持洗衣机查询", ldId)
	}
	return code, nil
}

// ==================== 位置 ID 映射 ====================

// newSLdToPositionId 东区校区 ld_id → positionId 映射
var newSLdToPositionId = map[string]string{
	// A~F 栋 → 9283（东区1~6号）
	"10": "9283", "11": "9283", "13": "9283", "14": "9283", "15": "9283", "16": "9283",
	// G/H/J/K/L 系列 → 9284
	"17": "9284", "18": "9284", "19": "9284",
	"20": "9284", "21": "9284", "22": "9284", "31": "9284",
	"23": "9284", "24": "9284", "25": "9284",
	"26": "9284", "27": "9284", "28": "9284",
	"29": "9284", "30": "9284",
	// 8号楼 → 11397
	"08": "11397",
}

// oldSLdToPositionId 本部校区 ld_id → positionId 映射
var oldSLdToPositionId = map[string]string{
	"01": "8993",
	"02": "8992",
	"03": "8967",
	"04": "8990",
	"05": "8984",
	"06": "8986",
	"07": "33657",
	"08": "8939",
}

func getPositionId(xiaoqu, ldId string) (string, error) {
	var pidMap map[string]string
	switch xiaoqu {
	case "NewS":
		pidMap = newSLdToPositionId
	case "OldS":
		pidMap = oldSLdToPositionId
	default:
		return "", fmt.Errorf("校区 %s 暂不支持洗衣机查询", xiaoqu)
	}
	pid, ok := pidMap[ldId]
	if !ok {
		return "", fmt.Errorf("楼栋 %s 暂不支持洗衣机查询", ldId)
	}
	return pid, nil
}

// ==================== 设备名匹配 ====================

// isAllDigits 检查字符串是否全为数字
func isAllDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// matchDeviceBuilding 检查设备名是否匹配指定楼栋
// 设备名多样:
//
//	"J1西4楼1号机"     → 前缀 J1，后接 西 → ✅
//	"B2东右侧"        → 前缀 B, 后接 2 (B含字母,允许数字) → ✅
//	"B 栋西 1 楼"     → 前缀 B, 后接 空格 → ✅
//	"G4-4"            → 前缀 G4, 后接 - → ✅
//	"K1四楼西"        → 前缀 K1, 后接 四 → ✅
//	"1栋" vs "10栋"   → 前缀 1, 后接 0 (1全是数字,数字后跟数字拒绝) → ❌ 正确
func matchDeviceBuilding(deviceName, buildingCode string) bool {
	if !strings.HasPrefix(deviceName, buildingCode) {
		return false
	}
	if len(deviceName) == len(buildingCode) {
		return true
	}
	next := deviceName[len(buildingCode)]
	// 楼栋代号全是数字时，后跟数字会误匹配（如 "1" ⇢ "10")
	if isAllDigits(buildingCode) && next >= '0' && next <= '9' {
		return false
	}
	return true
}

var chineseNum = map[rune]string{
	'一': "1", '二': "2", '三': "3", '四': "4", '五': "5",
	'六': "6", '七': "7", '八': "8", '九': "9",
}

// extractFloorFromName 从设备名提取楼层号
//
//	"J1西4楼右侧"      → "4"     (数字 + 楼)
//	"C栋3层右边洗衣机"  → "3"     (数字 + 层)
//	"K3-1"            → "1"     (短横 + 数字)
//	"K1四楼西"         → "4"     (中文数字 + 楼)
//	"B2东右侧"         → "2"     (紧挨建筑代号的数字)
//	"B 栋西 1 楼"     → "1"     (空格 + 数字 + 楼)
func extractFloorFromName(deviceName string) string {
	runes := []rune(deviceName)

	// 1) "X楼" — 阿拉伯数字
	if idx := strings.Index(deviceName, "楼"); idx > 0 {
		start := idx - 1
		for start >= 0 && unicode.IsDigit(rune(deviceName[start])) {
			start--
		}
		if start+1 < idx {
			return strings.TrimLeft(deviceName[start+1:idx], "0")
		}
		// 中文数字
		charIdx := -1
		for i, c := range runes {
			if c == '楼' {
				charIdx = i
				break
			}
		}
		if charIdx > 0 {
			if v, ok := chineseNum[runes[charIdx-1]]; ok {
				return v
			}
		}
	}

	// 2) "X层" — 阿拉伯数字
	if idx := strings.Index(deviceName, "层"); idx > 0 {
		start := idx - 1
		for start >= 0 && unicode.IsDigit(rune(deviceName[start])) {
			start--
		}
		if start+1 < idx {
			return strings.TrimLeft(deviceName[start+1:idx], "0")
		}
	}

	// 3) "XXX-N" — 短横后跟数字
	if idx := strings.Index(deviceName, "-"); idx >= 0 && idx+1 < len(deviceName) {
		end := idx + 1
		for end < len(deviceName) && unicode.IsDigit(rune(deviceName[end])) {
			end++
		}
		if end > idx+1 {
			return strings.TrimLeft(deviceName[idx+1:end], "0")
		}
		charIdx := -1
		for i, c := range runes {
			if c == '-' {
				charIdx = i
				break
			}
		}
		if charIdx >= 0 && charIdx+1 < len(runes) {
			if v, ok := chineseNum[runes[charIdx+1]]; ok {
				return v
			}
		}
	}

	// 4) 紧挨楼栋代号的数字：如 "B2东右侧" → 代号B后紧接2
	//   前提是设备名以字母开头（建筑代号），后面直接跟数字就是楼层
	if len(deviceName) > 1 {
		// 找到第一个数字开始位置
		firstDigit := -1
		for i, c := range deviceName {
			if unicode.IsDigit(c) {
				firstDigit = i
				break
			}
		}
		if firstDigit > 0 {
			end := firstDigit + 1
			for end < len(deviceName) && unicode.IsDigit(rune(deviceName[end])) {
				end++
			}
			floor := strings.TrimLeft(deviceName[firstDigit:end], "0")
			if floor != "" {
				return floor
			}
		}
	}

	return ""
}

// ==================== 业务逻辑 ====================

// QueryLaundryByUser 根据用户绑定的宿舍查询洗衣机设备
func QueryLaundryByUser(userID int) (*types.LaundryDeviceResult, error) {
	binding, err := model.GetDormBindingByUserID(userID)
	if err != nil {
		return nil, errors.New("请先绑定宿舍信息")
	}

	positionId, err := getPositionId(binding.Xiaoqu, binding.LdId)
	if err != nil {
		return nil, err
	}

	buildingCode, err := getBuildingCode(binding.Xiaoqu, binding.LdId)
	if err != nil {
		return nil, err
	}

	floor := string(binding.RoomNo[0])

	// 1号楼、2号楼、8号楼不按楼层过滤，查询全部设备
	// 其它楼栋发两次请求：floorCode="0"+floor 和 floorCode=floor
	var floorCodes []string
	switch binding.LdId {
	case "01", "02", "07", "08":
		floorCodes = []string{""}
	case "05":
		// 5A 栋特殊楼层映射
		floorCodes = []string{"0" + floor, floor}
		switch floor {
		case "1", "3":
			floorCodes = append(floorCodes, "06")
		case "2", "5":
			floorCodes = append(floorCodes, "07")
		case "6":
			floorCodes[0] = "其它"
		case "7":
			floorCodes[0] = "其它"
		}
	case "06":
		// 5B 栋特殊楼层映射
		floorCodes = []string{"0" + floor, floor}
		switch floor {
		case "1", "2":
			floorCodes = append(floorCodes, "06")
		case "3", "5":
			floorCodes = append(floorCodes, "07")
		case "6":
			floorCodes[0] = "其它"
		case "7":
			floorCodes = append(floorCodes, "07", "其它")
		}
	default:
		floorCodes = []string{"0" + floor, floor}
	}
	seen := make(map[int]bool)
	var matched []types.LaundryDeviceItem

	for _, fc := range floorCodes {
		resp, err := client.QueryLaundryDevices(positionId, 1, 200, fc)
		if err != nil || resp == nil || resp.Data == nil {
			continue
		}
		for _, item := range resp.Data.Items {
			if !matchDeviceBuilding(item.Name, buildingCode) {
				continue
			}
			// 按设备名中的楼层号过滤（5A/5B 跨楼层 floorCode 查询时排除无关设备）
			if binding.LdId == "05" || binding.LdId == "06" {
				if itemFloor := extractFloorFromName(item.Name); itemFloor != "" && itemFloor != floor {
					continue
				}
			}
			if seen[item.Id] {
				continue
			}
			seen[item.Id] = true
			matched = append(matched, item)
		}
	}

	// J1/J2/J3 一楼需要额外请求 positionId=5269（含部分一楼设备）
	if floor == "1" && (binding.LdId == "23" || binding.LdId == "24" || binding.LdId == "25") {
		for _, fc := range floorCodes {
			resp, err := client.QueryLaundryDevices("5269", 1, 200, fc)
			if err != nil || resp == nil || resp.Data == nil {
				continue
			}
			for _, item := range resp.Data.Items {
				if !matchDeviceBuilding(item.Name, buildingCode) {
					continue
				}
				if seen[item.Id] {
					continue
				}
				seen[item.Id] = true
				matched = append(matched, item)
			}
		}
	}

	if matched == nil {
		matched = []types.LaundryDeviceItem{}
	}

	voItems := make([]types.LaundryDeviceVO, len(matched))
	for i, item := range matched {
		voItems[i] = types.LaundryDeviceVO{
			Name:       item.Name,
			State:      item.State,
			FinishTime: item.FinishTime,
		}
	}

	return &types.LaundryDeviceResult{
		Total: len(matched),
		Items: voItems,
	}, nil
}

// QueryLaundryDevicesByFloor 按楼栋查询所有楼层设备（无需绑定）
func QueryLaundryDevicesByFloor(xiaoqu, ldId string) (map[string][]types.LaundryDeviceItem, error) {
	positionId, err := getPositionId(xiaoqu, ldId)
	if err != nil {
		return nil, err
	}

	buildingCode, err := getBuildingCode(xiaoqu, ldId)
	if err != nil {
		return nil, err
	}

	resp, err := client.QueryLaundryDevices(positionId, 1, 200, "")
	if err != nil {
		return nil, fmt.Errorf("查询洗衣机失败: %w", err)
	}
	if resp == nil || resp.Data == nil {
		return map[string][]types.LaundryDeviceItem{}, nil
	}

	result := make(map[string][]types.LaundryDeviceItem)
	for _, item := range resp.Data.Items {
		if !matchDeviceBuilding(item.Name, buildingCode) {
			continue
		}
		floor := extractFloorFromName(item.Name)
		result[floor] = append(result[floor], item)
	}

	return result, nil
}
