package domain

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	sharedDomain "github.com/domye/campus/internal/shared/domain"
)

// ---------- 位置 ID 映射 ----------

// CampusMap 校区楼栋映射类型
type CampusMap map[string]string

// positionIDs 楼栋上游位置 ID 映射（仅 /p 条目，非 /p 简码统一由 shared/domain 提供）
var positionIDs = map[string]CampusMap{
	sharedDomain.CampusNewS: {
		"10/p": "9283", "11/p": "9283", "13/p": "9283", "14/p": "9283", "15/p": "9283", "16/p": "9283",
		"17/p": "9284", "18/p": "9284", "19/p": "9284",
		"20/p": "9284", "21/p": "9284", "22/p": "9284", "31/p": "9284",
		"23/p": "9284", "24/p": "9284", "25/p": "9284",
		"26/p": "9284", "27/p": "9284", "28/p": "9284",
		"29/p": "9284", "30/p": "9284",
		"08/p": "11397",
	},
	sharedDomain.CampusOldS: {
		"01/p": "8993", "02/p": "8992", "03/p": "8967", "04/p": "8990",
		"05/p": "8984", "06/p": "8986", "07/p": "33657", "08/p": "8939",
	},
}

// GetMapVal 根据校区和键获取映射值
//   key 以 /p 结尾 → 上游位置 ID（来自本包 positionIDs）
//   否则 → 楼栋简编码（来自 shared/domain.GetBuildingShortCode）
func GetMapVal(xiaoqu, key string) (string, error) {
	if strings.HasSuffix(key, "/p") {
		m, ok := positionIDs[xiaoqu]
		if !ok {
			return "", fmt.Errorf("校区 %s 暂不支持洗衣机查询", xiaoqu)
		}
		v, ok := m[key]
		if !ok {
			return "", fmt.Errorf("楼栋 %s 暂不支持洗衣机查询", strings.TrimSuffix(key, "/p"))
		}
		return v, nil
	}
	v, ok := sharedDomain.GetBuildingShortCode(xiaoqu, key)
	if !ok {
		return "", fmt.Errorf("楼栋 %s 暂不支持洗衣机查询", key)
	}
	return v, nil
}

// ---------- 楼层规则 ----------

// FloorRule 楼层编码规则
type FloorRule struct {
	All       bool
	Extra06   []string
	Extra07   []string
	Extra07ot []string
	Replace06 []string
	Replace07 []string
}

// FloorRules 楼栋楼层编码规则映射
var FloorRules = map[string]FloorRule{
	"01": {All: true}, "02": {All: true},
	"07": {All: true}, "08": {All: true},
	"05": {Extra06: []string{"1", "3"}, Extra07: []string{"2", "5"}, Replace06: []string{"6"}, Replace07: []string{"7"}},
	"06": {Extra06: []string{"1", "2"}, Extra07: []string{"3", "5"}, Replace06: []string{"6"}, Extra07ot: []string{"7"}},
}

// BuildFloorCodes 根据楼栋和楼层生成楼层编码列表
func BuildFloorCodes(ldId, floor string) []string {
	r, ok := FloorRules[ldId]
	if !ok {
		return []string{"0" + floor, floor}
	}
	if r.All {
		return []string{""}
	}
	fcs := []string{"0" + floor, floor}
	if slices.Contains(r.Extra06, floor) {
		fcs = append(fcs, "06")
	}
	if slices.Contains(r.Extra07, floor) {
		fcs = append(fcs, "07")
	}
	if slices.Contains(r.Extra07ot, floor) {
		fcs = append(fcs, "07", "其它")
	}
	if slices.Contains(r.Replace06, floor) {
		fcs[0] = "其它"
	}
	if slices.Contains(r.Replace07, floor) {
		fcs[0] = "其它"
	}
	return fcs
}

// ---------- 设备名称解析 ----------

// IsAllDigits 判断字符串是否全为数字
func IsAllDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// MatchDeviceBuilding 判断设备名称是否匹配楼栋编码
func MatchDeviceBuilding(name, code string) bool {
	if !strings.HasPrefix(name, code) {
		return false
	}
	if len(name) == len(code) {
		return true
	}
	next := name[len(code)]
	if IsAllDigits(code) && next >= '0' && next <= '9' {
		return false
	}
	return true
}

var chineseNum = map[rune]string{
	'一': "1", '二': "2", '三': "3", '四': "4", '五': "5",
	'六': "6", '七': "7", '八': "8", '九': "9",
}

// ExtractFloorFromName 从设备名称中提取楼层号
func ExtractFloorFromName(name string) string {
	if f := ExtractAround(name, "楼"); f != "" {
		return f
	}
	if f := ExtractAround(name, "层"); f != "" {
		return f
	}
	if f := extractFloorByAdjacentChinese(name); f != "" {
		return f
	}
	if f := extractFloorAfterDash(name); f != "" {
		return f
	}
	return extractFloorByFirstDigit(name)
}

// extractFloorByAdjacentChinese 处理“X楼/X层”中 X 为单字中文数字的情形。
func extractFloorByAdjacentChinese(name string) string {
	runes := []rune(name)
	for i, c := range runes {
		if (c == '楼' || c == '层') && i > 0 {
			if v, ok := chineseNum[runes[i-1]]; ok {
				return v
			}
		}
	}
	return ""
}

// extractFloorAfterDash 处理“前缀-数字”中连字符后的楼层号。
func extractFloorAfterDash(name string) string {
	idx := strings.Index(name, "-")
	if idx < 0 || idx+1 >= len(name) {
		return ""
	}
	end := idx + 1
	for end < len(name) && unicode.IsDigit(rune(name[end])) {
		end++
	}
	if end > idx+1 {
		return strings.TrimLeft(name[idx+1:end], "0")
	}
	runes := []rune(name)
	if idx+1 < len(runes) {
		if v, ok := chineseNum[runes[idx+1]]; ok {
			return v
		}
	}
	return ""
}

// extractFloorByFirstDigit 退化为取名称中第一组连续数字作为楼层号。
func extractFloorByFirstDigit(name string) string {
	firstDigit := -1
	for i, c := range name {
		if unicode.IsDigit(c) {
			firstDigit = i
			break
		}
	}
	if firstDigit <= 0 {
		return ""
	}
	end := firstDigit + 1
	for end < len(name) && unicode.IsDigit(rune(name[end])) {
		end++
	}
	return strings.TrimLeft(name[firstDigit:end], "0")
}

// ExtractAround 从名称中提取分隔符周围的数字
func ExtractAround(name, sep string) string {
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
