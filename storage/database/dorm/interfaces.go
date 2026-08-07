package dorm

import "context"

// DormRepoInterface 宿舍绑定仓库接口
type DormRepoInterface interface {
	GetDormBindingByUserID(ctx context.Context, userID int) (*DormBinding, error)
	UpsertDormBinding(ctx context.Context, binding *DormBinding) error
	DeleteDormBinding(ctx context.Context, userID int) error
}
