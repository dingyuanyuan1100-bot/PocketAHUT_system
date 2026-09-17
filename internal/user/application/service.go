package application

import (
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/strutil"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	userDB "github.com/domye/campus/storage/database/user"
)

// ---------- Service ----------

// ServiceDeps 聚合 user Service 所有依赖。
type ServiceDeps struct {
	Recorder           oplog.Recorder
	MailSvc            *mail.Service
	UserRepo           userDB.UserRepoInterface
	UserSessionRepo    userDB.UserSessionRepoInterface
	UserTaskConfigRepo userDB.UserTaskConfigRepoInterface
	ExtSysUserRepo     extSysUserDB.ExtUserRepoInterface
	JWTSecret          string
}

// Service provides all user-domain business logic.
type Service struct {
	recorder           oplog.Recorder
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
		StudentID:   strutil.StringValue(user.StudentID),
		Email:       strutil.StringValue(user.Email),
		WeChatID:    strutil.StringValue(user.WeChatID),
		QQNumber:    strutil.StringValue(user.QQNumber),
		HasPassword: user.Password != nil,
		CreatedAt:   user.CreatedAt,
		LastLoginAt: user.LastLoginAt,
	}
}
