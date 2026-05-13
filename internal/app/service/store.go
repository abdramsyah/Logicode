package service

import (
	"database/sql"
	"errors"
	"sync"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type IStoreService interface {
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.StoreFilter) (data []model.Store, count int64, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.Store, err error)
	Create(ctx echo.Context, req *dto.CreateUpdateStoreRequest) (err error)
	Update(ctx echo.Context, ID uint, req *dto.CreateUpdateStoreRequest) (err error)
	Delete(ctx echo.Context, ID uint) (err error)
	FindAll(ctx echo.Context, filter *dto.StoreFilter) (data []model.Store, err error)
}

type storeService struct {
	opt Option
}

func NewStoreService(opt Option) IStoreService {
	return &storeService{
		opt: opt,
	}
}

func (s *storeService) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.StoreFilter) (stores []model.Store, count int64, err error) {
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.Store.Count(ctx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get stores count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		stores, err = s.opt.Repository.Store.FindStores(ctx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get stores",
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

func (s *storeService) FindByID(ctx echo.Context, ID uint) (data *model.Store, err error) {
	data, err = s.opt.Repository.Store.FindStoreByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get store by id",
			zap.Error(err),
			zap.Uint("store id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan toko melalui ID")
		}
	}
	return
}

func (s *storeService) Create(ctx echo.Context, req *dto.CreateUpdateStoreRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	_, err = s.opt.Repository.Store.FindStoreByCode(ctx, req.StoreCode)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrInternalServerError()
			return
		}
	} else {
		err = util.ErrRequestValidation("Kode toko sudah digunakan oleh toko lain")
		return
	}

	userID := actx.GetUserID()
	store := &model.Store{
		Name:        req.Name,
		StoreCode:   req.StoreCode,
		CreatedBy:   userID,
		UpdatedBy:   userID,
		City:        req.City,
		Province:    req.Province,
		Address:     req.Address,
		Status:      req.Status,
		PhoneNumber: req.PhoneNumber,
		WaNumber:    req.WaNumber,
		ZipCode: sql.NullString{
			String: req.ZipCode,
			Valid:  true,
		},
	}
	err = s.opt.Repository.Store.CreateStore(actx, store)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create store",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal menambahkan toko")
		return
	}
	return
}

func (s *storeService) Update(ctx echo.Context, ID uint, req *dto.CreateUpdateStoreRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.Store.FindStoreByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	codeCheck, err := s.opt.Repository.Store.FindStoreByCode(ctx, req.StoreCode)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrInternalServerError()
			return
		}
	} else {
		if codeCheck.ID != ID {
			err = util.ErrRequestValidation("Kode toko sudah digunakan oleh toko lain")
			return
		}
	}

	store := model.Store{
		Name:        req.Name,
		StoreCode:   req.StoreCode,
		UpdatedBy:   userID,
		Address:     req.Address,
		Status:      req.Status,
		City:        req.City,
		Province:    req.Province,
		PhoneNumber: req.PhoneNumber,
		WaNumber:    req.WaNumber,
		ZipCode: sql.NullString{
			String: req.ZipCode,
			Valid:  true,
		},
	}
	err = s.opt.Repository.Store.UpdateStore(actx, ID, store)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update store",
			zap.Error(err),
			zap.Uint("store id", ID),
		)
		err = util.ErrUnknownError("Gagal memperbaharui toko")
		return
	}
	return
}

func (s *storeService) Delete(ctx echo.Context, ID uint) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	userID := actx.GetUserID()
	data, err := s.opt.Repository.Store.FindStoreByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	if data.Status == constant.StoreStatusActive {
		err = util.ErrDeletionFailedTokoAktif()
		return
	}

	err = s.opt.Repository.Store.DeleteStore(actx, ID, userID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete store",
			zap.Error(err),
			zap.Uint("store id", ID),
		)
		if errors.Is(err, util.ErrDataRelatedToOtherData()) {
			err = util.ErrRequestValidation(err.Error())
		} else {
			err = util.ErrUnknownError("Gagal menghapus toko")
		}
	}
	return
}

func (s *storeService) FindAll(ctx echo.Context, filter *dto.StoreFilter) (data []model.Store, err error) {
	data, err = s.opt.Repository.Store.FindAllStores(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get stores",
			zap.Error(err),
		)
		err = util.ErrFailedFetchData()
	}
	return
}
