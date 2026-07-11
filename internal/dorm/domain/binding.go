package domain

// DormBindingRequest 绑定宿舍请求
type DormBindingRequest struct {
	Xiaoqu string `json:"xiaoqu" binding:"required"`  // 校区代码
	LdId   string `json:"ld_id" binding:"required"`   // 楼栋ID
	RoomNo string `json:"room_no" binding:"required"` // 房间号（3位数字）
}

// DormBindingResponse 宿舍绑定响应
type DormBindingResponse struct {
	Xiaoqu string `json:"xiaoqu"`  // 校区代码
	LdId   string `json:"ld_id"`   // 楼栋ID
	RoomNo string `json:"room_no"` // 房间号
}

// DormBuildingItem 楼栋项
type DormBuildingItem struct {
	Id   string `json:"id"`   // 楼栋ID
	Name string `json:"name"` // 楼栋名称
}

// DormBuildingListResponse 楼栋列表响应
type DormBuildingListResponse struct {
	Code int                `json:"Code"`
	Msg  string             `json:"Msg"`
	Data []DormBuildingItem `json:"Data"`
}

func (r DormBuildingListResponse) GetCode() int { return r.Code }
