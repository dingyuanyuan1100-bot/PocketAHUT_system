package domain

import (
	"testing"

	"github.com/domye/campus/internal/shared/campus"
	"github.com/stretchr/testify/assert"
)

// ---------- QiekjShopIDs ----------

func TestQiekjShopIDs(t *testing.T) {
	assert.Equal(t, []string{"202605040008490000013837919062"}, QiekjShopIDs(campus.CampusNewS, "20"))
	// K 栋同时属于大片区与 K 栋窗户侧片区
	assert.ElementsMatch(t, []string{"S201811061210180000000158", "202509022348260000037767288466"}, QiekjShopIDs(campus.CampusNewS, "26"))
	assert.Equal(t, []string{"202110311031530000044454824023"}, QiekjShopIDs(campus.CampusOldS, "02"))
	assert.Empty(t, QiekjShopIDs(campus.CampusNewS, "01")) // 海尔已有楼栋，不在 qiekj
	assert.Empty(t, QiekjShopIDs("Unknown", "20"))
}

// ---------- QiekjWorkStatusToState ----------

func TestQiekjWorkStatusToState(t *testing.T) {
	cases := []struct {
		workStatus int
		want       int
	}{
		{10, StateIdle},   // 空闲
		{20, StateBusy},   // 使用中
		{0, StateUnknown}, // 未知
		{30, StateUnknown},
		{-1, StateUnknown},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, QiekjWorkStatusToState(c.workStatus), "workStatus=%d", c.workStatus)
	}
}

// ---------- ExtractQiekjFloor ----------

func TestExtractQiekjFloor(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"山上7号楼1号机", ""},    // "号楼"后是机器编号，非楼层
		{"山上6号楼2号机", ""},    // 同上
		{"山上7号楼5楼3号机", "5"}, // 含明确"5楼"
		{"二号楼三楼B11", "3"},   // "号楼"被排除，取"三楼"
		{"G1东边3楼", "3"},     // 明确楼层
		{"K2西六楼进门机", "6"},   // 中文楼层
		{"研五栋四楼", "4"},
		{"G1栋东5楼", "5"},
		{"B3-1", ""}, // 无楼层标识
		{"G3栋洗衣房13号机", ""},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, ExtractQiekjFloor(c.name), c.name)
	}
}

// ---------- MatchQiekjBuilding ----------

func TestMatchQiekjBuilding(t *testing.T) {
	cases := []struct {
		name, xiaoqu, ldID string
		want               bool
	}{
		// ShortCode 前缀匹配
		{"K2西六楼进门机", campus.CampusNewS, "27", true},
		{"G2栋六楼东洗衣机", campus.CampusNewS, "21", true},
		{"G1东边3楼", campus.CampusNewS, "20", true},
		{"二号楼三楼B11", campus.CampusOldS, "02", true},
		{"三号楼二楼B24", campus.CampusOldS, "03", true},
		// 山上楼（阿拉伯/中文数字）
		{"山上7号楼1号机", campus.CampusNewS, "07", true},
		{"山上七号楼9号烘干机", campus.CampusNewS, "07", true},
		{"山上6号楼2号机", campus.CampusNewS, "06", true},
		{"山上六号楼一号烘干机", campus.CampusNewS, "06", true},
		// 研楼（中文/阿拉伯数字）
		{"研五栋四楼", campus.CampusNewS, "32", true},
		{"研7六楼2", campus.CampusNewS, "34", true},
		{"研6栋6楼", campus.CampusNewS, "33", true},
		// 负例
		{"K2西六楼进门机", campus.CampusNewS, "21", false},
		{"G1东边3楼", campus.CampusNewS, "21", false},
		{"山上7号楼1号机", campus.CampusNewS, "27", false},
		{"二号楼三楼B11", campus.CampusOldS, "03", false},
		{"K2西六楼进门机", campus.CampusNewS, "99", false}, // 楼栋无简码
	}
	for _, c := range cases {
		assert.Equal(t, c.want, MatchQiekjBuilding(c.name, c.xiaoqu, c.ldID), "%s in %s/%s", c.name, c.xiaoqu, c.ldID)
	}
}
