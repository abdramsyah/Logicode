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

type ISupplierRepository interface {
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.SupplierFilter) (Suppliers []model.Supplier, err error)
	Count(ctx echo.Context, filter *dto.SupplierFilter) (count int64, err error)
	FindSuppliers(ctx echo.Context, filter *dto.SupplierFilter) (Suppliers []model.Supplier, err error)
	FindSupplierByID(ctx echo.Context, ID uint) (supplier *model.Supplier, err error)
	CreateSupplier(ctx echo.Context, supplier *model.Supplier) (err error)
	UpdateSupplier(ctx echo.Context, ID uint, supplier model.Supplier) (err error)
	DeleteSupplier(ctx echo.Context, ID uint, userID uint) (err error)
	FindSupplierByCode(ctx echo.Context, code string) (Supplier *model.Supplier, err error)
}

type supplierRepository struct {
	opt Option
}

func NewSupplierRepository(opt Option) ISupplierRepository {
	return &supplierRepository{
		opt: opt,
	}
}

func (r *supplierRepository) generateCondition(db *gorm.DB, filter *dto.SupplierFilter) *gorm.DB {
	if filter.Kode != nil {
		db = db.Where("supplier.kode like LOWER(?)", "%"+*filter.Kode)
	}
	if filter.Name != nil {
		db = db.Where("LOWER(supplier.nama) like LOWER(?)", "%"+*filter.Name+"%")
	}
	if filter.Email != nil {
		db = db.Where("LOWER(supplier.email) like LOWER(?)", "%"+*filter.Email+"%")
	}
	return db
}

func (r *supplierRepository) Count(ctx echo.Context, filter *dto.SupplierFilter) (count int64, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Model(&model.Supplier{}).Count(&count).Error
	return
}

func (r *supplierRepository) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.SupplierFilter) (Suppliers []model.Supplier, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("UserCreate").
		Joins("UserUpdate").
		Order("id ASC").Debug().Find(&Suppliers).Error
	return
}

func (r *supplierRepository) FindSuppliers(ctx echo.Context, filter *dto.SupplierFilter) (Suppliers []model.Supplier, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.
		Joins("UserCreate").
		Joins("UserUpdate").
		// Preload("ProviderMerchants", func(db *gorm.DB) *gorm.DB {
		// 	return db.Where("status = ?", constant.ProviderMerchantActive).Order("id ASC")
		// }).
		Order("id ASC").Debug().Find(&Suppliers).Error
	return
}

func (r *supplierRepository) FindSupplierByID(ctx echo.Context, ID uint) (supplier *model.Supplier, err error) {
	supplier = &model.Supplier{}
	err = r.opt.DB.Preload("UserCreate").
		Preload("UserUpdate").First(supplier, ID).Error
	return
}

func (r *supplierRepository) CreateSupplier(ctx echo.Context, Supplier *model.Supplier) (err error) {
	err = r.opt.DB.Create(Supplier).Error
	return
}

func (r *supplierRepository) UpdateSupplier(ctx echo.Context, ID uint, Supplier model.Supplier) (err error) {
	err = r.opt.DB.Where("id = ?", ID).Updates(Supplier).Error
	return
}

func (r *supplierRepository) DeleteSupplier(ctx echo.Context, ID uint, userID uint) (err error) {
	Supplier := &model.Supplier{}
	Supplier.ID = ID
	Supplier.DeletedBy = sql.NullInt64{
		Valid: true,
		Int64: int64(userID),
	}
	err = r.opt.DB.Delete(Supplier, ID).Error
	return
}

func (r *supplierRepository) FindSupplierByCode(ctx echo.Context, code string) (Supplier *model.Supplier, err error) {
	Supplier = &model.Supplier{}
	err = r.opt.DB.Where("code = ?", code).Preload("UserCreate").
		Preload("UserUpdate").First(Supplier).Error
	return
}
