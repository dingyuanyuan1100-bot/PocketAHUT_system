// Package cacheinvalidate 提供跨模块复用的缓存前缀失效逻辑。
package cacheinvalidate

import (
	"context"

	"github.com/domye/campus/pkg/logger"
)

// PrefixInvalidator 支持按前缀批量失效的缓存仓库（各模块 redis 缓存接口的共同子集）。
type PrefixInvalidator interface {
	InvalidateByPrefix(ctx context.Context, prefix string) error
}

// InvalidateByPrefix 依次失效各前缀；单个前缀失败仅记录 errorPrefix 日志，不中断其余失效。
func InvalidateByPrefix(ctx context.Context, repo PrefixInvalidator, errorPrefix string, prefixes ...string) {
	for _, p := range prefixes {
		if err := repo.InvalidateByPrefix(ctx, p); err != nil {
			logger.SysError(errorPrefix + " prefix=" + p + ": " + err.Error())
		}
	}
}
