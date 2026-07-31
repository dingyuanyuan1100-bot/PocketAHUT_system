package application

import (
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/pkg/strutil"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	userDB "github.com/domye/campus/storage/database/user"
)

// ---------- Service ----------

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
func NewService(recorder shared.Recorder, mailSvc *mail.Service, userRepo userDB.UserRepoInterface, userSessionRepo userDB.UserSessionRepoInterface, userTaskConfigRepo userDB.UserTaskConfigRepoInterface, extSysUserRepo extSysUserDB.ExtUserRepoInterface, jwtSecret string) *Service {
	return &Service{
		recorder:           recorder,
		mailSvc:            mailSvc,
		userRepo:           userRepo,
		userSessionRepo:    userSessionRepo,
		userTaskConfigRepo: userTaskConfigRepo,
		extSysUserRepo:     extSysUserRepo,
		authTokenStore:     modelAuthTokenStore{userRepo: userRepo, sessionRepo: userSessionRepo},
		jwtSecret:          jwtSecret,
	}
}

// ---------- 转换辅助 ----------

func toUserVO(user *userDB.User) *UserVO {
	return &UserVO{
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
