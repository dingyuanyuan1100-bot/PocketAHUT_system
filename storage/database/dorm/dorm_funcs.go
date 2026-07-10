package dorm

import "context"

// ---------- 包级便捷函数（委托到 Default） ----------

func GetDormBindingByUserID(ctx context.Context, userID int) (*DormBinding, error) {
	return Default.GetDormBindingByUserID(ctx, userID)
}

func CreateDormBinding(ctx context.Context, binding *DormBinding) error {
	return Default.CreateDormBinding(ctx, binding)
}

func UpdateDormBinding(ctx context.Context, binding *DormBinding) error {
	return Default.UpdateDormBinding(ctx, binding)
}

func DeleteDormBinding(ctx context.Context, userID int) error {
	return Default.DeleteDormBinding(ctx, userID)
}
