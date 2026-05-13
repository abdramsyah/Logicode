package service

import (
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
)

type IPermissionGroupService interface {
	FindPermissionGroups(ctx echo.Context) (groups []model.PermissionGroup, err error)
}

type permissionGroupService struct {
	opt Option
}

func NewPermissionGroupService(opt Option) IPermissionGroupService {
	return &permissionGroupService{
		opt: opt,
	}
}

func (s *permissionGroupService) FindPermissionGroups(ctx echo.Context) (groups []model.PermissionGroup, err error) {
	groups, err = s.opt.Repository.PermissionGroup.FindPermissionGroups(ctx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get All Permission Groups",
			zap.Error(err),
		)
		err = util.ErrFailedFetchData()
	}
	return
}
