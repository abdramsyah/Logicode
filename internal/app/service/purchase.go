package service

import (
	"errors"
	"fmt"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
	"github.com/spf13/cast"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type IPurchaseService interface {
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.PurchaseFilter) (data []model.Purchase, count int64, err error)
	FindAll(ctx echo.Context, filter *dto.PurchaseFilter) (data []model.Purchase, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.Purchase, err error)
	Create(ctx echo.Context, req *dto.CreateUpdatePurchaseRequest) (err error)
	Update(ctx echo.Context, ID uint, req *dto.CreateUpdatePurchaseRequest) (err error)
	Delete(ctx echo.Context, ID uint) (err error)
}

type purchaseService struct {
	opt Option
}

func NewPurchaseService(opt Option) IPurchaseService {
	return &purchaseService{
		opt: opt,
	}
}

func (s *purchaseService) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.PurchaseFilter) (data []model.Purchase, count int64, err error) {
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.Purchase.Count(ctx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get purchase count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.Purchase.Find(ctx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get purchases",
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

func (s *purchaseService) FindAll(ctx echo.Context, filter *dto.PurchaseFilter) (data []model.Purchase, err error) {
	data, err = s.opt.Repository.Purchase.FindAll(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get all purchases",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menemukan data pembelian")
	}
	return
}

func (s *purchaseService) FindByID(ctx echo.Context, ID uint) (data *model.Purchase, err error) {
	data, err = s.opt.Repository.Purchase.FindPurchaseByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get purchase by id",
			zap.Error(err),
			zap.Uint("purchase id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan pembelian melalui ID")
		}
	}
	return
}

func (s *purchaseService) Create(ctx echo.Context, req *dto.CreateUpdatePurchaseRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	purchaseCodeInv, err := s.opt.Repository.Purchase.FindLastCodePurchase(actx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	// INV/PURCHASE/280225/890
	// fmt.Println("purchaseCodeInv: ", purchaseCodeInv.Code)

	purchaseDate := time.Now()
	formattedDate := purchaseDate.Format("060102")

	splitCode := strings.Split(purchaseCodeInv.Code, "/")
	lastNumberInv, err := strconv.Atoi(splitCode[3])
	if err != nil {
		fmt.Println("[ERROR] tidak bisa mengkonversi nomor terakhir: ", err)
		return
	}
	lastNumberInv++

	newInv := fmt.Sprintf("INV/PURCHASE/%s/%d", formattedDate, lastNumberInv)

	userID := actx.GetUserID()
	purchase := &model.Purchase{
		Code:                 newInv,
		SupplierCode:         req.SupplierCode,
		KodeKas:              cast.ToUint(req.KodeKas),
		Keterangan:           req.Keterangan,
		Diskon:               req.Diskon,
		Tax:                  req.Tax,
		Quantity:             req.Quantity,
		Lunas:                req.Lunas,
		Hutang:               req.Hutang,
		Po:                   req.Po,
		JasaKirim:            req.JasaKirim,
		BiayaKirim:           req.BiayaKirim,
		KekuranganDeposit:    req.KekuranganDeposit,
		PenggunaanDeposit:    req.PenggunaanDeposit,
		KekuranganSudahBayar: req.KekuranganBay,
		CreatedBy:            userID,
		// GrandTotal:           req.GrandTotal,
		ProductPurchase: []model.PurchaseProductHistories{},
	}

	for _, data := range req.Products {
		date, err := time.Parse("02/01/2006", data.Expired)
		if err != nil {
			fmt.Println("Error parsing date:", err)
			continue // Skip jika error
		}

		// totalStock := (data.StockInCarton * data.CartonToPack * data.PackToQuantity) +
		// 	(data.StockInPack * data.PackToQuantity) + data.StockInQuantity

		product := model.PurchaseProductHistories{
			PurchaseID: purchase.ID,
			ItemCode:   data.ItemCode,
			// CategoryProduct: data.CategoryProduct,
			PurchasePrice:    decimal.NewFromFloat(data.PurchasePrice),
			Expired:          date,
			CartonToPack:     data.CartonToPack,
			PackToPcs:        data.PackToPcs,
			QuantityInCarton: data.QuantityInCarton,
			QuantityInPack:   data.QuantityInPack,
			QuantityInPcs:    data.QuantityInPcs,
		}

		purchase.ProductPurchase = append(purchase.ProductPurchase, product)
	}

	tx := s.opt.DB.Begin()
	if tx.Error != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to begin transaction",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback().Error
			if errRollback != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to rollback transaction",
					zap.Error(errRollback),
				)
			}
		}
	}()

	err = s.opt.Repository.Purchase.CreatePurchase(actx, purchase, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to create purchase",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	for _, product := range purchase.ProductPurchase {
		err = s.opt.Repository.Product.UpdateStock(actx, product.ItemCode, product.Stock, tx)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to create purchase",
				zap.Error(err),
			)
			err = util.ErrInternalServerError()
			return
		}
	}

	// err = s.opt.Repository.Product.CreateProductHistory(actx, purchaseProducts, tx)
	// if err != nil {
	// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to create purchase",
	// 		zap.Error(err),
	// 	)
	// 	err = util.ErrInternalServerError()
	// 	return
	// }

	err = tx.Commit().Error
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to commit transaction",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}

	return
}

func (s *purchaseService) Update(ctx echo.Context, ID uint, req *dto.CreateUpdatePurchaseRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Purchase.FindPurchaseByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	payment_method := model.Purchase{
		// Code:                 req.Code,
		// Supplier:             req.Supplier,
		KodeKas:              cast.ToUint(req.KodeKas),
		Keterangan:           req.Keterangan,
		Diskon:               req.Diskon,
		Tax:                  req.Tax,
		Quantity:             req.Quantity,
		Lunas:                req.Lunas,
		Hutang:               req.Hutang,
		Po:                   req.Po,
		JasaKirim:            req.JasaKirim,
		BiayaKirim:           req.BiayaKirim,
		KekuranganDeposit:    req.KekuranganDeposit,
		PenggunaanDeposit:    req.PenggunaanDeposit,
		KekuranganSudahBayar: req.KekuranganBay,
		UpdatedBy:            userID,
		// LokasiStok:           req.LokasiStok,
	}

	err = s.opt.Repository.Purchase.UpdatePurchase(actx, ID, payment_method)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update purchase",
			zap.Error(err),
			zap.Uint("purchase id", ID),
		)
		err = util.ErrUnknownError("Gagal memperbaharui pembelian")
		return
	}
	return
}

func (s *purchaseService) Delete(ctx echo.Context, ID uint) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Purchase.FindPurchaseByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	err = s.opt.Repository.Purchase.DeletePurchase(actx, ID, userID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete purchase",
			zap.Error(err),
			zap.Uint("purchase id", ID),
		)
		if errors.Is(err, util.ErrDataRelatedToOtherData()) {
			err = util.ErrRequestValidation(err.Error())
		} else {
			err = util.ErrUnknownError("Gagal menghapus pembelian")
		}
	}
	return
}
