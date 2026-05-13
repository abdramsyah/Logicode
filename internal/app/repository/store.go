package repository

import (
	"database/sql"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
)

type IStoreRepository interface {
	Count(ctx echo.Context, filter *dto.StoreFilter) (count int64, err error)
	FindStores(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.StoreFilter) (stores []model.Store, err error)
	FindStoreByID(ctx echo.Context, ID uint) (store *model.Store, err error)
	FindStoreByCode(ctx echo.Context, storeCode string) (store *model.Store, err error)
	CreateStore(ctx echo.Context, store *model.Store) (err error)
	UpdateStore(ctx echo.Context, ID uint, store model.Store) (err error)
	DeleteStore(ctx echo.Context, ID uint, userID uint) (err error)
	FindAllStores(ctx echo.Context, filter *dto.StoreFilter) (stores []model.Store, err error)
}

type storeRepository struct {
	opt Option
}

func NewStoreRepository(opt Option) IStoreRepository {
	return &storeRepository{
		opt: opt,
	}
}

func (r *storeRepository) Count(ctx echo.Context, filter *dto.StoreFilter) (count int64, err error) {
	err = r.opt.DB.Model(&model.Store{}).Count(&count).Error
	return
}

func (r *storeRepository) FindStores(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.StoreFilter) (stores []model.Store, err error) {
	db := r.opt.DB
	if filter.Name != nil {
		db = db.Where("LOWER(name) like LOWER(?)", "%"+*filter.Name+"%")
	}
	err = db.Scopes(util.Paginate(pConfig)).
		Joins("UserCreate").
		Joins("UserUpdate").
		Order("id DESC").Find(&stores).Error
	return
}

func (r *storeRepository) FindStoreByID(ctx echo.Context, ID uint) (store *model.Store, err error) {
	store = &model.Store{}
	err = r.opt.DB.
		Joins("UserCreate").
		Joins("UserUpdate").First(store, ID).Error
	return
}

func (r *storeRepository) FindStoreByCode(ctx echo.Context, storeCode string) (store *model.Store, err error) {
	store = &model.Store{}
	err = r.opt.DB.
		Where("store_code = ?", storeCode).
		Joins("UserCreate").
		Joins("UserUpdate").First(store).Error
	return
}

func (r *storeRepository) CreateStore(ctx echo.Context, store *model.Store) (err error) {
	err = r.opt.DB.Create(store).Error
	return
}

func (r *storeRepository) UpdateStore(ctx echo.Context, ID uint, store model.Store) (err error) {
	err = r.opt.DB.Where("id = ?", ID).Updates(store).Error
	return
}

func (r *storeRepository) DeleteStore(ctx echo.Context, ID uint, userID uint) (err error) {
	store := &model.Store{}
	store.ID = ID
	store.DeletedBy = sql.NullInt64{
		Valid: true,
		Int64: int64(userID),
	}
	err = r.opt.DB.Delete(store, ID).Error
	return
}

func (r *storeRepository) FindAllStores(ctx echo.Context, filter *dto.StoreFilter) (stores []model.Store, err error) {
	db := r.opt.DB
	if filter.Name != nil {
		db = db.Where("LOWER(name) like LOWER(?)", "%"+*filter.Name+"%")
	}
	err = db.Joins("UserCreate").
		Joins("UserUpdate").
		Order("id DESC").Find(&stores).Error
	return
}
