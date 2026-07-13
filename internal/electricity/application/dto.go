package application

import "github.com/domye/campus/internal/electricity/domain"

// BuildingItem 楼栋列表项
type BuildingItem struct {
	LdId   string `json:"ld_Id"`
	LdName string `json:"ld_Name"`
}

// BuildingListResponse 楼栋列表响应（带 GetCode 用于 checkUnauthorized）
type BuildingListResponse struct {
	Code int            `json:"Code"`
	Msg  string         `json:"Msg"`
	Data []BuildingItem `json:"Data"`
}

func (r BuildingListResponse) GetCode() int { return r.Code }

// BalanceResult 电费余额结果（别名至领域类型）
type BalanceResult = domain.ElectricityBalanceResult
