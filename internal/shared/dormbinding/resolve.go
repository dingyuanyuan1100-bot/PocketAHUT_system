// Package dormbinding 提供宿舍绑定读取与校验的共享逻辑（电费 / 洗衣机等模块复用）。
package dormbinding

import (
	"context"
	"errors"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	dormDB "github.com/domye/campus/storage/database/dorm"
)

// Resolve 读取并校验用户绑定的宿舍信息。
// 未命中与查询失败必须区分，否则 DB 故障会被误报为「请先绑定宿舍」。
func Resolve(ctx context.Context, repo dormDB.DormRepoInterface, userID int) (*dormDB.DormBinding, *apperror.AppError) {
	binding, err := repo.GetDormBindingByUserID(ctx, userID)
	if errors.Is(err, dbutil.ErrNotFound) {
		return nil, apperror.NewAppError(apperror.ErrCodeNotBound, "请先绑定宿舍信息")
	}
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "查询宿舍绑定失败", err)
	}
	if len(binding.RoomNo) != 3 {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "房间号必须为3位数字")
	}
	return binding, nil
}
