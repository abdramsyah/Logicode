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

type IPromoProductRepository interface {
	Truncate(ctx echo.Context, tx *gorm.DB) (err error)
	CreateInBatches(ctx echo.Context, data []model.PromoProducts) (err error)
	Count(ctx echo.Context, filter *dto.ProductFilter) (count int64, err error)
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProductFilter) (data []model.PromoProducts, err error)
	FindAll(ctx echo.Context, filter *dto.ProductFilter) (data []model.PromoProducts, err error)
	Update(ctx echo.Context, ID uint, data model.PromoProducts) (err error)
	Delete(ctx echo.Context, ID uint, userID uint) (err error)
	FindByID(ctx echo.Context, ID uint) (store *model.PromoProducts, err error)
	FindByProductID(ctx echo.Context, productIDs []uint) (promo *model.PromoProducts, err error)
}

type promoProductRepository struct {
	opt Option
}

func NewPromoProductRepository(opt Option) IPromoProductRepository {
	return &promoProductRepository{
		opt: opt,
	}
}

func (r *promoProductRepository) Truncate(ctx echo.Context, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}
	err = executor.Exec("TRUNCATE TABLE promo_products").Error
	return
}

func (r *promoProductRepository) CreateInBatches(ctx echo.Context, data []model.PromoProducts) (err error) {
	err = r.opt.DB.CreateInBatches(data, 10).Error
	return
}

func (r *promoProductRepository) generateCondition(db *gorm.DB, filter *dto.ProductFilter) *gorm.DB {
	if filter.ProductName != nil {
		db = db.Where(`LOWER("Product"."product_name") like LOWER(?)`, "%"+*filter.ProductName+"%")
	}
	if filter.ItemCode != nil {
		db = db.Where(`"Product"."item_code" = ?`, *filter.ItemCode)
	}
	// if filter.SupplierCode != nil {
	// 	db = db.Where("supplier_code =?", *filter.SupplierCode)
	// }
	if filter.CategoryProduct != nil {
		db = db.Where("category_product =?", *filter.CategoryProduct)
	}
	return db
}

func (r *promoProductRepository) Count(ctx echo.Context, filter *dto.ProductFilter) (count int64, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Model(&model.PromoProducts{}).Joins("Product").Count(&count).Error
	return
}

func (r *promoProductRepository) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProductFilter) (data []model.PromoProducts, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("Product").
		Preload("UserCreate").
		Preload("UserUpdate").
		Order("id ASC").Find(&data).Error
	return
}

func (r *promoProductRepository) FindAll(ctx echo.Context, filter *dto.ProductFilter) (data []model.PromoProducts, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Joins("Product").
		Preload("UserCreate").
		Preload("UserUpdate").
		Order("id ASC").Find(&data).Error
	return
}

func (r *promoProductRepository) Update(ctx echo.Context, ID uint, data model.PromoProducts) (err error) {
	err = r.opt.DB.Where("id = ?", ID).Updates(data).Error
	return
}

func (r *promoProductRepository) Delete(ctx echo.Context, ID uint, userID uint) (err error) {
	promo := &model.PromoProducts{}
	promo.ID = ID
	promo.DeletedBy = sql.NullInt64{
		Valid: true,
		Int64: int64(userID),
	}
	err = r.opt.DB.Delete(promo, ID).Error
	return
}

func (r *promoProductRepository) FindByID(ctx echo.Context, ID uint) (promo *model.PromoProducts, err error) {
	promo = &model.PromoProducts{}
	err = r.opt.DB.Joins("Product").
		Preload("UserCreate").
		Preload("UserUpdate").First(promo, ID).Error
	return
}

func (r *promoProductRepository) FindByProductID(ctx echo.Context, productIDs []uint) (promo *model.PromoProducts, err error) {
	promo = &model.PromoProducts{}
	err = r.opt.DB.Joins("Product").
		Preload("UserCreate").
		Preload("UserUpdate").
		Where("product_id in ?", productIDs).First(promo).Error
	return
}
