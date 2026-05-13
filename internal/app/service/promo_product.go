package service

import (
	"errors"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sync"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
)

type IPromoProductService interface {
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProductFilter) (data []model.PromoProducts, count int64, err error)
	FindAll(ctx echo.Context, filter *dto.ProductFilter) (data []model.PromoProducts, err error)
	Create(ctx echo.Context, req *dto.CreatePromoProductRequest) (err error)
	Update(ctx echo.Context, ID uint, req *dto.UpdatePromoProductRequest) (err error)
	Delete(ctx echo.Context, ID uint) (err error)
	FindByID(ctx echo.Context, ID uint) (data *model.PromoProducts, err error)
}

type promoProductService struct {
	opt Option
}

func NewPromoProductService(opt Option) IPromoProductService {
	return &promoProductService{
		opt: opt,
	}
}

func (s *promoProductService) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProductFilter) (data []model.PromoProducts, count int64, err error) {
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.PromoProduct.Count(ctx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get promo product count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.PromoProduct.Find(ctx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get promo products",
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

func (s *promoProductService) FindAll(ctx echo.Context, filter *dto.ProductFilter) (data []model.PromoProducts, err error) {
	data, err = s.opt.Repository.PromoProduct.FindAll(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get promo products",
			zap.Error(err),
		)
		err = util.ErrFailedFetchData()
		return
	}
	return
}

func (s *promoProductService) Create(ctx echo.Context, req *dto.CreatePromoProductRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	productIDs := []uint{}
	data := []model.PromoProducts{}
	for _, r := range req.Data {
		productIDs = append(productIDs, r.ProductID)
		data = append(data, model.PromoProducts{
			ProductID:          r.ProductID,
			DiscountType:       "FIX_PRICE",
			MinimumTransaction: r.MinimumTransaction,
			DiscountPrice:      r.DiscountPrice,
			CreatedBy:          actx.GetUserID(),
		})
	}

	_, err = s.opt.Repository.PromoProduct.FindByProductID(actx, productIDs)
	if err == nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create promo products",
			zap.Error(err),
		)
		err = util.ErrRequestValidation("Gagal menambahkan, produk promo sudah ada")
		return
	}

	err = s.opt.Repository.PromoProduct.CreateInBatches(actx, data)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create promo products",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menambahkan produk promo")
		return
	}
	return
}

func (s *promoProductService) Update(ctx echo.Context, ID uint, req *dto.UpdatePromoProductRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.PromoProduct.FindByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	promo := model.PromoProducts{
		DiscountPrice:      req.DiscountPrice,
		MinimumTransaction: req.MinimumTransaction,
		UpdatedBy:          userID,
	}
	err = s.opt.Repository.PromoProduct.Update(actx, ID, promo)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update promo product",
			zap.Error(err),
			zap.Uint("promo product id", ID),
		)
		err = util.ErrUnknownError("Gagal memperbaharui produk promo")
		return
	}
	return
}

func (s *promoProductService) Delete(ctx echo.Context, ID uint) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	userID := actx.GetUserID()
	_, err = s.opt.Repository.PromoProduct.FindByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	err = s.opt.Repository.PromoProduct.Delete(actx, ID, userID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete promo product",
			zap.Error(err),
			zap.Uint("promo product id", ID),
		)
		if errors.Is(err, util.ErrDataRelatedToOtherData()) {
			err = util.ErrRequestValidation(err.Error())
		} else {
			err = util.ErrUnknownError("Gagal menghapus produk promo")
		}
	}
	return
}

func (s *promoProductService) FindByID(ctx echo.Context, ID uint) (data *model.PromoProducts, err error) {
	data, err = s.opt.Repository.PromoProduct.FindByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get promo product by id",
			zap.Error(err),
			zap.Uint("store id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan produk promo melalui ID")
		}
	}
	return
}
