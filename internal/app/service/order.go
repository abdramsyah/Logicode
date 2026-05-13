package service

import (
	"archive/zip"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/guregu/null"
	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type IOrderService interface {
	Create(ctx echo.Context, req *dto.OrderRequest) (order model.Orders, err error)
	FindOrderHistories(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderHistoryFilter) (data []model.OrderHistory, count int64, err error)
	FindByID(ctx echo.Context, ID uint) (data *model.Orders, refundHistory *model.RefundHistories, err error)
	// Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderFilter) (data []model.Orders, count int64, err error)
	Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderFilter) (data []model.OrdersNew, count int64, err error)
	Export(ctx echo.Context, filter *dto.OrderFilter) (fileName, filePath string, err error)
	ExportIritel(ctx echo.Context, filter *dto.OrderFilter) (fileName, filePath string, err error)
	ExportIritelXls(ctx echo.Context, filter *dto.OrderFilter) (fileName, filePath string, err error)
	VoidAuthorization(ctx echo.Context, req *dto.LoginRequest) (err error)
	Refund(ctx echo.Context, req *dto.RefundRequest) (order model.Orders, err error)
	FindOrderProductsByOrderID(ctx echo.Context, orderID uint) (products []model.OrderProducts, err error)

	// Report
	FindReportOrder(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderFilter) (data []model.OrdersNew, count int64, err error)
}

type orderService struct {
	opt Option
}

func NewOrderService(opt Option) IOrderService {
	return &orderService{
		opt: opt,
	}
}

func (s *orderService) Create(ctx echo.Context, req *dto.OrderRequest) (order model.Orders, err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	// orderCodeInv, err := s.opt.Repository.Order.FindByID(actx)
	orderCodeInv, err := s.opt.Repository.Order.FindLastCodeOrder(actx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrInternalServerError()
		}
		return
	}
	// INV/ORDER/280225/890
	fmt.Println("purchaseCodeInv: ", orderCodeInv.OrderNo)
	orderDate := time.Now()
	formattedDate := orderDate.Format("060102")

	splitCode := strings.Split(orderCodeInv.OrderNo, "/")
	lastNumberInv, err := strconv.Atoi(splitCode[3])
	if err != nil {
		fmt.Println("[ERROR] tidak bisa mengkonversi nomor terakhir: ", err)
		return
	}
	lastNumberInv++

	newInvNo := fmt.Sprintf("INV/PURCHASE/%s/%d", formattedDate, lastNumberInv)

	userID := actx.GetUserID()
	newOrder := model.Orders{
		OrderNo: newInvNo,
		// 	// Total:                req.Total,
		// 	// TotalDiscount:        req.TotalDiscount,
		// 	// NetValue:             req.NetValue,
		// 	// TotawlReceived:        req.TotalReceived,
		// 	// BalancePaid:          req.BalancePaid,
		// 	// PaymentMethodID:      req.PaymentMethodID,
		// 	// StoreID:              uint(userID),
		// 	// ProviderMerchantID:   null.NewInt(int64(req.ProviderMerchantID), req.ProviderMerchantID!= 0),
		// 	// BankRefno:            null.NewString(req.BankRefNo, req.BankRefNo!= ""),
		// 	// QrisRaw:              null.NewString(req.QrisRaw, req.QrisRaw!= ""),
		// 	// BankCardNo:           null.NewString(req.BankCardNo, req.BankCardNo!= ""),
		// 	// QrID:                 null.NewString(req.QrID, req.QrID!= ""),
		// 	// CustomerPhoneNumber:  null.NewString(req.CustomerPhoneNumber, req.CustomerPhoneNumber!= ""),
		// 	// CreatedAt:            time.Now(),
		// 	// CreatedBy:            actx.GetUserID(),
		// 	// PendingTransactionID: req.PendingTransactionID,
		// 	// TransactionType:      constant.OrderTransactionTypeSales,
		// 	// Total:                req.Total,
		// 	// TotalDiscount:        req.TotalDiscount,
		CreatedBy: userID,
	}

	fmt.Println("[LOG] : ", newOrder)

	// if !user.StoreID.Valid {
	// 	err = util.ErrUnknownError("Transaksi hanya dapat dilakukan oleh user toko")
	// 	return
	// }
	// if req.ProviderMerchantID != 0 {
	// 	_, errGetProviderMerchant := s.opt.Repository.ProviderMerchant.FindByID(actx, req.ProviderMerchantID)
	// 	if errGetProviderMerchant != nil {
	// 		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get provider merchant by ID",
	// 			zap.Error(errGetProviderMerchant),
	// 		)
	// 		err = util.ErrUnknownError("Gagal mendapatkan data provider merchant")
	// 		return
	// 	}
	// }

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

	// var (
	// 	inclusiveBillAmount  decimal.Decimal
	// 	inclusiveTotalTax    decimal.Decimal
	// 	nonTaxableBillAmount decimal.Decimal
	// 	orderProducts        []model.OrderProducts
	// )
	// for _, op := range req.Products {
	// 	if op.IsVoid {
	// 		continue
	// 	}
	// 	if op.TaxValue != 0 {
	// 		inclusiveBillAmount = inclusiveBillAmount.Add(op.TotalPrice.Sub(op.TotalDiscount).Sub(op.TotalTax))
	// 		inclusiveTotalTax = inclusiveTotalTax.Add(op.TotalTax)
	// 	} else {
	// 		nonTaxableBillAmount = nonTaxableBillAmount.Add(op.TotalPrice.Sub(op.TotalDiscount))
	// 	}
	// }
	order = model.Orders{
		OrderNo: newInvNo,
		// Total:                req.Total,
		// TotalDiscount:        req.TotalDiscount,
		// NetValue:             req.NetValue,
		// TotalReceived:        req.TotalReceived,
		// BalancePaid:          req.BalancePaid,
		// PaymentMethodID:      req.PaymentMethodID,
		// StoreID:              uint(user.StoreID.Int64),
		// ProviderMerchantID:   null.NewInt(int64(req.ProviderMerchantID), req.ProviderMerchantID != 0),
		// BankRefno:            null.NewString(req.BankRefNo, req.BankRefNo != ""),
		// QrisRaw:              null.NewString(req.QrisRaw, req.QrisRaw != ""),
		// BankCardNo:           null.NewString(req.BankCardNo, req.BankCardNo != ""),
		// QrID:                 null.NewString(req.QrID, req.QrID != ""),
		// CustomerPhoneNumber:  null.NewString(req.CustomerPhoneNumber, req.CustomerPhoneNumber != ""),
		// InclusiveBillAmount:  inclusiveBillAmount,
		// InclusiveTotalTax:    inclusiveTotalTax,
		// NonTaxableBillAmount: nonTaxableBillAmount,
		// CreatedAt:            time.Now(),
		// CreatedBy:            actx.GetUserID(),
		// PendingTransactionID: req.PendingTransactionID,
		// TransactionType:      constant.OrderTransactionTypeSales,
	}

	err = s.opt.Repository.Order.CreateOrder(actx, &order, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create order",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	// for _, op := range req.Products {
	// 	orderProducts = append(orderProducts, model.OrderProducts{
	// 		OrderID:       order.ID,
	// 		ItemCode:      op.ItemCode,
	// 		Barcode:       op.Barcode,
	// 		ItemShortName: op.ItemShortName,
	// 		ItemLongName:  op.ItemLongName,
	// 		SalesUnit:     op.SalesUnit,
	// 		TaxCategory:   op.TaxCategory,
	// 		TaxValue:      op.TaxValue,
	// 		SellingPrice:  op.SellingPrice,
	// 		DiscountType:  op.DiscountType,
	// 		DiscountPrice: op.DiscountPrice,
	// 		Qty:           op.Qty,
	// 		TotalPrice:    op.TotalPrice,
	// 		TotalDiscount: op.TotalDiscount,
	// 		TotalTax:      op.TotalTax,
	// 		IsVoid:        op.IsVoid,
	// 	})
	// }
	// err = s.opt.Repository.Order.CreateOrderProducts(actx, orderProducts, tx)
	// if err != nil {
	// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create order products",
	// 		zap.Error(err),
	// 	)
	// 	err = util.ErrInternalServerError()
	// 	return
	// }

	// if req.PendingTransactionID != 0 {
	// 	pendingTransaction := model.PendingTransactions{
	// 		Status:    constant.PendingTransactionStatusSuccess,
	// 		UpdatedAt: time.Now(),
	// 		UpdatedBy: actx.GetUserID(),
	// 	}
	// 	err = s.opt.Repository.PendingTransaction.UpdatePendingTransaction(actx, req.PendingTransactionID, pendingTransaction, tx)
	// 	if err != nil {
	// 		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update pending transaction status",
	// 			zap.Error(err),
	// 		)
	// 		err = util.ErrInternalServerError()
	// 		return
	// 	}
	// }
	return
}

func (s *orderService) FindOrderHistories(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderHistoryFilter) (data []model.OrderHistory, count int64, err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.Order.CountOrderHistories(actx, actx.GetUserID(), filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Get order count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.Order.FindOrderHistories(actx, actx.GetUserID(), pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Get orders",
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

func (s *orderService) FindByID(ctx echo.Context, ID uint) (data *model.Orders, refundHistory *model.RefundHistories, err error) {
	data, err = s.opt.Repository.Order.FindByID(ctx, ID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get order by id",
			zap.Error(err),
			zap.Uint("order id", ID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan pesanan melalui ID")
		}
	}
	if data.TransactionType == constant.OrderTransactionTypeRefund {
		refundHistory, err = s.opt.Repository.Order.FindRefundHistoryByOrderID(ctx, data.ID)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get refund history by order id",
				zap.Error(err),
				zap.Uint("order id", ID),
			)
			err = util.ErrUnknownError("Gagal menemukan data refund")
			return
		}
	}
	return
}

func (s *orderService) Find(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderFilter) (data []model.OrdersNew, count int64, err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.Order.CountOrders(actx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Get order count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.Order.FindOrdersNew(actx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Get orders",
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

func (s *orderService) Export(ctx echo.Context, filter *dto.OrderFilter) (fileName, filePath string, err error) {
	data, err := s.opt.Repository.Order.FindAllOrders(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error get order products",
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
	f.SetCellValue("Sheet1", "A1", "Nama Kasir")
	f.SetCellValue("Sheet1", "B1", "Nomor Transaksi")
	f.SetCellValue("Sheet1", "C1", "Tanggal Transaksi")
	f.SetCellValue("Sheet1", "D1", "Tanggal & Waktu Transaksi")
	f.SetCellValue("Sheet1", "E1", "Metode Pembayaran")
	f.SetCellValue("Sheet1", "F1", "Toko")
	f.SetCellValue("Sheet1", "G1", "Item Code")
	f.SetCellValue("Sheet1", "H1", "Barcode")
	f.SetCellValue("Sheet1", "I1", "Nama Pendek")
	f.SetCellValue("Sheet1", "J1", "Nama Panjang")
	f.SetCellValue("Sheet1", "K1", "Satuan")
	f.SetCellValue("Sheet1", "L1", "Kategori Pajak")
	f.SetCellValue("Sheet1", "M1", "Jumlah")
	f.SetCellValue("Sheet1", "N1", "Harga Jual Karton")
	f.SetCellValue("Sheet1", "O1", "Harga Jual Pack")
	f.SetCellValue("Sheet1", "P1", "Harga Jual Pcs")
	f.SetCellValue("Sheet1", "Q1", "Tipe Diskon")
	f.SetCellValue("Sheet1", "R1", "Harga Diskon")
	f.SetCellValue("Sheet1", "S1", "Total Harga")
	f.SetCellValue("Sheet1", "T1", "Total Diskon")
	f.SetCellValue("Sheet1", "U1", "Total Pajak")
	f.SetCellValue("Sheet1", "V1", "Net Sales")
	f.SetCellValue("Sheet1", "W1", "Refund")
	f.SetCellValue("Sheet1", "X1", "Jumlah Refund")
	i := 2
	for _, d := range data {
		for _, p := range d.Products {
			if p.IsVoid {
				continue
			}
			refundLabel := "No"
			if p.IsRefund {
				refundLabel = "Yes"
			}
			f.SetCellValue("Sheet1", fmt.Sprintf("A%d", i), d.UserCreate.FullName)
			f.SetCellValue("Sheet1", fmt.Sprintf("B%d", i), d.OrderNo)
			f.SetCellValue("Sheet1", fmt.Sprintf("C%d", i), d.CreatedAt.Format(constant.OrderReportDateFormat))
			f.SetCellValue("Sheet1", fmt.Sprintf("D%d", i), d.CreatedAt.Format(constant.FeDatetimeFormat))
			f.SetCellValue("Sheet1", fmt.Sprintf("E%d", i), d.PaymentMethod.Name)
			f.SetCellValue("Sheet1", fmt.Sprintf("F%d", i), d.Store.Name)
			f.SetCellValue("Sheet1", fmt.Sprintf("G%d", i), p.ItemCode)
			f.SetCellValue("Sheet1", fmt.Sprintf("H%d", i), p.Barcode)
			f.SetCellValue("Sheet1", fmt.Sprintf("I%d", i), p.ItemShortName)
			f.SetCellValue("Sheet1", fmt.Sprintf("J%d", i), p.ItemLongName)
			f.SetCellValue("Sheet1", fmt.Sprintf("K%d", i), p.SalesUnit)
			f.SetCellValue("Sheet1", fmt.Sprintf("L%d", i), p.TaxCategory)
			f.SetCellValue("Sheet1", fmt.Sprintf("M%d", i), p.Qty.String())
			f.SetCellValue("Sheet1", fmt.Sprintf("N%d", i), p.SellingPriceCarton.StringFixed(2))
			f.SetCellValue("Sheet1", fmt.Sprintf("O%d", i), p.SellingPricePack.StringFixed(2))
			f.SetCellValue("Sheet1", fmt.Sprintf("P%d", i), p.SellingPricePcs.StringFixed(2))
			f.SetCellValue("Sheet1", fmt.Sprintf("Q%d", i), p.DiscountType)
			f.SetCellValue("Sheet1", fmt.Sprintf("R%d", i), p.DiscountPrice.StringFixed(2))
			f.SetCellValue("Sheet1", fmt.Sprintf("S%d", i), p.TotalPrice.StringFixed(2))
			f.SetCellValue("Sheet1", fmt.Sprintf("T%d", i), p.TotalDiscount.StringFixed(2))
			f.SetCellValue("Sheet1", fmt.Sprintf("U%d", i), p.TotalTax.StringFixed(2))
			f.SetCellValue("Sheet1", fmt.Sprintf("V%d", i), p.TotalPrice.Sub(p.TotalDiscount).StringFixed(2))
			f.SetCellValue("Sheet1", fmt.Sprintf("W%d", i), refundLabel)
			f.SetCellValue("Sheet1", fmt.Sprintf("X%d", i), p.RefundQty.StringFixed(2))
			i++
		}
	}
	f.SetActiveSheet(index)
	fileName = fmt.Sprintf("order-report-%s.xlsx", time.Now().Format("20060102150405"))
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

func (s *orderService) ExportIritel(ctx echo.Context, filter *dto.OrderFilter) (fileName, filePath string, err error) {
	data, err := s.opt.Repository.Order.FindAllOrders(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error create order products",
			zap.Error(err),
		)
		return
	}
	sheetName := "SalesInvoiceItem"
	excelFilePaths := []string{}
	exportedOrderID := []uint{}
	if len(data) > 0 {
		for _, d := range data {
			exportedOrderID = append(exportedOrderID, d.ID)
			f := excelize.NewFile()
			// Create a new sheet.
			index, errCreateSheet := f.NewSheet(sheetName)
			if errCreateSheet != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to generate excel file",
					zap.Error(errCreateSheet),
				)
				err = util.ErrInternalServerError()
				return
			}
			f.SetCellValue(sheetName, "A1", "ITEM CODE")
			f.SetCellValue(sheetName, "B1", "STORE LOCATION")
			f.SetCellValue(sheetName, "C1", "BATCH NO")
			f.SetCellValue(sheetName, "D1", "QTY")
			i := 2
			for _, p := range d.Products {
				if p.IsVoid {
					continue
				}
				f.SetCellValue(sheetName, fmt.Sprintf("A%d", i), p.ItemCode)
				f.SetCellValue(sheetName, fmt.Sprintf("B%d", i), "STOCK LOCATION (DISPLAY)")
				f.SetCellValue(sheetName, fmt.Sprintf("C%d", i), "")
				f.SetCellValue(sheetName, fmt.Sprintf("D%d", i), p.Qty.String())
				i++
			}
			f.SetActiveSheet(index)
			// Remove Sheet1
			f.DeleteSheet("Sheet1")
			fileExcelName := fmt.Sprintf("%s_%s_%s.xlsx", d.OrderNo, d.Store.StoreCode, d.CreatedAt.Format("020106"))
			fileExcelPath := s.opt.Config.TempFilePath + "/" + fileExcelName
			if err = f.SaveAs(fileExcelPath); err != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to save excel file",
					zap.Error(err),
				)
				err = util.ErrInternalServerError()
				return
			}
			excelFilePaths = append(excelFilePaths, fileExcelPath)
			f.Close()
		}
	}
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	fileName = fmt.Sprintf("report_%s.zip", time.Now().Format("20060102150405"))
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
		if len(excelFilePaths) > 0 {
			// delete excel files
			for _, e := range excelFilePaths {
				os.Remove(e)
			}
		}
		zipw.Close()
	}()
	for _, ep := range excelFilePaths {
		if errAppendZip := s.appendFilesToZipFile(ep, zipw); err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to add file to zip",
				zap.Error(errAppendZip),
			)
			err = util.ErrInternalServerError()
			return
		}
	}
	if len(exportedOrderID) > 0 {
		errUpdateIsExported := s.opt.Repository.Order.SetExported(ctx, exportedOrderID)
		if errUpdateIsExported != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to set is_exported column",
				zap.Error(errUpdateIsExported),
			)
			return
		}
	}
	return
}

func (s *orderService) ExportIritelXls(ctx echo.Context, filter *dto.OrderFilter) (fileName, filePath string, err error) {
	data, err := s.opt.Repository.Order.FindAllOrders(ctx, filter)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error create order products",
			zap.Error(err),
		)
		return
	}
	excelFilePaths := []string{}
	exportedOrderID := []uint{}
	if len(data) > 0 {
		for _, d := range data {
			dataCsv := [][]string{
				{"ITEM CODE", "STORE LOCATION", "BATCH NO", "QTY"},
			}
			for _, p := range d.Products {
				if p.IsVoid {
					continue
				}
				dataCsv = append(dataCsv, []string{p.ItemCode, "STOCK LOCATION (DISPLAY)", "", p.Qty.String()})
			}
			fileCsvName := fmt.Sprintf("%s_%s_%s.csv", d.OrderNo, d.Store.StoreCode, d.CreatedAt.Format("020106"))
			fileXlsName := fmt.Sprintf("%s_%s_%s.xls", d.OrderNo, d.Store.StoreCode, d.CreatedAt.Format("020106"))
			fileCsv, errCreateFileCsv := os.Create(fileCsvName)

			pwd, errOs := os.Getwd()
			if errOs != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to get root path",
					zap.Error(errOs),
				)
				err = util.ErrInternalServerError()
			}
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Info("Root Path: " + pwd)

			if errCreateFileCsv != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to create csv file",
					zap.Error(errCreateFileCsv),
				)
				err = util.ErrInternalServerError()
				return
			}
			writer := csv.NewWriter(fileCsv)
			writer.WriteAll(dataCsv)

			// converter, errConvert := app2.NewCsv2XlsConverter(fileCsvName, fileXlsName, ",")
			// if errConvert != nil {
			// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to prepare convert csv file",
			// 		zap.Error(errConvert),
			// 	)
			// 	err = util.ErrInternalServerError()
			// 	return
			// }
			// err = converter.Convert()
			// if err != nil {
			// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to convert csv file",
			// 		zap.Error(err),
			// 	)
			// 	err = util.ErrInternalServerError()
			// 	return
			// }

			fileCsv.Close()
			writer.Flush()

			//export to xls
			dir := "/app"
			csvFile := dir + "/" + fileCsvName
			xlsFile := dir + "/" + fileXlsName
			app := dir + "/" + "tdn-xls.jar"
			cmd := exec.Command("java", "-jar", app, "/app/file/temp", csvFile, xlsFile)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if cmdErr := cmd.Start(); cmdErr != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to execute command",
					zap.Error(cmdErr),
				)
				err = util.ErrInternalServerError()
				return
			}

			if cmdErr := cmd.Wait(); cmdErr != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error waiting for command execution:",
					zap.Error(cmdErr),
				)
				err = util.ErrInternalServerError()
				return
			}

			os.Remove(fileCsvName)
			excelFilePaths = append(excelFilePaths, fileXlsName)
			exportedOrderID = append(exportedOrderID, d.ID)
		}
	}
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	fileName = fmt.Sprintf("report_%s.zip", time.Now().Format("20060102150405"))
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
		if len(excelFilePaths) > 0 {
			// delete excel files
			for _, e := range excelFilePaths {
				os.Remove(e)
			}
		}
		zipw.Close()
	}()
	for _, ep := range excelFilePaths {
		if errAppendZip := s.appendFilesToZipFile(ep, zipw); err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to add file to zip",
				zap.Error(errAppendZip),
			)
			err = util.ErrInternalServerError()
			return
		}
	}
	if len(exportedOrderID) > 0 {
		errUpdateIsExported := s.opt.Repository.Order.SetExported(ctx, exportedOrderID)
		if errUpdateIsExported != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to set is_exported column",
				zap.Error(errUpdateIsExported),
			)
			return
		}
	}
	return
}

func (s *orderService) appendFilesToZipFile(filePath string, zipw *zip.Writer) error {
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

func (s *orderService) VoidAuthorization(ctx echo.Context, req *dto.LoginRequest) (err error) {
	user, err := s.opt.Repository.User.FindByUsername(ctx, req.Username)
	if err != nil {
		s.opt.Logger.Warn(util.ErrLoginDefault().Error(),
			zap.String("Username", req.Username),
			zap.Error(err))
		err = util.ErrLoginDefault()
		return
	}

	if user.Status != constant.UserStatusActive {
		s.opt.Logger.Warn(util.ErrLoginDefault().Error(),
			zap.String("username", req.Username),
			zap.Error(errors.New("user status inactive")))
		err = util.ErrLoginDefault()
		return
	}

	check := util.CheckPasswordHash(req.Password, user.PasswordHash)
	if !check {
		err = util.ErrLoginDefault()
		return
	}

	subject := util.FormatRbacSubject(user.ID)
	isPermitted, err := s.opt.Options.Rbac.Enforce(subject, "7", "35")
	if err != nil {
		s.opt.Logger.Error("Error Checking Policy",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}
	if !isPermitted {
		err = util.ErrUnauthorized()
		return
	}
	return
}

func (s *orderService) Refund(ctx echo.Context, req *dto.RefundRequest) (order model.Orders, err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	user, err := s.opt.Repository.User.FindByID(actx, actx.GetUserID())
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get user by ID",
			zap.Error(err),
			zap.Uint("refund order id", req.RefundOrderID),
		)
		err = util.ErrUnknownError("Gagal mendapatkan data user")
		return
	}
	if !user.StoreID.Valid {
		err = util.ErrUnknownError("Transaksi hanya dapat dilakukan oleh user toko")
		return
	}

	refundOrderHistory, err := s.opt.Repository.Order.FindRefundHistoryByReferenceOrderID(actx, req.RefundOrderID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get order history",
			zap.Error(err),
			zap.Uint("refund order id", req.RefundOrderID),
		)
		err = util.ErrUnknownError("Gagal melakukan pengecekan doubel refund")
		return
	}
	if err == nil && refundOrderHistory.ID != 0 {
		err = util.ErrRequestValidation("Transaksi sudah pernah di refund, tidak dapat di refund ulang")
		return
	}

	refundOrder, err := s.opt.Repository.Order.FindByID(actx, req.RefundOrderID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Get order by id",
			zap.Error(err),
			zap.Uint("refund order id", req.RefundOrderID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan pesanan melalui ID")
		}
	}

	//Set payment method as tunai (PM001)
	paymentMethod, err := s.opt.Repository.PaymentMethod.FindPaymentMethodByCode(actx, constant.PaymentMethodCodeTunai)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Get payment method by code",
			zap.Error(err),
			zap.Uint("refund order id", req.RefundOrderID),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan metode pembayaran melalui kode")
		}
	}

	tx := s.opt.DB.Begin()
	if tx.Error != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create db transaction",
			zap.Error(tx.Error),
			zap.Uint("refund order id", req.RefundOrderID),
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
					zap.Uint("refund order id", req.RefundOrderID),
				)
			}
		} else {
			errCommit := tx.Commit().Error
			if errCommit != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create order",
					zap.Error(errCommit),
					zap.Uint("refund order id", req.RefundOrderID),
				)
			}
		}
	}()
	var (
		inclusiveBillAmount  decimal.Decimal
		inclusiveTotalTax    decimal.Decimal
		nonTaxableBillAmount decimal.Decimal
		orderProducts        []model.OrderProducts
	)
	for _, op := range req.Products {
		if op.IsVoid {
			continue
		}
		if op.TaxValue != 0 {
			inclusiveBillAmount = inclusiveBillAmount.Add(op.TotalPrice.Sub(op.TotalDiscount).Sub(op.TotalTax))
			inclusiveTotalTax = inclusiveTotalTax.Add(op.TotalTax)
		} else {
			nonTaxableBillAmount = nonTaxableBillAmount.Add(op.TotalPrice.Sub(op.TotalDiscount))
		}
	}
	order = model.Orders{
		Total:                req.Total,
		TotalDiscount:        req.TotalDiscount,
		NetValue:             req.NetValue,
		TotalReceived:        req.TotalReceived,
		BalancePaid:          req.BalancePaid,
		PaymentMethodID:      paymentMethod.ID,
		StoreID:              uint(user.StoreID.Int64),
		CustomerPhoneNumber:  null.NewString(req.CustomerPhoneNumber, req.CustomerPhoneNumber != ""),
		InclusiveBillAmount:  inclusiveBillAmount,
		InclusiveTotalTax:    inclusiveTotalTax,
		NonTaxableBillAmount: nonTaxableBillAmount,
		CreatedAt:            time.Now(),
		CreatedBy:            actx.GetUserID(),
		TransactionType:      constant.OrderTransactionTypeRefund,
		ReferenceOrderID:     refundOrder.ID,
	}

	err = s.opt.Repository.Order.CreateOrder(actx, &order, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create order",
			zap.Error(err),
			zap.Uint("refund order id", req.RefundOrderID),
		)
		err = util.ErrInternalServerError()
		return
	}
	for _, op := range req.Products {
		orderProducts = append(orderProducts, model.OrderProducts{
			OrderID:            order.ID,
			ItemCode:           op.ItemCode,
			Barcode:            op.Barcode,
			ItemShortName:      op.ItemShortName,
			ItemLongName:       op.ItemLongName,
			SalesUnit:          op.SalesUnit,
			TaxCategory:        op.TaxCategory,
			TaxValue:           op.TaxValue,
			SellingPriceCarton: decimal.NewFromFloat(op.SellingPriceCarton),
			SellingPricePack:   decimal.NewFromFloat(op.SellingPricePack),
			SellingPricePcs:    decimal.NewFromFloat(op.SellingPricePcs),
			DiscountType:       op.DiscountType,
			DiscountPrice:      op.DiscountPrice,
			Qty:                op.Qty,
			TotalPrice:         op.TotalPrice,
			TotalDiscount:      op.TotalDiscount,
			TotalTax:           op.TotalTax,
			IsVoid:             op.IsVoid,
		})
	}
	err = s.opt.Repository.Order.CreateOrderProducts(actx, orderProducts, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error create order products",
			zap.Error(err),
			zap.Uint("refund order id", req.RefundOrderID),
		)
		err = util.ErrInternalServerError()
		return
	}
	//Update refund order product flag and refund qty
	for _, rp := range req.RefundProducts {
		refundProduct := model.OrderProducts{
			IsRefund:  true,
			RefundQty: rp.Qty,
		}
		err = s.opt.Repository.Order.UpdateOrderProduct(actx, rp.ProductID, refundProduct, tx)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update refund product",
				zap.Error(err),
				zap.Uint("refund order id", req.RefundOrderID),
			)
			err = util.ErrInternalServerError()
			return
		}
	}

	//Add refund history
	refundHistory := model.RefundHistories{
		OrderID:             order.ID,
		ReferenceOrderID:    refundOrder.ID,
		CustomerName:        req.CustomerName,
		CustomerPhoneNumber: req.CustomerPhoneNumber,
		CustomerAddress:     req.CustomerAddress,
		Note:                req.Note,
		RefundAmount:        req.RefundAmount,
		BalancePaid:         req.BalancePaid,
		CreatedAt:           time.Now(),
		CreatedBy:           actx.GetUserID(),
	}
	err = s.opt.Repository.Order.CreateRefundHistory(actx, &refundHistory, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error save refund history",
			zap.Error(err),
			zap.Uint("refund order id", req.RefundOrderID),
		)
		err = util.ErrInternalServerError()
		return
	}

	updateOrder := model.Orders{
		HasRefund: true,
	}
	err = s.opt.Order.UpdateOrder(actx, refundOrder.ID, updateOrder, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error update order",
			zap.Error(err),
			zap.Uint("refund order id", req.RefundOrderID),
		)
		err = util.ErrInternalServerError()
		return
	}
	return
}

func (s *orderService) FindOrderProductsByOrderID(ctx echo.Context, orderID uint) (products []model.OrderProducts, err error) {
	products, err = s.opt.Repository.Order.FindOrderProductsByOrderID(ctx, orderID)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error get order products",
			zap.Error(err),
			zap.Uint("order id", orderID),
		)
		err = util.ErrInternalServerError()
	}
	return
}

func (s *orderService) FindReportOrder(ctx echo.Context, pConfig commons.PaginationConfig, filter *dto.OrderFilter) (data []model.OrdersNew, count int64, err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	var waitGroup sync.WaitGroup
	c := make(chan error)

	waitGroup.Add(2)

	go func() {
		waitGroup.Wait()
		close(c)
	}()

	go func() {
		defer waitGroup.Done()

		count, err = s.opt.Repository.Order.CountOrders(actx, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Get order count",
				zap.Error(err),
			)
			err = util.ErrFailedGetDataCount()
			c <- err
		}
	}()

	go func() {
		defer waitGroup.Done()

		data, err = s.opt.Repository.Order.FindOrdersNew(actx, pConfig, filter)
		if err != nil {
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Get orders",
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
