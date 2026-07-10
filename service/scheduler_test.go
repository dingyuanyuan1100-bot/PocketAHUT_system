package service

import (
	"testing"

	"github.com/domye/campus/common"
	dormDB "github.com/domye/campus/storage/database/dorm"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/domye/campus/types"
	"github.com/stretchr/testify/require"
)

func TestGradeHashIsStableAcrossInputOrderAndIgnoresNonSnapshotFields(t *testing.T) {
	left := []types.JwxtGradeResponse{
		{CourseName: "Algorithms", Score: "95", Credit: "3", SerialNumber: "1", GPA: "4.0"},
		{CourseName: "English", Score: "82", Credit: "2", SerialNumber: "2", GPA: "3.0"},
	}
	right := []types.JwxtGradeResponse{
		{CourseName: "English", Score: "82", Credit: "2", SerialNumber: "99", GPA: "different"},
		{CourseName: "Algorithms", Score: "95", Credit: "3", SerialNumber: "88", GPA: "different"},
	}

	require.Equal(t, gradeHash(left), gradeHash(right))

	right[0].Score = "83"
	require.NotEqual(t, gradeHash(left), gradeHash(right))
}

func TestRenderElectricityBodyFallsBackToPlainText(t *testing.T) {
	email := "tester@example.com"
	s := &Scheduler{airThreshold: 10, roomThreshold: 5}

	body := s.renderElectricityBody(
		&userDB.User{Username: "tester", Email: &email},
		&dormDB.DormBinding{Xiaoqu: "XS", LdId: "A1", RoomNo: "301"},
		&types.ElectricityBalanceResult{AirRemainAmp: 4.25, RoomRemainAmp: 8.5},
	)

	require.Contains(t, body, "XS-A1-301")
	require.Contains(t, body, "4.25")
	require.Contains(t, body, "8.50")
	require.Contains(t, body, "10.0")
	require.Contains(t, body, "5.0")
}

func TestRenderElectricityBodyUsesConfiguredTemplate(t *testing.T) {
	email := "tester@example.com"
	s := &Scheduler{airThreshold: 10, roomThreshold: 5}
	err := s.SetElectricityTemplate([]byte(`addr={{.DormAddr}};air={{.AirRemainAmpFormatted}};email={{.Email}}`))
	require.NoError(t, err)

	body := s.renderElectricityBody(
		&userDB.User{Username: "tester", Email: &email},
		&dormDB.DormBinding{Xiaoqu: "XS", LdId: "A1", RoomNo: "301"},
		&types.ElectricityBalanceResult{AirRemainAmp: 4.25, RoomRemainAmp: 8.5},
	)

	require.Equal(t, "addr=XS-A1-301;air=4.25;email=tester@example.com", body)
}

func TestRenderGradeBodyFallsBackToPlainTextRows(t *testing.T) {
	email := "tester@example.com"
	s := &Scheduler{}

	body := s.renderGradeBody(&userDB.User{Username: "tester", Email: &email}, []types.JwxtGradeResponse{
		{CourseName: "Algorithms", Credit: "3", Score: "95"},
		{CourseName: "English", Credit: "2", Score: "82"},
	}, "2025-2026-1")

	require.Contains(t, body, "2025-2026-1")
	require.Contains(t, body, "Algorithms\t3\t95")
	require.Contains(t, body, "English\t2\t82")
}

func TestRenderGradeBodyAssignsScoreColorsInTemplate(t *testing.T) {
	email := "tester@example.com"
	s := &Scheduler{}
	err := s.SetGradeTemplate([]byte(`{{range .Courses}}{{.Name}}={{.ScoreColor}};{{end}}`))
	require.NoError(t, err)

	body := s.renderGradeBody(&userDB.User{Username: "tester", Email: &email}, []types.JwxtGradeResponse{
		{CourseName: "Excellent", Credit: "3", Score: "95"},
		{CourseName: "Passed", Credit: "2", Score: "80"},
		{CourseName: "Failed", Credit: "2", Score: "59"},
		{CourseName: "Missing", Credit: "1", Score: ""},
		{CourseName: "Dash", Credit: "1", Score: "-"},
	}, common.GetCurrentSemester())

	require.Contains(t, body, "Excellent=#0f4c97;")
	require.Contains(t, body, "Passed=#27ae60;")
	require.Contains(t, body, "Failed=#c0392b;")
	require.Contains(t, body, "Missing=#6b85a6;")
	require.Contains(t, body, "Dash=#6b85a6;")
}
