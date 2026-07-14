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

