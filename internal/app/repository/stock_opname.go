package repository

import (
	"database/sql"
	"errors"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"strings"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"time"
)

type IStockOpnameRepository interface {
	DeleteByDateAndStore(ctx echo.Context, date time.Time, storeID, userID uint, tx *gorm.DB) (err error)
	Create(ctx echo.Context, data *model.StockOpnames, tx *gorm.DB) (err error)
	Update(ctx echo.Context, ID uint, data model.StockOpnames, tx *gorm.DB) (err error)
	CountByDate(ctx echo.Context, date time.Time) (count int64, err error)
	Count(ctx echo.Context, filter *dto.StockOpnameFilter) (count int64, err error)
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.StockOpnameFilter) (data []model.StockOpnames, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.StockOpnames, err error)
	CountProducts(ctx echo.Context, filter *dto.StockOpnameProductFilter) (count int64, err error)
	FindProducts(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.StockOpnameProductFilter) (data []model.StockOpnameProducts, err error)
	FindAllProducts(ctx echo.Context, filter *dto.StockOpnameProductFilter) (data []model.StockOpnameProducts, err error)
	FindCalculationByAreaAndProductID(ctx echo.Context, session, area string, productID uint) (data *model.StockOpnameProductCalculations, err error)
	CreateProductCalculation(ctx echo.Context, data *model.StockOpnameProductCalculations, tx *gorm.DB) (err error)
	FindStockOpnameProductByID(ctx echo.Context, ID uint) (data *model.StockOpnameProducts, err error)
	UpdateStockOpnameProductCalculationSummary(ctx echo.Context, session string, productID uint, tx *gorm.DB) (err error)
	InsertSecondCalculationData(ctx echo.Context, stockOpnameID uint, tx *gorm.DB) (err error)
	FindStockOpnameProductCalculationByID(ctx echo.Context, ID uint) (data *model.StockOpnameProductCalculations, err error)
	UpdateStockOpnameProductCalculation(ctx echo.Context, ID uint, data model.StockOpnameProductCalculations, tx *gorm.DB) (err error)
	SetSecondCalculationData(ctx echo.Context, stockOpnameID uint, tx *gorm.DB) (err error)
	DeleteStockOpnameProductCalculation(ctx echo.Context, ID uint, tx *gorm.DB) (err error)
}

type stockOpnameRepository struct {
	opt Option
}

func NewStockOpnameRepository(opt Option) IStockOpnameRepository {
	return &stockOpnameRepository{
		opt: opt,
	}
}

func (r *stockOpnameRepository) DeleteByDateAndStore(ctx echo.Context, date time.Time, storeID, userID uint, tx *gorm.DB) (err error) {
	stockOpnames := &model.StockOpnames{}
	stockOpnames.DeletedBy = sql.NullInt64{
		Valid: true,
		Int64: int64(userID),
	}
	err = tx.Where("stock_opname_date = ?", date.Format(constant.DbDateFormat)).
		Where("store_id = ?", storeID).
		Delete(stockOpnames).Error
	return
}

func (r *stockOpnameRepository) Create(ctx echo.Context, data *model.StockOpnames, tx *gorm.DB) (err error) {
	err = tx.Create(data).Error
	return
}

func (r *stockOpnameRepository) CountByDate(ctx echo.Context, date time.Time) (count int64, err error) {
	err = r.opt.DB.Model(model.StockOpnames{}).Where("stock_opname_date = ?", date.Format(constant.DbDateFormat)).Count(&count).Error
	return
}

func (r *stockOpnameRepository) generateCondition(db *gorm.DB, filter *dto.StockOpnameFilter) *gorm.DB {
	if filter.StoreID != nil {
		db = db.Where("stock_opnames.store_id = ?", *filter.StoreID)
	}
	if filter.Date != nil {
		date, err := time.Parse(constant.FeDateFormat, *filter.Date)
		if err == nil {
			db = db.Where("stock_opnames.stock_opname_date = ?", date.Format(constant.DbDateFormat))
		}
	}
	return db
}

func firstCalculationStatusCondition(status string) func(db *gorm.DB) *gorm.DB {
	statuses := strings.Split(status, "|")
	return func(db *gorm.DB) *gorm.DB {
		dbs := db.Session(&gorm.Session{NewDB: true})
		for _, s := range statuses {
			switch s {
			case constant.StockOpnameProductStatusNol:
				dbs = dbs.Or("((stock_first_calculation_display + stock_first_calculation_storage + stock_first_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) = 0")
				break
			case constant.StockOpnameProductStatusPlus:
				dbs = dbs.Or("((stock_first_calculation_display + stock_first_calculation_storage + stock_first_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) > 0.25")
				break
			case constant.StockOpnameProductStatusMinus:
				dbs = dbs.Or("((stock_first_calculation_display + stock_first_calculation_storage + stock_first_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) < -0.25")
				break
			case constant.StockOpnameProductStatusAdjIn:
				dbs = dbs.Or("((stock_first_calculation_display + stock_first_calculation_storage + stock_first_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) > 0 and ((stock_first_calculation_display + stock_first_calculation_storage + stock_first_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) <= 0.25")
				break
			case constant.StockOpnameProductStatusAdjOut:
				dbs = dbs.Or("((stock_first_calculation_display + stock_first_calculation_storage + stock_first_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) >= -0.25 and ((stock_first_calculation_display + stock_first_calculation_storage + stock_first_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) < 0")
				break
			}
		}
		return db.Where(dbs)
	}
}

func secondCalculationStatusCondition(status string) func(db *gorm.DB) *gorm.DB {
	statuses := strings.Split(status, "|")
	return func(db *gorm.DB) *gorm.DB {
		dbs := db.Session(&gorm.Session{NewDB: true})
		for _, s := range statuses {
			switch s {
			case constant.StockOpnameProductStatusNol:
				dbs = dbs.Or("((stock_second_calculation_display + stock_second_calculation_storage + stock_second_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) = 0")
				break
			case constant.StockOpnameProductStatusPlus:
				dbs = dbs.Or("((stock_second_calculation_display + stock_second_calculation_storage + stock_second_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) > 0.25")
				break
			case constant.StockOpnameProductStatusMinus:
				dbs = dbs.Or("((stock_second_calculation_display + stock_second_calculation_storage + stock_second_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) < -0.25")
				break
			case constant.StockOpnameProductStatusAdjIn:
				dbs = dbs.Or("((stock_second_calculation_display + stock_second_calculation_storage + stock_second_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) > 0 and ((stock_second_calculation_display + stock_second_calculation_storage + stock_second_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) <= 0.25")
				break
			case constant.StockOpnameProductStatusAdjOut:
				dbs = dbs.Or("((stock_second_calculation_display + stock_second_calculation_storage + stock_second_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) >= -0.25 and ((stock_second_calculation_display + stock_second_calculation_storage + stock_second_calculation_online) - (stock_iretail_display + stock_iretail_storage + stock_iretail_online)) < 0")
				break
			}
		}
		return db.Where(dbs)
	}
}

func (r *stockOpnameRepository) generateProductCondition(db *gorm.DB, filter *dto.StockOpnameProductFilter) *gorm.DB {
	if filter.ItemShortName != nil {
		db = db.Where("LOWER(item_short_name) like LOWER(?)", "%"+*filter.ItemShortName+"%")
	}
	if filter.ItemCode != nil {
		db = db.Where("item_code = ?", *filter.ItemCode)
	}
	if filter.Barcode != nil {
		db = db.Where("barcode = ?", *filter.Barcode)
	}
	if filter.StockOpnameID != nil {
		db = db.Where("stock_opname_id = ?", *filter.StockOpnameID)
	}
	if filter.FirstCalculationStatus != nil {
		db = db.Scopes(firstCalculationStatusCondition(*filter.FirstCalculationStatus))
	}
	if filter.SecondCalculationStatus != nil {
		db = db.Scopes(secondCalculationStatusCondition(*filter.SecondCalculationStatus))
	}
	return db
}

func (r *stockOpnameRepository) Count(ctx echo.Context, filter *dto.StockOpnameFilter) (count int64, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Model(&model.StockOpnames{}).Count(&count).Error
	return
}

func (r *stockOpnameRepository) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.StockOpnameFilter) (data []model.StockOpnames, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("Store").
		Joins("UserCreate").
		Joins("UserUpdate").
		Order("id DESC").Find(&data).Error
	return
}

func (r *stockOpnameRepository) CountProducts(ctx echo.Context, filter *dto.StockOpnameProductFilter) (count int64, err error) {
	db := r.opt.DB
	db = r.generateProductCondition(db, filter)
	err = db.Model(&model.StockOpnameProducts{}).Count(&count).Error
	return
}

func (r *stockOpnameRepository) FindProducts(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.StockOpnameProductFilter) (data []model.StockOpnameProducts, err error) {
	db := r.opt.DB
	db = r.generateProductCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Preload("Calculations").
		Order("id DESC").Find(&data).Error
	return
}

func (r *stockOpnameRepository) FindAllProducts(ctx echo.Context, filter *dto.StockOpnameProductFilter) (data []model.StockOpnameProducts, err error) {
	db := r.opt.DB
	db = r.generateProductCondition(db, filter)
	err = db.Preload("Calculations").Order("id DESC").Find(&data).Error
	return
}

func (r *stockOpnameRepository) FindCalculationByAreaAndProductID(ctx echo.Context, session, area string, productID uint) (data *model.StockOpnameProductCalculations, err error) {
	data = &model.StockOpnameProductCalculations{}
	err = r.opt.DB.
		Where("stock_opname_product_id = ?", productID).
		Where("area = ?", area).
		Where("session = ?", session).
		Preload("StockOpnameProduct").
		First(data).Error
	return
}

func (r *stockOpnameRepository) CreateProductCalculation(ctx echo.Context, data *model.StockOpnameProductCalculations, tx *gorm.DB) (err error) {
	err = tx.Create(data).Error
	return
}

func (r *stockOpnameRepository) FindStockOpnameProductByID(ctx echo.Context, ID uint) (data *model.StockOpnameProducts, err error) {
	data = &model.StockOpnameProducts{}
	err = r.opt.DB.
		Joins("StockOpname").
		Preload("Calculations", func(db *gorm.DB) *gorm.DB {
			return db.Order("id ASC")
		}).
		First(data, ID).Error
	return
}

func (r *stockOpnameRepository) UpdateStockOpnameProductCalculationSummary(ctx echo.Context, session string, productID uint, tx *gorm.DB) (err error) {
	var sqlStr string
	if session == constant.StockOpnameCalculationSessionFirst {
		sqlStr = `update stock_opname_products set stock_first_calculation_display = coalesce((select sum(qty) from stock_opname_product_calculations where stock_opname_product_id = stock_opname_products.id and location = 'display' and session = 'first'),0),
				stock_first_calculation_storage = coalesce((select sum(qty) from stock_opname_product_calculations where stock_opname_product_id = stock_opname_products.id and location = 'storage' and session = 'first'),0),
				stock_first_calculation_online = coalesce((select sum(qty) from stock_opname_product_calculations where stock_opname_product_id = stock_opname_products.id and location = 'online' and session = 'first'),0) where id = ?`
	} else if session == constant.StockOpnameCalculationSessionSecond {
		sqlStr = `update stock_opname_products set stock_second_calculation_display  = coalesce((select sum(qty) from stock_opname_product_calculations where stock_opname_product_id = stock_opname_products.id and location = 'display' and session = 'second'),0),
				stock_second_calculation_storage = coalesce((select sum(qty) from stock_opname_product_calculations where stock_opname_product_id = stock_opname_products.id and location = 'storage' and session = 'second'),0),
				stock_second_calculation_online = coalesce((select sum(qty) from stock_opname_product_calculations where stock_opname_product_id = stock_opname_products.id and location = 'online' and session = 'second'),0) where id = ?`
	} else {
		err = errors.New("Unknown session")
		return
	}
	err = tx.Exec(sqlStr, productID).Error
	return
}

func (r *stockOpnameRepository) FindByID(ctx echo.Context, ID uint) (data *model.StockOpnames, err error) {
	data = &model.StockOpnames{}
	err = r.opt.DB.
		Joins("Store").
		Joins("UserCreate").
		Joins("UserUpdate").First(data, ID).Error
	return
}

func (r *stockOpnameRepository) Update(ctx echo.Context, ID uint, data model.StockOpnames, tx *gorm.DB) (err error) {
	err = tx.Where("id = ?", ID).Updates(data).Error
	return
}

func (r *stockOpnameRepository) InsertSecondCalculationData(ctx echo.Context, stockOpnameID uint, tx *gorm.DB) (err error) {
	sqlStr := `insert into stock_opname_product_calculations(stock_opname_product_id, "location", area, qty, "session", created_at, created_by)
	select sopc.stock_opname_product_id, sopc.location , sopc.area , sopc.qty , 'second', sopc.created_at, sopc.created_by from  stock_opname_product_calculations sopc
	join stock_opname_products sop on sopc.stock_opname_product_id = sop.id 
	join stock_opnames so on sop.stock_opname_id = so.id 
	where so.id = ?`
	err = tx.Exec(sqlStr, stockOpnameID).Error
	return
}

func (r *stockOpnameRepository) SetSecondCalculationData(ctx echo.Context, stockOpnameID uint, tx *gorm.DB) (err error) {
	sqlStr := `update stock_opname_products set stock_second_calculation_display  = stock_first_calculation_display, stock_second_calculation_storage = stock_first_calculation_storage, stock_second_calculation_online = stock_first_calculation_online 
	where stock_opname_id = ?`
	err = tx.Exec(sqlStr, stockOpnameID).Error
	return
}

func (r *stockOpnameRepository) FindStockOpnameProductCalculationByID(ctx echo.Context, ID uint) (data *model.StockOpnameProductCalculations, err error) {
	data = &model.StockOpnameProductCalculations{}
	err = r.opt.DB.First(data, ID).Error
	return
}

func (r *stockOpnameRepository) UpdateStockOpnameProductCalculation(ctx echo.Context, ID uint, data model.StockOpnameProductCalculations, tx *gorm.DB) (err error) {
	err = tx.Where("id = ?", ID).Updates(data).Error
	return
}

func (r *stockOpnameRepository) DeleteStockOpnameProductCalculation(ctx echo.Context, ID uint, tx *gorm.DB) (err error) {
	data := &model.StockOpnameProductCalculations{}
	err = r.opt.DB.Delete(data, ID).Error
	return
}
