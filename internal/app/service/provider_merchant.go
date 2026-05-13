package service

import (
	"errors"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"sync"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type IProviderMerchantService interface {
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProviderMerchantFilter) (providerMerchants []model.ProviderMerchants, count int64, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.ProviderMerchants, err error)
	Create(ctx echo.Context, req *dto.CreateUpdateProviderMerchantRequest) (err error)
	Update(ctx echo.Context, ID uint, req *dto.CreateUpdateProviderMerchantRequest) (err error)
	Delete(ctx echo.Context, ID uint) (err error)
}

type providerMerchantService struct {
	opt Option
}

func NewProviderMerchantService(opt Option) IProviderMerchantService {
	return &providerMerchantService{
		opt: opt,
	}
}

func (s *providerMerchantService) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProviderMerchantFilter) (providerMerchants []model.ProviderMerchants, count int64, err error) {
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.ProviderMerchant.CountProviderMerchants(ctx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get provider merchant count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		providerMerchants, err = s.opt.Repository.ProviderMerchant.FindProviderMerchants(ctx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get all provider merchants",
				zap.Error(err),
			)
			err = util.ErrFailedFetchData()
			c <- err
		}
	}()

	for errChan := range c {
		if errChan != nil {
			err = errChan
			return
		}
	}

	return
}

func (s *providerMerchantService) FindByID(ctx echo.Context, ID uint) (data *model.ProviderMerchants, err error) {
	data, err = s.opt.Repository.ProviderMerchant.FindByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get provider merchant by id",
			zap.Error(err),
			zap.Uint("provider merchant id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan provider merchant melalui ID")
		}
	}
	return
}

func (s *providerMerchantService) Create(ctx echo.Context, req *dto.CreateUpdateProviderMerchantRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	// paymentCode, err := s.opt.Repository.PaymentMethod.FindPaymentMethodByID(ctx, req.PaymentMethodID)
	// if err != nil {
	// 	if errors.Is(err, gorm.ErrRecordNotFound) {
	// 		err = util.ErrRequestValidation("Metode pembayaran tidak ditemukan")
	// 	} else {
	// 		err = util.ErrInternalServerError()
	// 	}
	// 	return
	// }
	// var qrisSupport bool
	// if paymentCode.Name == "QRIS" {
	// qrisSupport = true
	// }
	userID := actx.GetUserID()
	providerMerchant := &model.ProviderMerchants{
		Name: req.Name,
		Code: req.Code,
		// Nns:                         req.Nns,
		// GloballyUniqueIdentifier:    req.GloballyUniqueIdentifier,
		// MerchantCriteria:            req.MerchantCriteria,
		// Mid:                         req.Mid,
		// GloballyUniqueIdentifierGpn: req.GloballyUniqueIdentifierGpn,
		// NmidGpn:                     req.NmidGpn,
		// MerchantCriteriaGpn:         req.MerchantCriteriaGpn,
		// MerchantCategoryCode:        req.MerchantCategoryCode,
		// MerchantName:                req.MerchantName,
		// MerchantCity:                req.MerchantCity,
		// PostalCode:                  req.PostalCode,
		IsDefault: req.IsDefault,
		// QRISSupport:                 qrisSupport,
		Status:    req.Status,
		CreatedBy: userID,
		UpdatedBy: userID,
		// PaymentMethodID:             req.PaymentMethodID,
		//TODO
		//AdditionalData:              req.AdditionalData,
	}
	// if req.QRISType != "" {
	// 	providerMerchant.QRISType = &sql.NullString{
	// 		Valid:  true,
	// 		String: req.QRISType,
	// 	}
	// }

	// if *providerMerchant.IsDefault {
	// 	err = s.opt.Repository.ProviderMerchant.SetUndefaultProviderMerchant(actx, req.PaymentMethodID)
	// 	if err != nil {
	// 		if errors.Is(err, gorm.ErrRecordNotFound) {
	// 			err = util.ErrFailedUpdateData()
	// 		} else {
	// 			err = util.ErrInternalServerError()
	// 		}
	// 		return
	// 	}
	// }

	err = s.opt.Repository.ProviderMerchant.CreateProviderMerchant(actx, providerMerchant)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create provider merchant",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menambahkan provider merchant")
		return
	}
	return
}

func (s *providerMerchantService) Update(ctx echo.Context, ID uint, req *dto.CreateUpdateProviderMerchantRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	userID := actx.GetUserID()
	// data, err := s.opt.Repository.ProviderMerchant.FindByID(actx, ID)
	// if err != nil {
	// 	if errors.Is(err, gorm.ErrRecordNotFound) {
	// 		err = util.ErrDataNotFound()
	// 	} else {
	// 		err = util.ErrInternalServerError()
	// 	}
	// 	return
	// }
	// paymentMethod, err := s.opt.Repository.PaymentMethod.FindPaymentMethodByID(ctx, req.PaymentMethodID)
	// if err != nil {
	// 	if errors.Is(err, gorm.ErrRecordNotFound) {
	// 		err = util.ErrRequestValidation("Metode pembayaran tidak ditemukan")
	// 	} else {
	// 		err = util.ErrInternalServerError()
	// 	}
	// 	return
	// }
	// var qrisSupport bool
	// if paymentMethod.Name == "QRIS" {
	// 	qrisSupport = true
	// }

	providerMerchant := model.ProviderMerchants{
		Name: req.Name,
		Code: req.Code,
		// Nns:                         req.Nns,
		// GloballyUniqueIdentifier:    req.GloballyUniqueIdentifier,
		// MerchantCriteria:            req.MerchantCriteria,
		// Mid:                         req.Mid,
		// GloballyUniqueIdentifierGpn: req.GloballyUniqueIdentifierGpn,
		// NmidGpn:                     req.NmidGpn,
		// MerchantCriteriaGpn:         req.MerchantCriteriaGpn,
		// MerchantCategoryCode:        req.MerchantCategoryCode,
		// MerchantName:                req.MerchantName,
		// MerchantCity:                req.MerchantCity,
		// PostalCode:                  req.PostalCode,
		IsDefault: req.IsDefault,
		// QRISSupport:                 qrisSupport,
		Status:    req.Status,
		// CreatedBy: userID,
		UpdatedBy: userID,
		// PaymentMethodID:             paymentMethod.ID,
		//TODO
		//AdditionalData:              req.AdditionalData,
	}
	// if req.QRISType != "" {
	// 	providerMerchant.QRISType = &sql.NullString{
	// 		Valid:  true,
	// 		String: req.QRISType,
	// 	}
	// } else {
	// 	providerMerchant.QRISType = &sql.NullString{}
	// }

	// if *providerMerchant.IsDefault != *data.IsDefault && *providerMerchant.IsDefault {
	// 	err = s.opt.Repository.ProviderMerchant.SetUndefaultProviderMerchant(actx, req.PaymentMethodID)
	// 	if err != nil {
	// 		if errors.Is(err, gorm.ErrRecordNotFound) {
	// 			err = util.ErrFailedUpdateData()
	// 		} else {
	// 			err = util.ErrInternalServerError()
	// 		}
	// 		return
	// 	}
	// }

	err = s.opt.Repository.ProviderMerchant.UpdateProviderMerchant(actx, ID, providerMerchant)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update provider merchant",
			zap.Error(err),
			zap.Uint("provider merchant id", ID),
		)
		err = util.ErrUnknownError("Gagal memperbaharui provider merchant")
		return
	}
	return
}

func (s *providerMerchantService) Delete(ctx echo.Context, ID uint) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	userID := actx.GetUserID()
	data, err := s.opt.Repository.ProviderMerchant.FindByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	if data.Status == constant.ProviderMerchantActive {
		err = util.ErrDeletionFailedProviderMerchantAktif()
		return
	}

	err = s.opt.Repository.ProviderMerchant.DeleteProviderMerchant(actx, ID, userID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete provider merchant",
			zap.Error(err),
			zap.Uint("provider merchant id", ID),
		)
		if errors.Is(err, util.ErrDataRelatedToOtherData()) {
			err = util.ErrRequestValidation(err.Error())
		} else {
			err = util.ErrUnknownError("Gagal menghapus provider merchant")
		}
	}
	return
}
