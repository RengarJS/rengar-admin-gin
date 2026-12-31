package page

import "gorm.io/gorm"

// Result 通用分页响应结构
type Result[T any] struct {
	Current int   `json:"current"`
	Size    int   `json:"size"`
	Total   int64 `json:"total"`
	Pages   int64 `json:"pages"`
	Records []T   `json:"records"`
}

// Paginate 通用 GORM 分页查询（按 id ASC 排序，records 永不为 nil）
func Paginate[M any, R any](
	query *gorm.DB,
	current int,
	size int,
	convert func(M) R,
) (*Result[R], error) {
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (current - 1) * size
	var rows []M
	if err := query.Order("id ASC").Offset(offset).Limit(size).Find(&rows).Error; err != nil {
		return nil, err
	}

	records := make([]R, 0, len(rows))
	for _, row := range rows {
		records = append(records, convert(row))
	}

	pages := (total + int64(size) - 1) / int64(size)

	return &Result[R]{
		Current: current,
		Size:    size,
		Total:   total,
		Pages:   pages,
		Records: records,
	}, nil
}
