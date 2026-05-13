package repository

import (
	"github.com/labstack/echo/v4"
	"retail-pos-be/internal/app/model"
)

type IPermissionRepository interface {
	FindPermissions(ctx echo.Context) (permissions []model.Permission, err error)
	FindPermissionByID(ctx echo.Context, ID uint) (permission *model.Permission, err error)
}

type permissionRepository struct {
	opt Option
}

func NewPermissionRepository(opt Option) IPermissionRepository {
	return &permissionRepository{
		opt: opt,
	}
}

func (r *permissionRepository) FindPermissions(ctx echo.Context) (permissions []model.Permission, err error) {
	err = r.opt.DB.Preload("PermissionGroup").Order("id DESC").Find(&permissions).Error
	return
}

func (r *permissionRepository) FindPermissionByID(ctx echo.Context, ID uint) (permission *model.Permission, err error) {
	permission = &model.Permission{}
	err = r.opt.DB.First(permission, ID).Error
	return
}
