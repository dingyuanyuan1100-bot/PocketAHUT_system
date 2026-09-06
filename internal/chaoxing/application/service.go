package application

import (
	"bytes"
	"context"
	"fmt"

	"github.com/domye/campus/internal/chaoxing/domain"
	"github.com/domye/campus/internal/chaoxing/infrastructure/parser"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// Gateway 学习通 HTTP 调用接口（由 ChaoxingClient 实现）。
type Gateway interface {
	Login(ctx context.Context, username, password string) (map[string]string, error)
	FetchAllCourses(ctx context.Context, cookies map[string]string) ([]byte, error)
	FetchMyWork(ctx context.Context, cookies map[string]string) ([]byte, error)
	FetchCourseTasks(ctx context.Context, cookies map[string]string, courseID, clazzID, cpi string) ([]byte, error)
}

// Service 学习通业务编排服务。
type Service struct {
	client       Gateway
	credMgr      *client.CredentialManager
	credResolver *credential.Resolver
	recorder     shared.Recorder
}

// NewService 创建学习通服务。
func NewService(gw Gateway, sysCredRepo extSysUserCache.SysCredentialRepoInterface, credResolver *credential.Resolver, recorder shared.Recorder) *Service {
	// 凭证管理：token 为 JSON 序列化的 cookies map（与既有存储格式一致）。
	credMgr := client.NewSysCredentialManager(extSysUserCache.ChaoxingSysCode, extSysUserCache.TokenRepo{Inner: sysCredRepo})
	return &Service{
		client:       gw,
		credMgr:      credMgr,
		credResolver: credResolver,
		recorder:     recorder,
	}
}

// ---------- 登录（含日志） ----------

func (s *Service) loginAndCache(ctx context.Context, username, password, userID string) (*client.CachedCredential, error) {
	cookies, err := s.client.Login(ctx, username, password)
	if err != nil {
		s.recorder.RecordLogin(&shared.LoginParams{
			UserID:    userID,
			Username:  username,
			LoginType: shared.LoginTypeChaoxing,
			Success:   0,
			FailReason: err.Error(),
		})
		return nil, err
	}
	s.recorder.RecordLogin(&shared.LoginParams{
		UserID:    userID,
		Username:  username,
		LoginType: shared.LoginTypeChaoxing,
		Success:   1,
	})
	return &client.CachedCredential{Cookies: cookies}, nil
}

// ---------- 凭证管理 ----------

func (s *Service) ensureCookies(ctx context.Context, userID string, force bool) (map[string]string, error) {
	cred, err := s.credMgr.EnsureWithCacheGuard(ctx, userID, force, func(ctx context.Context) error {
		return s.credResolver.RequireBinding(ctx, userID, extSysUserCache.ChaoxingSysCode, "请先绑定学习通账号")
	}, func(ctx context.Context) (*client.CachedCredential, error) {
		username, password, err := s.credResolver.ResolveByUserID(ctx, userID, extSysUserCache.ChaoxingSysCode, "请先绑定学习通账号")
		if err != nil {
			return nil, err
		}
		return s.loginAndCache(ctx, username, password, userID)
	})
	if err != nil {
		return nil, err
	}
	return cred.Cookies, nil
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
		s.recorder.RecordLogin(&shared.LoginParams{
			UserID:     userID,
			Username:   username,
			LoginType:  shared.LoginTypeChaoxing,
			Success:    0,
			FailReason: err.Error(),
		})
		return fmt.Errorf("学习通登录验证失败: %w", err)
	}

	if appErr := s.credResolver.Save(ctx, userID, extSysUserCache.ChaoxingSysCode, username, password); appErr != nil {
		return appErr
	}

	if err := s.credMgr.Save(ctx, userID, &client.CachedCredential{Cookies: cookies}); err != nil {
		logger.SysError("存储学习通凭证失败: " + err.Error())
	}

	s.recorder.RecordLogin(&shared.LoginParams{
		UserID:    userID,
		Username:  username,
		LoginType: shared.LoginTypeChaoxing,
		Success:   1,
	})
	return nil
}

// ---------- 业务接口 ----------

func (s *Service) doRequestWithRetry(ctx context.Context, userID string, fetchFn func(cookies map[string]string) ([]byte, error)) ([]byte, error) {
	policy := client.SessionRetryPolicy{MaxAttempts: 2, Backoff: 0}
	result, err := client.RetryWithSession(ctx, policy,
		func(ctx context.Context, force bool) (map[string]string, error) {
			return s.ensureCookies(ctx, userID, force)
		},
		func(ctx context.Context, cookies map[string]string) (client.SessionResult, error) {
			body, err := fetchFn(cookies)
			return client.SessionResult{Body: body}, err
		},
		func(r client.SessionResult) bool { return clientIsSessionExpired(r.Body) },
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
