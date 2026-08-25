package application

import (
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/strutil"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	userDB "github.com/domye/campus/storage/database/user"
)

// ---------- Service ----------

// ServiceDeps 聚合 user Service 所有依赖。
type ServiceDeps struct {
	Recorder           shared.Recorder
	MailSvc            *mail.Service
	UserRepo           userDB.UserRepoInterface
	UserSessionRepo    userDB.UserSessionRepoInterface
	UserTaskConfigRepo userDB.UserTaskConfigRepoInterface
	ExtSysUserRepo     extSysUserDB.ExtUserRepoInterface
	JWTSecret          string
}

// Service provides all user-domain business logic.
type Service struct {
	recorder           shared.Recorder
	mailSvc            *mail.Service
	userRepo           userDB.UserRepoInterface
	userSessionRepo    userDB.UserSessionRepoInterface
	userTaskConfigRepo userDB.UserTaskConfigRepoInterface
	extSysUserRepo     extSysUserDB.ExtUserRepoInterface
	authTokenStore     authTokenStore
	jwtSecret          string
}

// NewService creates a new user Service.
func NewService(deps ServiceDeps) *Service {
	return &Service{
		recorder:           deps.Recorder,
		mailSvc:            deps.MailSvc,
		userRepo:           deps.UserRepo,
		userSessionRepo:    deps.UserSessionRepo,
		userTaskConfigRepo: deps.UserTaskConfigRepo,
		extSysUserRepo:     deps.ExtSysUserRepo,
		authTokenStore:     modelAuthTokenStore{userRepo: deps.UserRepo, sessionRepo: deps.UserSessionRepo},
		jwtSecret:          deps.JWTSecret,
	}
}

// ---------- 转换辅助 ----------

func toUserVO(user *userDB.User) *domain.UserVO {
	return &domain.UserVO{
		ID:          user.ID,
		Username:    user.Username,
		StudentId:   strutil.StringValue(user.StudentId),
		Email:       strutil.StringValue(user.Email),
		WeChatId:    strutil.StringValue(user.WeChatId),
		QQNumber:    strutil.StringValue(user.QQNumber),
		HasPassword: user.Password != nil,
		CreatedAt:   user.CreatedAt,
		LastLoginAt: user.LastLoginAt,
	}
}
