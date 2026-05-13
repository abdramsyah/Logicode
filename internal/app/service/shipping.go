package service

import (
	"errors"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type IShippingService interface {
	Find(ctx echo.Context, filter *dto.ShippingFilter) (data []model.Shipping, err error)
	FindAll(ctx echo.Context, filter *dto.ShippingFilter) (data []model.Shipping, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.Shipping, err error)
	Create(ctx echo.Context, req *dto.CreateUpdateShippingRequest) (err error)
	Update(ctx echo.Context, ID uint, req *dto.CreateUpdateShippingRequest) (err error)
	Delete(ctx echo.Context, ID uint) (err error)
}

type ShippingService struct {
	opt Option
}

func NewShippingService(opt Option) IShippingService {
	return &ShippingService{
		opt: opt,
	}
}

func (s *ShippingService) Find(ctx echo.Context, filter *dto.ShippingFilter) (data []model.Shipping, err error) {
	data, err = s.opt.Repository.Shipping.FindShippings(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get all shipping",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menemukan data pengiriman")
	}
	return
}

func (s *ShippingService) FindAll(ctx echo.Context, filter *dto.ShippingFilter) (data []model.Shipping, err error) {
	data, err = s.opt.Repository.Shipping.FindAllShippings(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get all shipping",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menemukan data pengiriman")
	}
	return
}

func (s *ShippingService) FindByID(ctx echo.Context, ID uint) (data *model.Shipping, err error) {
	data, err = s.opt.Repository.Shipping.FindShippingByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get shipping by id",
			zap.Error(err),
			zap.Uint("shipping id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan pengiriman melalui ID")
		}
	}
	return
}

func (s *ShippingService) Create(ctx echo.Context, req *dto.CreateUpdateShippingRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	shipping := &model.Shipping{
		Code:        req.Code,
		Name:        req.Name,
		IsActive:    req.Status,
		Description: req.Description,
		CreatedBy:   userID,
		UpdatedBy:   userID,
	}

	err = s.opt.Repository.Shipping.CreateShipping(actx, shipping)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create shipping",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menambahkan pengiriman")
		return
	}
	return
}

func (s *ShippingService) Update(ctx echo.Context, ID uint, req *dto.CreateUpdateShippingRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Shipping.FindShippingByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	shipping := model.Shipping{
		Code:        req.Code,
		Name:        req.Name,
		IsActive:    req.Status,
		Description: req.Description,
		UpdatedBy:   userID,
	}

	err = s.opt.Repository.Shipping.UpdateShipping(actx, ID, shipping)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error shipping",
			zap.Error(err),
			zap.Uint("payment method id", ID),
		)
		err = util.ErrUnknownError("Gagal memperbaharui pengiriman")
		return
	}
	return
}

func (s *ShippingService) Delete(ctx echo.Context, ID uint) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Shipping.FindShippingByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	err = s.opt.Repository.Shipping.DeleteShipping(actx, ID, userID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete shipping",
			zap.Error(err),
			zap.Uint("shipping id", ID),
		)
		if errors.Is(err, util.ErrDataRelatedToOtherData()) {
			err = util.ErrRequestValidation(err.Error())
		} else {
			err = util.ErrUnknownError("Gagal menghapus pengiriman")
		}
	}
	return
}
