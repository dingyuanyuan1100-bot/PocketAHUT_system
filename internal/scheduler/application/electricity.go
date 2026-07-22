package application

import (
	"context"
	"fmt"

	"github.com/domye/campus/client"
	userDB "github.com/domye/campus/storage/database/user"
)

// ---------- 电费任务 ----------

func (s *Scheduler) executeElectricity(ctx context.Context, cfg userDB.UserTaskConfig) error {
	balance, appErr := s.electricityService.GetBalanceByUser(ctx, cfg.UserID)
	if appErr != nil {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return appErr
	}

	// 用户自定义阈值优先，无配置则走系统默认
	airThreshold := s.airThreshold
	roomThreshold := s.roomThreshold
	if cfg.AirRemindThreshold != nil {
		airThreshold = *cfg.AirRemindThreshold
	}
	if cfg.RoomRemindThreshold != nil {
		roomThreshold = *cfg.RoomRemindThreshold
	}

	if balance.AirRemainAmp >= airThreshold && balance.RoomRemainAmp >= roomThreshold {
		s.checkAutoDisable(ctx, cfg.UserID, cfg.TaskType, s.elecDisableDays)
		return fmt.Errorf("电量充足(空调=%.2f, 房间=%.2f)", balance.AirRemainAmp, balance.RoomRemainAmp)
	}

	user, err := s.userRepo.GetUserByID(ctx, fmt.Sprintf("%d", cfg.UserID))
	if err != nil || user.Email == nil || *user.Email == "" {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return fmt.Errorf("用户无邮箱")
	}

	dorm, err := s.dormRepo.GetDormBindingByUserID(ctx, cfg.UserID)
	if err != nil {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return fmt.Errorf("获取宿舍绑定失败: %w", err)
	}

	if err := s.mailGW.Send(ctx, client.MailMessage{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 电费低余额提醒",
		Body:        s.renderElectricityBody(user, dorm, balance),
		ContentType: "text/html",
	}); err != nil {
		s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
		return fmt.Errorf("邮件发送失败: %w", err)
	}

	s.updateLastSent(ctx, cfg.UserID, cfg.TaskType)
	return nil
}

// TestExecuteElectricity 手动触发电费提醒测试
func (s *Scheduler) TestExecuteElectricity(ctx context.Context, userID int) error {
	if err := s.executeElectricity(ctx, userDB.UserTaskConfig{UserID: userID, TaskType: "electricity"}); err != nil {
		return err
	}
	return nil
}
