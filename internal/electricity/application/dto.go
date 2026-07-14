package application

import "github.com/domye/campus/internal/electricity/domain"

// BuildingItem 上游响应的楼栋项（解析上游 JSON，字段匹配 PascalCase）
type BuildingItem struct {
	LdId   string `json:"Id"`
	LdName string `json:"Name"`
}

// BuildingItemResp 返回给前端的楼栋项（camelCase 适配前端 DormBuildingItem）
type BuildingItemResp struct {
	LdId   string `json:"id"`
	LdName string `json:"name"`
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
