package repository

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"time"
)

type IPendingTransactionRepository interface {
	CreatePendingTransaction(ctx echo.Context, data *model.PendingTransactions, tx *gorm.DB) (err error)
	CreatePendingTransactionProducts(ctx echo.Context, data []model.PendingTransactionProducts, tx *gorm.DB) (err error)
	FindPendingTransactionHistories(ctx echo.Context, userID uint, pConfig commons.PaginationConfig, filter *dto.PendingTransactionHistoryFilter) (data []model.PendingTransactionHistory, err error)
	CountPendingTransactionHistories(ctx echo.Context, userID uint, filter *dto.PendingTransactionHistoryFilter) (count int64, err error)
	FindPendingTransactionByID(ctx echo.Context, ID uint) (data *model.PendingTransactions, err error)
	CountPendingTransactions(ctx echo.Context, filter *dto.PendingTransactionFilter) (count int64, err error)
	FindPendingTransactions(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.PendingTransactionFilter) (data []model.PendingTransactions, err error)
	FindPendingTransactionByQrID(ctx echo.Context, qrID string, tx *gorm.DB) (data *model.PendingTransactions, err error)
	UpdatePendingTransaction(ctx echo.Context, ID uint, data model.PendingTransactions, tx *gorm.DB) (err error)
}

type pendingTransactionRepository struct {
	opt Option
}

func NewPendingTransactionRepository(opt Option) IPendingTransactionRepository {
	return &pendingTransactionRepository{
		opt: opt,
	}
}

func (r *pendingTransactionRepository) CreatePendingTransaction(ctx echo.Context, data *model.PendingTransactions, tx *gorm.DB) (err error) {
	err = tx.Create(data).Error
	return
}

func (r *pendingTransactionRepository) CreatePendingTransactionProducts(ctx echo.Context, data []model.PendingTransactionProducts, tx *gorm.DB) (err error) {
	err = tx.CreateInBatches(data, 10).Error
	return
}

func (r *pendingTransactionRepository) FindPendingTransactionHistories(ctx echo.Context, userID uint, pConfig commons.PaginationConfig, filter *dto.PendingTransactionHistoryFilter) (data []model.PendingTransactionHistory, err error) {
	params := map[string]interface{}{
		"userID": userID,
	}
	sql := `select id, customer_phone_number, net_value as total, created_at, 
       		coalesce ((select count(id) from pending_transaction_products where pending_transaction_id = pending_transactions.id), 0) as product_count 
			from pending_transactions where created_by = @userID`
	if filter.CustomerPhoneNumber != nil {
		sql += ` and customer_phone_number = @customerPhoneNumber`
		params["customerPhoneNumber"] = *filter.CustomerPhoneNumber
	}
	if filter.Status != nil {
		sql += ` and status = @status`
		params["status"] = *filter.Status
	}
	if filter.CallbackStatus != nil {
		sql += ` and callback_status = @callbackStatus`
		params["callbackStatus"] = *filter.CallbackStatus
	}
	if filter.StoreID != nil {
		sql += ` and store_id = @storeID`
		params["storeID"] = *filter.StoreID
	}
	sql += ` order by created_at DESC`
	sql += ` limit @limit offset @offset`
	params["limit"] = pConfig.PageSize
	params["offset"] = pConfig.Offset
	err = r.opt.DB.Raw(sql, params).Scan(&data).Error
	return
}

func (r *pendingTransactionRepository) CountPendingTransactionHistories(ctx echo.Context, userID uint, filter *dto.PendingTransactionHistoryFilter) (count int64, err error) {
	db := r.opt.DB.Where("created_by = ?", userID)
	if filter.CustomerPhoneNumber != nil {
		db = db.Where("customer_phone_number = ?", *filter.CustomerPhoneNumber)
	}
	if filter.Status != nil {
		db = db.Where("status = ?", *filter.Status)
	}
	if filter.CallbackStatus != nil {
		db = db.Where("callback_status = ?", *filter.CallbackStatus)
	}
	if filter.StoreID != nil {
		db = db.Where("store_id = ?", *filter.StoreID)
	}
	err = db.Model(&model.PendingTransactions{}).Count(&count).Error
	return
}

func (r *pendingTransactionRepository) FindPendingTransactionByID(ctx echo.Context, ID uint) (data *model.PendingTransactions, err error) {
	data = &model.PendingTransactions{}
	err = r.opt.DB.
		Joins("Store").
		Joins("PaymentMethod").
		Joins("ProviderMerchant").
		Joins("UserCreate").
		Preload("Products").
		Preload("UserCreate.Role").
		First(data, ID).Error
	return
}

func (r *pendingTransactionRepository) generateCondition(db *gorm.DB, filter *dto.PendingTransactionFilter) *gorm.DB {
	if filter.StoreID != nil {
		db = db.Where("pending_transactions.store_id = ?", *filter.StoreID)
	}
	if filter.UserID != nil {
		db = db.Where("pending_transactions.created_by = ?", *filter.UserID)
	}
	if filter.TransactionDateStart != nil {
		trxDate, err := time.Parse(constant.FeDateFormat, *filter.TransactionDateStart)
		if err == nil {
			db = db.Where("date(pending_transactions.created_at) >= ?", trxDate.Format(constant.DbDateFormat))
		}
	}
	if filter.TransactionDateEnd != nil {
		trxDate, err := time.Parse(constant.FeDateFormat, *filter.TransactionDateEnd)
		if err == nil {
			db = db.Where("date(pending_transactions.created_at) <= ?", trxDate.Format(constant.DbDateFormat))
		}
	}
	if filter.Status != nil {
		db = db.Where("pending_transactions.status = ?", *filter.Status)
	}
	if filter.CallbackStatus != nil {
		db = db.Where("pending_transactions.callback_status = ?", *filter.CallbackStatus)
	}
	return db
}

func (r *pendingTransactionRepository) CountPendingTransactions(ctx echo.Context, filter *dto.PendingTransactionFilter) (count int64, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Model(&model.PendingTransactions{}).Count(&count).Error
	return
}

func (r *pendingTransactionRepository) FindPendingTransactions(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.PendingTransactionFilter) (data []model.PendingTransactions, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("Store").
		Joins("UserCreate").
		Joins("PaymentMethod").
		Joins("ProviderMerchant").
		Preload("Products").
		Order("id DESC").Find(&data).Error
	return
}

func (r *pendingTransactionRepository) FindPendingTransactionByQrID(ctx echo.Context, qrID string, tx *gorm.DB) (data *model.PendingTransactions, err error) {
	data = &model.PendingTransactions{}
	err = tx.
		Joins("Store").
		Joins("PaymentMethod").
		Joins("ProviderMerchant").
		Joins("UserCreate").
		Preload("Products").
		Preload("UserCreate.Role").
		Where("qr_id = ?", qrID).
		Last(data).Error
	return
}

func (r *pendingTransactionRepository) UpdatePendingTransaction(ctx echo.Context, ID uint, data model.PendingTransactions, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}
	err = executor.Model(&model.PendingTransactions{}).
		Where("id", ID).
		Updates(data).Error
	return
}
