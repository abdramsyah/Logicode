package handler

import (
	"encoding/json"
	"net/http"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"
	"strconv"

	"github.com/casbin/casbin/v2"
	"github.com/labstack/echo/v4"
	"github.com/spf13/cast"
	"go.uber.org/zap"
)

type RoleHandler struct {
	HandlerOption
}

func (h RoleHandler) GetRolePermissions(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID role tidak valid"), nil)
		return
	}

	role := util.FormatRbacRole(cast.ToUint(ID))
	h.Options.Rbac.LoadPolicy()
	permissions, err := casbin.CasbinJsGetPermissionForUserOld(h.Options.Rbac, role)
	if err != nil {
		h.Options.Logger.Error("Failed Get Permission for FE", zap.Error(err))
		resp = dto.FailedHttpResponse(util.ErrUnknownError("Gagal mendapatkan akses role"), nil)
		return
	}

	var result map[string]interface{}
	err = json.Unmarshal(permissions, &result)
	if err != nil {
		h.Options.Logger.Error("Failed Get Permission for FE", zap.Error(err))
		resp = dto.FailedHttpResponse(util.ErrUnknownError("Gagal mendapatkan akses role"), nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan akses role", result)
	return
}

func (h RoleHandler) SetRolePermissions(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID role tidak valid"), nil)
		return
	}

	req := new(dto.UpdateRolePermissionsRequest)
	if err = c.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind request",
			zap.Error(err),
		)
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}

	//err = req.Validate()
	//if err != nil {
	//	resp = dto.FailedHttpResponse(util.ErrRequestValidation(err.Error()), nil)
	//	return
	//}

	err = h.Services.Role.SetPermissions(c, uint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menentukan hak akses role", nil)
	return
}

func (h RoleHandler) FindRoles(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.RoleFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	roles, err := h.Services.Role.FindRoles(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	roleResp := []dto.RoleResponse{}
	if len(roles) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua role", roleResp)
		return
	}

	description := ""
	for _, data := range roles {
		if data.Description.Valid {
			description = data.Description.String
		}
		roleResp = append(roleResp, dto.RoleResponse{
			ID:          data.ID,
			Name:        data.Name,
			Description: description,
			// RoleType:    data.RoleType,
			CreatedAt: data.CreatedAt.Format(constant.FeDatetimeFormat),
			CreatedBy: dto.UserAct{
				ID:       data.UserCreate.ID,
				FullName: data.UserCreate.FullName,
			},
			UpdatedAt: data.UpdatedAt.Format(constant.FeDatetimeFormat),
			UpdatedBy: dto.UserAct{
				ID:       data.UserUpdate.ID,
				FullName: data.UserUpdate.FullName,
			},
		})
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua role", roleResp)
	return
}

func (h RoleHandler) FindRoleByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID role tidak valid"), nil)
		return
	}

	role, err := h.Services.Role.FindRoleByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	roleResp := dto.RoleResponse{}
	description := ""
	if role.Description.Valid {
		description = role.Description.String
	}
	roleResp.ID = role.ID
	roleResp.Name = role.Name
	roleResp.Description = description
	// roleResp.RoleType = role.RoleType
	roleResp.CreatedAt = role.CreatedAt.Format(constant.FeDatetimeFormat)
	roleResp.CreatedBy = dto.UserAct{
		ID:       role.UserCreate.ID,
		FullName: role.UserCreate.FullName,
	}
	roleResp.UpdatedAt = role.UpdatedAt.Format(constant.FeDatetimeFormat)
	roleResp.UpdatedBy = dto.UserAct{
		ID:       role.UserUpdate.ID,
		FullName: role.UserUpdate.FullName,
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan role", roleResp)
	return
}

func (h RoleHandler) CreateRole(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateRoleRequest)
	if err = c.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind request",
			zap.Error(err),
		)
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}

	err = req.Validate()
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation(err.Error()), nil)
		return
	}

	err = h.Services.Role.CreateRole(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "berhasil membuat role", nil)
	return
}

func (h RoleHandler) UpdateRole(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateRoleRequest)
	if err = c.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind request",
			zap.Error(err),
		)
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}

	err = req.Validate()
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation(err.Error()), nil)
		return
	}

	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID role tidak valid"), nil)
		return
	}

	err = h.Services.Role.UpdateRole(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui role", nil)
	return
}

func (h RoleHandler) DeleteRole(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID role tidak valid"), nil)
		return
	}

	err = h.Services.Role.DeleteRole(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menghapus role", nil)
	return
}
