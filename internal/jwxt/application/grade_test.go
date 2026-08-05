package application

import "testing"

func TestBuildPlanScoreMapFromItems(t *testing.T) {
	items := []JwxtTrainingPlanItem{
		{CourseName: "高等数学", Completion: "已修(92)"},
		{CourseName: "大学英语", Completion: "已修(优秀)"},
		{CourseName: "体育", Completion: ""},
		{CourseName: "思想政治", Completion: "已修()"},
	}

	got := buildPlanScoreMapFromItems(items)
	if got["高等数学"] != "92" {
		t.Fatalf("高等数学成绩 = %q, want 92", got["高等数学"])
	}
	if got["大学英语"] != "优秀" {
		t.Fatalf("大学英语成绩 = %q, want 优秀", got["大学英语"])
	}
	if _, ok := got["体育"]; ok {
		t.Fatal("未完成课程不应写入培养方案成绩映射")
	}
	if _, ok := got["思想政治"]; ok {
		t.Fatal("空成绩不应写入培养方案成绩映射")
	}
}
