package domain

// ValidTimeSlots 合法的 timeSlot 取值
var ValidTimeSlots = map[string]bool{
	"1-2":  true,
	"3-4":  true,
	"5-6":  true,
	"7-8":  true,
	"1-4":  true,
	"5-8":  true,
	"9-11": true,
	"1-11": true,
}

// CompoundTimeSlot 复合时间段映射：输入值 → 内部查询参数 + 附加检查节次
type CompoundTimeSlot struct {
	QueryTimeSlot string
	CheckPeriods  []string
}

// CompoundTimeSlots 复合时间段映射表
var CompoundTimeSlots = map[string]CompoundTimeSlot{
	"1-4":  {QueryTimeSlot: "1-2", CheckPeriods: []string{"03", "04"}},
	"5-8":  {QueryTimeSlot: "5-6", CheckPeriods: []string{"07", "08"}},
	"9-11": {QueryTimeSlot: "9-10", CheckPeriods: []string{"11"}},
	"1-11": {QueryTimeSlot: "1-2", CheckPeriods: []string{"03", "04", "05", "06", "07", "08", "09", "10", "11"}},
}

// HasOccupiedPeriod 判断时间段映射中是否包含已占用的指定节次
func HasOccupiedPeriod(timeSlots map[string]int, periods []string) bool {
	for _, p := range periods {
		if v, ok := timeSlots[p]; ok && v != 0 {
			return true
		}
	}
	return false
}
