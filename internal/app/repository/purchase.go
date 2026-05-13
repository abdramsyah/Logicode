package repository

import (
	"database/sql"
	"fmt"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type IPurchaseRepository interface {
	FindPurchaseByID(ctx echo.Context, ID uint) (purchase *model.Purchase, err error)
	CreatePurchase(ctx echo.Context, data *model.Purchase, tx *gorm.DB) (err error)
	UpdatePurchase(ctx echo.Context, ID uint, purchase model.Purchase) (err error)
	DeletePurchase(ctx echo.Context, ID uint, userID uint) (err error)
	FindPurchaseByCode(ctx echo.Context, code string) (purchase *model.Purchase, err error)
	Count(ctx echo.Context, filter *dto.PurchaseFilter) (count int64, err error)
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.PurchaseFilter) (purchase []model.Purchase, err error)
	FindAll(ctx echo.Context, filter *dto.PurchaseFilter) (purchase []model.Purchase, err error)
	FindLastCodePurchase(ctx echo.Context) (purchase *model.Purchase, err error)
}

type purchaseRepository struct {
	opt Option
}

func NewPurchaseRepository(opt Option) IPurchaseRepository {
	return &purchaseRepository{
		opt: opt,
	}
}

func (r *purchaseRepository) generateCondition(db *gorm.DB, filter *dto.PurchaseFilter) *gorm.DB {
	if filter.Name != nil {
		db = db.Where("name = ?", *filter.Name)
	}
	if filter.Status != nil {
		db = db.Where("status = ?", *filter.Status)
	}
	return db
}

func (r *purchaseRepository) Count(ctx echo.Context, filter *dto.PurchaseFilter) (count int64, err error) {
	db := r.opt.DB.Debug()
	db = r.generateCondition(db, filter)
	err = db.Model(&model.Purchase{}).Count(&count).Error
	return
}

func (r *purchaseRepository) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.PurchaseFilter) (purchase []model.Purchase, err error) {
	db := r.opt.DB.Debug()
	db = r.generateCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("UserCreate").
		Joins("UserUpdate").
		Joins("Supplier").
		Preload("ProviderMerchants").
		Order("id ASC").Find(&purchase).Error
	return
}

func (r *purchaseRepository) FindAll(ctx echo.Context, filter *dto.PurchaseFilter) (purchase []model.Purchase, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.
		Preload("Shipping").
		Order("id DESC").Find(&purchase).Error
	return
}

func (r *purchaseRepository) FindPurchaseByID(ctx echo.Context, ID uint) (purchase *model.Purchase, err error) {
	purchase = &model.Purchase{}
	err = r.opt.DB.
		Joins("UserCreate").
		Joins("UserUpdate").
		Joins("Supplier").
		Preload("ProductPurchase.Product").
		Preload("Shipping").
		First(purchase, ID).Error
	return
}

func (r *purchaseRepository) CreatePurchase(ctx echo.Context, data *model.Purchase, tx *gorm.DB) (err error) {
	fmt.Println("data ", data.Code)
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}
	err = executor.Create(data).Error
	return
}

func (r *purchaseRepository) UpdatePurchase(ctx echo.Context, ID uint, purchase model.Purchase) (err error) {
	err = r.opt.DB.Where("id = ?", ID).Updates(purchase).Error
	return
}

func (r *purchaseRepository) DeletePurchase(ctx echo.Context, ID uint, userID uint) (err error) {
	purchase := &model.Purchase{}
	purchase.ID = ID
	purchase.DeletedBy = sql.NullInt64{
		Valid: true,
		Int64: int64(userID),
	}
	err = r.opt.DB.Delete(purchase, ID).Error
	return
}

func (r *purchaseRepository) FindPurchaseByCode(ctx echo.Context, code string) (purchase *model.Purchase, err error) {
	purchase = &model.Purchase{}
	err = r.opt.DB.Where("code = ?", code).Preload("UserCreate").
		Preload("UserUpdate").First(purchase).Error
	return
}

func (r *purchaseRepository) FindLastCodePurchase(ctx echo.Context) (purchase *model.Purchase, err error) {
	purchase = &model.Purchase{}
	err = r.opt.DB.
		Unscoped().
		Select("code").
		Order("id DESC").
		Limit(1).
		First(&purchase).
		Error
	return
}
