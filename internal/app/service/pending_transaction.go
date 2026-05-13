package service

import (
	"errors"
	"github.com/guregu/null"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sync"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"time"
)

type IPendingTransactionService interface {
	Create(ctx echo.Context, req *dto.PendingTransactionRequest) (order model.PendingTransactions, err error)
	FindPendingTransactionHistories(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.PendingTransactionHistoryFilter) (data []model.PendingTransactionHistory, count int64, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.PendingTransactions, err error)
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.PendingTransactionFilter) (data []model.PendingTransactions, count int64, err error)
	UpdateStatus(ctx echo.Context, ID uint, req *dto.UpdateStatusPendingTransactionRequest) (err error)
}

type pendingTransactionService struct {
	opt Option
}

func NewPendingTransactionService(opt Option) IPendingTransactionService {
	return &pendingTransactionService{
		opt: opt,
	}
}

func (s *pendingTransactionService) Create(ctx echo.Context, req *dto.PendingTransactionRequest) (order model.PendingTransactions, err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	user, err := s.opt.Repository.User.FindByID(actx, actx.GetUserID())
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get user by ID",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal mendapatkan data user")
		return
	}
	if !user.StoreID.Valid {
		err = util.ErrUnknownError("Transaksi hanya dapat dilakukan oleh user toko")
		return
	}

	if req.ProviderMerchantID != 0 {
		_, errGetProviderMerchant := s.opt.Repository.ProviderMerchant.FindByID(actx, req.ProviderMerchantID)
		if errGetProviderMerchant != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get provider merchant by ID",
				zap.Error(errGetProviderMerchant),
			)
			err = util.ErrUnknownError("Gagal mendapatkan data provider merchant")
			return
		}
	}

	tx := s.opt.DB.Begin()
	if tx.Error != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create db transaction",
			zap.Error(tx.Error),
		)
		err = util.ErrInternalServerError()
		return
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback().Error
			if errRollback != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create order",
					zap.Error(errRollback),
				)
			}
		} else {
			errCommit := tx.Commit().Error
			if errCommit != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create order",
					zap.Error(errCommit),
				)
			}
		}
	}()

	var (
		orderProducts []model.PendingTransactionProducts
	)
	order = model.PendingTransactions{
		Total:               req.Total,
		TotalDiscount:       req.TotalDiscount,
		NetValue:            req.NetValue,
		TotalReceived:       req.TotalReceived,
		BalancePaid:         req.BalancePaid,
		PaymentMethodID:     req.PaymentMethodID,
		StoreID:             uint(user.StoreID.Int64),
		ProviderMerchantID:  null.NewInt(int64(req.ProviderMerchantID), req.ProviderMerchantID != 0),
		BankRefno:           null.NewString(req.BankRefNo, req.BankRefNo != ""),
		QrisRaw:             null.NewString(req.QrisRaw, req.QrisRaw != ""),
		BankCardNo:          null.NewString(req.BankCardNo, req.BankCardNo != ""),
		QrID:                null.NewString(req.QrID, req.QrID != ""),
		CustomerPhoneNumber: null.NewString(req.CustomerPhoneNumber, req.CustomerPhoneNumber != ""),
		Status:              constant.PendingTransactionStatusPending,
		CallbackStatus:      constant.PendingTransactionCallbackStatusPending,
		CreatedAt:           time.Now(),
		CreatedBy:           actx.GetUserID(),
	}

	err = s.opt.Repository.PendingTransaction.CreatePendingTransaction(actx, &order, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create pending order",
			zap.Error(tx.Error),
		)
		return
	}
	for _, op := range req.Products {
		orderProducts = append(orderProducts, model.PendingTransactionProducts{
			PendingTransactionID: order.ID,
			ItemCode:             op.ItemCode,
			Barcode:              op.Barcode,
			ItemShortName:        op.ItemShortName,
			ItemLongName:         op.ItemLongName,
			SalesUnit:            op.SalesUnit,
			TaxCategory:          op.TaxCategory,
			TaxValue:             op.TaxValue,
			// SellingPrice:         op.SellingPrice,
			DiscountType:         op.DiscountType,
			DiscountPrice:        op.DiscountPrice,
			Qty:                  op.Qty,
			TotalPrice:           op.TotalPrice,
			TotalDiscount:        op.TotalDiscount,
			TotalTax:             op.TotalTax,
		})
	}
	err = s.opt.Repository.PendingTransaction.CreatePendingTransactionProducts(actx, orderProducts, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create pending order products",
			zap.Error(tx.Error),
		)
		return
	}
	return
}

func (s *pendingTransactionService) FindPendingTransactionHistories(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.PendingTransactionHistoryFilter) (data []model.PendingTransactionHistory, count int64, err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.PendingTransaction.CountPendingTransactionHistories(actx, actx.GetUserID(), filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Get pending transaction count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.PendingTransaction.FindPendingTransactionHistories(actx, actx.GetUserID(), pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Get pending transactions",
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

func (s *pendingTransactionService) FindByID(ctx echo.Context, ID uint) (data *model.PendingTransactions, err error) {
	data, err = s.opt.Repository.PendingTransaction.FindPendingTransactionByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get pending transaction by id",
			zap.Error(err),
			zap.Uint("order id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan transaksi tertunda melalui ID")
		}
	}
	return
}

func (s *pendingTransactionService) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.PendingTransactionFilter) (data []model.PendingTransactions, count int64, err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.PendingTransaction.CountPendingTransactions(actx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Get pending transaction count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.PendingTransaction.FindPendingTransactions(actx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Get pending transactions",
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

func (s *pendingTransactionService) UpdateStatus(ctx echo.Context, ID uint, req *dto.UpdateStatusPendingTransactionRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	userID := actx.GetUserID()
	_, err = s.opt.Repository.PendingTransaction.FindPendingTransactionByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}
	pendingTransaction := model.PendingTransactions{
		Status:    req.Status,
		UpdatedAt: time.Now(),
		UpdatedBy: userID,
	}
	err = s.opt.Repository.PendingTransaction.UpdatePendingTransaction(actx, ID, pendingTransaction, nil)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update pending transaction",
			zap.Error(err),
			zap.Uint("store id", ID),
		)
		err = util.ErrUnknownError("Gagal memperbaharui transaksi tertunda")
		return
	}
	return
}
