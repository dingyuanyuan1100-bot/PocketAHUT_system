package interfaces

import (
	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/pkg/httputil"
	"github.com/gin-gonic/gin"
)

// Handler 食堂管理 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建食堂管理处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// bindUpdateMap 绑定 JSON 为字段映射并剔除 id（避免调用方覆盖路径 ID）。
// 返回 false 表示已写错误响应，调用方应直接 return。
func bindUpdateMap(c *gin.Context) (map[string]any, bool) {
	var data map[string]any
	if !httputil.BindJSON(c, &data) {
		return nil, false
	}
	delete(data, "id")
	return data, true
}
