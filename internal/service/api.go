package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"rengari-admin-gin/internal/constant"
	"rengari-admin-gin/internal/dto"
	"rengari-admin-gin/internal/model"
	"rengari-admin-gin/internal/pkg/page"
	"rengari-admin-gin/internal/pkg/response"

	"gorm.io/gorm"
)

type APIService struct {
	db *gorm.DB
}

func NewAPIService(db *gorm.DB) *APIService {
	return &APIService{db: db}
}

func toAPIDetailResponse(a model.API) dto.APIDetailResponse {
	return dto.APIDetailResponse{
		ID:     a.ID,
		Name:   a.Name,
		Group:  a.Group,
		Method: a.Method,
		Path:   a.Path,
		Status: a.Status,
		TimeFields: dto.TimeFields{
			CreatedAt: a.CreatedAt,
			UpdatedAt: a.UpdatedAt,
		},
	}
}

func normalizeHTTPMethod(raw *string) (string, error) {
	if raw == nil {
		return "POST", nil
	}
	cleaned := strings.ToUpper(strings.TrimSpace(*raw))
	if cleaned == "" {
		return "", response.BadRequest("请求参数验证失败")
	}
	return cleaned, nil
}

func (s *APIService) Create(ctx context.Context, req *dto.APIAddRequest) (bool, error) {
	method, err := normalizeHTTPMethod(req.Method)
	if err != nil {
		return false, err
	}

	group := "默认分组"
	if req.Group != nil {
		group = *req.Group
	}
	status := constant.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}

	var count int64
	if err := s.db.WithContext(ctx).
		Model(&model.API{}).
		Where("method = ? AND path = ?", method, req.Path).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, response.BadRequest(fmt.Sprintf("接口 '%s %s' 已存在", method, req.Path))
	}

	record := model.API{
		Name:   req.Name,
		Group:  group,
		Method: method,
		Path:   req.Path,
		Status: status,
	}
	if err := s.db.WithContext(ctx).Create(&record).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s *APIService) Update(ctx context.Context, req *dto.APIEditRequest) (bool, error) {
	method, err := normalizeHTTPMethod(req.Method)
	if err != nil {
		return false, err
	}

	var record model.API
	if err := s.db.WithContext(ctx).First(&record, req.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, response.NotFound("接口不存在")
		}
		return false, err
	}

	var count int64
	if err := s.db.WithContext(ctx).
		Model(&model.API{}).
		Where("method = ? AND path = ? AND id != ?", method, req.Path, req.ID).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, response.BadRequest(fmt.Sprintf("接口 '%s %s' 已存在", method, req.Path))
	}

	group := "默认分组"
	if req.Group != nil {
		group = *req.Group
	}
	status := constant.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}

	updates := map[string]any{
		"name":   req.Name,
		"group":  group,
		"method": method,
		"path":   req.Path,
		"status": status,
	}
	if err := s.db.WithContext(ctx).Model(&record).Updates(updates).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s *APIService) Remove(ctx context.Context, id int) (bool, error) {
	var record model.API
	if err := s.db.WithContext(ctx).First(&record, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, response.NotFound("接口不存在")
		}
		return false, err
	}
	if err := s.db.WithContext(ctx).Delete(&record).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s *APIService) Detail(ctx context.Context, id int) (*dto.APIDetailResponse, error) {
	var record model.API
	if err := s.db.WithContext(ctx).First(&record, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NotFound("接口不存在")
		}
		return nil, err
	}
	resp := toAPIDetailResponse(record)
	return &resp, nil
}

func (s *APIService) ListPage(ctx context.Context, req *dto.APIListPageRequest) (*page.Result[dto.APIDetailResponse], error) {
	query := s.db.WithContext(ctx).Model(&model.API{})

	if req.Name != nil && *req.Name != "" {
		query = query.Where("name LIKE ?", "%"+*req.Name+"%")
	}
	if req.Group != nil && *req.Group != "" {
		query = query.Where("`group` LIKE ?", "%"+*req.Group+"%")
	}
	if req.Method != nil {
		cleaned := strings.ToUpper(strings.TrimSpace(*req.Method))
		if cleaned != "" {
			query = query.Where("method LIKE ?", "%"+cleaned+"%")
		}
	}
	if req.Path != nil && *req.Path != "" {
		query = query.Where("path LIKE ?", "%"+*req.Path+"%")
	}
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}

	return page.Paginate[model.API, dto.APIDetailResponse](
		query,
		req.Current,
		req.Size,
		toAPIDetailResponse,
	)
}

func (s *APIService) ListEnabled(ctx context.Context) ([]dto.APIDetailResponse, error) {
	var rows []model.API
	if err := s.db.WithContext(ctx).
		Where("status = ?", constant.StatusEnabled).
		Order("`group` ASC, path ASC, method ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	res := make([]dto.APIDetailResponse, 0, len(rows))
	for _, row := range rows {
		res = append(res, toAPIDetailResponse(row))
	}
	return res, nil
}
