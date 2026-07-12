package dorm

import "context"

// DormRepoInterface 宿舍绑定仓库接口
type DormRepoInterface interface {
	GetDormBindingByUserID(ctx context.Context, userID int) (*DormBinding, error)
	CreateDormBinding(ctx context.Context, binding *DormBinding) error
	UpdateDormBinding(ctx context.Context, binding *DormBinding) error
	DeleteDormBinding(ctx context.Context, userID int) error
}
