package initcmd

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"rengari-admin-gin/internal/constant"
	"rengari-admin-gin/internal/model"
	"rengari-admin-gin/internal/router"

	"gorm.io/gorm"
)

type apiPair struct {
	method string
	path   string
}

// SyncAPI 按 (method, path) 幂等增量同步受控接口到 apis 表，保留既有 ID 与启停状态
func SyncAPI(ctx context.Context, db *gorm.DB, routes []router.RouteMeta) error {
	discoveredMap := make(map[apiPair]router.RouteMeta, len(routes))
	for _, r := range routes {
		key := apiPair{method: strings.ToUpper(r.Method), path: r.Path}
		discoveredMap[key] = router.RouteMeta{
			Name:   r.Name,
			Group:  r.Group,
			Method: key.method,
			Path:   r.Path,
		}
	}

	var existingRows []model.API
	if err := db.WithContext(ctx).Find(&existingRows).Error; err != nil {
		return err
	}

	existingMap := make(map[apiPair]model.API, len(existingRows))
	for _, row := range existingRows {
		existingMap[apiPair{method: strings.ToUpper(row.Method), path: row.Path}] = row
	}

	createdCount := 0
	updatedCount := 0
	staleItems := make([]apiPair, 0)

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, r := range routes {
			key := apiPair{method: strings.ToUpper(r.Method), path: r.Path}
			existing, ok := existingMap[key]
			if !ok {
				record := model.API{
					Name:   r.Name,
					Group:  r.Group,
					Method: key.method,
					Path:   r.Path,
					Status: constant.StatusEnabled,
				}
				if err := tx.Create(&record).Error; err != nil {
					return err
				}
				createdCount++
				continue
			}

			updates := map[string]any{}
			if existing.Name != r.Name {
				updates["name"] = r.Name
			}
			if existing.Group != r.Group {
				updates["group"] = r.Group
			}
			if existing.Method != key.method {
				updates["method"] = key.method
			}
			if len(updates) > 0 {
				if err := tx.Model(&existing).Updates(updates).Error; err != nil {
					return err
				}
				updatedCount++
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	for key := range existingMap {
		if _, ok := discoveredMap[key]; !ok {
			staleItems = append(staleItems, key)
		}
	}
	sort.Slice(staleItems, func(i, j int) bool {
		if staleItems[i].method != staleItems[j].method {
			return staleItems[i].method < staleItems[j].method
		}
		return staleItems[i].path < staleItems[j].path
	})

	fmt.Printf(
		"接口增量同步完成：扫描 %d 个受控接口，新增 %d 条，更新 %d 条，保留既有记录 ID 与状态。\n",
		len(routes), createdCount, updatedCount,
	)
	if len(staleItems) > 0 {
		fmt.Printf("⚠️ 检测到 %d 条数据库接口在当前路由中已不存在（未自动删除，请按需人工清理）：\n", len(staleItems))
		for _, item := range staleItems {
			fmt.Printf("   - %s %s\n", item.method, item.path)
		}
	}

	return nil
}
