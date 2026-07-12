package application

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/pkg/jwt"
	"github.com/domye/campus/pkg/password"
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/shared"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	userDB "github.com/domye/campus/storage/database/user"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
)

// ---------- 身份令牌基础设施 ----------

type authTokenPair struct {
	AccessToken  string
	RefreshToken string
}

// authTokenStore abstracts refresh-token persistence for testability.
type authTokenStore interface {
	CreateUserSession(ctx context.Context, session *userDB.UserSession) error
	GetUserSessionByRefreshTokenHash(ctx context.Context, hash string) (*userDB.UserSession, error)
	RotateUserSession(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error
	RevokeUserSessionByRefreshTokenHash(ctx context.Context, hash string, revokedAt time.Time) error
	RevokeUserSessionsByUserID(ctx context.Context, userID int, revokedAt time.Time) error
	DeleteExpiredUserSessions(ctx context.Context, before time.Time, limit int) (int64, error)
	GetUserByID(ctx context.Context, id string) (*userDB.User, error)
}

type modelAuthTokenStore struct {
	userRepo      userDB.UserRepoInterface
	sessionRepo   userDB.UserSessionRepoInterface
}

func (s modelAuthTokenStore) CreateUserSession(ctx context.Context, session *userDB.UserSession) error {
	return s.sessionRepo.CreateUserSession(ctx, session)
}

func (s modelAuthTokenStore) GetUserSessionByRefreshTokenHash(ctx context.Context, hash string) (*userDB.UserSession, error) {
	return s.sessionRepo.GetUserSessionByRefreshTokenHash(ctx, hash)
}

func (s modelAuthTokenStore) RotateUserSession(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error {
	return s.sessionRepo.RotateUserSession(ctx, id, oldHash, newHash, expiresAt, usedAt)
}

func (s modelAuthTokenStore) RevokeUserSessionByRefreshTokenHash(ctx context.Context, hash string, revokedAt time.Time) error {
	return s.sessionRepo.RevokeUserSessionByRefreshTokenHash(ctx, hash, revokedAt)
}

func (s modelAuthTokenStore) RevokeUserSessionsByUserID(ctx context.Context, userID int, revokedAt time.Time) error {
	return s.sessionRepo.RevokeUserSessionsByUserID(ctx, userID, revokedAt)
}

func (s modelAuthTokenStore) DeleteExpiredUserSessions(ctx context.Context, before time.Time, limit int) (int64, error) {
	return s.sessionRepo.DeleteExpiredUserSessions(ctx, before, limit)
}

func (s modelAuthTokenStore) GetUserByID(ctx context.Context, id string) (*userDB.User, error) {
	return s.userRepo.GetUserByID(ctx, id)
}

// currentAuthTokenStore is set once during init.
var currentAuthTokenStore authTokenStore

// setAuthTokenStoreForTesting replaces the token store for tests and returns a cleanup func.
func setAuthTokenStoreForTesting(store authTokenStore) func() {
	old := currentAuthTokenStore
	currentAuthTokenStore = store
	return func() {
		currentAuthTokenStore = old
	}
}

// ---------- Service ----------

// Service provides all user-domain business logic.
type Service struct {
	recorder          *shared.Recorder
	mailSvc           *mail.Service
	userRepo          userDB.UserRepoInterface
	userSessionRepo   userDB.UserSessionRepoInterface
	userTaskConfigRepo userDB.UserTaskConfigRepoInterface
	extSysUserRepo    extSysUserDB.ExtUserRepoInterface
}

// NewService creates a new user Service.
func NewService(recorder *shared.Recorder, mailSvc *mail.Service, userRepo userDB.UserRepoInterface, userSessionRepo userDB.UserSessionRepoInterface, userTaskConfigRepo userDB.UserTaskConfigRepoInterface, extSysUserRepo extSysUserDB.ExtUserRepoInterface) *Service {
	currentAuthTokenStore = modelAuthTokenStore{userRepo: userRepo, sessionRepo: userSessionRepo}
	return &Service{
		recorder:           recorder,
		mailSvc:            mailSvc,
		userRepo:           userRepo,
		userSessionRepo:    userSessionRepo,
		userTaskConfigRepo: userTaskConfigRepo,
		extSysUserRepo:     extSysUserRepo,
	}
}

// ---------- 用户注册 ----------

// Register creates a new user after verifying the email code.
func (s *Service) Register(ctx context.Context, req *RegisterRequest, ip, userAgent string) (*UserVO, error) {
	if err := mail.VerifyEmailCode(ctx, req.Email, req.VerifyCode); err != nil {
		return nil, err
	}

	hashedPassword, err := password.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	normalizedEmail := strings.TrimSpace(req.Email)
	user := &userDB.User{
		Username: req.Username,
		Password: &hashedPassword,
		Email:    &normalizedEmail,
	}

	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		if infrastructure.IsDuplicateKeyError(err) {
			if _, emailErr := s.userRepo.GetUserByEmail(ctx, normalizedEmail); emailErr == nil {
				return nil, errors.New("邮箱已被注册")
			}
			return nil, errors.New("用户名已存在")
		}
		return nil, err
	}

	vo := toUserVO(user)
	s.recorder.RecordLogin(&shared.LoginParams{
		UserID:    strconv.Itoa(vo.ID),
		Username:  vo.Username,
		IP:        ip,
		UserAgent: userAgent,
		LoginType: shared.LoginTypeRegister,
		Success:   1,
	})
	return vo, nil
}

// ---------- 用户登录 ----------

// Login authenticates a user and issues auth tokens.
func (s *Service) Login(ctx context.Context, req *LoginRequest, ip, userAgent string) (*LoginResponse, error) {
	user, err := s.userRepo.GetUserByUsername(ctx, req.Username)
	if err != nil {
		s.recorder.RecordLogin(&shared.LoginParams{
			Username:   req.Username,
			IP:         ip,
			UserAgent:  userAgent,
			LoginType:  shared.LoginTypePassword,
			Success:    0,
			FailReason: "用户名或密码错误",
		})
		return nil, errors.New("用户名或密码错误")
	}

	if user.Password == nil || common.StringValue(user.Password) == "" {
		return nil, errors.New("不可登录空密码账号")
	}

	if !password.CheckPassword(req.Password, *user.Password) {
		s.recorder.RecordLogin(&shared.LoginParams{
			Username:   req.Username,
			IP:         ip,
			UserAgent:  userAgent,
			LoginType:  shared.LoginTypePassword,
			Success:    0,
			FailReason: "用户名或密码错误",
		})
		return nil, errors.New("用户名或密码错误")
	}

	now := time.Now().Unix()
	if err := s.userRepo.UpdateLastLoginTime(ctx, user.ID, now); err != nil {
		common.SysError("登录-更新用户登录时间失败: " + err.Error())
	}
	user.LastLoginAt = now

	tokenPair, err := s.issueAuthTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	s.recorder.RecordLogin(&shared.LoginParams{
		UserID:    strconv.Itoa(user.ID),
		Username:  user.Username,
		IP:        ip,
		UserAgent: userAgent,
		LoginType: shared.LoginTypePassword,
		Success:   1,
	})

	return &LoginResponse{
		Token:        tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		UserInfo:     toUserVO(user),
	}, nil
}

// ---------- 用户查询 ----------

// GetUserByID returns the user view object for the given user ID.
func (s *Service) GetUserByID(ctx context.Context, userID string) (*UserVO, error) {
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toUserVO(user), nil
}

// ---------- 微信登录/绑定 ----------

// WeChatLogin performs login or auto-registration via WeChat code.
func (s *Service) WeChatLogin(ctx context.Context, code, ip, userAgent string) (*WeChatLoginResponse, error) {
	session, err := common.GetWeChatOpenID(code)
	if err != nil {
		return nil, fmt.Errorf("微信登录失败: %w", err)
	}

	if session.OpenID == "" {
		return nil, errors.New("获取 openid 失败")
	}

	user, err := s.userRepo.GetUserByWeChatID(ctx, session.OpenID)
	isNew := false

	if err != nil {
		isNew = true

		hash := fmt.Sprintf("%x", sha256.Sum256([]byte(session.OpenID)))[:12]
		baseUsername := "wx_" + hash
		username := baseUsername

		for retry := range 4 {
			user = &userDB.User{
				Username: username,
				WeChatId: &session.OpenID,
				Password: nil,
			}
			createErr := s.userRepo.CreateUser(ctx, user)
			if createErr == nil {
				break
			}
			if !infrastructure.IsDuplicateKeyError(createErr) || retry == 3 {
				return nil, fmt.Errorf("创建用户失败: %w", createErr)
			}
			username = baseUsername + "_" + common.GetRandomString(4)
		}
	}

	now := time.Now().Unix()
	if err := s.userRepo.UpdateLastLoginTime(ctx, user.ID, now); err != nil {
		common.SysError("微信登录-更新用户登录时间失败: " + err.Error())
	}
	user.LastLoginAt = now

	tokenPair, err := s.issueAuthTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	loginType := shared.LoginTypePassword
	if isNew {
		loginType = shared.LoginTypeRegister
	}
	s.recorder.RecordLogin(&shared.LoginParams{
		UserID:    strconv.Itoa(user.ID),
		Username:  user.Username,
		IP:        ip,
		UserAgent: userAgent,
		LoginType: loginType,
		Success:   1,
	})

	return &WeChatLoginResponse{
		Token:        tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		UserInfo:     toUserVO(user),
		IsNew:        isNew,
	}, nil
}

// BindWeChat binds a WeChat account to an existing user.
func (s *Service) BindWeChat(ctx context.Context, userID string, code string) error {
	session, err := common.GetWeChatOpenID(code)
	if err != nil {
		return fmt.Errorf("获取微信信息失败: %w", err)
	}

	uid, err := strconv.Atoi(userID)
	if err != nil {
		return fmt.Errorf("用户ID无效: %w", err)
	}
	return s.userRepo.UpdateUserWeChatID(ctx, uid, &session.OpenID)
}

// ---------- 用户资料 ----------

// UpdateProfile updates the current user's profile (QQ number, username).
func (s *Service) UpdateProfile(ctx context.Context, userID string, req *UpdateProfileRequest) (*UserVO, error) {
	uid, err := strconv.Atoi(userID)
	if err != nil {
		return nil, errors.New("用户ID无效")
	}

	qqNumber := common.StringPtr(req.QQNumber)
	if err := s.userRepo.UpdateUserQQNumber(ctx, uid, qqNumber); err != nil {
		return nil, fmt.Errorf("更新QQ号失败: %w", err)
	}

	userName := strings.TrimSpace(req.Username)
	if userName != "" {
		if err := s.userRepo.UpdateUserUsername(ctx, uid, userName); err != nil {
			if infrastructure.IsDuplicateKeyError(err) {
				return nil, errors.New("用户名已存在")
			}
			return nil, fmt.Errorf("更新用户名失败: %w", err)
		}
	}

	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toUserVO(user), nil
}

// ---------- 密码管理 ----------

// ChangePassword changes the user's password (old password required unless first time for WeChat users).
func (s *Service) ChangePassword(ctx context.Context, userID string, req *ChangePasswordRequest) error {
	uid, err := strconv.Atoi(userID)
	if err != nil {
		return errors.New("用户ID无效")
	}

	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return errors.New("用户不存在")
	}

	if user.Password != nil {
		if req.OldPassword == "" {
			return errors.New("请输入旧密码")
		}
		if !password.CheckPassword(req.OldPassword, *user.Password) {
			return errors.New("旧密码错误")
		}
	}

	hashedPassword, err := password.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	if err := s.userRepo.UpdateUserPassword(ctx, uid, hashedPassword); err != nil {
		return fmt.Errorf("更新密码失败: %w", err)
	}

	s.revokeUserSessionsAfterPasswordChange(ctx, uid)
	return nil
}

// ForgotPasswordReset resets the password after verifying the email code.
func (s *Service) ForgotPasswordReset(ctx context.Context, req *ForgotPasswordResetRequest) error {
	if err := mail.VerifyEmailCode(ctx, req.Email, req.VerifyCode); err != nil {
		return err
	}

	user, err := s.userRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return errors.New("该邮箱未注册")
	}

	hashedPassword, err := password.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	if err := s.userRepo.UpdateUserPassword(ctx, user.ID, hashedPassword); err != nil {
		return fmt.Errorf("重置密码失败: %w", err)
	}

	s.revokeUserSessionsAfterPasswordChange(ctx, user.ID)
	return nil
}

// ---------- 邮箱绑定 ----------

// BindEmail verifies the email code and binds the email to the user.
func (s *Service) BindEmail(ctx context.Context, userID string, email, code string) error {
	if err := mail.VerifyEmailCode(ctx, email, code); err != nil {
		return err
	}

	uid, err := strconv.Atoi(userID)
	if err != nil {
		return errors.New("用户ID无效")
	}

	normalizedEmail := strings.TrimSpace(email)
	if err := s.userRepo.UpdateUserEmail(ctx, uid, &normalizedEmail); err != nil {
		if infrastructure.IsDuplicateKeyError(err) {
			return errors.New("该邮箱已被其他账号绑定")
		}
		return fmt.Errorf("绑定邮箱失败: %w", err)
	}

	return nil
}

// ---------- 系统绑定 ----------

// ListSysBinds returns all system bindings for the given user.
func (s *Service) ListSysBinds(ctx context.Context, userID string) ([]userDB.SysUserVO, error) {
	sysUsers, err := s.extSysUserRepo.ListSysUsersByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	vos := make([]userDB.SysUserVO, 0, len(sysUsers))
	for _, su := range sysUsers {
		vos = append(vos, userDB.SysUserVO{
			UserID:      su.UserID,
			SysCode:     su.SysCode,
			Username:    su.Username,
			CreatedAt:   su.CreatedAt,
			LastLoginAt: su.LastLoginAt,
		})
	}
	return vos, nil
}

// DeleteSysBind removes a system binding.
func (s *Service) DeleteSysBind(ctx context.Context, userID string, sysCode string) error {
	return s.extSysUserRepo.DeleteSysUser(ctx, userID, sysCode)
}

// CheckBindStatus returns an error if the user is not bound to the given system.
func (s *Service) CheckBindStatus(ctx context.Context, userID, sysCode string) error {
	_, err := s.extSysUserRepo.GetSysUserByUserID(ctx, userID, sysCode)
	if err != nil {
		return errors.New("未绑定")
	}
	return nil
}

// ---------- 密码重置邮件 ----------

// RequestPasswordReset sends a verification code to the user's email for password reset.
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	if s.mailSvc == nil {
		common.SysError("mail service not initialized for password reset")
		return nil
	}
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil || user == nil {
		return nil
	}
	return s.mailSvc.SendVerificationCodeToEmail(ctx, email)
}

// ---------- 身份令牌管理 ----------

// RefreshToken rotates the refresh token and returns a new token pair.
func (s *Service) RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*RefreshTokenResponse, error) {
	if req == nil || strings.TrimSpace(req.RefreshToken) == "" {
		return nil, errors.New("refresh token 不能为空")
	}

	oldRefreshToken := strings.TrimSpace(req.RefreshToken)
	oldHash := jwt.HashRefreshToken(oldRefreshToken)
	session, err := currentAuthTokenStore.GetUserSessionByRefreshTokenHash(ctx, oldHash)
	if err != nil {
		return nil, errors.New("refresh token 无效或已过期")
	}

	now := time.Now()
	if session.RevokedAt != nil || !session.ExpiresAt.After(now) {
		return nil, errors.New("refresh token 无效或已过期")
	}

	user, err := currentAuthTokenStore.GetUserByID(ctx, strconv.Itoa(session.UserID))
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	accessToken, err := jwt.GenerateToken(strconv.Itoa(user.ID), user.Username)
	if err != nil {
		return nil, err
	}
	newRefreshToken, err := jwt.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}
	newHash := jwt.HashRefreshToken(newRefreshToken)

	if err := currentAuthTokenStore.RotateUserSession(ctx, session.ID, oldHash, newHash, now.Add(jwt.RefreshTokenTTL), now); err != nil {
		return nil, errors.New("refresh token 无效或已过期")
	}

	return &RefreshTokenResponse{
		Token:        accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

// Logout revokes the given refresh token.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return nil
	}
	return currentAuthTokenStore.RevokeUserSessionByRefreshTokenHash(ctx, jwt.HashRefreshToken(refreshToken), time.Now())
}

// ---------- 内部：令牌辅助 ----------

func (s *Service) issueAuthTokens(ctx context.Context, user *userDB.User) (*authTokenPair, error) {
	accessToken, err := jwt.GenerateToken(strconv.Itoa(user.ID), user.Username)
	if err != nil {
		return nil, err
	}

	refreshToken, err := jwt.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	session := &userDB.UserSession{
		UserID:           user.ID,
		RefreshTokenHash: jwt.HashRefreshToken(refreshToken),
		ExpiresAt:        now.Add(jwt.RefreshTokenTTL),
	}
	if err := currentAuthTokenStore.CreateUserSession(ctx, session); err != nil {
		return nil, err
	}

	return &authTokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// revokeUserSessionsAfterPasswordChange is best-effort; errors are logged but not returned.
func (s *Service) revokeUserSessionsAfterPasswordChange(ctx context.Context, userID int) {
	if err := currentAuthTokenStore.RevokeUserSessionsByUserID(ctx, userID, time.Now()); err != nil {
		common.SysError("撤销用户 refresh token 失败: " + err.Error())
	}
}

// ---------- 后台清理 ----------

// StartAuthTokenCleanup launches a background goroutine that periodically deletes expired refresh tokens.
func (s *Service) StartAuthTokenCleanup(shutdown <-chan struct{}) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	run := func() {
		if err := s.cleanupExpiredRefreshTokens(context.Background(), 7*24*time.Hour, 1000); err != nil {
			common.SysError("refresh token 清理失败: " + err.Error())
		}
	}

	run()
	for {
		select {
		case <-shutdown:
			common.SysLog("refresh token 清理协程已退出")
			return
		case <-ticker.C:
			run()
		}
	}
}

func (s *Service) cleanupExpiredRefreshTokens(ctx context.Context, retention time.Duration, limit int) error {
	if retention <= 0 {
		retention = 7 * 24 * time.Hour
	}
	if limit <= 0 {
		limit = 1000
	}

	before := time.Now().Add(-retention)
	for {
		deleted, err := currentAuthTokenStore.DeleteExpiredUserSessions(ctx, before, limit)
		if err != nil {
			return err
		}
		if deleted > 0 {
			common.SysLog(fmt.Sprintf("refresh token 清理完成: deleted=%d before=%s", deleted, before.Format(time.RFC3339)))
		}
		if deleted < int64(limit) {
			return nil
		}
	}
}

// ---------- 转换辅助 ----------

func toUserVO(user *userDB.User) *UserVO {
	return &UserVO{
		ID:          user.ID,
		Username:    user.Username,
		StudentId:   common.StringValue(user.StudentId),
		Email:       common.StringValue(user.Email),
		WeChatId:    common.StringValue(user.WeChatId),
		QQNumber:    common.StringValue(user.QQNumber),
		HasPassword: user.Password != nil,
		CreatedAt:   user.CreatedAt,
		LastLoginAt: user.LastLoginAt,
	}
}
