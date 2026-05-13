package repository

import (
	"database/sql"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type ICustomerRepository interface {
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.CustomerFilter) (customers []model.Customer, err error)
	Count(ctx echo.Context, filter *dto.CustomerFilter) (count int64, err error)
	FindCustomers(ctx echo.Context, filter *dto.CustomerFilter) (customers []model.Customer, err error)
	FindCustomerByID(ctx echo.Context, ID uint) (customer *model.Customer, err error)
	CreateCustomer(ctx echo.Context, customer *model.Customer) (err error)
	UpdateCustomer(ctx echo.Context, ID uint, customer model.Customer) (err error)
	DeleteCustomer(ctx echo.Context, ID uint, userID uint) (err error)
	FindCustomerByCode(ctx echo.Context, code string) (customer *model.Customer, err error)
	FindCodeLastCustomer(ctx echo.Context) (customer *model.Customer, err error)
}

type customerRepository struct {
	opt Option
}

func NewCustomerRepository(opt Option) ICustomerRepository {
	return &customerRepository{
		opt: opt,
	}
}

func (r *customerRepository) generateCondition(db *gorm.DB, filter *dto.CustomerFilter) *gorm.DB {
	if filter.NamaPemilik != nil {
		db = db.Where("LOWER(customer.nama_pemilik) like LOWER(?)", "%"+*filter.NamaPemilik+"%")
	}
	if filter.NamaToko != nil {
		db = db.Where("LOWER(customer.nama_toko) like LOWER(?)", "%"+*filter.NamaToko+"%")
	}
	if filter.Email != nil {
		db = db.Where("customer.email = ?", *filter.Email)
		// db = db.Where("LOWER(customer.email) like LOWER(?)", "%"+*filter.Email+"%")
	}
	return db
}

func (r *customerRepository) Count(ctx echo.Context, filter *dto.CustomerFilter) (count int64, err error) {
	db := r.opt.DB.Debug()
	db = r.generateCondition(db, filter)
	err = db.Model(&model.Customer{}).Count(&count).Error
	return
}

func (r *customerRepository) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.CustomerFilter) (customers []model.Customer, err error) {

	db := r.opt.DB.Debug()
	if filter.NamaPemilik != nil {
		db = db.Where("LOWER(customer.nama_pemilik) like LOWER(?)", "%"+*filter.NamaPemilik+"%")
	}
	if filter.NamaToko != nil {
		db = db.Where("LOWER(customer.nama_toko) like LOWER(?)", "%"+*filter.NamaToko+"%")
	}
	if filter.Email != nil {
		db = db.Where("customer.email = ?", *filter.Email)
	}
	err = db.
		Joins("UserCreate").
		Joins("UserUpdate").
		// Preload("ProviderMerchants", func(db *gorm.DB) *gorm.DB {
		// 	return db.Where("status = ?", constant.ProviderMerchantActive).Order("id ASC")
		// }).
		Order("id ASC").Find(&customers).Error
	return
}

func (r *customerRepository) FindCustomers(ctx echo.Context, filter *dto.CustomerFilter) (customers []model.Customer, err error) {
	db := r.opt.DB
	if filter.NamaPemilik != nil {
		db = db.Where("LOWER(customer.nama_pemilik) like LOWER(?)", "%"+*filter.NamaPemilik+"%")
	}
	if filter.NamaToko != nil {
		db = db.Where("LOWER(customer.nama_toko) like LOWER(?)", "%"+*filter.NamaToko+"%")
	}
	if filter.Email != nil {
		db = db.Where("customer.email = ?", *filter.Email)
	}
	err = db.
		Joins("UserCreate").
		Joins("UserUpdate").
		// Preload("ProviderMerchants", func(db *gorm.DB) *gorm.DB {
		// 	return db.Where("status = ?", constant.ProviderMerchantActive).Order("id ASC")
		// }).
		Order("id ASC").Find(&customers).Error
	return
}

func (r *customerRepository) FindCustomerByID(ctx echo.Context, ID uint) (customer *model.Customer, err error) {
	customer = &model.Customer{}
	err = r.opt.DB.Preload("UserCreate").
		Preload("UserUpdate").First(customer, ID).Error
	return
}

func (r *customerRepository) CreateCustomer(ctx echo.Context, customer *model.Customer) (err error) {
	err = r.opt.DB.Create(customer).Error
	return
}

func (r *customerRepository) UpdateCustomer(ctx echo.Context, ID uint, customer model.Customer) (err error) {
	err = r.opt.DB.Where("id = ?", ID).Updates(customer).Error
	return
}

func (r *customerRepository) DeleteCustomer(ctx echo.Context, ID uint, userID uint) (err error) {
	customer := &model.Customer{}
	customer.ID = ID
	customer.DeletedBy = sql.NullInt64{
		Valid: true,
		Int64: int64(userID),
	}
	err = r.opt.DB.Delete(customer, ID).Error
	return
}

func (r *customerRepository) FindCustomerByCode(ctx echo.Context, code string) (customer *model.Customer, err error) {
	customer = &model.Customer{}
	err = r.opt.DB.Where("code = ?", code).Preload("UserCreate").
		Preload("UserUpdate").First(customer).Error
	return
}

// func (r *customerRepository) FindCodeLastCustomer(ctx echo.Context) (lastCode string, err error) {
// 	customer = &model.Customer{}
// 	err = r.opt.DB.Where("code = ?", code).Preload("UserCreate").
// 		Preload("UserUpdate").First(customer).Error
// 	return
// }

func (r *customerRepository) FindCodeLastCustomer(ctx echo.Context) (customer *model.Customer, err error) {
	customer = &model.Customer{}
	err = r.opt.DB.
		Select("kode").   // Mengambil kolom 'code' saja
		Order("id DESC"). // Urutkan berdasarkan 'id' secara descending
		Limit(1).         // Ambil hanya satu data terakhir
		First(&customer). // Ambil data pertama setelah diurutkan
		Error
	return
}
