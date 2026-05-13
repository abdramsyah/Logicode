package repository

import (
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"time"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type IProductHistoryRepository interface {
	Count(ctx echo.Context, filter *dto.ProductFilter) (count int64, err error)
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProductFilter) (data []model.ProductHistories, err error)
	FindAll(ctx echo.Context, filter *dto.ProductFilter) (data []model.ProductHistories, err error)
}

type productHistoryRepository struct {
	opt Option
}

func NewProductHistoryRepository(opt Option) IProductHistoryRepository {
	return &productHistoryRepository{
		opt: opt,
	}
}

func (r *productHistoryRepository) generateCondition(db *gorm.DB, filter *dto.ProductFilter) *gorm.DB {
	if filter.ProductName != nil {
		db = db.Where("LOWER(product_name) like LOWER(?)", "%"+*filter.ProductName+"%")
	}
	if filter.ItemCode != nil {
		db = db.Where("item_code = ?", *filter.ItemCode)
	}
	if filter.Date != nil {
		date, err := time.Parse(constant.FeDateFormat, *filter.Date)
		if err == nil {
			db = db.Where("date(product_histories.created_at) = ?", date.Format(constant.DbDateFormat))
		}
	}
	// if filter.SupplierCode != nil {
	// 	db = db.Where("supplier_code =?", *filter.SupplierCode)
	// }
	if filter.CategoryProduct != nil {
		db = db.Where("category_product =?", *filter.CategoryProduct)
	}
	return db
}

func (r *productHistoryRepository) Count(ctx echo.Context, filter *dto.ProductFilter) (count int64, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Model(&model.ProductHistories{}).Count(&count).Error
	return
}

func (r *productHistoryRepository) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProductFilter) (data []model.ProductHistories, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("UserCreate").
		Joins("UserUpdate").
		Order("id DESC").Find(&data).Error
	return
}

func (r *productHistoryRepository) FindAll(ctx echo.Context, filter *dto.ProductFilter) (data []model.ProductHistories, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Order("id DESC").Find(&data).Error
	return
}
