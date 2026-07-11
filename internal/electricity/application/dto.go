package application

import "github.com/domye/campus/internal/electricity/domain"

// BuildingItem 楼栋列表项
type BuildingItem struct {
	LdId   string `json:"ld_Id"`
	LdName string `json:"ld_Name"`
}

// BalanceResult 电费余额结果（别名至领域类型）
type BalanceResult = domain.ElectricityBalanceResult
