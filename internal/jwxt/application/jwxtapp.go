package application

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/pkg/apperror"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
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

// JwxtAppCourse jwxtapp 课表课程项
type JwxtAppCourse struct {
	CourseName string `json:"courseName"`
}

// JwxtAppIdleClassroom jwxtapp 空教室查询结果
type JwxtAppIdleClassroom struct {
	TeachingBuildingName string                     `json:"teachingBuildingName"`
	ClassroomList        []JwxtAppIdleClassroomItem `json:"classroomList"`
}

// JwxtAppIdleClassroomItem jwxtapp 空教室单项
type JwxtAppIdleClassroomItem struct {
	Classroomname string `json:"classroomname"`
	Seatnumber    string `json:"seatnumber"`
}

// jwxtAppResponse jwxtapp 统一响应外壳（code 为字符串类型）
type jwxtAppResponse struct {
	Code string          `json:"code"`
	Msg  string          `json:"Msg"`
	Data json.RawMessage `json:"data"`
}

// ---------- 查询实现 ----------

// jwxtAppQuery 通用 jwxtapp JSON 查询：认证 → 请求 → 解析统一外壳（code!=1 返回 failMsg+Msg）→ 返回 data 原始字节。
// 上层各自反序列化 data 到具体 DTO。
func (s *Service) jwxtAppQuery(ctx context.Context, userID, path string, params url.Values, failMsg, parseMsg string) (json.RawMessage, error) {
	token, vpnUser, vpnPass, err := s.jwxtAppAuth(ctx, userID)
	if err != nil {
		return nil, err
	}
	body, err := s.vpnAppAdapter.JwxtAppRequest(ctx, userID, vpnUser, vpnPass, path, params, token)
	if err != nil {
		return nil, err
	}
	var resp jwxtAppResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, parseMsg, err)
	}
	if resp.Code != "1" {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, failMsg+resp.Msg)
	}
	return resp.Data, nil
}

// QueryJwxtAppGrade 查询学期成绩（JSON 直取，semester 必填）
// 无成绩数据时返回 nil,nil
func (s *Service) QueryJwxtAppGrade(ctx context.Context, userID, semester string) (*JwxtAppGradeResult, error) {
	params := url.Values{}
	params.Set("semester", semester)
	params.Set("type", "1")
	data, err := s.jwxtAppQuery(ctx, userID, "/student/termGPA", params, "查询成绩失败: ", "解析成绩失败")
	if err != nil {
		return nil, err
	}
	var results []JwxtAppGradeResult
	if err := json.Unmarshal(data, &results); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析成绩数据失败", err)
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}

// QueryJwxtAppSchedule 查询课表课程列表（JSON 直取，semester 必填）
func (s *Service) QueryJwxtAppSchedule(ctx context.Context, userID, semester string) ([]JwxtAppCourse, error) {
	params := url.Values{}
	params.Set("semester", semester)
	data, err := s.jwxtAppQuery(ctx, userID, "/student/teachingCourse", params, "查询课表失败: ", "解析课表失败")
	if err != nil {
		return nil, err
	}
	var courses []JwxtAppCourse
	if err := json.Unmarshal(data, &courses); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析课表数据失败", err)
	}
	return courses, nil
}

// QueryJwxtAppIdleClassroom 查询空教室
func (s *Service) QueryJwxtAppIdleClassroom(ctx context.Context, userID string, params map[string]string) ([]JwxtAppIdleClassroom, error) {
	urlParams := url.Values{}
	for k, v := range params {
		if v != "" {
			urlParams.Set(k, v)
		}
	}
	data, err := s.jwxtAppQuery(ctx, userID, "/student/getIdleClassroom", urlParams, "查询空教室失败: ", "解析空教室数据失败")
	if err != nil {
		return nil, err
	}
	var classrooms []JwxtAppIdleClassroom
	if err := json.Unmarshal(data, &classrooms); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析空教室数据失败", err)
	}
	return classrooms, nil
}

// ---------- 内部：token 管理与认证 ----------

// jwxtAppTokenCacheMax jwxtapp token 缓存条目上限。
const jwxtAppTokenCacheMax = 1000

// jwxtAppTokenTTL jwxtapp token 有效期（与 HS512 JWT 一致）
const jwxtAppTokenTTL = 4 * time.Hour

// jwxtAppAuth 返回 jwxtapp token + VPN 凭证；token 优先内存缓存（未过期），未命中时通过 vpncas 获取
func (s *Service) jwxtAppAuth(ctx context.Context, userID string) (token, vpnUser, vpnPass string, err error) {
	if s.vpnSession == nil {
		return "", "", "", apperror.NewAppError(apperror.ErrCodeUpstreamError, "jwxtapp 通道未启用（未配置智慧校园）")
	}
	vpnCreds := credential.SystemCredsFromContext(ctx, extSysUserCache.VpnCasSysCode)
	if vpnCreds == nil {
		return "", "", "", apperror.NewAppError(apperror.ErrCodeNotBound, "智慧校园未绑定")
	}
	vpnUser, vpnPass = vpnCreds.Account, vpnCreds.Password

	token, err = s.jwxtAppToken(ctx, userID, vpnUser, vpnPass)
	if err != nil {
		return "", "", "", err
	}
	return token, vpnUser, vpnPass, nil
}

// jwxtAppToken 返回 jwxtapp token：优先内存缓存，miss 时 singleflight 合并登录。
// 支持并发调用：同 userID 并发 miss 只触发一次 LoginJwxtApp。
func (s *Service) jwxtAppToken(ctx context.Context, userID, vpnUser, vpnPass string) (string, error) {
	if t, ok := s.tokenCacheGet(userID); ok {
		return t, nil
	}

	v, err, _ := s.tokenGroup.Do(userID, func() (any, error) {
		// singleflight 只合并并发窗口；等待者可能已由其他请求写入缓存，二次检查避免重复登录。
		if t, ok := s.tokenCacheGet(userID); ok {
			return t, nil
		}
		token, err := s.vpnAppAdapter.LoginJwxtApp(ctx, userID, vpnUser, vpnPass)
		if err != nil {
			return "", err
		}
		s.tokenCacheSet(userID, token)
		return token, nil
	})
	if err != nil {
		return "", err
	}
	token, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("jwxt app token 缓存类型异常: %T", v)
	}
	return token, nil
}

// tokenCacheGet 读取未过期的缓存 token；缺失或过期返回 ok=false（TTL 由 ttlCache 处理）。
func (s *Service) tokenCacheGet(key string) (string, bool) {
	t, ok := s.tokenCache.Get(key, time.Now(), jwxtAppTokenTTL)
	return t, ok && t != ""
}

// tokenCacheSet 写入缓存（上限清理由 ttlCache 处理）。
func (s *Service) tokenCacheSet(key, token string) {
	s.tokenCache.Set(key, token, time.Now(), jwxtAppTokenTTL)
}
