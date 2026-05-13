package service

import (
	"archive/zip"
	"errors"
	"fmt"
	"github.com/guregu/null"
	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
	"github.com/spf13/cast"
	"github.com/xuri/excelize/v2"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"time"
)

type IStockOpnameService interface {
	Upload(ctx echo.Context) (err error)
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.StockOpnameFilter) (data []model.StockOpnames, count int64, err error)
	FindProducts(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.StockOpnameProductFilter) (data []model.StockOpnameProducts, count int64, err error)
	FindCalculationByAreaAndProductID(ctx echo.Context, area string, productID uint) (data *model.StockOpnameProductCalculations, err error)
	AddProductCount(ctx echo.Context, req *dto.AddProductCountRequest) (err error)
	UpdateProductCount(ctx echo.Context, req *dto.UpdateProductCountRequest) (err error)
	UpdateStatusStockOpname(ctx echo.Context, ID uint) (err error)
	FindStockOpnameProductByID(ctx echo.Context, ID uint) (data *model.StockOpnameProducts, err error)
	FindAllProducts(ctx echo.Context, filter *dto.StockOpnameProductFilter) (data []model.StockOpnameProducts, err error)
	ExportIritel(ctx echo.Context, req *dto.ExportIRitailStockOpnameRequest) (fileName, filePath string, err error)
	Export(ctx echo.Context, filter *dto.StockOpnameProductFilter) (fileName, filePath string, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.StockOpnames, err error)
	DeleteProductCount(ctx echo.Context, productID uint) (err error)
}

type stockOpnameService struct {
	opt Option
}

func NewStockOpnameService(opt Option) IStockOpnameService {
	return &stockOpnameService{
		opt: opt,
	}
}

func (s *stockOpnameService) Upload(ctx echo.Context) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	storeIDStr := actx.FormValue("store_id")
	dateStr := actx.FormValue("date")
	req := dto.UploadStockOpnameRequest{
		StoreID: storeIDStr,
		Date:    dateStr,
	}
	err = req.Validate()
	if err != nil {
		err = util.ErrRequestValidation(err.Error())
		return
	}

	store, err := s.opt.Repository.Store.FindStoreByID(ctx, cast.ToUint(storeIDStr))
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get store",
			zap.Error(err),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrRequestValidation("Data toko tidak ditemukan")
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}

	file, err := actx.FormFile("file")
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

	//Delete data if the date is same
	userID := actx.GetUserID()
	reqDate, _ := time.Parse(constant.FeDateFormat, req.Date)
	countByDate, err := s.opt.Repository.StockOpname.CountByDate(actx, reqDate)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error check stock opname by date",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal melakukan pengecekan stock opname berdasarkan tanggal")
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

	productTemplateColumnCount := 11
	requests := []dto.CreateStockOpnameProductRequest{}
	for row, record := range records {
		// Skip header
		if row == 0 {
			if len(record) != productTemplateColumnCount {
				err = util.ErrRequestValidation("Format template tidak valid")
				return
			}
			continue
		}

		var (
			organizationCode, itemCode, barCode, itemShortName, itemLongName, salesUnit, department string
			sellingPrice, stockIretailStorage, stockIretailDisplay, stockIretailOnline              decimal.Decimal
		)

		for colIdx, colCell := range record {
			switch colIdx {
			case 0:
				organizationCode = strings.TrimSpace(colCell)
				if organizationCode != store.StoreCode {
					err = util.ErrRequestValidation("Org code tidak sesuai dengan kode toko")
					return
				}
				break
			case 1:
				itemCode = strings.TrimSpace(colCell)
				break
			case 2:
				barCode = strings.TrimSpace(colCell)
				break
			case 3:
				itemShortName = strings.TrimSpace(colCell)
				break
			case 4:
				itemLongName = strings.TrimSpace(colCell)
				break
			case 5:
				salesUnit = strings.TrimSpace(colCell)
				break
			case 6:
				sellingPriceStr := strings.TrimSpace(colCell)
				if sellingPriceDecimal, errSellingPrice := decimal.NewFromString(sellingPriceStr); errSellingPrice != nil {
					err = util.ErrRequestValidation(fmt.Sprintf("Format harga jual tidak valid. Err: %s", errSellingPrice))
					return
				} else {
					sellingPrice = sellingPriceDecimal
				}
				break
			case 7:
				stockIretailDisplayStr := strings.TrimSpace(colCell)
				if stockIretailDisplayDecimal, errStockIretailDisplay := decimal.NewFromString(stockIretailDisplayStr); errStockIretailDisplay != nil {
					err = util.ErrRequestValidation(fmt.Sprintf("Stock IRetail display tidak valid. Err: %s", errStockIretailDisplay))
					return
				} else {
					stockIretailDisplay = stockIretailDisplayDecimal
				}
				break
			case 8:
				stockIretailStorageStr := strings.TrimSpace(colCell)
				if stockIretailStorageDecimal, errStockIretailStorage := decimal.NewFromString(stockIretailStorageStr); errStockIretailStorage != nil {
					err = util.ErrRequestValidation(fmt.Sprintf("Stock IRetail storage tidak valid. Err: %s", errStockIretailStorage))
					return
				} else {
					stockIretailStorage = stockIretailStorageDecimal
				}
				break
			case 9:
				stockIretailOnlineStr := strings.TrimSpace(colCell)
				if stockIretailOnlineDecimal, errStockIretailOnline := decimal.NewFromString(stockIretailOnlineStr); errStockIretailOnline != nil {
					err = util.ErrRequestValidation(fmt.Sprintf("Stock IRetail online tidak valid. Err: %s", errStockIretailOnline))
					return
				} else {
					stockIretailOnline = stockIretailOnlineDecimal
				}
				break
			case 10:
				department = strings.TrimSpace(colCell)
				break
			}
		}
		product := dto.CreateStockOpnameProductRequest{
			OrganizationCode:    organizationCode,
			ItemCode:            itemCode,
			Barcode:             barCode,
			ItemShortName:       itemShortName,
			ItemLongName:        itemLongName,
			SalesUnit:           salesUnit,
			SellingPrice:        sellingPrice,
			StockIretailDisplay: stockIretailDisplay,
			StockIretailStorage: stockIretailStorage,
			StockIretailOnline:  stockIretailOnline,
			Department:          department,
		}
		errValidate := product.Validate()
		if errValidate != nil {
			err = util.ErrRequestValidation(errValidate.Error())
			return
		}
		requests = append(requests, product)
	}
	products := []model.StockOpnameProducts{}
	for _, r := range requests {
		products = append(products, model.StockOpnameProducts{
			OrgCode:             r.OrganizationCode,
			ItemCode:            r.ItemCode,
			Barcode:             r.Barcode,
			ItemShortName:       r.ItemShortName,
			ItemLongName:        r.ItemLongName,
			SalesUnit:           r.SalesUnit,
			SellingPrice:        r.SellingPrice,
			StockIretailDisplay: r.StockIretailDisplay,
			StockIretailStorage: r.StockIretailStorage,
			StockIretailOnline:  r.StockIretailOnline,
			Department:          r.Department,
		})
	}

	tx := s.opt.DB.Begin()
	if tx.Error != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create db transaction",
			zap.Error(tx.Error),
		)
		err = util.ErrInternalServerError()
		return
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback().Error
			if errRollback != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create order",
					zap.Error(errRollback),
				)
			}
		} else {
			errCommit := tx.Commit().Error
			if errCommit != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create order",
					zap.Error(errCommit),
				)
			}
		}
	}()
	if countByDate > 0 {
		err = s.opt.Repository.StockOpname.DeleteByDateAndStore(actx, reqDate, store.ID, userID, tx)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete stock opname by date",
				zap.Error(tx.Error),
			)
			err = util.ErrInternalServerError()
		}
	}

	stockOpname := model.StockOpnames{
		StoreID:         cast.ToUint(storeIDStr),
		StockOpnameDate: reqDate,
		Status:          constant.StockOpnameStatusFirstCalculation,
		CreatedBy:       userID,
		UpdatedBy:       userID,
		Products:        products,
	}

	err = s.opt.Repository.StockOpname.Create(actx, &stockOpname, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create stock opname",
			zap.Error(tx.Error),
		)
		err = util.ErrInternalServerError()
	}
	return
}

func (s *stockOpnameService) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.StockOpnameFilter) (data []model.StockOpnames, count int64, err error) {
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.StockOpname.Count(ctx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get stock opname count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.StockOpname.Find(ctx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get stock opname",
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

func (s *stockOpnameService) FindProducts(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.StockOpnameProductFilter) (data []model.StockOpnameProducts, count int64, err error) {
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.StockOpname.CountProducts(ctx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get stock opname product count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.StockOpname.FindProducts(ctx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get stock opname products",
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

func (s *stockOpnameService) FindCalculationByAreaAndProductID(ctx echo.Context, area string, productID uint) (data *model.StockOpnameProductCalculations, err error) {
	product, err := s.opt.Repository.StockOpname.FindStockOpnameProductByID(ctx, productID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get calculation by area and product id",
			zap.Error(err),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan produk")
		}
	}
	data, err = s.opt.Repository.StockOpname.FindCalculationByAreaAndProductID(ctx, constant.MapStockOpnameStatusToCalculationSession[product.StockOpname.Status], area, productID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get calculation by area and product id",
			zap.Error(err),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan data perhitungan produk")
		}
	}
	return
}

func (s *stockOpnameService) AddProductCount(ctx echo.Context, req *dto.AddProductCountRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	product, err := s.opt.Repository.StockOpname.FindStockOpnameProductByID(actx, req.StockOpnameProductID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get stock opname product",
			zap.Error(err),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}
	if product.StockOpname.Status == constant.StockOpnameStatusDone {
		err = util.ErrRequestValidation("Proses tidak dapat dilanjutkan karena stock opname telah selesai.")
		return
	}
	userID := actx.GetUserID()
	session := constant.MapStockOpnameStatusToCalculationSession[product.StockOpname.Status]
	data := model.StockOpnameProductCalculations{
		StockOpnameProductID: req.StockOpnameProductID,
		Location:             req.Location,
		Area:                 req.Area,
		Qty:                  req.Qty,
		Session:              session,
		CreatedAt:            time.Now(),
		CreatedBy:            userID,
	}

	tx := s.opt.DB.Begin()
	if tx.Error != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create db transaction",
			zap.Error(tx.Error),
		)
		err = util.ErrInternalServerError()
		return
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback().Error
			if errRollback != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error add product count",
					zap.Error(errRollback),
				)
			}
		} else {
			errCommit := tx.Commit().Error
			if errCommit != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error add product count",
					zap.Error(errCommit),
				)
			}
		}
	}()

	err = s.opt.Repository.StockOpname.CreateProductCalculation(actx, &data, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create stock opname product calculation",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
	}

	err = s.opt.Repository.StockOpname.UpdateStockOpnameProductCalculationSummary(actx, session, req.StockOpnameProductID, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update stock opname product summary",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
	}
	return
}

func (s *stockOpnameService) UpdateStatusStockOpname(ctx echo.Context, ID uint) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	stockOpname, err := s.opt.Repository.StockOpname.FindByID(actx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get stock opname by id",
			zap.Error(err),
			zap.Uint("Stock opname ID", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}
	if stockOpname.Status == constant.StockOpnameStatusDone {
		return
	}
	var nextStatus string
	switch stockOpname.Status {
	case constant.StockOpnameStatusFirstCalculation:
		nextStatus = constant.StockOpnameStatusSecondCalculation
		break
	case constant.StockOpnameStatusSecondCalculation:
		nextStatus = constant.StockOpnameStatusDone
		break
	}

	dataUpdate := model.StockOpnames{
		Status:    nextStatus,
		UpdatedBy: actx.GetUserID(),
	}
	tx := s.opt.DB.Begin()
	if tx.Error != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create db transaction",
			zap.Error(tx.Error),
		)
		err = util.ErrInternalServerError()
		return
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback().Error
			if errRollback != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create order",
					zap.Error(errRollback),
				)
			}
		} else {
			errCommit := tx.Commit().Error
			if errCommit != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create order",
					zap.Error(errCommit),
				)
			}
		}
	}()
	err = s.opt.Repository.StockOpname.Update(actx, ID, dataUpdate, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update stock opname status",
			zap.Error(err),
			zap.Uint("Stock opname ID", ID),
		)
		err = util.ErrInternalServerError()
	}
	if nextStatus == constant.StockOpnameStatusSecondCalculation {
		err = s.opt.Repository.StockOpname.InsertSecondCalculationData(ctx, ID, tx)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error insert second calculation data",
				zap.Error(err),
				zap.Uint("Stock opname ID", ID),
			)
			err = util.ErrInternalServerError()
		}
		err = s.opt.Repository.StockOpname.SetSecondCalculationData(ctx, ID, tx)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error set second calculation data",
				zap.Error(err),
				zap.Uint("Stock opname ID", ID),
			)
			err = util.ErrInternalServerError()
		}
	}
	return
}

func (s *stockOpnameService) UpdateProductCount(ctx echo.Context, req *dto.UpdateProductCountRequest) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	stockOpnameProductCalculation, err := s.opt.Repository.StockOpname.FindStockOpnameProductCalculationByID(ctx, req.ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get stock opname product calculation data",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	var dataUpdate model.StockOpnameProductCalculations
	if req.Action == constant.UpdateProductCountActionAdd {
		dataUpdate = model.StockOpnameProductCalculations{
			Qty:       req.Qty.Add(stockOpnameProductCalculation.Qty),
			UpdatedAt: null.NewTime(time.Now(), true),
			UpdatedBy: null.NewInt(cast.ToInt64(actx.GetUserID()), true),
		}
	} else if req.Action == constant.UpdateProductCountActionUpdate {
		dataUpdate = model.StockOpnameProductCalculations{
			Qty:       req.Qty,
			UpdatedAt: null.NewTime(time.Now(), true),
			UpdatedBy: null.NewInt(cast.ToInt64(actx.GetUserID()), true),
		}
	}

	tx := s.opt.DB.Begin()
	if tx.Error != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create db transaction",
			zap.Error(tx.Error),
		)
		err = util.ErrInternalServerError()
		return
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback().Error
			if errRollback != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update product count",
					zap.Error(errRollback),
				)
			}
		} else {
			errCommit := tx.Commit().Error
			if errCommit != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update product count",
					zap.Error(errCommit),
				)
			}
		}
	}()
	err = s.opt.Repository.StockOpname.UpdateStockOpnameProductCalculation(actx, req.ID, dataUpdate, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update stock opname product calculation data",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	err = s.opt.Repository.StockOpname.UpdateStockOpnameProductCalculationSummary(actx, stockOpnameProductCalculation.Session, stockOpnameProductCalculation.StockOpnameProductID, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update stock opname product summary",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
	}
	return
}

func (s *stockOpnameService) FindStockOpnameProductByID(ctx echo.Context, ID uint) (data *model.StockOpnameProducts, err error) {
	data, err = s.opt.Repository.StockOpname.FindStockOpnameProductByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get stock opname product by id",
			zap.Error(err),
			zap.Uint("stock opname product id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan produk stok opname melalui ID")
		}
	}
	return
}

func (s *stockOpnameService) FindAllProducts(ctx echo.Context, filter *dto.StockOpnameProductFilter) (data []model.StockOpnameProducts, err error) {
	data, err = s.opt.Repository.StockOpname.FindAllProducts(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get stock opname products",
			zap.Error(err),
		)
		err = util.ErrFailedFetchData()
	}

	return
}

func (s *stockOpnameService) ExportIritel(ctx echo.Context, req *dto.ExportIRitailStockOpnameRequest) (fileName, filePath string, err error) {
	stockOpname, err := s.opt.Repository.StockOpname.FindByID(ctx, req.StockOpnameID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get stock opname by id",
			zap.Error(err),
			zap.Uint("stock opname id", req.StockOpnameID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan data stok opname melalui ID")
		}
	}
	filterProduct := dto.StockOpnameProductFilter{
		StockOpnameID: &req.StockOpnameID,
	}
	products, err := s.opt.Repository.StockOpname.FindAllProducts(ctx, &filterProduct)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get stock opname products",
			zap.Error(err),
			zap.Uint("stock opname id", req.StockOpnameID),
		)
		err = util.ErrInternalServerError()
		return
	}
	var (
		adj0DisplayItemCode           []string
		adj0StorageItemCode           []string
		adj0OnlineItemCode            []string
		stockTakeCountDisplayItemCode []string
		stockTakeCountStorageItemCode []string
		stockTakeCountOnlineItemCode  []string
	)
	for _, p := range products {
		if p.StockSecondCalculationDisplay.Equals(decimal.Zero) {
			adj0DisplayItemCode = append(adj0DisplayItemCode, p.ItemCode)
		}
		if p.StockSecondCalculationStorage.Equals(decimal.Zero) {
			adj0StorageItemCode = append(adj0StorageItemCode, p.ItemCode)
		}
		if p.StockSecondCalculationOnline.Equals(decimal.Zero) {
			adj0OnlineItemCode = append(adj0OnlineItemCode, p.ItemCode)
		}
		if p.StockSecondCalculationDisplay.GreaterThan(decimal.Zero) {
			qty := p.StockSecondCalculationDisplay.String()
			stockTakeCountDisplayItemCode = append(stockTakeCountDisplayItemCode, p.ItemCode+"|"+qty)
		}
		if p.StockSecondCalculationStorage.GreaterThan(decimal.Zero) {
			qty := p.StockSecondCalculationStorage.String()
			stockTakeCountStorageItemCode = append(stockTakeCountStorageItemCode, p.ItemCode+"|"+qty)
		}
		if p.StockSecondCalculationOnline.GreaterThan(decimal.Zero) {
			qty := p.StockSecondCalculationOnline.String()
			stockTakeCountOnlineItemCode = append(stockTakeCountOnlineItemCode, p.ItemCode+"|"+qty)
		}
	}

	var filePaths []string
	if len(adj0DisplayItemCode) > 0 {
		file := fmt.Sprintf("adj0_%s_display_%s.txt", stockOpname.Store.StoreCode, stockOpname.StockOpnameDate.Format("020106"))
		path := s.opt.Config.TempFilePath + "/" + file
		f, errCreateFile := os.Create(path)
		if errCreateFile != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to create file",
				zap.Error(err),
				zap.Uint("stock opname id", req.StockOpnameID),
			)
			err = util.ErrInternalServerError()
			return
		}
		defer f.Close()
		_, errWrite := f.WriteString(fmt.Sprintf("ITEM CODE|STORE LOCATION|BATCH NO|EXPIRY DATE|QTY\n"))
		if errWrite != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to write file",
				zap.Error(err),
				zap.Uint("stock opname id", req.StockOpnameID),
			)
			err = util.ErrInternalServerError()
			return
		}
		for _, adj := range adj0DisplayItemCode {
			_, errWrite = f.WriteString(fmt.Sprintf("%s|STOCK LOCATION (DISPLAY)|||0\n", adj))
		}
		filePaths = append(filePaths, path)
	}
	if len(adj0StorageItemCode) > 0 {
		file := fmt.Sprintf("adj0_%s_storage_%s.txt", stockOpname.Store.StoreCode, stockOpname.StockOpnameDate.Format("020106"))
		path := s.opt.Config.TempFilePath + "/" + file
		f, errCreateFile := os.Create(path)
		if errCreateFile != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to create file",
				zap.Error(err),
				zap.Uint("stock opname id", req.StockOpnameID),
			)
			err = util.ErrInternalServerError()
			return
		}
		defer f.Close()
		_, errWrite := f.WriteString(fmt.Sprintf("ITEM CODE|STORE LOCATION|BATCH NO|EXPIRY DATE|QTY\n"))
		if errWrite != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to write file",
				zap.Error(err),
				zap.Uint("stock opname id", req.StockOpnameID),
			)
			err = util.ErrInternalServerError()
			return
		}
		for _, adj := range adj0StorageItemCode {
			_, errWrite = f.WriteString(fmt.Sprintf("%s|STORE STORAGE|||0\n", adj))
		}
		filePaths = append(filePaths, path)
	}
	if len(adj0OnlineItemCode) > 0 {
		file := fmt.Sprintf("adj0_%s_online_%s.txt", stockOpname.Store.StoreCode, stockOpname.StockOpnameDate.Format("020106"))
		path := s.opt.Config.TempFilePath + "/" + file
		f, errCreateFile := os.Create(path)
		if errCreateFile != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to create file",
				zap.Error(err),
				zap.Uint("stock opname id", req.StockOpnameID),
			)
			err = util.ErrInternalServerError()
			return
		}
		defer f.Close()
		_, errWrite := f.WriteString(fmt.Sprintf("ITEM CODE|STORE LOCATION|BATCH NO|EXPIRY DATE|QTY\n"))
		if errWrite != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to write file",
				zap.Error(err),
				zap.Uint("stock opname id", req.StockOpnameID),
			)
			err = util.ErrInternalServerError()
			return
		}
		for _, adj := range adj0OnlineItemCode {
			_, errWrite = f.WriteString(fmt.Sprintf("%s|ONLINE|||0\n", adj))
		}
		filePaths = append(filePaths, path)
	}
	if len(stockTakeCountDisplayItemCode) > 0 {
		//3.StockTakeCount - DISPLAY
		file := fmt.Sprintf("%s_display_%s.txt", stockOpname.Store.StoreCode, stockOpname.StockOpnameDate.Format("020106"))
		path := s.opt.Config.TempFilePath + "/" + file
		f, errCreateFile := os.Create(path)
		if errCreateFile != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to create file",
				zap.Error(err),
				zap.Uint("stock opname id", req.StockOpnameID),
			)
			err = util.ErrInternalServerError()
			return
		}
		defer f.Close()
		_, errWrite := f.WriteString(fmt.Sprintf("barcode|BatchSrNo| Qty |UOM|RefDocNo|StorageLoc\n"))
		if errWrite != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to write file",
				zap.Error(err),
				zap.Uint("stock opname id", req.StockOpnameID),
			)
			err = util.ErrInternalServerError()
			return
		}
		for _, data := range stockTakeCountDisplayItemCode {
			dataSplit := strings.Split(data, "|")
			_, errWrite = f.WriteString(fmt.Sprintf("%s|| %s ||%s|DISPLAY0001\n", dataSplit[0], dataSplit[1], req.RefDocNo))
		}
		filePaths = append(filePaths, path)
	}
	if len(stockTakeCountStorageItemCode) > 0 {
		//3.StockTakeCount - STORAGE
		file := fmt.Sprintf("%s_storage_%s.txt", stockOpname.Store.StoreCode, stockOpname.StockOpnameDate.Format("020106"))
		path := s.opt.Config.TempFilePath + "/" + file
		f, errCreateFile := os.Create(path)
		if errCreateFile != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to create file",
				zap.Error(err),
				zap.Uint("stock opname id", req.StockOpnameID),
			)
			err = util.ErrInternalServerError()
			return
		}
		defer f.Close()
		_, errWrite := f.WriteString(fmt.Sprintf("barcode|BatchSrNo| Qty |UOM|RefDocNo|StorageLoc\n"))
		if errWrite != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to write file",
				zap.Error(err),
				zap.Uint("stock opname id", req.StockOpnameID),
			)
			err = util.ErrInternalServerError()
			return
		}
		for _, data := range stockTakeCountStorageItemCode {
			dataSplit := strings.Split(data, "|")
			_, errWrite = f.WriteString(fmt.Sprintf("%s||%s||%s|STORAGE0001\n", dataSplit[0], dataSplit[1], req.RefDocNo))
		}
		filePaths = append(filePaths, path)
	}
	if len(stockTakeCountOnlineItemCode) > 0 {
		//3.StockTakeCount - Online
		file := fmt.Sprintf("%s_online_%s.txt", stockOpname.Store.StoreCode, stockOpname.StockOpnameDate.Format("020106"))
		path := s.opt.Config.TempFilePath + "/" + file
		f, errCreateFile := os.Create(path)
		if errCreateFile != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to create file",
				zap.Error(err),
				zap.Uint("stock opname id", req.StockOpnameID),
			)
			err = util.ErrInternalServerError()
			return
		}
		defer f.Close()
		_, errWrite := f.WriteString(fmt.Sprintf("barcode|BatchSrNo| Qty |UOM|RefDocNo|StorageLoc\n"))
		if errWrite != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to write file",
				zap.Error(err),
				zap.Uint("stock opname id", req.StockOpnameID),
			)
			err = util.ErrInternalServerError()
			return
		}
		for _, data := range stockTakeCountOnlineItemCode {
			dataSplit := strings.Split(data, "|")
			_, errWrite = f.WriteString(fmt.Sprintf("%s||%s||%s|OL0001\n", dataSplit[0], dataSplit[1], req.RefDocNo))
		}
		filePaths = append(filePaths, path)
	}
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	fileName = fmt.Sprintf("report_stock_opname_%s.zip", time.Now().Format("20060102150405"))
	filePath = s.opt.Config.TempFilePath + "/" + fileName
	zipFile, err := os.OpenFile(filePath, flags, 0644)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to create zip file",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	zipw := zip.NewWriter(zipFile)
	defer func() {
		if len(filePaths) > 0 {
			// delete temp files
			for _, e := range filePaths {
				os.Remove(e)
			}
		}
		zipw.Close()
	}()
	for _, fp := range filePaths {
		if errAppendZip := s.appendFilesToZipFile(fp, zipw); err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to add file to zip",
				zap.Error(errAppendZip),
			)
			err = util.ErrInternalServerError()
			return
		}
	}
	return
}

func (s *stockOpnameService) appendFilesToZipFile(filePath string, zipw *zip.Writer) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open %s: %s", filePath, err)
	}
	defer file.Close()
	filename := filepath.Base(filePath)
	wr, err := zipw.Create(filename)
	if err != nil {
		msg := "failed to create entry for %s in zip file: %s"
		return fmt.Errorf(msg, filename, err)
	}

	if _, err := io.Copy(wr, file); err != nil {
		return fmt.Errorf("failed to write %s to zip: %s", filename, err)
	}

	return nil
}

func (s *stockOpnameService) Export(ctx echo.Context, filter *dto.StockOpnameProductFilter) (fileName, filePath string, err error) {
	data, err := s.opt.Repository.StockOpname.FindAllProducts(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error get stock opname products",
			zap.Error(err),
		)
		return
	}
	f := excelize.NewFile()
	defer func() {
		if err = f.Close(); err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to close generated excel file",
				zap.Error(err),
			)
			err = util.ErrInternalServerError()
		}
	}()
	// Create a new sheet.
	index, err := f.NewSheet("Sheet1")
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to generate excel file",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	f.MergeCell("Sheet1", "A1", "H1")
	f.SetCellValue("Sheet1", "A1", "Mater Data")
	f.MergeCell("Sheet1", "I1", "L1")
	f.SetCellValue("Sheet1", "I1", "SoH Sistem IRetail")
	f.MergeCell("Sheet1", "M1", "O1")
	f.SetCellValue("Sheet1", "M1", "Hitung Pertama Fisik Lokasi Storage")
	f.MergeCell("Sheet1", "P1", "R1")
	f.SetCellValue("Sheet1", "P1", "Hitung Pertama Fisik Lokasi Display")
	f.MergeCell("Sheet1", "S1", "U1")
	f.SetCellValue("Sheet1", "S1", "Hitung Pertama Fisik Lokasi Online")
	f.MergeCell("Sheet1", "V1", "X1")
	f.SetCellValue("Sheet1", "V1", "Hitung Pertama Fisik Total (Storage + Display + Online)")
	f.SetCellValue("Sheet1", "Y1", "Keterangan")
	f.MergeCell("Sheet1", "Z1", "AB1")
	f.SetCellValue("Sheet1", "Z1", "Hitung Kedua Fisik Lokasi Storage")
	f.MergeCell("Sheet1", "AC1", "AE1")
	f.SetCellValue("Sheet1", "AC1", "Hitung Kedua Fisik Lokasi Display")
	f.MergeCell("Sheet1", "AF1", "AH1")
	f.SetCellValue("Sheet1", "AF1", "Hitung Kedua Fisik Lokasi Online")
	f.MergeCell("Sheet1", "AI1", "AK1")
	f.SetCellValue("Sheet1", "AI1", "Hitung Kedua Fisik Total (Storage + Display)")
	f.SetCellValue("Sheet1", "AL1", "Keterangan")
	f.SetCellValue("Sheet1", "A2", "No")
	f.SetCellValue("Sheet1", "B2", "Org. Code")
	f.SetCellValue("Sheet1", "C2", "Item Code")
	f.SetCellValue("Sheet1", "D2", "Barcode Number")
	f.SetCellValue("Sheet1", "E2", "Item Short Name")
	f.SetCellValue("Sheet1", "F2", "Item Long Name")
	f.SetCellValue("Sheet1", "G2", "UoM")
	f.SetCellValue("Sheet1", "H2", "Harga Jual")
	f.SetCellValue("Sheet1", "I2", "Stock IRetail Display")
	f.SetCellValue("Sheet1", "J2", "Stock IRetail Storage")
	f.SetCellValue("Sheet1", "K2", "Stock IRetail Online")
	f.SetCellValue("Sheet1", "L2", "Stock IRetail Total")
	f.SetCellValue("Sheet1", "M2", "Fisik Total Storage")
	f.SetCellValue("Sheet1", "N2", "Storage Varian Qty")
	f.SetCellValue("Sheet1", "O2", "Storage Varian Value")
	f.SetCellValue("Sheet1", "P2", "Fisik Total Display")
	f.SetCellValue("Sheet1", "Q2", "Display Varian Qty")
	f.SetCellValue("Sheet1", "R2", "Display Varian Value")
	f.SetCellValue("Sheet1", "S2", "Fisik Total Online")
	f.SetCellValue("Sheet1", "T2", "Online Varian Qty")
	f.SetCellValue("Sheet1", "U2", "Online Varian Value")
	f.SetCellValue("Sheet1", "V2", "Fisik Display + Storage + Online")
	f.SetCellValue("Sheet1", "W2", "Varian Qty")
	f.SetCellValue("Sheet1", "X2", "Varian Value")
	f.SetCellValue("Sheet1", "Y2", "Ket")
	f.SetCellValue("Sheet1", "Z2", "Fisik Total Storage")
	f.SetCellValue("Sheet1", "AA2", "Storage Varian Qty")
	f.SetCellValue("Sheet1", "AB2", "Storage Varian Value")
	f.SetCellValue("Sheet1", "AC2", "Fisik Total Display")
	f.SetCellValue("Sheet1", "AD2", "Display Varian Qty")
	f.SetCellValue("Sheet1", "AE2", "Display Varian Value")
	f.SetCellValue("Sheet1", "AF2", "Fisik Total Online")
	f.SetCellValue("Sheet1", "AG2", "Online Varian Qty")
	f.SetCellValue("Sheet1", "AH2", "Online Varian Value")
	f.SetCellValue("Sheet1", "AI2", "Fisik Display + Storage + Online")
	f.SetCellValue("Sheet1", "AJ2", "Varian Qty")
	f.SetCellValue("Sheet1", "AK2", "Varian Value")
	f.SetCellValue("Sheet1", "AL2", "Ket")

	i := 3
	for _, d := range data {
		iRetailStockTotal := d.StockIretailStorage.Add(d.StockIretailDisplay).Add(d.StockIretailOnline)
		firstCalculationTotal := d.StockFirstCalculationDisplay.Add(d.StockFirstCalculationStorage).Add(d.StockFirstCalculationOnline)
		secondCalculationTotal := d.StockSecondCalculationDisplay.Add(d.StockSecondCalculationStorage).Add(d.StockSecondCalculationOnline)
		f.SetCellValue("Sheet1", fmt.Sprintf("A%d", i), i-2)
		f.SetCellValue("Sheet1", fmt.Sprintf("B%d", i), d.OrgCode)
		f.SetCellValue("Sheet1", fmt.Sprintf("C%d", i), d.ItemCode)
		f.SetCellValue("Sheet1", fmt.Sprintf("D%d", i), d.Barcode)
		f.SetCellValue("Sheet1", fmt.Sprintf("E%d", i), d.ItemShortName)
		f.SetCellValue("Sheet1", fmt.Sprintf("F%d", i), d.ItemLongName)
		f.SetCellValue("Sheet1", fmt.Sprintf("G%d", i), d.SalesUnit)
		f.SetCellValue("Sheet1", fmt.Sprintf("H%d", i), d.SellingPrice.StringFixed(2))
		f.SetCellValue("Sheet1", fmt.Sprintf("I%d", i), d.StockIretailDisplay.String())
		f.SetCellValue("Sheet1", fmt.Sprintf("J%d", i), d.StockIretailStorage.String())
		f.SetCellValue("Sheet1", fmt.Sprintf("K%d", i), d.StockIretailOnline.String())
		f.SetCellValue("Sheet1", fmt.Sprintf("L%d", i), iRetailStockTotal.String())
		f.SetCellValue("Sheet1", fmt.Sprintf("M%d", i), d.StockFirstCalculationStorage.String())
		f.SetCellValue("Sheet1", fmt.Sprintf("N%d", i), d.StockFirstCalculationStorage.Sub(d.StockIretailStorage).String())
		f.SetCellValue("Sheet1", fmt.Sprintf("O%d", i), d.StockFirstCalculationStorage.Sub(d.StockIretailStorage).Mul(d.SellingPrice).StringFixed(2))
		f.SetCellValue("Sheet1", fmt.Sprintf("P%d", i), d.StockFirstCalculationDisplay.String())
		f.SetCellValue("Sheet1", fmt.Sprintf("Q%d", i), d.StockFirstCalculationDisplay.Sub(d.StockIretailDisplay).String())
		f.SetCellValue("Sheet1", fmt.Sprintf("R%d", i), d.StockFirstCalculationDisplay.Sub(d.StockIretailDisplay).Mul(d.SellingPrice).StringFixed(2))
		f.SetCellValue("Sheet1", fmt.Sprintf("S%d", i), d.StockFirstCalculationOnline.String())
		f.SetCellValue("Sheet1", fmt.Sprintf("T%d", i), d.StockFirstCalculationOnline.Sub(d.StockIretailOnline).String())
		f.SetCellValue("Sheet1", fmt.Sprintf("U%d", i), d.StockFirstCalculationOnline.Sub(d.StockIretailOnline).Mul(d.SellingPrice).StringFixed(2))
		f.SetCellValue("Sheet1", fmt.Sprintf("V%d", i), firstCalculationTotal.String())
		f.SetCellValue("Sheet1", fmt.Sprintf("W%d", i), firstCalculationTotal.Sub(iRetailStockTotal).String())
		f.SetCellValue("Sheet1", fmt.Sprintf("X%d", i), firstCalculationTotal.Sub(iRetailStockTotal).Mul(d.SellingPrice).String())
		f.SetCellValue("Sheet1", fmt.Sprintf("Y%d", i), util.GetCalculationStatusByVarian(firstCalculationTotal.Sub(iRetailStockTotal)))
		f.SetCellValue("Sheet1", fmt.Sprintf("Z%d", i), d.StockSecondCalculationStorage.String())
		f.SetCellValue("Sheet1", fmt.Sprintf("AA%d", i), d.StockSecondCalculationStorage.Sub(d.StockIretailStorage).String())
		f.SetCellValue("Sheet1", fmt.Sprintf("AB%d", i), d.StockSecondCalculationStorage.Sub(d.StockIretailStorage).Mul(d.SellingPrice).StringFixed(2))
		f.SetCellValue("Sheet1", fmt.Sprintf("AC%d", i), d.StockSecondCalculationDisplay.String())
		f.SetCellValue("Sheet1", fmt.Sprintf("AD%d", i), d.StockSecondCalculationDisplay.Sub(d.StockIretailDisplay).String())
		f.SetCellValue("Sheet1", fmt.Sprintf("AE%d", i), d.StockSecondCalculationDisplay.Sub(d.StockIretailDisplay).Mul(d.SellingPrice).StringFixed(2))
		f.SetCellValue("Sheet1", fmt.Sprintf("AF%d", i), d.StockSecondCalculationOnline.String())
		f.SetCellValue("Sheet1", fmt.Sprintf("AG%d", i), d.StockSecondCalculationOnline.Sub(d.StockIretailOnline).String())
		f.SetCellValue("Sheet1", fmt.Sprintf("AH%d", i), d.StockSecondCalculationOnline.Sub(d.StockIretailOnline).Mul(d.SellingPrice).StringFixed(2))
		f.SetCellValue("Sheet1", fmt.Sprintf("AI%d", i), secondCalculationTotal.String())
		f.SetCellValue("Sheet1", fmt.Sprintf("AJ%d", i), secondCalculationTotal.Sub(iRetailStockTotal).String())
		f.SetCellValue("Sheet1", fmt.Sprintf("AK%d", i), secondCalculationTotal.Sub(iRetailStockTotal).Mul(d.SellingPrice).String())
		f.SetCellValue("Sheet1", fmt.Sprintf("AL%d", i), util.GetCalculationStatusByVarian(secondCalculationTotal.Sub(iRetailStockTotal)))
		i++
	}
	f.SetActiveSheet(index)
	fileName = fmt.Sprintf("stock-opname-report-%s.xlsx", time.Now().Format("20060102150405"))
	filePath = s.opt.Config.TempFilePath + "/" + fileName
	if err = f.SaveAs(filePath); err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to save excel file",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	return
}

func (s *stockOpnameService) FindByID(ctx echo.Context, ID uint) (data *model.StockOpnames, err error) {
	data, err = s.opt.Repository.StockOpname.FindByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get stock opname by id",
			zap.Error(err),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan data stock opname")
		}
	}
	return
}

func (s *stockOpnameService) DeleteProductCount(ctx echo.Context, productID uint) (err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	stockOpnameProductCalculation, err := s.opt.Repository.StockOpname.FindStockOpnameProductCalculationByID(ctx, productID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get stock opname product calculation data",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	tx := s.opt.DB.Begin()
	if tx.Error != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create db transaction",
			zap.Error(tx.Error),
		)
		err = util.ErrInternalServerError()
		return
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback().Error
			if errRollback != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete product count",
					zap.Error(errRollback),
				)
			}
		} else {
			errCommit := tx.Commit().Error
			if errCommit != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete product count",
					zap.Error(errCommit),
				)
			}
		}
	}()
	err = s.opt.Repository.StockOpname.DeleteStockOpnameProductCalculation(actx, productID, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error delete stock opname product calculation data",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	err = s.opt.Repository.StockOpname.UpdateStockOpnameProductCalculationSummary(actx, stockOpnameProductCalculation.Session, stockOpnameProductCalculation.StockOpnameProductID, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update stock opname product summary",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
	}
	return
}
