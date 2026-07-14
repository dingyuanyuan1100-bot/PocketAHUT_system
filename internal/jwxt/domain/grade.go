package domain

// JwxtGradeResponse 成绩响应
type JwxtGradeResponse struct {
	SerialNumber string `json:"serial_number"` // 序号
	CourseName   string `json:"course_name"`   // 课程名称
	Score        string `json:"score"`         // 成绩
	ScoreTag     string `json:"score_tag"`     // 成绩标识
	Credit       string `json:"credit"`        // 学分
	TotalHours   string `json:"total_hours"`   // 总学时
	GPA          string `json:"gpa"`           // 绩点
	CourseAttr   string `json:"course_attr"`   // 课程属性
	CourseNature string `json:"course_nature"` // 课程性质
	// 保留字段供内部使用（解析时填充）
	Term         string `json:"-"`
	CourseCode   string `json:"-"`
	GroupName    string `json:"-"`
	RetakeTerm   string `json:"-"`
	ExamMethod   string `json:"-"`
	ExamType     string `json:"-"`
	ElectiveType string `json:"-"`
	Xs0101id     string `json:"-"` // 学生ID，内部缓存使用
	// 成绩明细链接参数（从成绩列的 <a> 链接中提取）
	Jx0404id string `json:"jx0404id,omitempty"` // 教学任务ID
	Cj0708id string `json:"cj0708id,omitempty"` // 成绩记录ID
	Zcj      string `json:"zcj,omitempty"`      // 总成绩（与 score 相同）
}

// JwxtGradeDetailResponse 成绩明细响应
type JwxtGradeDetailResponse struct {
	FinalExamScore string `json:"final_exam_score"` // 期末成绩
	FinalExamRatio string `json:"final_exam_ratio"` // 期末成绩比例
	LabScore       string `json:"lab_score"`        // 实验成绩
	LabRatio       string `json:"lab_ratio"`        // 实验成绩比例
	RegularScore   string `json:"regular_score"`    // 平时成绩
	RegularRatio   string `json:"regular_ratio"`    // 平时成绩比例
	TotalScore     string `json:"total_score"`      // 总成绩
}

// JwxtRankingProofResponse 成绩排名证明解析结果
type JwxtRankingProofResponse struct {
	MajorRank  string `json:"major_rank"`  // 专业排名
	MajorTotal string `json:"major_total"` // 专业总人数
	AvgScore   string `json:"avg_score"`   // 平均学分绩
}
