package application

import (
	"context"
	"time"

	dormDomain "github.com/domye/campus/internal/dorm/domain"
	"github.com/domye/campus/internal/shared"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// BindDorm 绑定晚寝系统
func (s *Service) BindDorm(ctx context.Context, userID, sysUserAccount, password string) (*dormDomain.DormBindResponse, *apperror.AppError) {
	loginResp, err := s.dormGateway.DormLogin(ctx, sysUserAccount, password)
	if err != nil {
		s.recorder.RecordLogin(&shared.LoginParams{
			UserID:     userID,
			Username:   sysUserAccount,
			LoginType:  shared.LoginTypeDorm,
			Success:    0,
			FailReason: err.Error(),
		})
		return nil, apperror.WrapAppError(apperror.ErrCodeBindFailed, "登录失败，请检查账号密码", err)
	}

	s.recorder.RecordLogin(&shared.LoginParams{
		UserID:    userID,
		Username:  sysUserAccount,
		LoginType: shared.LoginTypeDorm,
		Success:   1,
	})

	encryptedPwd, err := infrastructure.EncryptSysPassword(password)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "密码加密失败", err)
	}
	if err := s.extSysUserRepo.UpsertSysUser(ctx, userID, extSysUserCache.DormSysCode, sysUserAccount, encryptedPwd); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "保存绑定信息失败", err)
	}

	// 登录成功后同步保存 token
	if err := s.sysCredRepo.Set(ctx, sysUserAccount, extSysUserCache.DormSysCode, loginResp.RefreshToken); err != nil {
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

	existing, err := s.dormRepo.GetDormBindingByUserID(ctx, userID)
	if err == nil && existing != nil {
		existing.Xiaoqu = req.Xiaoqu
		existing.LdId = req.LdId
		existing.RoomNo = req.RoomNo
		if err := s.dormRepo.UpdateDormBinding(ctx, existing); err != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "更新宿舍绑定失败", err)
		}
	} else {
		binding := &dormDB.DormBinding{
			UserID: userID,
			Xiaoqu: req.Xiaoqu,
			LdId:   req.LdId,
			RoomNo: req.RoomNo,
		}
		if err := s.dormRepo.CreateDormBinding(ctx, binding); err != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "创建宿舍绑定失败", err)
		}
	}

	return &DormBindingResponse{
		Xiaoqu: req.Xiaoqu,
		LdId:   req.LdId,
		RoomNo: req.RoomNo,
	}, nil
}

// GetDormBinding 获取用户宿舍绑定
func (s *Service) GetDormBinding(ctx context.Context, userID int) (*DormBindingVO, *apperror.AppError) {
	binding, err := s.dormRepo.GetDormBindingByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeNotBound, "未绑定宿舍", err)
	}

	return &DormBindingVO{
		Xiaoqu: binding.Xiaoqu,
		LdId:   binding.LdId,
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
