package repository

import (
	"github.com/labstack/echo/v4"
	"retail-pos-be/internal/app/model"
)

type IPermissionGroupRepository interface {
	FindPermissionGroups(ctx echo.Context) (permissionGroups []model.PermissionGroup, err error)
	FindPermissionGroupByID(ctx echo.Context, ID uint) (group *model.PermissionGroup, err error)
}

type permissionGroupRepository struct {
	opt Option
}

func NewPermissionGroupRepository(opt Option) IPermissionGroupRepository {
	return &permissionGroupRepository{
		opt: opt,
	}
}

func (r *permissionGroupRepository) FindPermissionGroups(ctx echo.Context) (permissionGroups []model.PermissionGroup, err error) {
	err = r.opt.DB.Preload("Permissions").Order("id DESC").Find(&permissionGroups).Error
	return
}

func (r *permissionGroupRepository) FindPermissionGroupByID(ctx echo.Context, ID uint) (group *model.PermissionGroup, err error) {
	group = &model.PermissionGroup{}
	err = r.opt.DB.First(group, ID).Error
	return
}
