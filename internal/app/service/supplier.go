package service

import (
	"errors"
	"fmt"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"sync"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ISupplierService interface {
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.SupplierFilter) (data []model.Supplier, count int64, err error)
	FindAll(ctx echo.Context, filter *dto.SupplierFilter) (data []model.Supplier, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.Supplier, err error)
	Create(ctx echo.Context, req *dto.CreateUpdateSupplierRequest) (err error)
	Update(ctx echo.Context, ID uint, req *dto.CreateUpdateSupplierRequest) (err error)
	Delete(ctx echo.Context, ID uint) (err error)
	FindForTransaction(ctx echo.Context) (resp dto.PaymentMethodForTransactionResponse, err error)
}

type SupplierService struct {
	opt Option
}

func NewSupplierService(opt Option) ISupplierService {
	return &SupplierService{
		opt: opt,
	}
}

func (s *SupplierService) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.SupplierFilter) (data []model.Supplier, count int64, err error) {
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.Supplier.Count(ctx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get Supplier count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.Supplier.Find(ctx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get Suppliers",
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

func (s *SupplierService) FindAll(ctx echo.Context, filter *dto.SupplierFilter) (data []model.Supplier, err error) {
	data, err = s.opt.Repository.Supplier.FindSuppliers(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get all suppliers",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menemukan data supplier")
	}
	fmt.Println("data : ", len(data))
	return
}

func (s *SupplierService) FindByID(ctx echo.Context, ID uint) (data *model.Supplier, err error) {
	data, err = s.opt.Repository.Supplier.FindSupplierByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get supplier by id",
			zap.Error(err),
			zap.Uint("supplier id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan supplier melalui ID")
		}
	}
	return
}

func (s *SupplierService) Create(ctx echo.Context, req *dto.CreateUpdateSupplierRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	userID := actx.GetUserID()
	supplier := &model.Supplier{
		Kode:          req.Kode,
		Nama:          req.Name,
		Alamat:        req.Alamat,
		SecondAddress: req.Alamat2,
		Kota:          req.Kota,
		Telp:          req.Telp,
		Fax:           req.Fax,
		Email:         req.Email,
		NoNPWP:        req.NoNPWP,
		SaldoDeposit:  req.SaldoDeposit,
		CreatedBy:     userID,
	}

	err = s.opt.Repository.Supplier.CreateSupplier(actx, supplier)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create supplier",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menambahkan supplier")
		return
	}
	return
}

func (s *SupplierService) Update(ctx echo.Context, ID uint, req *dto.CreateUpdateSupplierRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Supplier.FindSupplierByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}
	supplier := model.Supplier{
		Kode:          req.Kode,
		Nama:          req.Name,
		Alamat:        req.Alamat,
		SecondAddress: req.Alamat2,
		Kota:          req.Kota,
		Telp:          req.Telp,
		Fax:           req.Fax,
		Email:         req.Email,
		NoNPWP:        req.NoNPWP,
		SaldoDeposit:  req.SaldoDeposit,
		UpdatedBy:     userID,
	}

	err = s.opt.Repository.Supplier.UpdateSupplier(actx, ID, supplier)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update supplier",
			zap.Error(err),
			zap.Uint("supplier id", ID),
		)
		err = util.ErrUnknownError("Gagal memperbaharui supplier")
		return
	}
	return
}

func (s *SupplierService) Delete(ctx echo.Context, ID uint) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Supplier.FindSupplierByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	err = s.opt.Repository.Supplier.DeleteSupplier(actx, ID, userID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete supplier",
			zap.Error(err),
			zap.Uint("supplier id", ID),
		)
		if errors.Is(err, util.ErrDataRelatedToOtherData()) {
			err = util.ErrRequestValidation(err.Error())
		} else {
			err = util.ErrUnknownError("Gagal menghapus supplier")
		}
	}
	return
}

func (s *SupplierService) FindForTransaction(ctx echo.Context) (resp dto.PaymentMethodForTransactionResponse, err error) {
	// paymentMethodFilter := new(dto.PaymentMethodFilter)
	// paymentMethodStatus := constant.PaymentMethodStatusActive
	// paymentMethodFilter.Status = &paymentMethodStatus
	// paymentMethods, err := s.opt.Repository.Supplier.FindCustomers(ctx, paymentMethodFilter)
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
