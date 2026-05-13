package service

import (
	"errors"
	"fmt"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ISalesService interface {
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.SalesFilter) (data []model.Sales, count int64, err error)
	FindAll(ctx echo.Context, filter *dto.SalesFilter) (data []model.Sales, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.Sales, err error)
	Create(ctx echo.Context, req *dto.CreateUpdateSalesRequest) (err error)
	Update(ctx echo.Context, ID uint, req *dto.CreateUpdateSalesRequest) (err error)
	Delete(ctx echo.Context, ID uint) (err error)
	FindForTransaction(ctx echo.Context) (resp dto.PaymentMethodForTransactionResponse, err error)
}

type SalesService struct {
	opt Option
}

func NewSalesService(opt Option) ISalesService {
	return &SalesService{
		opt: opt,
	}
}

func (s *SalesService) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.SalesFilter) (data []model.Sales, count int64, err error) {
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.Sales.Count(ctx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get Sales count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.Sales.Find(ctx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get Sales",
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

func (s *SalesService) FindAll(ctx echo.Context, filter *dto.SalesFilter) (data []model.Sales, err error) {
	data, err = s.opt.Repository.Sales.FindSales(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get all sales",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menemukan data sales")
	}
	return
}

func (s *SalesService) FindByID(ctx echo.Context, ID uint) (data *model.Sales, err error) {
	data, err = s.opt.Repository.Sales.FindSalesByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get sales by id",
			zap.Error(err),
			zap.Uint("sales id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan sales melalui ID")
		}
	}
	return
}

func (s *SalesService) Create(ctx echo.Context, req *dto.CreateUpdateSalesRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	date, err := time.Parse("02-01-2006", req.StartWorking)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	userID := actx.GetUserID()
	sales := &model.Sales{
		Code:         req.Code,
		Name:         req.Name,
		Nik:          req.Nik,
		NPWP:         req.NPWP,
		Alamat:       req.Alamat,
		Telp:         req.Telp,
		Divisi:       req.Divisi,
		NoRekening:   req.NoRekening,
		BankName:     req.BankName,
		StartWorking: date,
		CreatedBy:    userID,
	}

	err = s.opt.Repository.Sales.CreateSales(actx, sales)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create sales",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menambahkan sales")
		return
	}
	return
}

func (s *SalesService) Update(ctx echo.Context, ID uint, req *dto.CreateUpdateSalesRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Sales.FindSalesByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	date, err := time.Parse("02-01-2006", req.StartWorking)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	sales := model.Sales{
		Code:         req.Code,
		Name:         req.Name,
		Nik:          req.Nik,
		NPWP:         req.NPWP,
		Alamat:       req.Alamat,
		Telp:         req.Telp,
		Divisi:       req.Divisi,
		NoRekening:   req.NoRekening,
		BankName:     req.BankName,
		StartWorking: date,
		CreatedBy:    userID,
		UpdatedBy:    userID,
	}

	err = s.opt.Repository.Sales.UpdateSales(actx, ID, sales)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update sales",
			zap.Error(err),
			zap.Uint("sales id", ID),
		)
		err = util.ErrUnknownError("Gagal memperbaharui sales")
		return
	}
	return
}

func (s *SalesService) Delete(ctx echo.Context, ID uint) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Sales.FindSalesByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	err = s.opt.Repository.Sales.DeleteSales(actx, ID, userID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete sales",
			zap.Error(err),
			zap.Uint("sales id", ID),
		)
		if errors.Is(err, util.ErrDataRelatedToOtherData()) {
			err = util.ErrRequestValidation(err.Error())
		} else {
			err = util.ErrUnknownError("Gagal menghapus sales")
		}
	}
	return
}

func (s *SalesService) FindForTransaction(ctx echo.Context) (resp dto.PaymentMethodForTransactionResponse, err error) {
	// paymentMethodFilter := new(dto.PaymentMethodFilter)
	// paymentMethodStatus := constant.PaymentMethodStatusActive
	// paymentMethodFilter.Status = &paymentMethodStatus
	// paymentMethods, err := s.opt.Repository.Sales.FindCustomers(ctx, paymentMethodFilter)
	// if err != nil {
	// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get suppliers",
	// 		zap.Error(err),
	// 	)
	// 	err = util.ErrInternalServerError()
	// 	return
	// }

	// var data []dto.PaymentMethodForTransactionData
	// for _, pMethod := range paymentMethods {
	// 	paymentMethodEmbed := dto.PaymentMethodEmbed{
	// 		ID:   pMethod.ID,
	// 		Code: pMethod.Code,
	// 		Name: pMethod.Name,
	// 	}
	// 	providerMerchantsEmbed := []dto.ProviderMerchantEmbed{}
	// 	for _, pMerchant := range pMethod.ProviderMerchants {
	// 		providerMerchantName := pMerchant.Name
	// 		if pMerchant.QRISSupport && pMerchant.QRISType != nil {
	// 			providerMerchantName = pMerchant.Name + " - " + strings.ToUpper(pMerchant.QRISType.String)
	// 		}
	// 		providerMerchantsEmbed = append(providerMerchantsEmbed, dto.ProviderMerchantEmbed{
	// 			ID:   pMerchant.ID,
	// 			Code: pMerchant.Code,
	// 			Name: providerMerchantName,
	// 		})
	// 	}
	// 	data = append(data, dto.PaymentMethodForTransactionData{
	// 		paymentMethodEmbed,
	// 		providerMerchantsEmbed,
	// 	})
	// }
	// resp.Data = data
	return
}
