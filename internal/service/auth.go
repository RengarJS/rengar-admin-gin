package service

import (
	"context"
	"errors"

	"rengari-admin-gin/internal/constant"
	"rengari-admin-gin/internal/dto"
	"rengari-admin-gin/internal/model"
	"rengari-admin-gin/internal/pkg/password"
	"rengari-admin-gin/internal/pkg/response"
	tokenutil "rengari-admin-gin/internal/pkg/token"

	"gorm.io/gorm"
)

type AuthService struct {
	db             *gorm.DB
	tokenManager   *tokenutil.Manager
	captchaService *CaptchaService
	passwordCrypto *PasswordCryptoService
}

func NewAuthService(
	db *gorm.DB,
	tokenManager *tokenutil.Manager,
	captchaService *CaptchaService,
	passwordCrypto *PasswordCryptoService,
) *AuthService {
	return &AuthService{
		db:             db,
		tokenManager:   tokenManager,
		captchaService: captchaService,
		passwordCrypto: passwordCrypto,
	}
}

func (s *AuthService) GetPublicKey(ctx context.Context) (*dto.AuthPublicKeyResponse, error) {
	publicKey, err := s.passwordCrypto.GetPublicKey(ctx)
	if err != nil {
		return nil, err
	}
	return &dto.AuthPublicKeyResponse{PublicKey: publicKey}, nil
}

func (s *AuthService) Login(ctx context.Context, req *dto.AuthLoginRequest) (*dto.AuthLoginResponse, error) {
	if err := s.captchaService.ConsumeCaptchaToken(ctx, req.CaptchaToken); err != nil {
		var appErr *response.AppError
		if errors.As(err, &appErr) {
			return nil, response.BadRequest("验证码已失效，请重新验证")
		}
		return nil, err
	}

	plainPassword, err := s.passwordCrypto.DecryptPassword(ctx, req.Password, 6, 24, "密码")
	if err != nil {
		return nil, err
	}

	var user model.User
	err = s.db.WithContext(ctx).Where("username = ?", req.Username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.BadRequest("用户名或密码错误")
	}
	if err != nil {
		return nil, err
	}

	if !password.Verify(plainPassword, user.Password) {
		return nil, response.BadRequest("用户名或密码错误")
	}

	if user.Status == constant.StatusDisabled {
		return nil, response.BadRequest("用户已被禁用，无法登录")
	}

	token, err := s.tokenManager.CreateToken(ctx, user.ID, user.Username)
	if err != nil {
		return nil, err
	}

	return &dto.AuthLoginResponse{Token: token}, nil
}

func (s *AuthService) Detail(ctx context.Context, userID int) (*dto.AuthDetailResponse, error) {
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NotFound("用户不存在")
		}
		return nil, err
	}

	var roleIDs []int
	if err := s.db.WithContext(ctx).
		Model(&model.UserRole{}).
		Where("user_id = ?", user.ID).
		Pluck("role_id", &roleIDs).Error; err != nil {
		return nil, err
	}

	var enabledRoles []model.Role
	if len(roleIDs) > 0 {
		if err := s.db.WithContext(ctx).
			Where("id IN ? AND status = ?", roleIDs, constant.StatusEnabled).
			Find(&enabledRoles).Error; err != nil {
			return nil, err
		}
	}

	isAdmin := false
	enabledRoleIDs := make([]int, 0, len(enabledRoles))
	for _, r := range enabledRoles {
		if r.IsAdmin {
			isAdmin = true
		}
		enabledRoleIDs = append(enabledRoleIDs, r.ID)
	}

	menuCodes := make([]string, 0)
	if isAdmin {
		var codes []string
		if err := s.db.WithContext(ctx).
			Model(&model.Menu{}).
			Distinct("code").
			Where("status = ?", constant.StatusEnabled).
			Pluck("code", &codes).Error; err != nil {
			return nil, err
		}
		menuCodes = dedupStrings(codes)
	} else if len(enabledRoleIDs) > 0 {
		var menuIDs []int
		if err := s.db.WithContext(ctx).
			Model(&model.RoleMenu{}).
			Where("role_id IN ?", enabledRoleIDs).
			Pluck("menu_id", &menuIDs).Error; err != nil {
			return nil, err
		}
		if len(menuIDs) > 0 {
			var codes []string
			if err := s.db.WithContext(ctx).
				Model(&model.Menu{}).
				Distinct("code").
				Where("id IN ? AND status = ?", menuIDs, constant.StatusEnabled).
				Pluck("code", &codes).Error; err != nil {
				return nil, err
			}
			menuCodes = dedupStrings(codes)
		}
	}

	return &dto.AuthDetailResponse{
		ID:       user.ID,
		Username: user.Username,
		Codes:    menuCodes,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, userID int) (bool, error) {
	if err := s.tokenManager.InvalidateTokens(ctx, userID); err != nil {
		return false, err
	}
	return true, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID int, req *dto.AuthPasswordRequest) (bool, error) {
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, response.NotFound("用户不存在")
		}
		return false, err
	}

	oldPassword, err := s.passwordCrypto.DecryptPassword(ctx, req.OldPassword, 6, 24, "旧密码")
	if err != nil {
		return false, err
	}
	newPassword, err := s.passwordCrypto.DecryptPassword(ctx, req.NewPassword, 6, 24, "新密码")
	if err != nil {
		return false, err
	}

	if !password.Verify(oldPassword, user.Password) {
		return false, response.BadRequest("原密码错误")
	}

	hashed, err := password.Hash(newPassword)
	if err != nil {
		return false, err
	}

	if err := s.db.WithContext(ctx).
		Model(&user).
		Update("password", hashed).Error; err != nil {
		return false, err
	}

	if err := s.tokenManager.InvalidateTokens(ctx, user.ID); err != nil {
		return false, err
	}

	return true, nil
}

func dedupStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	res := make([]string, 0, len(items))
	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		res = append(res, item)
	}
	return res
}
