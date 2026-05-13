package service

import (
	"errors"
	"fmt"
	"log"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"strconv"
	"strings"
	"sync"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ICustomerService interface {
	FindAll(ctx echo.Context, filter *dto.CustomerFilter) (data []model.Customer, err error)
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.CustomerFilter) (data []model.Customer, count int64, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.Customer, err error)
	Create(ctx echo.Context, req *dto.CreateUpdateCustomerRequest) (err error)
	Update(ctx echo.Context, ID uint, req *dto.CreateUpdateCustomerRequest) (err error)
	Delete(ctx echo.Context, ID uint) (err error)
	FindForTransaction(ctx echo.Context) (resp dto.PaymentMethodForTransactionResponse, err error)
}

type CustomerService struct {
	opt Option
}

func NewCustomerService(opt Option) ICustomerService {
	return &CustomerService{
		opt: opt,
	}
}

func (s *CustomerService) FindAll(ctx echo.Context, filter *dto.CustomerFilter) (data []model.Customer, err error) {
	data, err = s.opt.Repository.Customer.FindCustomers(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get all customers",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menemukan data pelanggan")
	}
	return
}

func (s *CustomerService) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.CustomerFilter) (data []model.Customer, count int64, err error) {
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.Customer.Count(ctx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get customer count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.Customer.Find(ctx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get customers",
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

func (s *CustomerService) FindByID(ctx echo.Context, ID uint) (data *model.Customer, err error) {
	data, err = s.opt.Repository.Customer.FindCustomerByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get customer by id",
			zap.Error(err),
			zap.Uint("customer id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan pelanggan melalui ID")
		}
	}
	return
}

func (s *CustomerService) Create(ctx echo.Context, req *dto.CreateUpdateCustomerRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	lastCode, err := s.opt.Repository.Customer.FindCodeLastCustomer(actx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// err = util.ErrDataNotFound()
			lastCode.Kode = "ISABIR-0001"
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	// Logika untuk membuat kode baru berdasarkan kode terakhir
	var newCode string
	if lastCode.Kode == "ISABIR-0001" {
		newCode = "ISABIR-0002" // Jika kode pertama, langsung set ke 0002
	} else {
		// Ambil angka dari kode terakhir (ISABIR-xxxx) dan tambahkan 1
		parts := strings.Split(lastCode.Kode, "-")
		if len(parts) == 2 {
			lastNumber := parts[1]

			// Validasi dan konversi angka dari string
			lastNumberInt, err := strconv.Atoi(lastNumber)
			if err != nil {
				// Jika terjadi error dalam konversi angka, log error dan set kode default
				log.Printf("Error converting lastNumber '%s' to integer: %v\n", lastNumber, err)
				newCode = "ISABIR-0001"
			} else {
				// Tambah angka terakhir dengan 1 dan buat kode baru
				newCode = fmt.Sprintf("ISABIR-%04d", lastNumberInt+1)
			}
		} else {
			// Jika format kode tidak valid, set kode default
			newCode = "ISABIR-0001"
		}
	}

	userID := actx.GetUserID()
	customer := &model.Customer{
		Kode:               newCode,
		Nama:               req.Nama,
		Alamat:             req.Alamat,
		MaxPiutang:         req.MaxPiutang,
		Area:               req.Area,
		Email:              req.Email,
		Telp:               req.Telp,
		Kota:               req.Kota,
		Sales:              req.Sales,
		KodeSales:          req.KodeSales,
		NIK:                req.NIK,
		Nonpwp:             req.Nonpwp,
		Nofax:              req.Nofax,
		NamaToko:           req.NamaToko,
		PelangganKenaPajak: req.PelangganKenaPajak,
		// Status:             req.Status,
		NamaPemilik: req.NamaPemilik,
		CreatedBy:   userID,
	}

	err = s.opt.Repository.Customer.CreateCustomer(actx, customer)

	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create customer",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menambahkan pelanggan")
		return
	}
	return
}

func (s *CustomerService) Update(ctx echo.Context, ID uint, req *dto.CreateUpdateCustomerRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Customer.FindCustomerByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	customer := model.Customer{
		// Kode:               req.Kode,       // Assuming 'Kode' corresponds to 'Code' in your DTO
		Nama:               req.Nama,       // Assuming 'Name' corresponds to 'Nama' in your DTO
		Alamat:             req.Alamat,     // Assuming 'Alamat' is available in your customer struct
		MaxPiutang:         req.MaxPiutang, // Conversion from sql.NullFloat64 if necessary
		Area:               req.Area,
		Email:              req.Email,
		Telp:               req.Telp,
		Kota:               req.Kota,
		Sales:              req.Sales,
		KodeSales:          req.KodeSales,
		NIK:                req.NIK,
		Nonpwp:             req.Nonpwp,
		Nofax:              req.Nofax,
		NamaToko:           req.NamaToko,
		PelangganKenaPajak: req.PelangganKenaPajak,
		NamaPemilik:        req.NamaPemilik,
		UpdatedBy:          userID,
	}

	err = s.opt.Repository.Customer.UpdateCustomer(actx, ID, customer)
	if err != nil {

		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update customer",
			zap.Error(err),
			zap.Uint("customer id", ID),
		)
		err = util.ErrUnknownError("Gagal memperbaharui pelanggan")
		return
	}
	return
}

func (s *CustomerService) Delete(ctx echo.Context, ID uint) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Customer.FindCustomerByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	err = s.opt.Repository.Customer.DeleteCustomer(actx, ID, userID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete customer",
			zap.Error(err),
			zap.Uint("customer id", ID),
		)
		if errors.Is(err, util.ErrDataRelatedToOtherData()) {
			err = util.ErrRequestValidation(err.Error())
		} else {
			err = util.ErrUnknownError("Gagal menghapus pelanggan")
		}
	}
	return
}

func (s *CustomerService) FindForTransaction(ctx echo.Context) (resp dto.PaymentMethodForTransactionResponse, err error) {
	// paymentMethodFilter := new(dto.PaymentMethodFilter)
	// paymentMethodStatus := constant.PaymentMethodStatusActive
	// paymentMethodFilter.Status = &paymentMethodStatus
	// paymentMethods, err := s.opt.Repository.Customer.FindCustomers(ctx, paymentMethodFilter)
	// if err != nil {
	// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get customers",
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
