package application

import (
	"context"
	"fmt"

	"github.com/domye/campus/pkg/mail"
	userDB "github.com/domye/campus/storage/database/user"
)

// ---------- 电费任务 ----------

func (s *Scheduler) executeElectricity(ctx context.Context, cfg userDB.UserTaskSchedule) error {
	balance, appErr := s.electricityService.GetBalanceByUser(ctx, cfg.UserID)
	if appErr != nil {
		return fmt.Errorf("查询电费余额失败: %w", appErr)
	}

	// 阈值已由调度投影(LEFT JOIN 配置表)携带,无需每次执行再查库
	airThreshold, roomThreshold := s.resolveElectricityThresholds(cfg)
	if balance.AirRemainAmp > airThreshold && balance.RoomRemainAmp > roomThreshold {
		return nil
	}

	user, err := s.resolveNotifiableUser(ctx, fmt.Sprintf("%d", cfg.UserID))
	if err != nil {
		return err
	}

	dorm, err := s.dormRepo.GetDormBindingByUserID(ctx, cfg.UserID)
	if err != nil {
		return fmt.Errorf("获取宿舍绑定失败: %w", err)
	}

	if err := s.mailGW.Send(ctx, mail.Message{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 电费低余额提醒",
		Body:        s.renderElectricityBody(user, dorm, balance, airThreshold, roomThreshold),
		ContentType: "text/html",
	}); err != nil {
		return fmt.Errorf("邮件发送失败: %w", err)
	}
	return nil
}

// resolveElectricityThresholds 解析电费提醒阈值：优先取任务级配置，否则回退全局默认。
func (s *Scheduler) resolveElectricityThresholds(cfg userDB.UserTaskSchedule) (air, room float64) {
	air, room = s.airThreshold, s.roomThreshold
	if cfg.AirRemindThreshold != nil {
		air = *cfg.AirRemindThreshold
	}
	if cfg.RoomRemindThreshold != nil {
		room = *cfg.RoomRemindThreshold
	}
	return air, room
}
