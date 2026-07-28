package application

import (
	"bytes"
	"fmt"
	"strconv"
	"time"

	electricityApp "github.com/domye/campus/internal/electricity/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	dormDB "github.com/domye/campus/storage/database/dorm"
	userDB "github.com/domye/campus/storage/database/user"
)

// ---------- 模板数据 ----------

type electricityTmplData struct {
	Username               string
	DormAddr               string
	AirRemainAmp           float64
	AirRemainAmpFormatted  string
	RoomRemainAmp          float64
	RoomRemainAmpFormatted string
	ThresholdAir           float64
	ThresholdAirFormatted  string
	ThresholdRoom          float64
	ThresholdRoomFormatted string
	Email                  string
	Year                   int
}

type gradeCourseItem struct {
	Name       string
	Credit     string
	Score      string
	ScoreColor string
}

type gradeTmplData struct {
	Username  string
	Semester  string
	QueryTime string
	Courses   []gradeCourseItem
	Email     string
	Year      int
}

// ---------- 模板渲染 ----------

func (s *Scheduler) renderElectricityBody(user *userDB.User, dorm *dormDB.DormBinding, balance *electricityApp.BalanceResult, airThreshold, roomThreshold float64) string {
	data := electricityTmplData{
		Username:               user.Username,
		DormAddr:               fmt.Sprintf("%s-%s-%s", dorm.Xiaoqu, dorm.LdId, dorm.RoomNo),
		AirRemainAmp:           balance.AirRemainAmp,
		AirRemainAmpFormatted:  fmt.Sprintf("%.2f", balance.AirRemainAmp),
		RoomRemainAmp:          balance.RoomRemainAmp,
		RoomRemainAmpFormatted: fmt.Sprintf("%.2f", balance.RoomRemainAmp),
		ThresholdAir:           airThreshold,
		ThresholdAirFormatted:  fmt.Sprintf("%.1f", airThreshold),
		ThresholdRoom:          roomThreshold,
		ThresholdRoomFormatted: fmt.Sprintf("%.1f", roomThreshold),
		Email:                  *user.Email,
		Year:                   time.Now().Year(),
	}

	if s.electricityTmpl != nil {
		var buf bytes.Buffer
		if err := s.electricityTmpl.Execute(&buf, data); err == nil {
			return buf.String()
		}
	}

	// 降级：纯文本
	return fmt.Sprintf("电费低余额提醒\n\n宿舍 %s 电费余额较低：\n空调用电：%s 度（阈值：%s）\n房间用电：%s 度（阈值：%s）",
		data.DormAddr, data.AirRemainAmpFormatted, data.ThresholdAirFormatted, data.RoomRemainAmpFormatted, data.ThresholdRoomFormatted)
}

func (s *Scheduler) renderGradeBody(user *userDB.User, grades []jwxtApp.JwxtGradeResponse, semester string) string {
	items := make([]gradeCourseItem, 0, len(grades))
	for _, g := range grades {
		color := "#27ae60"
		score := g.Score
		scoreFloat, parseErr := strconv.ParseFloat(score, 64)
		if parseErr != nil || score == "" || score == "-" {
			color = "#6b85a6"
		} else if scoreFloat < 60 {
			color = "#c0392b"
		} else if scoreFloat >= 90 {
			color = "#0f4c97"
		}
		items = append(items, gradeCourseItem{
			Name:       g.CourseName,
			Credit:     g.Credit,
			Score:      g.Score,
			ScoreColor: color,
		})
	}

	data := gradeTmplData{
		Username:  user.Username,
		Semester:  semester,
		QueryTime: time.Now().Format("2006-01-02 15:04"),
		Courses:   items,
		Email:     *user.Email,
		Year:      time.Now().Year(),
	}

	if s.gradeTmpl != nil {
		var buf bytes.Buffer
		if err := s.gradeTmpl.Execute(&buf, data); err == nil {
			return buf.String()
		}
	}

	// 降级：纯文本
	rows := ""
	for _, g := range grades {
		rows += fmt.Sprintf("%s\t%s\t%s\n", g.CourseName, g.Credit, g.Score)
	}
	return fmt.Sprintf("成绩更新提醒\n\n当前学期：%s\n查询时间：%s\n\n课程\t学分\t成绩\n%s", semester, data.QueryTime, rows)
}
