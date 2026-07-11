package domain

// ExternalClassroomResponse 外部 API 完整响应
type ExternalClassroomResponse struct {
	Total int                    `json:"total"`
	Rows  []ExternalClassroomRow `json:"rows"`
}

// ExternalClassroomRow 外部 API 教室行
type ExternalClassroomRow struct {
	JSLXM     string         `json:"JSLXM"`
	XQMC      string         `json:"XQMC"`
	JSYT      any            `json:"JSYT"`
	SFKY      string         `json:"SFKY"`
	KSZWS     string         `json:"KSZWS"`
	TimeSlots map[string]int `json:"timeSlots"`
	JSLBMC    string         `json:"JSLBMC"`
	LHMC      string         `json:"LHMC"`
	IsFree    bool           `json:"isFree"`
	ZWS       string         `json:"ZWS"`
	YXZWS     string         `json:"YXZWS"`
	SZLC      any            `json:"SZLC"`
	JSMC      string         `json:"JSMC"`
	JSH       string         `json:"JSH"`
}

// ClassroomRow 精简后的教室信息
type ClassroomRow struct {
	ZWS  string `json:"ZWS"`
	JSMC string `json:"JSMC"`
}
