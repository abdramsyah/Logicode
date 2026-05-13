package repository

import (
	"database/sql"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type ISalesRepository interface {
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.SalesFilter) (sales []model.Sales, err error)
	Count(ctx echo.Context, filter *dto.SalesFilter) (count int64, err error)
	FindSales(ctx echo.Context, filter *dto.SalesFilter) (sales []model.Sales, err error)
	FindSalesByID(ctx echo.Context, ID uint) (sales *model.Sales, err error)
	CreateSales(ctx echo.Context, sales *model.Sales) (err error)
	UpdateSales(ctx echo.Context, ID uint, sales model.Sales) (err error)
	DeleteSales(ctx echo.Context, ID uint, userID uint) (err error)
	FindSalesByCode(ctx echo.Context, code string) (sales *model.Sales, err error)
}

type salesRepository struct {
	opt Option
}

func NewSalesRepository(opt Option) ISalesRepository {
	return &salesRepository{
		opt: opt,
	}
}

func (r *salesRepository) generateCondition(db *gorm.DB, filter *dto.SalesFilter) *gorm.DB {
	if filter.Code != nil {
		db = db.Where("sales.code = ?", *filter.Code)
	}
	if filter.Name != nil {
		db = db.Where("LOWER(sales.name) like LOWER(?)", "%"+*filter.Name+"%")
	}
	return db
}

func (r *salesRepository) Count(ctx echo.Context, filter *dto.SalesFilter) (count int64, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Model(&model.Sales{}).Count(&count).Error
	return
}

func (r *salesRepository) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.SalesFilter) (sales []model.Sales, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("UserCreate").
		Joins("UserUpdate").
		Order("id ASC").Debug().Find(&sales).Error
	return
}

func (r *salesRepository) FindSales(ctx echo.Context, filter *dto.SalesFilter) (sales []model.Sales, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.
		Joins("UserCreate").
		Joins("UserUpdate").
		// Preload("ProviderMerchants", func(db *gorm.DB) *gorm.DB {
		// 	return db.Where("status = ?", constant.ProviderMerchantActive).Order("id ASC")
		// }).
		Order("id ASC").Debug().Find(&sales).Error
	return
}

func (r *salesRepository) FindSalesByID(ctx echo.Context, ID uint) (sales *model.Sales, err error) {
	sales = &model.Sales{}
	err = r.opt.DB.Preload("UserCreate").
		Preload("UserUpdate").First(sales, ID).Error
	return
}

func (r *salesRepository) CreateSales(ctx echo.Context, sales *model.Sales) (err error) {
	err = r.opt.DB.Create(sales).Error
	return
}

func (r *salesRepository) UpdateSales(ctx echo.Context, ID uint, sales model.Sales) (err error) {
	err = r.opt.DB.Where("id = ?", ID).Updates(sales).Error
	return
}

func (r *salesRepository) DeleteSales(ctx echo.Context, ID uint, userID uint) (err error) {
	sales := &model.Sales{}
	sales.ID = ID
	sales.DeletedBy = sql.NullInt64{
		Valid: true,
		Int64: int64(userID),
	}
	err = r.opt.DB.Delete(sales, ID).Error
	return
}

func (r *salesRepository) FindSalesByCode(ctx echo.Context, code string) (sales *model.Sales, err error) {
	sales = &model.Sales{}
	err = r.opt.DB.Where("code = ?", code).Preload("UserCreate").
		Preload("UserUpdate").First(sales).Error
	return
}
