package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"

	"rengari-admin-gin/internal/constant"
	"rengari-admin-gin/internal/dto"
	"rengari-admin-gin/internal/model"
	"rengari-admin-gin/internal/pkg/response"

	"gorm.io/gorm"
)

type MenuService struct {
	db *gorm.DB
}

func NewMenuService(db *gorm.DB) *MenuService {
	return &MenuService{db: db}
}

func (s *MenuService) Add(ctx context.Context, req *dto.MenuAddRequest) (bool, error) {
	code, err := s.generateUniqueCode(ctx, req.Type)
	if err != nil {
		return false, err
	}

	var count int64
	if err := s.db.WithContext(ctx).Model(&model.Menu{}).Where("code = ?", code).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, response.BadRequest(fmt.Sprintf("Code '%s' 已存在", code))
	}

	status := constant.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	sortVal := 1
	if req.Sort != nil {
		sortVal = *req.Sort
	}

	menu := model.Menu{
		Name:     req.Name,
		Sort:     sortVal,
		Status:   status,
		Type:     req.Type,
		ParentID: *req.ParentID,
		Code:     code,
	}
	if err := s.db.WithContext(ctx).Create(&menu).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s *MenuService) Update(ctx context.Context, req *dto.MenuEditRequest) (bool, error) {
	var menu model.Menu
	if err := s.db.WithContext(ctx).First(&menu, req.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, response.NotFound("菜单不存在")
		}
		return false, err
	}

	status := constant.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	sortVal := 1
	if req.Sort != nil {
		sortVal = *req.Sort
	}

	// 更新时保护 code 不被修改
	updates := map[string]any{
		"name":      req.Name,
		"sort":      sortVal,
		"status":    status,
		"type":      req.Type,
		"parent_id": *req.ParentID,
	}
	if err := s.db.WithContext(ctx).Model(&menu).Updates(updates).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s *MenuService) Detail(ctx context.Context, id int) (*dto.MenuDetailResponse, error) {
	var menu model.Menu
	if err := s.db.WithContext(ctx).First(&menu, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NotFound("菜单不存在")
		}
		return nil, err
	}

	return &dto.MenuDetailResponse{
		ID:       menu.ID,
		Name:     menu.Name,
		Sort:     menu.Sort,
		Status:   menu.Status,
		Type:     menu.Type,
		ParentID: menu.ParentID,
		TimeFields: dto.TimeFields{
			CreatedAt: menu.CreatedAt,
			UpdatedAt: menu.UpdatedAt,
		},
	}, nil
}

func (s *MenuService) Remove(ctx context.Context, id int) (bool, error) {
	var menu model.Menu
	if err := s.db.WithContext(ctx).First(&menu, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, response.NotFound("菜单不存在")
		}
		return false, err
	}

	var childCount int64
	if err := s.db.WithContext(ctx).Model(&model.Menu{}).Where("parent_id = ?", id).Count(&childCount).Error; err != nil {
		return false, err
	}
	if childCount > 0 {
		return false, response.BadRequest("菜单下有子菜单，不能删除")
	}

	if err := s.db.WithContext(ctx).Delete(&menu).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s *MenuService) Tree(ctx context.Context) ([]*dto.MenuTreeResponse, error) {
	var menus []model.Menu
	if err := s.db.WithContext(ctx).
		Where("type = ?", constant.MenuTypeMenu).
		Order("parent_id ASC, sort ASC").
		Find(&menus).Error; err != nil {
		return nil, err
	}
	return BuildMenuTree(menus), nil
}

func (s *MenuService) EnabledTree(ctx context.Context) ([]*dto.MenuTreeResponse, error) {
	var menus []model.Menu
	if err := s.db.WithContext(ctx).
		Where("status = ?", constant.StatusEnabled).
		Order("parent_id ASC, sort ASC").
		Find(&menus).Error; err != nil {
		return nil, err
	}
	return BuildMenuTree(menus), nil
}

func (s *MenuService) Buttons(ctx context.Context, req *dto.MenuButtonListRequest) ([]dto.MenuButtonListResponse, error) {
	var buttons []model.Menu
	if err := s.db.WithContext(ctx).
		Where("parent_id = ? AND type = ?", *req.ParentID, constant.MenuTypeButton).
		Order("sort ASC").
		Find(&buttons).Error; err != nil {
		return nil, err
	}

	res := make([]dto.MenuButtonListResponse, 0, len(buttons))
	for _, b := range buttons {
		res = append(res, dto.MenuButtonListResponse{
			ID:       b.ID,
			Name:     b.Name,
			Sort:     b.Sort,
			Status:   b.Status,
			Type:     b.Type,
			ParentID: b.ParentID,
			Code:     b.Code,
			TimeFields: dto.TimeFields{
				CreatedAt: b.CreatedAt,
				UpdatedAt: b.UpdatedAt,
			},
		})
	}
	return res, nil
}

func (s *MenuService) generateUniqueCode(ctx context.Context, menuType constant.MenuType) (string, error) {
	prefix := "btn"
	if menuType == constant.MenuTypeMenu {
		prefix = "menu"
	}

	var existingCodes []string
	if err := s.db.WithContext(ctx).
		Model(&model.Menu{}).
		Where("type = ? AND code LIKE ?", menuType, prefix+"%").
		Pluck("code", &existingCodes).Error; err != nil {
		return "", err
	}

	return NextMenuCode(prefix, existingCodes), nil
}

// NextMenuCode 按前缀和已有编码列表生成下一个 4 位递增编号（menu0001 / btn0001）
func NextMenuCode(prefix string, existingCodes []string) string {
	pattern := regexp.MustCompile("^" + regexp.QuoteMeta(prefix) + `(\d{4})`)
	maxNum := 0
	for _, code := range existingCodes {
		matches := pattern.FindStringSubmatch(code)
		if len(matches) == 2 {
			if n, err := strconv.Atoi(matches[1]); err == nil && n > maxNum {
				maxNum = n
			}
		}
	}
	return fmt.Sprintf("%s%04d", prefix, maxNum+1)
}

// BuildMenuTree 将扁平菜单列表构建为树形响应结构（无子节点时省略 children）
func BuildMenuTree(menus []model.Menu) []*dto.MenuTreeResponse {
	nodes := make(map[int]*dto.MenuTreeResponse, len(menus))
	for _, m := range menus {
		nodes[m.ID] = &dto.MenuTreeResponse{
			ID:       m.ID,
			Name:     m.Name,
			Sort:     m.Sort,
			Status:   m.Status,
			Type:     m.Type,
			ParentID: m.ParentID,
			Code:     m.Code,
			TimeFields: dto.TimeFields{
				CreatedAt: m.CreatedAt,
				UpdatedAt: m.UpdatedAt,
			},
		}
	}

	roots := make([]*dto.MenuTreeResponse, 0)
	for _, m := range menus {
		node := nodes[m.ID]
		if m.ParentID == 0 {
			roots = append(roots, node)
		} else if parent, ok := nodes[m.ParentID]; ok {
			parent.Children = append(parent.Children, node)
		}
	}

	sort.SliceStable(roots, func(i, j int) bool {
		return roots[i].Sort < roots[j].Sort
	})

	return roots
}
