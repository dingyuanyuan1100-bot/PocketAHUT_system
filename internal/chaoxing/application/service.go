package application

import (
	"bytes"
	"context"
	"fmt"

	"github.com/domye/campus/internal/chaoxing/domain"
	"github.com/domye/campus/internal/chaoxing/infrastructure/parser"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/session"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

// Gateway 学习通 HTTP 调用接口（由 ChaoxingClient 实现）。
type Gateway interface {
	Login(ctx context.Context, username, password string) (map[string]string, error)
	FetchAllCourses(ctx context.Context, cookies map[string]string) ([]byte, error)
	FetchMyWork(ctx context.Context, cookies map[string]string) ([]byte, error)
	FetchCourseTasks(ctx context.Context, cookies map[string]string, courseID, clazzID, cpi string) ([]byte, error)
}

// notBoundChaoxing 未绑定学习通的统一文案。
const notBoundChaoxing = "请先绑定学习通账号"

// Service 学习通业务编排服务。
type Service struct {
	client   Gateway
	sys      *credential.BoundSystem
	recorder shared.Recorder
}

// loginChaoxing 解析绑定凭证并登录，同时记录登录日志。
func loginChaoxing(ctx context.Context, gw Gateway, credResolver *credential.Resolver, recorder shared.Recorder, userID string) (*session.CachedCredential, error) {
	username, password, err := credResolver.ResolveByUserID(ctx, userID, extSysUserCache.ChaoxingSysCode, notBoundChaoxing)
	if err != nil {
		return nil, err
	}
	cookies, err := gw.Login(ctx, username, password)
	shared.RecordLoginResult(recorder, shared.LoginParams{
		UserID:    userID,
		Username:  username,
		LoginType: shared.LoginTypeChaoxing,
	}, err)
	if err != nil {
		return nil, err
	}
	return &session.CachedCredential{Cookies: cookies}, nil
}

// NewService 创建学习通服务。
func NewService(gw Gateway, sysCredRepo extSysUserCache.SysCredentialRepoInterface, credResolver *credential.Resolver, recorder shared.Recorder) *Service {
	// 凭证管理：token 为 JSON 序列化的 cookies map（与既有存储格式一致）。
	sys := credential.NewBoundSystem(credential.BoundSystemOptions{
		Resolver:    credResolver,
		Tokens:      extSysUserCache.TokenRepo{Inner: sysCredRepo},
		SysCode:     extSysUserCache.ChaoxingSysCode,
		NotBoundMsg: notBoundChaoxing,
		Login: func(ctx context.Context, userID string) (*session.CachedCredential, error) {
			return loginChaoxing(ctx, gw, credResolver, recorder, userID)
		},
	})
	return &Service{
		client:   gw,
		sys:      sys,
		recorder: recorder,
	}
}

// ---------- 凭证管理 ----------

func (s *Service) ensureCookies(ctx context.Context, userID string, force bool) (map[string]string, error) {
	return s.sys.EnsureCookies(ctx, userID, force)
}

// ---------- 会话过期检测 ----------

func clientIsSessionExpired(body []byte) bool {
	return bytes.Contains(body, []byte("用户登录")) ||
		(bytes.Contains(body, []byte("登录")) && bytes.Contains(body, []byte("passport2.chaoxing.com")))
}

// ---------- 绑定 ----------

func (s *Service) BindChaoxing(ctx context.Context, userID, username, password string) error {
	cookies, err := s.client.Login(ctx, username, password)
	if err != nil {
		shared.RecordLoginResult(s.recorder, shared.LoginParams{
			UserID:    userID,
			Username:  username,
			LoginType: shared.LoginTypeChaoxing,
		}, err)
		return fmt.Errorf("学习通登录验证失败: %w", err)
	}

	if appErr := s.sys.SaveBinding(ctx, userID, username, password); appErr != nil {
		return appErr
	}

	if err := s.sys.SaveCookies(ctx, userID, cookies); err != nil {
		logger.SysError("存储学习通凭证失败: " + err.Error())
	}

	shared.RecordLoginResult(s.recorder, shared.LoginParams{
		UserID:    userID,
		Username:  username,
		LoginType: shared.LoginTypeChaoxing,
	}, nil)
	return nil
}

// ---------- 业务接口 ----------

func (s *Service) doRequestWithRetry(ctx context.Context, userID string, fetchFn func(cookies map[string]string) ([]byte, error)) ([]byte, error) {
	policy := session.SessionRetryPolicy{MaxAttempts: 2, Backoff: 0}
	result, err := session.RetryWithSession(ctx, policy,
		func(ctx context.Context, force bool) (map[string]string, error) {
			return s.ensureCookies(ctx, userID, force)
		},
		func(ctx context.Context, cookies map[string]string) (session.SessionResult, error) {
			body, err := fetchFn(cookies)
			return session.SessionResult{Body: body}, err
		},
		func(r session.SessionResult) bool { return clientIsSessionExpired(r.Body) },
		apperror.NewAppError(apperror.ErrCodeUpstreamError, "学习通凭证已过期，请重新绑定"),
	)
	if err != nil {
		return nil, err
	}
	return result.Body, nil
}

func (s *Service) GetCourses(ctx context.Context, userID string) (*domain.CoursesResponse, error) {
	body, err := s.doRequestWithRetry(ctx, userID, func(cookies map[string]string) ([]byte, error) {
		return s.client.FetchAllCourses(ctx, cookies)
	})
	if err != nil {
		return nil, err
	}

	courses, err := parser.ParseCourseList(body)
	if err != nil {
		return nil, fmt.Errorf("解析课程列表失败: %w", err)
	}
	return &domain.CoursesResponse{Success: true, Courses: courses, Count: len(courses)}, nil
}

// fetchMyWorks 获取作业列表并按参数过滤完成/未完成。
func (s *Service) fetchMyWorks(ctx context.Context, userID string, filterFinished bool) (*domain.WorksResponse, error) {
	body, err := s.doRequestWithRetry(ctx, userID, func(cookies map[string]string) ([]byte, error) {
		return s.client.FetchMyWork(ctx, cookies)
	})
	if err != nil {
		return nil, err
	}
	works := parser.ParseMyWork(body, filterFinished)
	return &domain.WorksResponse{Success: true, Result: works}, nil
}

func (s *Service) GetWorks(ctx context.Context, userID string) (*domain.WorksResponse, error) {
	return s.fetchMyWorks(ctx, userID, true)
}

func (s *Service) GetUnfinishedWorks(ctx context.Context, userID string) (*domain.WorksResponse, error) {
	return s.fetchMyWorks(ctx, userID, false)
}

// GetCourseWorks 获取指定课程的作业列表（task-list 接口）。
func (s *Service) GetCourseWorks(ctx context.Context, userID, courseID, clazzID, cpi string) (*domain.CourseWorkDetail, error) {
	if courseID == "" || clazzID == "" || cpi == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeBadRequest, "参数错误: 需要 courseId, classId, cpi")
	}

	body, err := s.doRequestWithRetry(ctx, userID, func(cookies map[string]string) ([]byte, error) {
		return s.client.FetchCourseTasks(ctx, cookies, courseID, clazzID, cpi)
	})
	if err != nil {
		return nil, err
	}

	works, err := parser.ParseTaskList(body)
	if err != nil {
		return nil, fmt.Errorf("解析课程作业失败: %w", err)
	}

	return &domain.CourseWorkDetail{
		CourseID:  courseID,
		ClassName: clazzID,
		CPI:       cpi,
		Works:     works,
	}, nil
}
