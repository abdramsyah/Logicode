package repository

import (
	"fmt"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"time"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type IProductRepository interface {
	Truncate(ctx echo.Context, tx *gorm.DB) (err error)
	CreateProductInBatches(ctx echo.Context, data []model.Products, tx *gorm.DB) (err error)
	CreateProduct(ctx echo.Context, data []model.Products, tx *gorm.DB) (err error)
	UpdateProduct(ctx echo.Context, ID uint, data []model.Products, tx *gorm.DB) (err error)
	CreateProductHistoryInBatches(ctx echo.Context, createdAt time.Time, tx *gorm.DB) (err error)
	Count(ctx echo.Context, filter *dto.ProductFilter) (count int64, err error)
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProductFilter) (data []model.Products, err error)
	FindAll(ctx echo.Context, filter *dto.ProductFilter) (data []model.Products, err error)
	FindByID(ctx echo.Context, ID uint) (product *model.Products, err error)
	UpdateStock(ctx echo.Context, itemCode string, newStock int, tx *gorm.DB) (err error)
	CreateProductHistory(ctx echo.Context, data []model.PurchaseProductHistories, tx *gorm.DB) (err error)
}

type productRepository struct {
	opt Option
}

func NewProductRepository(opt Option) IProductRepository {
	return &productRepository{
		opt: opt,
	}
}

func (r *productRepository) Truncate(ctx echo.Context, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}
	err = executor.Exec("TRUNCATE TABLE products").Error
	return
}

func (r *productRepository) CreateProductInBatches(ctx echo.Context, data []model.Products, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}
	err = executor.CreateInBatches(data, 10).Error
	return
}

func (r *productRepository) CreateProduct(ctx echo.Context, data []model.Products, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}
	err = executor.Create(data).Error
	return
}

func (r *productRepository) UpdateProduct(ctx echo.Context, ID uint, data []model.Products, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}
	// Update the product where ID matches
	err = executor.Model(&model.Products{}).Where("id = ?", ID).Updates(data).Error
	return
}

func (r *productRepository) UpdateStock(ctx echo.Context, itemCode string, newStock int, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}

	// Update hanya kolom stock
	err = executor.Model(&model.Products{}).Where("item_code = ?", itemCode).Update("stock", newStock).Error
	return
}

func (r *productRepository) CreateProductHistory(ctx echo.Context, data []model.PurchaseProductHistories, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}

	// Bulk insert langsung ke tabel product_histories
	err = executor.Create(&data).Error
	return
}

func (r *productRepository) CreateProductHistoryInBatches(ctx echo.Context, createdAt time.Time, tx *gorm.DB) (err error) {
	executor := r.opt.DB
	if tx != nil {
		executor = tx
	}
	err = executor.Unscoped().Where("date(created_at) = ?", createdAt.Format(constant.DbDateFormat)).Delete(&model.ProductHistories{}).Error
	if err != nil {
		return
	}
	err = executor.Exec("insert into product_histories (item_code,barcode,item_short_name,item_long_name,sales_unit,tax_category,tax_value,created_at,created_by,updated_at,updated_by,deleted_at,deleted_by,selling_price,discount_type,discount_price,multiple_from,multiple_to,discount_in_monday,discount_in_tuesday,discount_in_wednesday,discount_in_thursday,discount_in_friday,discount_in_saturday,discount_in_sunday) (select item_code,barcode,item_short_name,item_long_name,sales_unit,tax_category,tax_value,created_at,created_by,updated_at,updated_by,deleted_at,deleted_by,selling_price,discount_type,discount_price,multiple_from,multiple_to,discount_in_monday,discount_in_tuesday,discount_in_wednesday,discount_in_thursday,discount_in_friday,discount_in_saturday,discount_in_sunday from products)").Error
	return
}

func (r *productRepository) generateCondition(db *gorm.DB, filter *dto.ProductFilter) *gorm.DB {
	if filter.ProductName != nil {
		db = db.Where("LOWER(product_name) like LOWER(?)", "%"+*filter.ProductName+"%")
	}
	if filter.ItemCode != nil {
		db = db.Where("LOWER(item_code) like LOWER(?)", "%"+*filter.ItemCode+"%")
	}
	if filter.Name != nil {
		fmt.Println("Name: ", *filter.Name)
		db = db.Where("LOWER(\"Supplier\".nama) like LOWER(?)", "%"+*filter.Name+"%")
	}
	if filter.CategoryProduct != nil {
		db = db.Where("LOWER(category_product) like LOWER(?)", "%"+*filter.CategoryProduct+"%")
	}
	return db
}

func (r *productRepository) Count(ctx echo.Context, filter *dto.ProductFilter) (count int64, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Model(&model.Products{}).Joins("Supplier").Count(&count).Error
	return
}

func (r *productRepository) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProductFilter) (data []model.Products, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("UserCreate").
		Joins("UserUpdate").
		Joins("Supplier").
		Order("id ASC").Find(&data).Error
	return
}

func (r *productRepository) FindAll(ctx echo.Context, filter *dto.ProductFilter) (data []model.Products, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Order("id ASC").Find(&data).Error
	return
}

func (r *productRepository) FindByID(ctx echo.Context, ID uint) (product *model.Products, err error) {
	product = &model.Products{}
	err = r.opt.DB.Preload("UserCreate").
		Preload("Supplier").
		Preload("UserUpdate").First(product, ID).Error
	return
}
