package application

import (
	"context"
	"fmt"

	"github.com/domye/campus/internal/client"
	userDB "github.com/domye/campus/storage/database/user"
)

// ---------- 电费任务 ----------

func (s *Scheduler) executeElectricity(ctx context.Context, cfg userDB.UserTaskSchedule) error {
	balance, appErr := s.electricityService.GetBalanceByUser(ctx, cfg.UserID)
	if appErr != nil {
		return fmt.Errorf("查询电费余额失败: %w", appErr)
	}

	// 阈值已由调度投影(LEFT JOIN 配置表)携带,无需每次执行再查库
	airThreshold := s.airThreshold
	roomThreshold := s.roomThreshold
	if cfg.AirRemindThreshold != nil {
		airThreshold = *cfg.AirRemindThreshold
	}
	if cfg.RoomRemindThreshold != nil {
		roomThreshold = *cfg.RoomRemindThreshold
	}

	if balance.AirRemainAmp > airThreshold && balance.RoomRemainAmp > roomThreshold {
		return nil
	}

	user, err := s.userRepo.GetUserByID(ctx, fmt.Sprintf("%d", cfg.UserID))
	if err != nil || user.Email == nil || *user.Email == "" {
		return fmt.Errorf("用户无邮箱")
	}

	dorm, err := s.dormRepo.GetDormBindingByUserID(ctx, cfg.UserID)
	if err != nil {
		return fmt.Errorf("获取宿舍绑定失败: %w", err)
	}

	if err := s.mailGW.Send(ctx, client.MailMessage{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 电费低余额提醒",
		Body:        s.renderElectricityBody(user, dorm, balance, airThreshold, roomThreshold),
		ContentType: "text/html",
	}); err != nil {
		return fmt.Errorf("邮件发送失败: %w", err)
	}
	return nil
}
