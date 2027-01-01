package service

import (
	"context"
	"errors"

	"rengari-admin-gin/internal/constant"
	"rengari-admin-gin/internal/dto"
	"rengari-admin-gin/internal/model"
	"rengari-admin-gin/internal/pkg/page"
	"rengari-admin-gin/internal/pkg/password"
	"rengari-admin-gin/internal/pkg/response"
	tokenutil "rengari-admin-gin/internal/pkg/token"

	"gorm.io/gorm"
)

type UserService struct {
	db             *gorm.DB
	tokenManager   *tokenutil.Manager
	passwordCrypto *PasswordCryptoService
}

func NewUserService(db *gorm.DB, tokenManager *tokenutil.Manager, passwordCrypto *PasswordCryptoService) *UserService {
	return &UserService{
		db:             db,
		tokenManager:   tokenManager,
		passwordCrypto: passwordCrypto,
	}
}

func (s *UserService) Create(ctx context.Context, req *dto.UserAddRequest) (bool, error) {
	status := constant.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}

	plainPassword, err := s.passwordCrypto.DecryptPassword(ctx, req.Password, 6, 128, "密码")
	if err != nil {
		return false, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&model.User{}).Where("username = ?", req.Username).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return response.BadRequest("用户名已存在")
		}

		hashed, err := password.Hash(plainPassword)
		if err != nil {
			return err
		}

		user := model.User{
			Username: req.Username,
			Password: hashed,
			Status:   status,
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		if len(req.RoleIDs) > 0 {
			userRoles := make([]model.UserRole, 0, len(req.RoleIDs))
			for _, roleID := range req.RoleIDs {
				userRoles = append(userRoles, model.UserRole{
					UserID: user.ID,
					RoleID: roleID,
				})
			}
			if err := tx.Create(&userRoles).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *UserService) Update(ctx context.Context, req *dto.UserEditRequest) (bool, error) {
	shouldInvalidate := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.First(&user, req.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.NotFound("用户不存在")
			}
			return err
		}

		// 若状态从启用改为禁用，稍后撤销该用户所有 token
		if req.Status != nil {
			if user.Status == constant.StatusEnabled && *req.Status == constant.StatusDisabled {
				shouldInvalidate = true
			}
			user.Status = *req.Status
			// 不更新用户名和密码，与 FastAPI 一致
			if err := tx.Model(&user).Update("status", user.Status).Error; err != nil {
				return err
			}
		}

		if err := tx.Where("user_id = ?", user.ID).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}

		if len(req.RoleIDs) > 0 {
			userRoles := make([]model.UserRole, 0, len(req.RoleIDs))
			for _, roleID := range req.RoleIDs {
				userRoles = append(userRoles, model.UserRole{
					UserID: user.ID,
					RoleID: roleID,
				})
			}
			if err := tx.Create(&userRoles).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return false, err
	}

	if shouldInvalidate {
		if err := s.tokenManager.InvalidateTokens(ctx, req.ID); err != nil {
			return false, err
		}
	}

	return true, nil
}

func (s *UserService) ChangePassword(ctx context.Context, req *dto.UserPasswordRequest) (bool, error) {
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, req.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, response.NotFound("用户不存在")
		}
		return false, err
	}

	newPassword, err := s.passwordCrypto.DecryptPassword(ctx, req.NewPassword, 6, 128, "新密码")
	if err != nil {
		return false, err
	}
	confirmPassword, err := s.passwordCrypto.DecryptPassword(ctx, req.ConfirmPassword, 6, 128, "确认密码")
	if err != nil {
		return false, err
	}
	if newPassword != confirmPassword {
		return false, response.BadRequest("两次输入的密码不一致")
	}

	hashed, err := password.Hash(newPassword)
	if err != nil {
		return false, err
	}

	if err := s.db.WithContext(ctx).Model(&user).Update("password", hashed).Error; err != nil {
		return false, err
	}

	if err := s.tokenManager.InvalidateTokens(ctx, user.ID); err != nil {
		return false, err
	}

	return true, nil
}

func (s *UserService) Remove(ctx context.Context, id int) (bool, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.First(&user, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.NotFound("用户不存在")
			}
			return err
		}

		if err := tx.Where("user_id = ?", id).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}
		return tx.Delete(&user).Error
	})
	if err != nil {
		return false, err
	}

	if err := s.tokenManager.InvalidateTokens(ctx, id); err != nil {
		return false, err
	}

	return true, nil
}

func (s *UserService) ListPage(ctx context.Context, req *dto.UserListPageRequest) (*page.Result[dto.UserPageListItem], error) {
	query := s.db.WithContext(ctx).Model(&model.User{})
	if req.Username != nil && *req.Username != "" {
		query = query.Where("username LIKE ?", "%"+*req.Username+"%")
	}

	return page.Paginate[model.User, dto.UserPageListItem](
		query,
		req.Current,
		req.Size,
		func(u model.User) dto.UserPageListItem {
			return dto.UserPageListItem{
				ID:       u.ID,
				Username: u.Username,
				Status:   u.Status,
				TimeFields: dto.TimeFields{
					CreatedAt: u.CreatedAt,
					UpdatedAt: u.UpdatedAt,
				},
			}
		},
	)
}

func (s *UserService) Detail(ctx context.Context, id int) (*dto.UserDetailResponse, error) {
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NotFound("用户不存在")
		}
		return nil, err
	}

	var roleIDs []int
	if err := s.db.WithContext(ctx).
		Model(&model.UserRole{}).
		Where("user_id = ?", id).
		Pluck("role_id", &roleIDs).Error; err != nil {
		return nil, err
	}
	if roleIDs == nil {
		roleIDs = []int{}
	}

	return &dto.UserDetailResponse{
		ID:       user.ID,
		Username: user.Username,
		Status:   user.Status,
		RoleIDs:  roleIDs,
		TimeFields: dto.TimeFields{
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	}, nil
}
