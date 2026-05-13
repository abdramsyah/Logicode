package service

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"sync"

	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type IProductService interface {
	Upload(ctx echo.Context) (err error)
	Create(ctx echo.Context, req *dto.CreateProductRequest) (err error)
	Update(ctx echo.Context, ID uint, req *dto.CreateProductRequest) (err error)
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProductFilter) (data []model.Products, count int64, err error)
	FindAll(ctx echo.Context, filter *dto.ProductFilter) (data []model.Products, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.Products, err error)
}

type productService struct {
	opt Option
}

func NewProductService(opt Option) IProductService {
	return &productService{
		opt: opt,
	}
}

func (s *productService) Upload(ctx echo.Context) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	file, err := ctx.FormFile("file")
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get file",
			zap.Error(err),
		)
		err = util.ErrRequestValidation("File yang Anda upload tidak valid")
		return
	}
	extension := filepath.Ext(file.Filename)
	if extension == "" {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get file extension",
			zap.Error(err),
		)
		err = util.ErrRequestValidation("Ekstensi file tidak di support (hanya .xlsx)")
		return
	}
	extension = util.LowerAndTrimSpace(extension[1:])
	if extension != constant.FormatXLSX {
		err = util.ErrRequestValidation("Ekstensi file tidak di support (hanya .xlsx)")
		return
	}

	src, errOpen := file.Open()
	defer src.Close()
	if errOpen != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error open file",
			zap.Error(errOpen),
		)
		err = util.ErrUnknownError("Gagal untuk memproses file")
		return
	}
	localFilePath := fmt.Sprintf("%s/%s", s.opt.Config.TempFilePath, file.Filename)
	dst, errCreate := os.Create(localFilePath)
	if errCreate != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create file",
			zap.Error(errCreate),
		)
		err = util.ErrUnknownError("Gagal untuk memproses file")
		return
	}

	if _, err = io.Copy(dst, src); err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error copy file",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal untuk memproses file")
		return
	}

	f, err := excelize.OpenFile(localFilePath)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to read file",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal untuk memproses file")
		return
	}
	defer func() {
		dst.Close()
		// Close the spreadsheet.
		if errCloseFile := f.Close(); errCloseFile != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to close file",
				zap.Error(err),
				zap.String("File path", localFilePath),
			)
		}
		// Delete temporary file
		os.Remove(localFilePath)
	}()

	// Get all the rows in the Sheet1. Get raw cell value to get cell value without style (different excel editor sometime has different style than can make error to read)
	records, err := f.GetRows("Sheet1", excelize.Options{RawCellValue: true})
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error read excel records",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal membaca file excel")
		return
	}

	// Records min 2 because 1st record is header
	if len(records) < 2 {
		err = util.ErrRequestValidation("Data produk tidak boleh kosong")
		return
	}

	// productTemplateColumnCount := 18
	// requests := []dto.CreateProductRequest{}
	// for row, record := range records {
	// 	// Skip header
	// 	if row == 0 {
	// 		if len(record) != productTemplateColumnCount {
	// 			err = util.ErrRequestValidation("Format template tidak valid")
	// 			return
	// 		}
	// 		continue
	// 	}

	// 	var (
	// 		itemCode, barCode, itemShortName, itemLongName, salesUnit, taxCategory, discountType                                                 string
	// 		sellingPrice, discountPrice, multipleFrom, multipleTo                                                                                decimal.Decimal
	// 		discountInMonday, discountInTuesday, discountInThursday, discountInWednesday, discountInFriday, discountInSaturday, discountInSunday int
	// 	)

	// 	for colIdx, colCell := range record {
	// 		switch colIdx {
	// 		case 0:
	// 			itemCode = strings.TrimSpace(colCell)
	// 			break
	// 		case 1:
	// 			barCode = strings.TrimSpace(colCell)
	// 			break
	// 		case 2:
	// 			itemShortName = strings.TrimSpace(colCell)
	// 			break
	// 		case 3:
	// 			itemLongName = strings.TrimSpace(colCell)
	// 			break
	// 		case 4:
	// 			salesUnit = strings.TrimSpace(colCell)
	// 			break
	// 		case 5:
	// 			taxCategory = strings.TrimSpace(colCell)
	// 			break
	// 		case 6:
	// 			sellingPriceStr := strings.TrimSpace(colCell)
	// 			if sellingPriceDecimal, errSellingPrice := decimal.NewFromString(sellingPriceStr); errSellingPrice != nil {
	// 				err = util.ErrRequestValidation(fmt.Sprintf("Format harga jual tidak valid. Err: %s", errSellingPrice))
	// 				return
	// 			} else {
	// 				sellingPrice = sellingPriceDecimal
	// 			}
	// 			break
	// 		case 7:
	// 			discountType = strings.TrimSpace(colCell)
	// 			if discountType == constant.NULLValue {
	// 				discountType = ""
	// 			}
	// 			break
	// 		case 8:
	// 			multipleFromStr := strings.TrimSpace(colCell)
	// 			if multipleFromStr != constant.NULLValue {
	// 				multipleFrom = decimal.NewFromFloat(cast.ToFloat64(multipleFromStr))
	// 			}
	// 			break
	// 		case 9:
	// 			multipleToStr := strings.TrimSpace(colCell)
	// 			if multipleToStr != constant.NULLValue {
	// 				multipleTo = decimal.NewFromFloat(cast.ToFloat64(multipleToStr))
	// 			}
	// 			break
	// 		case 10:
	// 			discountPriceStr := strings.TrimSpace(colCell)
	// 			if discountPriceDecimal, errDiscountPrice := decimal.NewFromString(discountPriceStr); errDiscountPrice != nil {
	// 				err = util.ErrRequestValidation(fmt.Sprintf("Format discount tidak valid. Err: %s", errDiscountPrice))
	// 				return
	// 			} else {
	// 				discountPrice = discountPriceDecimal
	// 			}
	// 			break
	// 		case 11:
	// 			discountInMondayStr := strings.TrimSpace(colCell)
	// 			if discountInMondayStr != constant.NULLValue {
	// 				discountInMonday = cast.ToInt(discountInMondayStr)
	// 			}
	// 			break
	// 		case 12:
	// 			discountInTuesdayStr := strings.TrimSpace(colCell)
	// 			if discountInTuesdayStr != constant.NULLValue {
	// 				discountInTuesday = cast.ToInt(discountInTuesdayStr)
	// 			}
	// 			break
	// 		case 13:
	// 			discountInWednesdayStr := strings.TrimSpace(colCell)
	// 			if discountInWednesdayStr != constant.NULLValue {
	// 				discountInWednesday = cast.ToInt(discountInWednesdayStr)
	// 			}
	// 			break
	// 		case 14:
	// 			discountInThursdayStr := strings.TrimSpace(colCell)
	// 			if discountInThursdayStr != constant.NULLValue {
	// 				discountInThursday = cast.ToInt(discountInThursdayStr)
	// 			}
	// 			break
	// 		case 15:
	// 			discountInFridayStr := strings.TrimSpace(colCell)
	// 			if discountInFridayStr != constant.NULLValue {
	// 				discountInFriday = cast.ToInt(discountInFridayStr)
	// 			}
	// 			break
	// 		case 16:
	// 			discountInSaturdayStr := strings.TrimSpace(colCell)
	// 			if discountInSaturdayStr != constant.NULLValue {
	// 				discountInSaturday = cast.ToInt(discountInSaturdayStr)
	// 			}
	// 			break
	// 		case 17:
	// 			discountInSundayStr := strings.TrimSpace(colCell)
	// 			if discountInSundayStr != constant.NULLValue {
	// 				discountInSunday = cast.ToInt(discountInSundayStr)
	// 			}
	// 			break
	// 		}
	// 	}

	// 	product := dto.CreateProductRequest{
	// 		ItemCode:     itemCode,
	// 		SellingPrice: sellingPrice,
	// 	}
	// 	errValidate := product.Validate()
	// 	if errValidate != nil {
	// 		err = util.ErrRequestValidation(errValidate.Error())
	// 		return
	// 	}
	// 	requests = append(requests, product)
	// }

	// products := []model.Products{}
	// for _, r := range requests {
	// 	products = append(products, model.Products{
	// 		ItemCode:     r.ItemCode,
	// 		SellingPrice: r.SellingPrice,
	// 		CreatedBy:    actx.GetUserID(),
	// 	})
	// }
	// tx := s.opt.DB.Begin()
	// if tx.Error != nil {
	// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to begin transaction",
	// 		zap.Error(err),
	// 	)
	// 	err = util.ErrInternalServerError()
	// 	return
	// }
	// defer func() {
	// 	if err != nil {
	// 		errRollback := tx.Rollback().Error
	// 		if errRollback != nil {
	// 			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to rollback transaction",
	// 				zap.Error(errRollback),
	// 			)
	// 		}
	// 	}
	// }()
	// err = s.opt.Repository.Product.CreateProductHistoryInBatches(actx, time.Now(), tx)
	// if err != nil {
	// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to create product histories in batches",
	// 		zap.Error(err),
	// 	)
	// 	err = util.ErrInternalServerError()
	// 	return
	// }
	// err = s.opt.Repository.Product.Truncate(actx, tx)
	// if err != nil {
	// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to truncate product table",
	// 		zap.Error(err),
	// 	)
	// 	err = util.ErrInternalServerError()
	// 	return
	// }
	// err = s.opt.Repository.PromoProduct.Truncate(actx, tx)
	// if err != nil {
	// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to truncate promo product table",
	// 		zap.Error(err),
	// 	)
	// 	err = util.ErrInternalServerError()
	// 	return
	// }
	// err = s.opt.Repository.Product.CreateProductInBatches(actx, products, tx)
	// if err != nil {
	// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to create product in batches",
	// 		zap.Error(err),
	// 	)
	// 	err = util.ErrInternalServerError()
	// 	return
	// }
	// err = tx.Commit().Error
	// if err != nil {
	// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to commit transaction",
	// 		zap.Error(err),
	// 	)
	// 	err = util.ErrInternalServerError()
	// 	return
	// }
	return
}

func (s *productService) Create(ctx echo.Context, req *dto.CreateProductRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	// date, err := time.Parse("02-01-2006", req.Expired)
	// if err != nil {
	// 	fmt.Println("Error:", err)
	// 	return
	// }

	products := []model.Products{}
	products = append(products, model.Products{
		ItemCode:        req.ItemCode,
		ProductName:     req.ProductName,
		CategoryProduct: req.CategoryProduct,
		SupplierCode:    req.SupplierCode,
		Stock:           0,
		// PurchasePrice:      decimal.NewFromFloat(req.PurchasePrice),
		SellingPriceCarton: decimal.NewFromFloat(req.SellingPriceCarton),
		SellingPricePack:   decimal.NewFromFloat(req.SellingPricePack),
		SellingPricePcs:    decimal.NewFromFloat(req.SellingPricePcs),
		// Expired:            date,
		CartonToPack:   req.CartonToPack,
		PackToQuantity: req.PackToQuantity,
		CreatedBy:      actx.GetUserID(),
	})
	tx := s.opt.DB.Begin()
	if tx.Error != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to begin transaction",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback().Error
			if errRollback != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to rollback transaction",
					zap.Error(errRollback),
				)
			}
		}
	}()
	err = s.opt.Repository.Product.CreateProduct(actx, products, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to create product",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	err = tx.Commit().Error
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to commit transaction",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	return
}

func (s *productService) Update(ctx echo.Context, ID uint, req *dto.CreateProductRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	_, err = s.opt.Repository.Product.FindByID(actx, ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	// date, err := time.Parse("02-01-2006", req.Expired)
	// if err != nil {
	// 	fmt.Println("Error:", err)
	// 	return
	// }

	products := []model.Products{}
	products = append(products, model.Products{
		ItemCode:        req.ItemCode,
		ProductName:     req.ProductName,
		CategoryProduct: req.CategoryProduct,
		SupplierCode:    req.SupplierCode,
		Stock:           0,
		// PurchasePrice:      decimal.NewFromFloat(req.PurchasePrice),
		SellingPriceCarton: decimal.NewFromFloat(req.SellingPriceCarton),
		SellingPricePack:   decimal.NewFromFloat(req.SellingPricePack),
		SellingPricePcs:    decimal.NewFromFloat(req.SellingPricePcs),
		// Expired:            date,
		CartonToPack:   req.CartonToPack,
		PackToQuantity: req.PackToQuantity,
		CreatedBy:      actx.GetUserID(),
	})
	tx := s.opt.DB.Begin()
	if tx.Error != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to begin transaction",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback().Error
			if errRollback != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to rollback transaction",
					zap.Error(errRollback),
				)
			}
		}
	}()
	err = s.opt.Repository.Product.UpdateProduct(actx, ID, products, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to update product",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	err = tx.Commit().Error
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to commit transaction",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	return
}

func (s *productService) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.ProductFilter) (data []model.Products, count int64, err error) {
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.Product.Count(ctx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get product count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.Product.Find(ctx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get products",
				zap.Error(err),
			)
			err = util.ErrFailedFetchData()
			c <- err
		}
	}()

	for errChan := range c {
		if errChan != nil {
			err = errChan
			return
		}
	}

	return
}

func (s *productService) FindAll(ctx echo.Context, filter *dto.ProductFilter) (data []model.Products, err error) {
	data, err = s.opt.Repository.Product.FindAll(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get products",
			zap.Error(err),
		)
		err = util.ErrFailedFetchData()
		return
	}
	return
}

func (s *productService) FindByID(ctx echo.Context, ID uint) (data *model.Products, err error) {
	data, err = s.opt.Repository.Product.FindByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get product by id",
			zap.Error(err),
			zap.Uint("store id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan produk melalui ID")
		}
	}
	return
}
