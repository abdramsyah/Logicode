package repository

import (
	"database/sql"
	"github.com/labstack/echo/v4"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
)

type IRoleRepository interface {
	FindRoles(ctx echo.Context, filter *dto.RoleFilter) (roles []model.Role, err error)
	FindRoleByID(ctx echo.Context, ID uint) (role *model.Role, err error)
	CreateRole(ctx echo.Context, role *model.Role) (err error)
	UpdateRole(ctx echo.Context, ID uint, role model.Role) (err error)
	DeleteRole(ctx echo.Context, ID uint, userID uint) (err error)
}

type roleRepository struct {
	opt Option
}

func NewRoleRepository(opt Option) IRoleRepository {
	return &roleRepository{
		opt: opt,
	}
}

func (r *roleRepository) FindRoles(ctx echo.Context, filter *dto.RoleFilter) (roles []model.Role, err error) {
	db := r.opt.DB
	if filter.Name != nil {
		db = db.Where("LOWER(name) like LOWER(?)", "%"+*filter.Name+"%")
	}
	err = db.Preload("UserCreate").
		Preload("UserUpdate").
		Order("id DESC").Find(&roles).Error
	return
}

func (r *roleRepository) FindRoleByID(ctx echo.Context, ID uint) (role *model.Role, err error) {
	role = &model.Role{}
	err = r.opt.DB.Preload("UserCreate").
		Preload("UserUpdate").First(role, ID).Error
	return
}

func (r *roleRepository) CreateRole(ctx echo.Context, role *model.Role) (err error) {
	err = r.opt.DB.Create(role).Error
	return
}

func (r *roleRepository) UpdateRole(ctx echo.Context, ID uint, role model.Role) (err error) {
	err = r.opt.DB.Where("id = ?", ID).Updates(role).Error
	return
}

func (r *roleRepository) DeleteRole(ctx echo.Context, ID uint, userID uint) (err error) {
	role := &model.Role{}
	role.ID = ID
	role.DeletedBy = sql.NullInt64{
		Valid: true,
		Int64: int64(userID),
	}
	err = r.opt.DB.Delete(role, ID).Error
	return
}
