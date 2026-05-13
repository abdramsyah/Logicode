package service

import (
	"database/sql"
	"errors"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type IPaymentMethodService interface {
	Find(ctx echo.Context, filter *dto.PaymentMethodFilter) (data []model.PaymentMethod, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.PaymentMethod, err error)
	Create(ctx echo.Context, req *dto.CreateUpdatePaymentMethodRequest) (err error)
	Update(ctx echo.Context, ID uint, req *dto.CreateUpdatePaymentMethodRequest) (err error)
	Delete(ctx echo.Context, ID uint) (err error)
	FindForTransaction(ctx echo.Context) (resp dto.PaymentMethodForTransactionResponse, err error)
}

type paymentMethodService struct {
	opt Option
}

func NewPaymentMethodService(opt Option) IPaymentMethodService {
	return &paymentMethodService{
		opt: opt,
	}
}

func (s *paymentMethodService) Find(ctx echo.Context, filter *dto.PaymentMethodFilter) (data []model.PaymentMethod, err error) {
	data, err = s.opt.Repository.PaymentMethod.FindPaymentMethods(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get all payment methods",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menemukan data metode pembayaran")
	}
	return
}

func (s *paymentMethodService) FindByID(ctx echo.Context, ID uint) (data *model.PaymentMethod, err error) {
	data, err = s.opt.Repository.PaymentMethod.FindPaymentMethodByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get payment method by id",
			zap.Error(err),
			zap.Uint("payment method id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan metode pembayaran melalui ID")
		}
	}
	return
}

func (s *paymentMethodService) Create(ctx echo.Context, req *dto.CreateUpdatePaymentMethodRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	payment_method := &model.PaymentMethod{
		Code:      req.Code,
		Name:      req.Name,
		Status:    req.Status,
		CreatedBy: userID,
		UpdatedBy: userID,
	}
	if req.Description != nil {
		payment_method.Description = sql.NullString{
			Valid:  true,
			String: *req.Description,
		}
	}
	err = s.opt.Repository.PaymentMethod.CreatePaymentMethod(actx, payment_method)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create payment_method",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menambahkan metode pembayaran")
		return
	}
	return
}

func (s *paymentMethodService) Update(ctx echo.Context, ID uint, req *dto.CreateUpdatePaymentMethodRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.PaymentMethod.FindPaymentMethodByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	payment_method := model.PaymentMethod{
		Code:      req.Code,
		Name:      req.Name,
		Status:    req.Status,
		UpdatedBy: userID,
	}
	if req.Description != nil {
		payment_method.Description = sql.NullString{
			Valid:  true,
			String: *req.Description,
		}
	}
	err = s.opt.Repository.PaymentMethod.UpdatePaymentMethod(actx, ID, payment_method)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update payment method",
			zap.Error(err),
			zap.Uint("payment method id", ID),
		)
		err = util.ErrUnknownError("Gagal memperbaharui metode pembayaran")
		return
	}
	return
}

func (s *paymentMethodService) Delete(ctx echo.Context, ID uint) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.PaymentMethod.FindPaymentMethodByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	err = s.opt.Repository.PaymentMethod.DeletePaymentMethod(actx, ID, userID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete payment method",
			zap.Error(err),
			zap.Uint("payment method id", ID),
		)
		if errors.Is(err, util.ErrDataRelatedToOtherData()) {
			err = util.ErrRequestValidation(err.Error())
		} else {
			err = util.ErrUnknownError("Gagal menghapus metode pembayaran")
		}
	}
	return
}

func (s *paymentMethodService) FindForTransaction(ctx echo.Context) (resp dto.PaymentMethodForTransactionResponse, err error) {
	paymentMethodFilter := new(dto.PaymentMethodFilter)
	paymentMethodStatus := constant.PaymentMethodStatusActive
	paymentMethodFilter.Status = &paymentMethodStatus
	paymentMethods, err := s.opt.Repository.PaymentMethod.FindPaymentMethods(ctx, paymentMethodFilter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get payment methods",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}

	var data []dto.PaymentMethodForTransactionData
	for _, pMethod := range paymentMethods {
		paymentMethodEmbed := dto.PaymentMethodEmbed{
			ID:   pMethod.ID,
			Code: pMethod.Code,
			Name: pMethod.Name,
		}
		providerMerchantsEmbed := []dto.ProviderMerchantEmbed{}
		// for _, pMerchant := range pMethod.ProviderMerchants {
		// 	providerMerchantName := pMerchant.Name
		// 	// if pMerchant.QRISSupport && pMerchant.QRISType != nil {
		// 	// 	providerMerchantName = pMerchant.Name + " - " + strings.ToUpper(pMerchant.QRISType.String)
		// 	// }
		// 	providerMerchantsEmbed = append(providerMerchantsEmbed, dto.ProviderMerchantEmbed{
		// 		ID:   pMerchant.ID,
		// 		Code: pMerchant.Code,
		// 		Name: providerMerchantName,
		// 	})
		// }
		data = append(data, dto.PaymentMethodForTransactionData{
			paymentMethodEmbed,
			providerMerchantsEmbed,
		})
	}
	resp.Data = data
	return
}
