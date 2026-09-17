package application

import (
	"context"
	"errors"
	"time"

	dormDomain "github.com/domye/campus/internal/dorm/domain"
	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/logger"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

// BindDorm 绑定晚寝系统
func (s *Service) BindDorm(ctx context.Context, userID, sysUserAccount, password string) (*dormDomain.DormBindResponse, *apperror.AppError) {
	loginResp, err := s.dormGateway.DormLogin(ctx, sysUserAccount, password)
	oplog.RecordLoginResult(s.recorder, oplog.LoginParams{
		UserID:    userID,
		Username:  sysUserAccount,
		LoginType: oplog.LoginTypeDorm,
	}, err)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeBindFailed, "登录失败，请检查账号密码", err)
	}

	if appErr := s.dorm.SaveBinding(ctx, userID, sysUserAccount, password); appErr != nil {
		return nil, appErr
	}

	// 登录成功后同步保存 token（key 用后端 userID）
	if err := s.dorm.SaveCookies(ctx, userID, map[string]string{TokenKeyRefresh: loginResp.RefreshToken}); err != nil {
		logger.SysError("存储晚寝 token 失败: " + err.Error())
	}

	return &dormDomain.DormBindResponse{
		SysCode:  extSysUserCache.DormSysCode,
		Username: loginResp.Username,
		NickName: loginResp.NickName,
		// BindTime 语义为绑定时间戳（Unix 秒），而非 token 有效期。
		BindTime: time.Now().Unix(),
	}, nil
}

// ---------- 宿舍绑定----------

// BindDormRoom 绑定宿舍
func (s *Service) BindDormRoom(ctx context.Context, userID int, req *DormBindingRequest) (*DormBindingResponse, *apperror.AppError) {
	if len(req.RoomNo) != 3 {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "房间号必须为3位数字")
	}

	binding := &dormDB.DormBinding{
		UserID: userID,
		Xiaoqu: req.Xiaoqu,
		LdID:   req.LdID,
		RoomNo: req.RoomNo,
	}
	// 一次写路径完成更新/插入（user_id 唯一索引），避免先查后改
	if err := s.dormRepo.UpsertDormBinding(ctx, binding); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "保存宿舍绑定失败", err)
	}

	return &DormBindingResponse{
		Xiaoqu: req.Xiaoqu,
		LdID:   req.LdID,
		RoomNo: req.RoomNo,
	}, nil
}

// GetDormBinding 获取用户宿舍绑定
func (s *Service) GetDormBinding(ctx context.Context, userID int) (*DormBindingVO, *apperror.AppError) {
	binding, err := s.dormRepo.GetDormBindingByUserID(ctx, userID)
	if errors.Is(err, dbutil.ErrNotFound) {
		return nil, apperror.NewAppError(apperror.ErrCodeNotBound, "未绑定宿舍")
	}
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "查询宿舍绑定失败", err)
	}

	return &DormBindingVO{
		Xiaoqu: binding.Xiaoqu,
		LdID:   binding.LdID,
		RoomNo: binding.RoomNo,
	}, nil
}

// DeleteDormBindingService 删除用户宿舍绑定
func (s *Service) DeleteDormBindingService(ctx context.Context, userID int) *apperror.AppError {
	err := s.dormRepo.DeleteDormBinding(ctx, userID)
	if err != nil {
		return apperror.WrapAppError(apperror.ErrCodeDBError, "删除绑定失败", err)
	}
	return nil
}
