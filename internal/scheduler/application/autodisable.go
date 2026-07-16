package application

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
)

// ---------- 自动关闭逻辑 ----------

func (s *Scheduler) lastSentKey(userID int, taskType string) string {
	return fmt.Sprintf("task:last_sent:%d:%s", userID, taskType)
}

func (s *Scheduler) updateLastSent(ctx context.Context, userID int, taskType string) {
	_ = s.kvRepo.Set(ctx, s.lastSentKey(userID, taskType), fmt.Sprintf("%d", time.Now().Unix()), 0)
}

// checkAutoDisable 检查是否长时间未触发提醒，若是则自动关闭任务并发送通知
func (s *Scheduler) checkAutoDisable(ctx context.Context, userID int, taskType string, maxDays int) {
	if maxDays <= 0 {
		return
	}

	key := s.lastSentKey(userID, taskType)
	val, err := s.kvRepo.Get(ctx, key)
	if err != nil {
		// 从未发送过提醒，开始计时
		_ = s.kvRepo.Set(ctx, key, fmt.Sprintf("%d", time.Now().Unix()), 0)
		return
	}

	lastSentUnix, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return
	}

	elapsed := time.Since(time.Unix(lastSentUnix, 0))
	if elapsed < time.Duration(maxDays)*24*time.Hour {
		return
	}

	// 超过最大天数 → 自动关闭
	_ = s.userTaskConfigRepo.DeleteTaskConfig(ctx, userID, taskType)
	_ = s.kvRepo.Del(ctx, key)

	// 发送关闭通知邮件
	user, _ := s.userRepo.GetUserByID(ctx, fmt.Sprintf("%d", userID))
	if user == nil || user.Email == nil || *user.Email == "" {
		return
	}

	var taskName, daysStr string
	switch taskType {
	case "electricity":
		taskName = "电费低余额提醒"
		daysStr = fmt.Sprintf("%d", maxDays)
	case "grade":
		taskName = "成绩更新提醒"
		daysStr = fmt.Sprintf("%d", maxDays)
	}

	body := fmt.Sprintf(`<h2>定时任务已自动关闭</h2>
<p>你好：</p>
<p>由于过去 <strong>%s</strong> 天内未触发任何提醒，你的「%s」定时任务已被自动关闭。</p>
<p>如需继续使用，请前往应用重新启用。</p>
<hr>
<p style="color:#6b85a6;font-size:12px">这是一封系统自动发送的邮件，请勿直接回复。</p>`,
		daysStr, taskName)

	if err := s.mailGW.Send(ctx, client.MailMessage{
		To:          []string{*user.Email},
		Subject:     "口袋安工大 · 定时任务已自动关闭",
		Body:        body,
		ContentType: "text/html",
	}); err != nil {
		common.SysError(fmt.Sprintf("scheduler: user=%d %s 自动关闭通知邮件发送失败: %v", userID, taskType, err))
	}

	common.SysLog(fmt.Sprintf("scheduler: user=%d %s 自动关闭（%d天未触发）", userID, taskType, maxDays))
}
