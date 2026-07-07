package service

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
)

// LaundryGateway 洗衣机查询接口
type LaundryGateway interface {
	QueryLaundryDevices(positionId string, page, pageSize int, floorCode string) (*types.LaundryDeviceQueryResponse, error)
}

// LaundryService 洗衣机服务
type LaundryService struct {
	laundry_client LaundryGateway
}

// NewLaundryService 新建洗衣机服务
func NewLaundryService(laundry_client LaundryGateway) LaundryService {
	return LaundryService{laundry_client: laundry_client}
}

// ==================== 校区映射 ====================

type campusMap map[string]string

// newSMap 东区校区 ld_id 映射
var newSMap = campusMap{
	// 楼栋代号
	"01": "1", "02": "2", "03": "3", "04": "4", "05": "5",
	"06": "6", "07": "7", "08": "8", "09": "9",
	"10": "A", "11": "B", "13": "C", "14": "D", "15": "E", "16": "F",
	"20": "G1", "21": "G2", "22": "G3", "31": "G4",
	"17": "H1", "18": "H2", "19": "H3",
	"23": "J1", "24": "J2", "25": "J3",
	"26": "K1", "27": "K2", "28": "K3",
	"29": "L1", "30": "L2",
	"40": "M栋南", "41": "M栋北", "42": "N栋南", "43": "N栋北",
	"36": "研1", "37": "研2", "38": "研3", "39": "研4",
	"32": "研5", "33": "研6", "34": "研7", "35": "研8",
	// positionId
	"10/p": "9283", "11/p": "9283", "13/p": "9283", "14/p": "9283", "15/p": "9283", "16/p": "9283",
	"17/p": "9284", "18/p": "9284", "19/p": "9284",
	"20/p": "9284", "21/p": "9284", "22/p": "9284", "31/p": "9284",
	"23/p": "9284", "24/p": "9284", "25/p": "9284",
	"26/p": "9284", "27/p": "9284", "28/p": "9284",
	"29/p": "9284", "30/p": "9284",
	"08/p": "11397",
}

// oldSMap 本部校区 ld_id 映射
var oldSMap = campusMap{
	"01": "一号楼", "02": "二号楼", "03": "三号楼", "04": "四号楼",
	"05": "5A", "06": "5B",
	"07": "矿东", "08": "矿西",
	"01/p": "8993", "02/p": "8992", "03/p": "8967", "04/p": "8990",
	"05/p": "8984", "06/p": "8986", "07/p": "33657", "08/p": "8939",
}

func getMapVal(xiaoqu, key string) (string, error) {
	var m campusMap
	switch xiaoqu {
	case "NewS":
		m = newSMap
	case "OldS":
		m = oldSMap
	default:
		return "", fmt.Errorf("校区 %s 暂不支持洗衣机查询", xiaoqu)
	}
	v, ok := m[key]
	if !ok {
		return "", fmt.Errorf("楼栋 %s 暂不支持洗衣机查询", strings.TrimSuffix(key, "/p"))
	}
	return v, nil
}

// ==================== 楼层策略 ====================

// floorRule 定义某栋楼的楼层查询规则
type floorRule struct {
	all       bool     // true=返回全部，忽略以下字段
	extra06   []string // 这些楼层额外查 floorCode "06"
	extra07   []string // 这些楼层额外查 floorCode "07"
	extra07ot []string // 这些楼层额外查 "07"+"其它"
	replace06 []string // 这些楼层将 "0"+floor 替换为 "其它"
	replace07 []string // 这些楼层将 "0"+floor 替换为 "其它"
}

var floorRules = map[string]floorRule{
	"01": {all: true},
	"02": {all: true},
	"07": {all: true},
	"08": {all: true},
	"05": {
		extra06:   []string{"1", "3"},
		extra07:   []string{"2", "5"},
		replace06: []string{"6"},
		replace07: []string{"7"},
	},
	"06": {
		extra06:   []string{"1", "2"},
		extra07:   []string{"3", "5"},
		replace06: []string{"6"},
		extra07ot: []string{"7"},
	},
}

// buildFloorCodes 根据楼层规则和用户楼层生成 floorCodes
func buildFloorCodes(ldId, floor string) []string {
	r, ok := floorRules[ldId]
	if !ok {
		// 默认：发两次请求
		return []string{"0" + floor, floor}
	}
	if r.all {
		return []string{""}
	}

	fcs := []string{"0" + floor, floor}

	if contains(r.extra06, floor) {
		fcs = append(fcs, "06")
	}
	if contains(r.extra07, floor) {
		fcs = append(fcs, "07")
	}
	if contains(r.extra07ot, floor) {
		fcs = append(fcs, "07", "其它")
	}
	if contains(r.replace06, floor) {
		fcs[0] = "其它"
	}
	if contains(r.replace07, floor) {
		fcs[0] = "其它"
	}
	return fcs
}

func contains(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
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

// matchDeviceBuilding 检查设备名是否匹配指定楼栋代号
func matchDeviceBuilding(name, code string) bool {
	if !strings.HasPrefix(name, code) {
		return false
	}
	if len(name) == len(code) {
		return true
	}
	next := name[len(code)]
	if isAllDigits(code) && next >= '0' && next <= '9' {
		return false
	}
	return true
}

var chineseNum = map[rune]string{
	'一': "1", '二': "2", '三': "3", '四': "4", '五': "5",
	'六': "6", '七': "7", '八': "8", '九': "9",
}

// extractFloorFromName 从设备名提取楼层号
func extractFloorFromName(name string) string {
	runes := []rune(name)

	// 1) "X楼" / "X层" — 阿拉伯数字优先
	if floor := extractAround(name, "楼"); floor != "" {
		return floor
	}
	if floor := extractAround(name, "层"); floor != "" {
		return floor
	}

	// 2) 中文数字 + "楼" / "层"
	for i, c := range runes {
		if (c == '楼' || c == '层') && i > 0 {
			if v, ok := chineseNum[runes[i-1]]; ok {
				return v
			}
		}
	}

	// 3) "XXX-N" — 短横后跟数字
	if idx := strings.Index(name, "-"); idx >= 0 && idx+1 < len(name) {
		end := idx + 1
		for end < len(name) && unicode.IsDigit(rune(name[end])) {
			end++
		}
		if end > idx+1 {
			return strings.TrimLeft(name[idx+1:end], "0")
		}
		if idx+1 < len(runes) {
			if v, ok := chineseNum[runes[idx+1]]; ok {
				return v
			}
		}
	}

	// 4) 紧挨开头的数字（如 "B2东右侧" → 2）
	firstDigit := -1
	for i, c := range name {
		if unicode.IsDigit(c) {
			firstDigit = i
			break
		}
	}
	if firstDigit > 0 {
		end := firstDigit + 1
		for end < len(name) && unicode.IsDigit(rune(name[end])) {
			end++
		}
		if floor := strings.TrimLeft(name[firstDigit:end], "0"); floor != "" {
			return floor
		}
	}

	return ""
}

// extractAround 在 name 中查找分隔符 sep（"楼"/"层"），提取前面的数字
func extractAround(name, sep string) string {
	idx := strings.Index(name, sep)
	if idx <= 0 {
		return ""
	}
	start := idx - 1
	for start >= 0 && unicode.IsDigit(rune(name[start])) {
		start--
	}
	if start+1 < idx {
		return strings.TrimLeft(name[start+1:idx], "0")
	}
	return ""
}

// ==================== 公共查询 ====================

// fetchAndFilter 查询指定 floorCodes 并过滤楼栋+楼层
func (s LaundryService) fetchAndFilter(positionId string, floorCodes []string, buildingCode string, seen map[int]bool, needFloorFilter bool, floor string) []types.LaundryDeviceItem {
	var matched []types.LaundryDeviceItem
	for _, fc := range floorCodes {
		resp, err := s.laundry_client.QueryLaundryDevices(positionId, 1, 200, fc)
		if err != nil || resp == nil || resp.Data == nil {
			continue
		}
		for _, item := range resp.Data.Items {
			if !matchDeviceBuilding(item.Name, buildingCode) {
				continue
			}
			if needFloorFilter {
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
	return matched
}

// j1j3PositionId 东区 J1/J2/J3 一楼需额外查询的位置 ID
const j1j3PositionId = "5269"

// ==================== 业务逻辑 ====================

// QueryLaundryByUser 根据用户绑定的宿舍查询洗衣机设备
func (s LaundryService) QueryLaundryByUser(ctx context.Context, userID int) (*types.LaundryDeviceResult, *types.AppError) {
	binding, err := model.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, types.NewAppError(types.ErrCodeNotBound, "请先绑定宿舍信息")
	}

	positionId, mapErr := getMapVal(binding.Xiaoqu, binding.LdId+"/p")
	if mapErr != nil {
		return nil, types.WrapAppError(types.ErrCodeUpstreamError, mapErr.Error(), mapErr)
	}
	buildingCode, mapErr := getMapVal(binding.Xiaoqu, binding.LdId)
	if mapErr != nil {
		return nil, types.WrapAppError(types.ErrCodeUpstreamError, mapErr.Error(), mapErr)
	}

	floor := string(binding.RoomNo[0])
	fcs := buildFloorCodes(binding.LdId, floor)
	needFilter := binding.LdId == "05" || binding.LdId == "06"

	seen := make(map[int]bool)
	matched := s.fetchAndFilter(positionId, fcs, buildingCode, seen, needFilter, floor)

	// J1/J2/J3 一楼需额外查另一个 positionId
	if floor == "1" && (binding.LdId == "23" || binding.LdId == "24" || binding.LdId == "25") {
		matched = append(matched, s.fetchAndFilter(j1j3PositionId, fcs, buildingCode, seen, false, "")...)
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
	return &types.LaundryDeviceResult{Total: len(matched), Items: voItems}, nil
}

// QueryLaundryDevicesByFloor 按楼栋查询所有楼层设备（无需绑定）
func (s LaundryService) QueryLaundryDevicesByFloor(xiaoqu, ldId string) (map[string][]types.LaundryDeviceItem, error) {
	positionId, err := getMapVal(xiaoqu, ldId+"/p")
	if err != nil {
		return nil, err
	}
	buildingCode, err := getMapVal(xiaoqu, ldId)
	if err != nil {
		return nil, err
	}

	resp, err := s.laundry_client.QueryLaundryDevices(positionId, 1, 200, "")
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
