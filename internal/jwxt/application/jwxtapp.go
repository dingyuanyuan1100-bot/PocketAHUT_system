package application

import (
	"context"
	"encoding/json"
	"net/url"
	"sync"
	"time"

	"github.com/domye/campus/pkg/apperror"
)

// ---------- jwxtapp 智慧教务（本科生教务系统 H5）JSON 查询 ----------
//
// jwxtapp.ahut.edu.cn 提供原生 JSON API，认证走 HS512 JWT token header
// （由 vpncas LoginJwxtApp 通过 CAS SSO 自动获取，约 4 小时有效）。
// 与 jwxt.ahut.edu.cn（HTML 解析）互为独立通道，互不影响。

// ---------- 业务 DTO ----------

// FlexString 兼容 JSON 数字/字符串的字符串类型（jwxtapp 部分字段返回数字）
type FlexString string

// UnmarshalJSON 同时接受 JSON 数字与字符串
func (f *FlexString) UnmarshalJSON(data []byte) error {
	s := string(data)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		*f = FlexString(s[1 : len(s)-1])
		return nil
	}
	*f = FlexString(s)
	return nil
}

// JwxtAppGradeItem jwxtapp 成绩项
// 注意：credit 等字段 API 返回数字（如 0.5），用 FlexString 兼容
type JwxtAppGradeItem struct {
	CourseName        string     `json:"courseName"`
	Credit            FlexString `json:"credit"`
	Fraction          string     `json:"fraction"`
	CurriculumAttrs   string     `json:"curriculumAttributes"`
	CourseNature      string     `json:"courseNature"`
	ExaminationNature string     `json:"examinationNature"`
	CurSemesterName   string     `json:"curSemesterName"`
	Kcbh              string     `json:"kcbh"`
}

// JwxtAppGradeResult jwxtapp 学期成绩结果
type JwxtAppGradeResult struct {
	StudentID   string             `json:"studentID"`
	Name        string             `json:"name"`
	YXZXF       string             `json:"yxzxf"`  // 已修总学分
	ZXFJD       string             `json:"zxfjd"`  // 总学分绩点
	PJXFJD      string             `json:"pjxfjd"` // 平均学分绩点
	Achievement []JwxtAppGradeItem `json:"achievement"`
}

// JwxtAppTerm jwxtapp 学期
type JwxtAppTerm struct {
	SemesterID   string `json:"semesterId"`
	SemesterName string `json:"semesterName"`
}

// JwxtAppCourse jwxtapp 课表课程项
type JwxtAppCourse struct {
	CourseName string `json:"courseName"`
}


// jwxtAppResponse jwxtapp 统一响应外壳（code 为字符串类型）
type jwxtAppResponse struct {
	Code string          `json:"code"`
	Msg  string          `json:"Msg"`
	Data json.RawMessage `json:"data"`
}

// ---------- 查询实现 ----------

// QueryJwxtAppCurrentTerm 获取当前学期
func (s *Service) QueryJwxtAppCurrentTerm(ctx context.Context, userID string) (*JwxtAppTerm, error) {
	token, vpnUser, vpnPass, err := s.jwxtAppAuth(ctx, userID)
	if err != nil {
		return nil, err
	}
	body, err := s.vpnCasService.JwxtAppRequest(ctx, vpnUser, vpnPass, "/currentTerm", nil, token)
	if err != nil {
		return nil, err
	}
	var resp jwxtAppResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析当前学期失败", err)
	}
	if resp.Code != "1" {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "获取当前学期失败: "+resp.Msg)
	}
	var terms []JwxtAppTerm
	if err := json.Unmarshal(resp.Data, &terms); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析学期数据失败", err)
	}
	if len(terms) == 0 {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "无学期数据")
	}
	return &terms[0], nil
}

// QueryJwxtAppGrade 查询学期成绩（JSON 直取）
// semester 为空时使用当前学期；无成绩数据时返回 nil,nil
func (s *Service) QueryJwxtAppGrade(ctx context.Context, userID, semester string) (*JwxtAppGradeResult, error) {
	token, vpnUser, vpnPass, err := s.jwxtAppAuth(ctx, userID)
	if err != nil {
		return nil, err
	}
	if semester == "" {
		term, terr := s.QueryJwxtAppCurrentTerm(ctx, userID)
		if terr != nil {
			return nil, terr
		}
		semester = term.SemesterID
	}
	params := url.Values{}
	params.Set("semester", semester)
	params.Set("type", "1")
	body, err := s.vpnCasService.JwxtAppRequest(ctx, vpnUser, vpnPass, "/student/termGPA", params, token)
	if err != nil {
		return nil, err
	}
	var resp jwxtAppResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析成绩失败", err)
	}
	if resp.Code != "1" {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "查询成绩失败: "+resp.Msg)
	}
	var results []JwxtAppGradeResult
	if err := json.Unmarshal(resp.Data, &results); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析成绩数据失败", err)
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}

// QueryJwxtAppSchedule 查询课表课程列表（JSON 直取）
// semester 为空时使用当前学期
func (s *Service) QueryJwxtAppSchedule(ctx context.Context, userID, semester string) ([]JwxtAppCourse, error) {
	token, vpnUser, vpnPass, err := s.jwxtAppAuth(ctx, userID)
	if err != nil {
		return nil, err
	}
	if semester == "" {
		term, terr := s.QueryJwxtAppCurrentTerm(ctx, userID)
		if terr != nil {
			return nil, terr
		}
		semester = term.SemesterID
	}
	params := url.Values{}
	params.Set("semester", semester)
	body, err := s.vpnCasService.JwxtAppRequest(ctx, vpnUser, vpnPass, "/student/teachingCourse", params, token)
	if err != nil {
		return nil, err
	}
	var resp jwxtAppResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析课表失败", err)
	}
	if resp.Code != "1" {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "查询课表失败: "+resp.Msg)
	}
	var courses []JwxtAppCourse
	if err := json.Unmarshal(resp.Data, &courses); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析课表数据失败", err)
	}
	return courses, nil
}

// ---------- 内部：token 管理与认证 ----------

// jwxtAppTokenCache token 内存缓存：vpnUser -> 带过期时间的 token（约 4 小时有效）
var jwxtAppTokenCache = struct {
	mu sync.Mutex
	m  map[string]cachedJwxtAppToken
}{m: make(map[string]cachedJwxtAppToken)}

// cachedJwxtAppToken token 及其过期时间
type cachedJwxtAppToken struct {
	token     string
	expiredAt time.Time
}

// jwxtAppTokenTTL jwxtapp token 有效期（与 HS512 JWT 一致）
const jwxtAppTokenTTL = 4 * time.Hour

// jwxtAppAuth 返回 jwxtapp token + VPN 凭证；token 优先内存缓存（未过期），未命中时通过 vpncas 获取
func (s *Service) jwxtAppAuth(ctx context.Context, userID string) (token, vpnUser, vpnPass string, err error) {
	if s.vpnCasService == nil {
		return "", "", "", apperror.NewAppError(apperror.ErrCodeUpstreamError, "jwxtapp 通道未启用（未配置 VPN）")
	}
	vpnUser, vpnPass, err = s.resolveVpnByUserID(ctx, userID)
	if err != nil {
		return "", "", "", err
	}

	jwxtAppTokenCache.mu.Lock()
	if cached, ok := jwxtAppTokenCache.m[vpnUser]; ok && cached.token != "" && time.Now().Before(cached.expiredAt) {
		jwxtAppTokenCache.mu.Unlock()
		return cached.token, vpnUser, vpnPass, nil
	}
	jwxtAppTokenCache.mu.Unlock()

	token, err = s.vpnCasService.LoginJwxtApp(ctx, vpnUser, vpnPass)
	if err != nil {
		return "", "", "", err
	}
	jwxtAppTokenCache.mu.Lock()
	jwxtAppTokenCache.m[vpnUser] = cachedJwxtAppToken{token: token, expiredAt: time.Now().Add(jwxtAppTokenTTL)}
	jwxtAppTokenCache.mu.Unlock()
	return token, vpnUser, vpnPass, nil
}
