package handler

import (
	"database/sql"
	"net/http"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
	"github.com/spf13/cast"
	"go.uber.org/zap"
)

type UserHandler struct {
	HandlerOption
}

func (h UserHandler) GetPermission(c echo.Context) (resp dto.HttpResponse) {
	actx, err := util.NewAppContext(c)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	res, err := h.Services.User.GetPermissions(actx, userID)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan akses pengguna", res)
	return
}

func (h UserHandler) GetPermissionGroup(c echo.Context) (resp dto.HttpResponse) {
	actx, err := util.NewAppContext(c)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	res, err := h.Services.User.GetPermissions(actx, userID)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan akses pengguna", res)
	return
}

func (h UserHandler) Profile(c echo.Context) (resp dto.HttpResponse) {
	actx, err := util.NewAppContext(c)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	var res dto.UserProfileResponse
	res, err = h.findByID(actx, userID)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan profil", res)
	return
}

func (h UserHandler) findByID(ctx echo.Context, userID uint) (resp dto.UserProfileResponse, err error) {
	user, err := h.Services.User.Profile(ctx, userID)
	if err != nil {
		return
	}

	resp = dto.UserProfileResponse{
		ID:       user.ID,
		FullName: user.FullName,
		Email:    user.Email,
		Status:   user.Status,
		Role: dto.RoleEmbed{
			ID:   user.Role.ID,
			Name: user.Role.Name,
			// RoleType: user.Role.RoleType,
		},
		CreatedAt: user.CreatedAt.Format(constant.FeDatetimeFormat),
		CreatedBy: dto.UserAct{
			ID:       user.UserCreate.ID,
			FullName: user.UserCreate.FullName,
		},
		UpdatedAt: user.UpdatedAt.Format(constant.FeDatetimeFormat),
		UpdatedBy: dto.UserAct{
			ID:       user.UserUpdate.ID,
			FullName: user.UserUpdate.FullName,
		},
		Username:    user.Username,
		PhoneNumber: user.PhoneNumber,
		EmployeeID:  user.EmployeeID,
	}

	return
}

func (h UserHandler) SetRole(c echo.Context) (resp dto.HttpResponse) {
	var err error
	ID := c.Param("ID")
	if ID == "" {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pengguna tidak valid"), nil)
		return
	}

	req := new(dto.SetUserRoleRequest)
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

	err = h.Services.User.UpdateRole(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui role pengguna", nil)
	return
}

func (h UserHandler) Create(c echo.Context) (resp dto.HttpResponse) {

	var err error
	req := new(dto.CreateUserRequest)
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

	err = h.Services.User.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil membuat pengguna", nil)
	return
}

func (h UserHandler) Update(c echo.Context) (resp dto.HttpResponse) {
	actx, err := util.NewAppContext(c)
	if err != nil {
		return
	}
	req := new(dto.UpdateUserRequest)
	if err = actx.Bind(req); err != nil {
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

	ID := c.Param("ID")
	if ID == "" {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pengguna tidak valid"), nil)
		return
	}

	userID := actx.GetUserID()
	user := model.User{
		FullName:    req.FullName,
		Email:       req.Email,
		UpdatedBy:   userID,
		Status:      req.Status,
		EmployeeID:  req.EmployeeID,
		PhoneNumber: req.PhoneNumber,
		RoleID:      req.RoleID,
		StoreID: sql.NullInt64{
			Valid: true,
			Int64: int64(req.StoreID),
		},
	}
	err = h.Services.User.Update(c, cast.ToUint(ID), user)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui pengguna", nil)
	return
}

func (h UserHandler) ChangePassword(c echo.Context) (resp dto.HttpResponse) {
	actx, err := util.NewAppContext(c)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	req := new(dto.ChangePasswordRequest)
	if err = actx.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind ChangePasswordRequest request",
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

	if req.NewPassword != req.ConfirmPassword {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("Kata sandi baru tidak cocok dengan konfirmasi kata sandi"), nil)
		return
	}

	err = h.Services.User.ChangePassword(actx, userID, req.OldPassword, req.NewPassword)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Ubah kata sandi berhasil", nil)
	return
}

func (h UserHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	ID := c.Param("ID")
	if ID == "" {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pengguna tidak valid"), nil)
		return
	}
	var res dto.UserProfileResponse
	res, err := h.findByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menemukan pengguna melalui ID", res)
	return
}

func (h UserHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.UserFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	users, count, err := h.Services.User.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.UserProfileResponse{}
	res := commons.PaginateResponse{
		List:  respData,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua pengguna", res)
		return
	}

	for _, data := range users {
		user := dto.UserProfileResponse{
			ID:       data.ID,
			FullName: data.FullName,
			Email:    data.Email,
			Status:   data.Status,
			Role: dto.RoleEmbed{
				ID:   data.Role.ID,
				Name: data.Role.Name,
				// RoleType: data.Role.RoleType,
			},
			CreatedAt: data.CreatedAt.Format(constant.FeDatetimeFormat),
			CreatedBy: dto.UserAct{
				// ID: data.UserCreate.ID,
				// FullName: data.UserCreate.FullName,
				ID:       1,
				FullName: "Super Admin",
			},
			UpdatedAt: data.UpdatedAt.Format(constant.FeDatetimeFormat),
			UpdatedBy: dto.UserAct{
				// 	ID:       data.UserUpdate.ID,
				// 	FullName: data.UserUpdate.FullName,
				ID:       1,
				FullName: "Super Admin",
			},
			Username:    data.Username,
			PhoneNumber: data.PhoneNumber,
			EmployeeID:  data.EmployeeID,
		}
		respData = append(respData, user)
	}

	res.List = respData
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua pengguna", res)
	return
}

func (h UserHandler) FindAll(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.UserFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	users, err := h.Services.User.FindAll(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.UserProfileResponse{}
	if len(users) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua pengguna", respData)
		return
	}

	for _, data := range users {
		user := dto.UserProfileResponse{
			ID:       data.ID,
			FullName: data.FullName,
			Email:    data.Email,
			Status:   data.Status,
			Role: dto.RoleEmbed{
				ID:   data.Role.ID,
				Name: data.Role.Name,
				// RoleType: data.Role.RoleType,
			},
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
			Username:    data.Username,
			PhoneNumber: data.PhoneNumber,
			EmployeeID:  data.EmployeeID,
		}
		// if data.Role.RoleType == constant.RoleTypeStore && data.Store != nil {
		// 	user.Store = dto.StoreEmbed{
		// 		ID:        data.Store.ID,
		// 		Name:      data.Store.Name,
		// 		StoreCode: data.Store.StoreCode,
		// 	}
		// }
		respData = append(respData, user)
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua pengguna", respData)
	return
}

func (h UserHandler) UpdateProfile(c echo.Context) (resp dto.HttpResponse) {
	actx, err := util.NewAppContext(c)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	req := new(dto.UpdateProfileRequest)
	if err = actx.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind ChangePasswordRequest request",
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

	err = h.Services.User.UpdateProfile(actx, userID, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	res, err := h.findByID(actx, userID)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Ubah profile pengguna berhasil", res)
	return
}
