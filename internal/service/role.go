package service

import (
	"context"
	"errors"
	"strings"

	"rengari-admin-gin/internal/constant"
	"rengari-admin-gin/internal/dto"
	"rengari-admin-gin/internal/model"
	"rengari-admin-gin/internal/pkg/page"
	"rengari-admin-gin/internal/pkg/response"

	"gorm.io/gorm"
)

type RoleService struct {
	db *gorm.DB
}

func NewRoleService(db *gorm.DB) *RoleService {
	return &RoleService{db: db}
}

func toRoleDetailResponse(r model.Role) dto.RoleDetailResponse {
	return dto.RoleDetailResponse{
		ID:     r.ID,
		Name:   r.Name,
		Status: r.Status,
		Sort:   r.Sort,
		TimeFields: dto.TimeFields{
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
		},
	}
}

func (s *RoleService) Add(ctx context.Context, req *dto.RoleAddRequest) (bool, error) {
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.Role{}).Where("name = ?", req.Name).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, response.BadRequest("角色名称已存在")
	}

	status := constant.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	sortVal := 1
	if req.Sort != nil {
		sortVal = *req.Sort
	}

	role := model.Role{
		Name:    req.Name,
		Status:  status,
		Sort:    sortVal,
		IsAdmin: false,
	}
	if err := s.db.WithContext(ctx).Create(&role).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s *RoleService) Update(ctx context.Context, req *dto.RoleEditRequest) (bool, error) {
	var role model.Role
	if err := s.db.WithContext(ctx).First(&role, req.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, response.NotFound("角色不存在")
		}
		return false, err
	}

	if role.IsAdmin {
		return false, response.BadRequest("不能修改管理员角色")
	}

	var count int64
	if err := s.db.WithContext(ctx).
		Model(&model.Role{}).
		Where("name = ? AND id != ?", req.Name, req.ID).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, response.BadRequest("角色名称已存在")
	}

	status := constant.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	sortVal := 1
	if req.Sort != nil {
		sortVal = *req.Sort
	}

	updates := map[string]any{
		"name":   req.Name,
		"status": status,
		"sort":   sortVal,
	}
	if err := s.db.WithContext(ctx).Model(&role).Updates(updates).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s *RoleService) Remove(ctx context.Context, id int) (bool, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var role model.Role
		if err := tx.First(&role, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.NotFound("角色不存在")
			}
			return err
		}

		if role.IsAdmin {
			return response.BadRequest("不能删除管理员角色")
		}

		if err := tx.Where("role_id = ?", id).Delete(&model.RoleMenu{}).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id = ?", id).Delete(&model.RoleAPI{}).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id = ?", id).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}
		return tx.Delete(&role).Error
	})
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *RoleService) ListPage(ctx context.Context, req *dto.RoleListPageRequest) (*page.Result[dto.RoleDetailResponse], error) {
	query := s.db.WithContext(ctx).Model(&model.Role{})
	if req.Name != nil && *req.Name != "" {
		query = query.Where("name LIKE ?", "%"+*req.Name+"%")
	}

	return page.Paginate[model.Role, dto.RoleDetailResponse](
		query,
		req.Current,
		req.Size,
		toRoleDetailResponse,
	)
}

func (s *RoleService) ListEnabled(ctx context.Context) ([]dto.RoleDetailResponse, error) {
	var roles []model.Role
	if err := s.db.WithContext(ctx).
		Where("status = ?", constant.StatusEnabled).
		Order("sort ASC").
		Find(&roles).Error; err != nil {
		return nil, err
	}

	res := make([]dto.RoleDetailResponse, 0, len(roles))
	for _, r := range roles {
		res = append(res, toRoleDetailResponse(r))
	}
	return res, nil
}

func (s *RoleService) Detail(ctx context.Context, id int) (*dto.RoleDetailResponse, error) {
	var role model.Role
	if err := s.db.WithContext(ctx).First(&role, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NotFound("角色不存在")
		}
		return nil, err
	}
	resp := toRoleDetailResponse(role)
	return &resp, nil
}

func (s *RoleService) ConfigMenu(ctx context.Context, req *dto.RoleConfigMenuRequest) (bool, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var role model.Role
		if err := tx.First(&role, req.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.NotFound("角色不存在")
			}
			return err
		}

		if role.IsAdmin {
			return response.BadRequest("管理员角色禁止修改")
		}

		if err := tx.Where("role_id = ?", req.ID).Delete(&model.RoleMenu{}).Error; err != nil {
			return err
		}

		if req.MenuIDs != nil && len(*req.MenuIDs) > 0 {
			seen := make(map[int]struct{}, len(*req.MenuIDs))
			rows := make([]model.RoleMenu, 0, len(*req.MenuIDs))
			for _, menuID := range *req.MenuIDs {
				if _, ok := seen[menuID]; ok {
					continue
				}
				seen[menuID] = struct{}{}
				rows = append(rows, model.RoleMenu{
					RoleID: req.ID,
					MenuID: menuID,
				})
			}
			if len(rows) > 0 {
				if err := tx.Create(&rows).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *RoleService) ConfigDetail(ctx context.Context, id int) ([]int, error) {
	var role model.Role
	if err := s.db.WithContext(ctx).First(&role, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NotFound("角色不存在")
		}
		return nil, err
	}

	var menuIDs []int
	if err := s.db.WithContext(ctx).
		Model(&model.RoleMenu{}).
		Where("role_id = ?", id).
		Pluck("menu_id", &menuIDs).Error; err != nil {
		return nil, err
	}
	if menuIDs == nil {
		menuIDs = []int{}
	}
	return menuIDs, nil
}

func (s *RoleService) ConfigAPIs(ctx context.Context, req *dto.RoleConfigAPIRequest) (bool, error) {
	// 规范化 method 并校验非空
	type apiKey struct {
		method string
		path   string
	}
	deduped := make([]apiKey, 0)
	seen := make(map[apiKey]struct{})
	if req.APIs != nil {
		for _, item := range *req.APIs {
			method := strings.ToUpper(strings.TrimSpace(item.Method))
			if method == "" {
				return false, response.BadRequest("请求参数验证失败")
			}
			k := apiKey{method: method, path: item.Path}
			if _, ok := seen[k]; ok {
				continue
			}
			seen[k] = struct{}{}
			deduped = append(deduped, k)
		}
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var role model.Role
		if err := tx.First(&role, req.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.NotFound("角色不存在")
			}
			return err
		}

		if role.IsAdmin {
			return response.BadRequest("管理员角色禁止修改")
		}

		if err := tx.Where("role_id = ?", req.ID).Delete(&model.RoleAPI{}).Error; err != nil {
			return err
		}

		if len(deduped) > 0 {
			rows := make([]model.RoleAPI, 0, len(deduped))
			for _, k := range deduped {
				rows = append(rows, model.RoleAPI{
					RoleID:    req.ID,
					APIMethod: k.method,
					APIPath:   k.path,
				})
			}
			if err := tx.Create(&rows).Error; err != nil {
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

func (s *RoleService) ConfigAPIsDetail(ctx context.Context, id int) ([]dto.RoleAPIItem, error) {
	var role model.Role
	if err := s.db.WithContext(ctx).First(&role, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NotFound("角色不存在")
		}
		return nil, err
	}

	var rows []model.RoleAPI
	if err := s.db.WithContext(ctx).
		Where("role_id = ?", id).
		Order("api_path ASC, api_method ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	items := make([]dto.RoleAPIItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, dto.RoleAPIItem{
			Method: row.APIMethod,
			Path:   row.APIPath,
		})
	}
	return items, nil
}
