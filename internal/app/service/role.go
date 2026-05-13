package service

import (
	"database/sql"
	"errors"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"strconv"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type IRoleService interface {
	FindRoles(ctx echo.Context, filter *dto.RoleFilter) (roles []model.Role, err error)
	FindRoleByID(ctx echo.Context, roleID uint) (role *model.Role, err error)
	CreateRole(ctx echo.Context, req *dto.CreateUpdateRoleRequest) (err error)
	UpdateRole(ctx echo.Context, ID uint, req *dto.CreateUpdateRoleRequest) (err error)
	DeleteRole(ctx echo.Context, ID uint) (err error)
	SetPermissions(ctx echo.Context, roleID uint, permissions *dto.UpdateRolePermissionsRequest) (err error)
}

type roleService struct {
	opt Option
}

func NewRoleService(opt Option) IRoleService {
	return &roleService{
		opt: opt,
	}
}

func (s *roleService) FindRoles(ctx echo.Context, filter *dto.RoleFilter) (roles []model.Role, err error) {
	roles, err = s.opt.Repository.Role.FindRoles(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get All Roles",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menemukan data role")
	}
	return
}

func (s *roleService) FindRoleByID(ctx echo.Context, roleID uint) (role *model.Role, err error) {
	role, err = s.opt.Repository.Role.FindRoleByID(ctx, roleID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get Role By ID",
			zap.Error(err),
			zap.Uint("Role ID", roleID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan role melalui ID")
		}
	}
	return
}

func (s *roleService) CreateRole(ctx echo.Context, req *dto.CreateUpdateRoleRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	role := &model.Role{
		Name:      req.Name,
		CreatedBy: userID,
		UpdatedBy: userID,
	}
	if req.Description != nil {
		role.Description = sql.NullString{
			Valid:  true,
			String: *req.Description,
		}
	}
	err = s.opt.Repository.Role.CreateRole(actx, role)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error Create Role",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menambahkan role")
		return
	}
	return
}

func (s *roleService) UpdateRole(ctx echo.Context, ID uint, req *dto.CreateUpdateRoleRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Role.FindRoleByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	role := model.Role{
		Name:      req.Name,
		UpdatedBy: userID,
	}
	if req.Description != nil {
		role.Description = sql.NullString{
			Valid:  true,
			String: *req.Description,
		}
	}
	err = s.opt.Repository.Role.UpdateRole(actx, ID, role)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error Update Role",
			zap.Error(err),
			zap.Uint("Role ID", ID),
		)
		err = util.ErrUnknownError("Gagal memperbaharui role")
		return
	}
	return
}

func (s *roleService) DeleteRole(ctx echo.Context, ID uint) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Role.FindRoleByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	err = s.opt.Repository.Role.DeleteRole(actx, ID, userID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error Delete Role",
			zap.Error(err),
			zap.Uint("Role ID", ID),
		)
		if errors.Is(err, util.ErrDataRelatedToOtherData()) {
			err = util.ErrRequestValidation(err.Error())
		} else {
			err = util.ErrUnknownError("Gagal menghapus role")
		}
	}
	return
}

func (s *roleService) SetPermissions(ctx echo.Context, roleID uint, permissions *dto.UpdateRolePermissionsRequest) (err error) {
	_, err = s.opt.Repository.Role.FindRoleByID(ctx, roleID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error Find Permission Group",
			zap.Error(err),
			zap.Uint("Role ID", roleID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	_, err = s.opt.Options.Rbac.DeletePermissionsForUser(util.FormatRbacRole(roleID))
	if err != nil {
		err = util.ErrInternalServerError()
		return
	}

	// Enable set no permissions for role
	if len(permissions.Permissions) == 0 {
		return
	}

	var success uint
	for _, p := range permissions.Permissions {
		_, errFindGroup := s.opt.Repository.PermissionGroup.FindPermissionGroupByID(ctx, uint(p.PermissionGroupID))
		if errFindGroup != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error Find Permission Group",
				zap.Error(errFindGroup),
				zap.Int("Permission Group ID", p.PermissionGroupID),
			)
			continue
		}
		_, errFindPermission := s.opt.Repository.Permission.FindPermissionByID(ctx, uint(p.PermissionID))
		if errFindPermission != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error Find Permission",
				zap.Error(errFindPermission),
				zap.Int("Permission ID", p.PermissionID),
			)
			continue
		}
		groupID := strconv.Itoa(p.PermissionGroupID)
		permissionID := strconv.Itoa(p.PermissionID)
		_, err = s.opt.Options.Rbac.AddPermissionForUser(util.FormatRbacRole(roleID), groupID, permissionID)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error Set Role Permission",
				zap.Error(err),
				zap.Uint("Role ID", roleID),
			)
			continue
		}
		success++
	}

	if success == 0 {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error Set Permission Data")
		err = util.ErrUnknownError("Gagal menentukan hak akses role")
	}
	return
}
