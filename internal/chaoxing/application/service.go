package application

import (
	"bytes"
	"context"
	"fmt"

	"github.com/domye/campus/internal/chaoxing/domain"
	"github.com/domye/campus/internal/chaoxing/infrastructure/parser"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/shared/infrastructure"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	logDB "github.com/domye/campus/storage/database/log"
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
	client         Gateway
	credMgr        *client.CredentialManager
	extSysUserRepo extSysUserDB.ExtUserRepoInterface
}

// NewService 创建学习通服务。
func NewService(gw Gateway, sysCredRepo extSysUserCache.SysCredentialRepoInterface, extSysUserRepo extSysUserDB.ExtUserRepoInterface) *Service {
	// 凭证存储适配：token 为 JSON 序列化的 cookies map（与既有存储格式一致）。
	credMgr := client.NewCredentialManager(
		"chaoxing",
		func(ctx context.Context, key string) (string, bool, error) {
			cred, err := sysCredRepo.Get(ctx, key, extSysUserCache.ChaoxingSysCode)
			if err != nil {
				return "", false, err
			}
			if cred == nil || cred.Token == "" {
				return "", false, nil
			}
			return cred.Token, true, nil
		},
		func(ctx context.Context, key, token string) error {
			return sysCredRepo.Set(ctx, key, extSysUserCache.ChaoxingSysCode, token)
		},
	)
	return &Service{
		client:         gw,
		credMgr:        credMgr,
		extSysUserRepo: extSysUserRepo,
	}
}

// ---------- 登录（含日志） ----------

func (s *Service) loginAndCache(ctx context.Context, username, password, userID string) (*client.CachedCredential, error) {
	cookies, err := s.client.Login(ctx, username, password)

	loginLog := logDB.LoginLog{
		UserID:   userID,
		Username: username,
		Type:     logDB.LoginTypeChaoxing,
	}
	if err != nil {
		loginLog.Success = 0
		r := err.Error()
		loginLog.FailReason = &r
		logger.Push(loginLog)
		return nil, err
	}
	loginLog.Success = 1
	logger.Push(loginLog)
	return &client.CachedCredential{Cookies: cookies}, nil
}

// ---------- 凭证管理 ----------

func (s *Service) resolveChaoxingCreds(ctx context.Context, userID string) (username, password string, err error) {
	sysUser, err := s.extSysUserRepo.GetSysUserByUserID(ctx, userID, extSysUserCache.ChaoxingSysCode)
	if err != nil {
		return "", "", apperror.NewAppError(apperror.ErrCodeNotBound, "请先绑定学习通账号")
	}
	decrypted, err := infrastructure.DecryptSysPassword(sysUser.Password)
	if err != nil {
		return "", "", apperror.NewAppError(apperror.ErrCodeInternal, "解密学习通密码失败")
	}
	return sysUser.Username, decrypted, nil
}

func (s *Service) ensureCookies(ctx context.Context, userID string, force bool) (string, map[string]string, error) {
	username, password, err := s.resolveChaoxingCreds(ctx, userID)
	if err != nil {
		return "", nil, err
	}

	cred, err := s.credMgr.Ensure(ctx, username, force, func(ctx context.Context) (*client.CachedCredential, error) {
		return s.loginAndCache(ctx, username, password, userID)
	})
	if err != nil {
		return "", nil, err
	}
	return username, cred.Cookies, nil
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
		r := err.Error()
		logger.Push(logDB.LoginLog{
			UserID:     userID,
			Username:   username,
			Type:       logDB.LoginTypeChaoxing,
			Success:    0,
			FailReason: &r,
		})
		return fmt.Errorf("学习通登录验证失败: %w", err)
	}

	encryptedPwd, err := infrastructure.EncryptSysPassword(password)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}
	if err := s.extSysUserRepo.UpsertSysUser(ctx, userID, extSysUserCache.ChaoxingSysCode, username, encryptedPwd); err != nil {
		return fmt.Errorf("保存绑定信息失败: %w", err)
	}

	if err := s.credMgr.Save(ctx, username, &client.CachedCredential{Cookies: cookies}); err != nil {
		logger.SysError("存储学习通凭证失败: " + err.Error())
	}

	logger.Push(logDB.LoginLog{
		UserID:   userID,
		Username: username,
		Type:     logDB.LoginTypeChaoxing,
		Success:  1,
	})
	return nil
}

// ---------- 业务接口 ----------

func (s *Service) doRequestWithRetry(ctx context.Context, userID string, fetchFn func(cookies map[string]string) ([]byte, error)) ([]byte, error) {
	_, cookies, err := s.ensureCookies(ctx, userID, false)
	if err != nil {
		return nil, err
	}

	body, err := fetchFn(cookies)
	if err != nil {
		return nil, err
	}

	if clientIsSessionExpired(body) {
		// 凭证失效：清除缓存后强制重登并重试一次。
		_, cookies, err = s.ensureCookies(ctx, userID, true)
		if err != nil {
			return nil, err
		}
		body, err = fetchFn(cookies)
		if err != nil {
			return nil, err
		}
		if clientIsSessionExpired(body) {
			return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "学习通凭证已过期，请重新绑定")
		}
	}
	return body, nil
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

func (s *Service) GetWorks(ctx context.Context, userID string) (*domain.WorksResponse, error) {
	body, err := s.doRequestWithRetry(ctx, userID, func(cookies map[string]string) ([]byte, error) {
		return s.client.FetchMyWork(ctx, cookies)
	})
	if err != nil {
		return nil, err
	}
	works := parser.ParseMyWork(body, true)
	return &domain.WorksResponse{Success: true, Result: works}, nil
}

func (s *Service) GetUnfinishedWorks(ctx context.Context, userID string) (*domain.WorksResponse, error) {
	body, err := s.doRequestWithRetry(ctx, userID, func(cookies map[string]string) ([]byte, error) {
		return s.client.FetchMyWork(ctx, cookies)
	})
	if err != nil {
		return nil, err
	}
	works := parser.ParseMyWork(body, false)
	return &domain.WorksResponse{Success: true, Result: works}, nil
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
