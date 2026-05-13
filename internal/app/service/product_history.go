package service

import (
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"sync"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
)

type IProductHistoryService interface {
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProductFilter) (data []model.ProductHistories, count int64, err error)
	FindAll(ctx echo.Context, filter *dto.ProductFilter) (data []model.ProductHistories, err error)
}

type productHistoryService struct {
	opt Option
}

func NewProductHistoryService(opt Option) IProductHistoryService {
	return &productHistoryService{
		opt: opt,
	}
}

func (s *productHistoryService) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProductFilter) (data []model.ProductHistories, count int64, err error) {
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.ProductHistory.Count(ctx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get product count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.ProductHistory.Find(ctx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get products",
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

func (s *productHistoryService) FindAll(ctx echo.Context, filter *dto.ProductFilter) (data []model.ProductHistories, err error) {
	data, err = s.opt.Repository.ProductHistory.FindAll(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get products",
			zap.Error(err),
		)
		err = util.ErrFailedFetchData()
		return
	}
	return
}
