package repository

import (
	"database/sql"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type IShippingRepository interface {
	FindShippings(ctx echo.Context, filter *dto.ShippingFilter) (shipping []model.Shipping, err error)
	FindAllShippings(ctx echo.Context, filter *dto.ShippingFilter) (shipping []model.Shipping, err error)
	FindShippingByID(ctx echo.Context, ID uint) (shipping *model.Shipping, err error)
	CreateShipping(ctx echo.Context, shipping *model.Shipping) (err error)
	UpdateShipping(ctx echo.Context, ID uint, shipping model.Shipping) (err error)
	DeleteShipping(ctx echo.Context, ID uint, userID uint) (err error)
	FindShippingByCode(ctx echo.Context, code string) (shipping *model.Shipping, err error)
}

type shippingRepository struct {
	opt Option
}

func NewShippingRepository(opt Option) IShippingRepository {
	return &shippingRepository{
		opt: opt,
	}
}

func (r *shippingRepository) generateCondition(db *gorm.DB, filter *dto.ShippingFilter) *gorm.DB {
	if filter.Name != nil {
		db = db.Where("LOWER(shipping_services.name) like LOWER(?)", "%"+*filter.Name+"%")
	}
	if filter.Status != nil {
		db = db.Where("shipping_services.status = ?", *filter.Status)
	}
	return db
}

func (r *shippingRepository) FindShippings(ctx echo.Context, filter *dto.ShippingFilter) (shipping []model.Shipping, err error) {
	db := r.opt.DB
	db = r.generateCondition(db, filter)
	err = db.
		Joins("UserCreate").
		Joins("UserUpdate").
		Order("id ASC").Find(&shipping).Error
	return
}

func (r *shippingRepository) FindAllShippings(ctx echo.Context, filter *dto.ShippingFilter) (shipping []model.Shipping, err error) {
	db := r.opt.DB.Debug()
	db = r.generateCondition(db, filter)
	err = db.
		Joins("UserCreate").
		Joins("UserUpdate").
		Order("id ASC").Find(&shipping).Error
	return
}

func (r *shippingRepository) FindShippingByID(ctx echo.Context, ID uint) (shipping *model.Shipping, err error) {
	shipping = &model.Shipping{}
	err = r.opt.DB.Preload("UserCreate").
		Preload("UserUpdate").First(shipping, ID).Error
	return
}

func (r *shippingRepository) CreateShipping(ctx echo.Context, shipping *model.Shipping) (err error) {
	err = r.opt.DB.Create(shipping).Error
	return
}

func (r *shippingRepository) UpdateShipping(ctx echo.Context, ID uint, shipping model.Shipping) (err error) {
	err = r.opt.DB.Where("id = ?", ID).Updates(shipping).Error
	return
}

func (r *shippingRepository) DeleteShipping(ctx echo.Context, ID uint, userID uint) (err error) {
	shipping := &model.Shipping{}
	shipping.ID = ID
	shipping.DeletedBy = sql.NullInt64{
		Valid: true,
		Int64: int64(userID),
	}
	err = r.opt.DB.Delete(shipping, ID).Error
	return
}

func (r *shippingRepository) FindShippingByCode(ctx echo.Context, code string) (shipping *model.Shipping, err error) {
	shipping = &model.Shipping{}
	err = r.opt.DB.Where("code = ?", code).Preload("UserCreate").
		Preload("UserUpdate").First(shipping).Error
	return
}
