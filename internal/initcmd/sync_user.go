package initcmd

import (
	"context"
	"errors"
	"fmt"

	"rengari-admin-gin/internal/constant"
	"rengari-admin-gin/internal/model"
	"rengari-admin-gin/internal/pkg/password"

	"gorm.io/gorm"
)

// SyncUser 幂等创建默认超级管理员角色与账号（admin / admin@2027）
func SyncUser(ctx context.Context, db *gorm.DB) error {
	var adminRole model.Role
	err := db.WithContext(ctx).Where("is_admin = ?", true).First(&adminRole).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fmt.Println("创建超级管理员角色...")
		adminRole = model.Role{
			Name:    "超级管理员",
			Status:  constant.StatusEnabled,
			Sort:    1,
			IsAdmin: true,
		}
		if err := db.WithContext(ctx).Create(&adminRole).Error; err != nil {
			return err
		}
		fmt.Printf("超级管理员角色创建成功，ID: %d\n", adminRole.ID)
	} else if err != nil {
		return err
	} else {
		fmt.Printf("超级管理员角色已存在，ID: %d\n", adminRole.ID)
	}

	var adminUser model.User
	err = db.WithContext(ctx).Where("username = ?", "admin").First(&adminUser).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fmt.Println("创建管理员用户...")
		hashed, err := password.Hash("admin@2027")
		if err != nil {
			return err
		}
		adminUser = model.User{
			Username: "admin",
			Password: hashed,
			Status:   constant.StatusEnabled,
		}
		if err := db.WithContext(ctx).Create(&adminUser).Error; err != nil {
			return err
		}
		fmt.Printf("管理员用户创建成功，ID: %d\n", adminUser.ID)
	} else if err != nil {
		return err
	} else {
		fmt.Printf("管理员用户已存在，ID: %d\n", adminUser.ID)
	}

	var userRole model.UserRole
	err = db.WithContext(ctx).
		Where("user_id = ? AND role_id = ?", adminUser.ID, adminRole.ID).
		First(&userRole).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fmt.Println("关联用户到管理员角色...")
		userRole = model.UserRole{
			UserID: adminUser.ID,
			RoleID: adminRole.ID,
		}
		if err := db.WithContext(ctx).Create(&userRole).Error; err != nil {
			return err
		}
		fmt.Println("用户与管理员角色关联成功")
	} else if err != nil {
		return err
	} else {
		fmt.Println("用户已关联到管理员角色")
	}

	fmt.Println("初始化完成！")
	fmt.Println("管理员账号: admin")
	fmt.Println("管理员密码: admin@2027")
	return nil
}
