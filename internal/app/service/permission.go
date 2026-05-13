package service

import (
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
)

type IPermissionService interface {
	FindPermissions(ctx echo.Context) (permissions []model.Permission, err error)
}

type permissionService struct {
	opt Option
}

func NewPermissionService(opt Option) IPermissionService {
	return &permissionService{
		opt: opt,
	}
}

func (s *permissionService) FindPermissions(ctx echo.Context) (permissions []model.Permission, err error) {
	permissions, err = s.opt.Repository.Permission.FindPermissions(ctx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get All Permissions",
			zap.Error(err),
		)
		err = util.ErrFailedFetchData()
	}
	return
}
