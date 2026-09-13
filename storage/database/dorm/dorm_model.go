package dorm

type DormBinding struct {
	ID        int    `json:"id" gorm:"primarykey"`
	UserID    int    `json:"user_id" gorm:"not null;uniqueIndex;column:user_id"`
	Xiaoqu    string `json:"xiaoqu" gorm:"size:10;not null;column:xiaoqu"`
	LdID      string `json:"ld_id" gorm:"size:20;not null;column:ld_id"`
	RoomNo    string `json:"room_no" gorm:"size:10;not null;column:room_no"`
	CreatedAt int64  `json:"created_at" gorm:"autoCreateTime;column:created_at"`
	UpdatedAt int64  `json:"updated_at" gorm:"autoUpdateTime;column:updated_at"`
}
