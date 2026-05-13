package repository

import (
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type IOrderRepository interface {
	CreateOrder(ctx echo.Context, data *model.Orders, tx *gorm.DB) (err error)
	CreateOrderProducts(ctx echo.Context, data []model.OrderProducts, tx *gorm.DB) (err error)
	FindOrderHistories(ctx echo.Context, userID uint, pConfig commons.PaginationConfig, filter *dto.OrderHistoryFilter) (data []model.OrderHistory, err error)
	CountOrderHistories(ctx echo.Context, userID uint, filter *dto.OrderHistoryFilter) (count int64, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.Orders, err error)
	CountOrders(ctx echo.Context, filter *dto.OrderFilter) (count int64, err error)
	FindOrders(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderFilter) (orders []model.Orders, err error)
	FindAllOrders(ctx echo.Context, filter *dto.OrderFilter) (orders []model.Orders, err error)
	SetExported(ctx echo.Context, orderIDs []uint) (err error)
	UpdateOrderProduct(ctx echo.Context, ID uint, data model.OrderProducts, tx *gorm.DB) (err error)
	UpdateOrder(ctx echo.Context, ID uint, data model.Orders, tx *gorm.DB) (err error)
	CreateRefundHistory(ctx echo.Context, data *model.RefundHistories, tx *gorm.DB) (err error)
	FindRefundHistoryByOrderID(ctx echo.Context, orderID uint) (data *model.RefundHistories, err error)
	FindRefundHistoryByReferenceOrderID(ctx echo.Context, referenceOrderID uint) (data *model.RefundHistories, err error)
	FindOrderProductsByOrderID(ctx echo.Context, orderID uint) (products []model.OrderProducts, err error)
	FindLastCodeOrder(ctx echo.Context) (purchase *model.Orders, err error)

	FindOrdersNew(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderFilter) (orders []model.OrdersNew, err error)
	FindReportOrder(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderFilter) (orders []model.OrdersNew, err error)
}

type orderRepository struct {
	opt Option
}

func NewOrderRepository(opt Option) IOrderRepository {
	return &orderRepository{
		opt: opt,
	}
}

func (r *orderRepository) CreateOrder(ctx echo.Context, data *model.Orders, tx *gorm.DB) (err error) {
	err = tx.Create(data).Error
	return
}

func (r *orderRepository) CreateOrderProducts(ctx echo.Context, data []model.OrderProducts, tx *gorm.DB) (err error) {
	err = tx.CreateInBatches(data, 10).Error
	return
}

func (r *orderRepository) FindOrderHistories(ctx echo.Context, userID uint, pConfig commons.PaginationConfig, filter *dto.OrderHistoryFilter) (data []model.OrderHistory, err error) {
	params := map[string]interface{}{
		"userID": userID,
	}
	sql := `select id, order_no, net_value as total, created_at, coalesce ((select count(id) from order_products where order_id = orders.id and is_void = false), 0) as product_count, transaction_type, has_refund from orders where created_by = @userID`
	if filter.TransactionDateStart != nil {
		date, errParseDate := time.Parse(constant.FeDateFormat, *filter.TransactionDateStart)
		if errParseDate == nil {
			sql += ` and date(created_at) >= @transactionDateStart`
			params["transactionDateStart"] = date.Format(constant.DbDateFormat)
		}
	}
	if filter.TransactionDateEnd != nil {
		date, errParseDate := time.Parse(constant.FeDateFormat, *filter.TransactionDateEnd)
		if errParseDate == nil {
			sql += ` and date(created_at) <= @transactionDateEnd`
			params["transactionDateEnd"] = date.Format(constant.DbDateFormat)
		}
	}
	if filter.OrderNo != nil {
		sql += ` and order_no = @orderNo`
		params["orderNo"] = *filter.OrderNo
	}
	if filter.TransactionType != nil {
		sql += ` and transaction_type in @transactionType`
		params["transactionType"] = strings.Split(*filter.TransactionType, "|")
	}
	sql += ` order by created_at DESC`
	sql += ` limit @limit offset @offset`
	params["limit"] = pConfig.PageSize
	params["offset"] = pConfig.Offset
	err = r.opt.DB.Raw(sql, params).Scan(&data).Error
	return
}

func (r *orderRepository) CountOrderHistories(ctx echo.Context, userID uint, filter *dto.OrderHistoryFilter) (count int64, err error) {
	db := r.opt.DB.Where("created_by = ?", userID)
	if filter.TransactionDateStart != nil {
		date, errParseDate := time.Parse(constant.FeDateFormat, *filter.TransactionDateStart)
		if errParseDate == nil {
			db = db.Where("date(created_at) >= ?", date.Format(constant.DbDateFormat))
		}
	}
	if filter.TransactionDateEnd != nil {
		date, errParseDate := time.Parse(constant.FeDateFormat, *filter.TransactionDateEnd)
		if errParseDate == nil {
			db = db.Where("date(created_at) <= ?", date.Format(constant.DbDateFormat))
		}
	}
	if filter.OrderNo != nil {
		db = db.Where("order_no = ?", *filter.OrderNo)
	}
	if filter.TransactionType != nil {
		db = db.Where("transaction_type in ?", strings.Split(*filter.TransactionType, "|"))
	}
	err = db.Model(&model.Orders{}).Count(&count).Error
	return
}

func (r *orderRepository) FindByID(ctx echo.Context, ID uint) (data *model.Orders, err error) {
	data = &model.Orders{}
	err = r.opt.DB.
		Joins("Store").
		Joins("PaymentMethod").
		Joins("ProviderMerchant").
		Joins("UserCreate").
		Preload("Products").
		Preload("UserCreate.Role").
		Preload("Reference").
		First(data, ID).Error
	return
}

func (r *orderRepository) generateCondition(db *gorm.DB, filter *dto.OrderFilter) *gorm.DB {
	if filter.StoreID != nil {
		db = db.Where("orders.store_id = ?", *filter.StoreID)
	}
	if filter.UserID != nil {
		db = db.Where("orders.created_by = ?", *filter.UserID)
	}
	if filter.TransactionDateStart != nil {
		trxDate, err := time.Parse(constant.FeDateFormat, *filter.TransactionDateStart)
		if err == nil {
			db = db.Where("date(orders.created_at) >= ?", trxDate.Format(constant.DbDateFormat))
		}
	}
	if filter.TransactionDateEnd != nil {
		trxDate, err := time.Parse(constant.FeDateFormat, *filter.TransactionDateEnd)
		if err == nil {
			db = db.Where("date(orders.created_at) <= ?", trxDate.Format(constant.DbDateFormat))
		}
	}
	if filter.UnExported != nil && *filter.UnExported == true {
		db = db.Where("orders.is_exported = false")
	}
	if filter.OrderNo != nil {
		db = db.Where("orders.order_no = ?", *filter.OrderNo)
	}
	if filter.TransactionType != nil {
		db = db.Where("orders.transaction_type in ?", strings.Split(*filter.TransactionType, "|"))
	}
	if filter.EligibleToRefund != nil && *filter.EligibleToRefund == true {
		db = db.Where("orders.transaction_type = 'sales' AND orders.has_refund = false AND EXTRACT(DAY FROM now()-orders.created_at) <= 3")
	}
	return db
}

func (r *orderRepository) CountOrders(ctx echo.Context, filter *dto.OrderFilter) (count int64, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Model(&model.Orders{}).Count(&count).Error
	return
}

func (r *orderRepository) FindOrders(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderFilter) (orders []model.Orders, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("Store").
		Joins("UserCreate").
		Joins("PaymentMethod").
		Joins("ProviderMerchant").
		Preload("Products").
		Preload("Reference").
		Preload("Reference.Products").
		Order("id DESC").Find(&orders).Error
	return
}

func (r *orderRepository) FindOrdersNew(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderFilter) (orders []model.OrdersNew, err error) {
	db := r.opt.DB.Debug()
	db = r.generateCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("UserCreate").
		Joins("UserUpdate").
		Joins("PaymentMethod").
		Joins("Customer").
		Order("id DESC").Find(&orders).Error
	return
}

func (r *orderRepository) FindReportOrder(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderFilter) (orders []model.OrdersNew, err error) {
	db := r.opt.DB.Debug()
	db = r.generateCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("UserCreate").
		Joins("UserUpdate").
		Joins("PaymentMethod").
		Joins("Customer").
		Order("id DESC").Find(&orders).Error
	return
}

func (r *orderRepository) FindAllOrders(ctx echo.Context, filter *dto.OrderFilter) (orders []model.Orders, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.
		Joins("Store").
		Joins("UserCreate").
		Joins("PaymentMethod").
		Joins("ProviderMerchant").
		Preload("Products").
		Order("id DESC").Find(&orders).Error
	return
}

func (r *orderRepository) SetExported(ctx echo.Context, orderIDs []uint) (err error) {
	err = r.opt.DB.Model(&model.Orders{}).Where("id in ?", orderIDs).
		Update("is_exported", true).Error
	return
}

func (r *orderRepository) UpdateOrderProduct(ctx echo.Context, ID uint, data model.OrderProducts, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}
	err = executor.Where("id = ?", ID).Updates(data).Error
	return
}

func (r *orderRepository) CreateRefundHistory(ctx echo.Context, data *model.RefundHistories, tx *gorm.DB) (err error) {
	err = tx.Create(data).Error
	return
}

func (r *orderRepository) FindRefundHistoryByOrderID(ctx echo.Context, orderID uint) (data *model.RefundHistories, err error) {
	data = &model.RefundHistories{}
	err = r.opt.DB.Where("order_id = ?", orderID).First(data).Error
	return
}

func (r *orderRepository) FindRefundHistoryByReferenceOrderID(ctx echo.Context, referenceOrderID uint) (data *model.RefundHistories, err error) {
	data = &model.RefundHistories{}
	err = r.opt.DB.Where("reference_order_id = ?", referenceOrderID).First(data).Error
	return
}

func (r *orderRepository) UpdateOrder(ctx echo.Context, ID uint, data model.Orders, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}
	err = executor.Where("id = ?", ID).Updates(data).Error
	return
}

func (r *orderRepository) FindOrderProductsByOrderID(ctx echo.Context, orderID uint) (products []model.OrderProducts, err error) {
	err = r.opt.DB.Where("order_id = ?", orderID).Find(&products).Error
	return
}

func (r *orderRepository) FindLastCodeOrder(ctx echo.Context) (order *model.Orders, err error) {
	order = &model.Orders{}
	err = r.opt.DB.
		Select("code").
		Order("id DESC").
		Limit(1).
		First(&order).
		Error
	return
}
