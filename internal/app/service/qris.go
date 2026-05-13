package service

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/pkg/mpm"
	"retail-pos-be/internal/app/pkg/pg/xendit"
	"retail-pos-be/internal/app/util"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type IQrisService interface {
	Generate(ctx echo.Context, req *dto.GenerateQrisRequest) (generateResp dto.GenerateQrisResponse, err error)
	GenerateQrisXendit(ctx echo.Context, req *dto.GenerateQrisRequest) (generateResp dto.GenerateQrisResponse, err error)
	FindQRByID(ctx echo.Context, QrId string) (qrStatus dto.CheckQrCodeStatus, err error)
	UpdateQrCodePayment(ctx echo.Context, req *dto.QrCodePaymentCallback) error
}

type qrisService struct {
	opt Option
}

func NewQrisService(opt Option) IQrisService {
	return &qrisService{
		opt: opt,
	}
}

func (s *qrisService) Generate(ctx echo.Context, req *dto.GenerateQrisRequest) (generateResp dto.GenerateQrisResponse, err error) {
	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}
	// providerMerchant, err := s.opt.Repository.ProviderMerchant.FindByID(ctx, req.ProviderMerchantID)
	// if err != nil {
	// 	s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get provider merchant by ID",
	// 		zap.Error(err),
	// 		zap.Uint("provider merchant id", req.ProviderMerchantID),
	// 	)
	// 	if errors.Is(err, util.ErrDataRelatedToOtherData()) {
	// 		err = util.ErrRequestValidation("Data provider merchant tidak ditemukan")
	// 	} else {
	// 		err = util.ErrInternalServerError()
	// 	}
	// 	return
	// }
	//Encode
	emvqr := new(mpm.EMVQR)

	//Tag 00 Payload Format Indicator
	payloadFormatIndicator := "01"
	emvqr.SetPayloadFormatIndicator(payloadFormatIndicator)

	//Tag 01 Point of Initiation Method - 11 = statis qrcode, 12 = dynamic qrcode
	pointOfInitiationMethodDynamic := "11" //set sementara to Static
	emvqr.SetPointOfInitiationMethod(pointOfInitiationMethodDynamic)
	//============= End tag 01 =============

	//Tag 02-45 Merchant Account Information
	// Tag 02-45 terdiri dari subtag: 00, 01, 02, 03
	// Jika ada lebih dari satu informasi di tag 02 - 45 disebut multi acquiring
	merchantAccountInformation := new(mpm.MerchantAccountInformation)

	// Tag 02-45 subtag 00 Global Unique Identifier
	// globallyUniqueIdentifier := providerMerchant.GloballyUniqueIdentifier
	// merchantAccountInformation.SetGloballyUniqueIdentifier(globallyUniqueIdentifier)

	// Tag 02-45 subtag 01 MPAN
	//mpan := "936000091500023054"

	//req.InstrumentCode set to 3 for BCA statis
	req.InstrumentCode = 3

	//Primary Account Number : 9 digit number uniq : untuk acquiring ganti sesuai dpt register dari PJSP
	//primaryAccountNumber := "002125181" //actx.GetUserID()
	//mpan := fmt.Sprintf("%s%d%s", providerMerchant.Nns, req.InstrumentCode, primaryAccountNumber) //actx.GetUserID())
	// mpan := providerMerchant.Nns
	// merchantAccountInformation.SetMpan(mpan)

	// Tag 02-45 subtag 02 MID
	// mid := providerMerchant.Mid
	// merchantAccountInformation.SetMid(mid)

	// Tag 02-45 subtag 03 Merchant Criteria
	// merchantCriteria := providerMerchant.MerchantCriteria
	// merchantAccountInformation.SetMerchantCriteria(merchantCriteria)

	//Add tag
	emvqr.AddMerchantAccountInformation(mpm.ID("26"), merchantAccountInformation)

	//============= End tag 02 - 45 =============

	// Tag 51 Merchant Account Information Untuk Central Repository Domestik (GPN)
	// Tag 51 terdiri dari subtag : 00, 02, 03
	// if providerMerchant.MerchantCriteriaGpn != "" && providerMerchant.NmidGpn != "" && providerMerchant.GloballyUniqueIdentifierGpn != "" {
	// 	merchantAccountInformationGpn := new(mpm.MerchantAccountInformation)

	// 	// Tag 51 subtag 00 Global Unique Identifier
	// 	globallyUniqueIdentifierGpn := providerMerchant.GloballyUniqueIdentifierGpn
	// 	merchantAccountInformationGpn.SetGloballyUniqueIdentifier(globallyUniqueIdentifierGpn)

	// 	// Tag 51 subtag 02 NMID
	// 	nmidGpn := providerMerchant.NmidGpn
	// 	merchantAccountInformationGpn.SetMid(nmidGpn)

	// 	// Tag 51 subtag 03 NMID
	// 	merchantCriteriaGpn := providerMerchant.MerchantCriteriaGpn
	// 	merchantAccountInformationGpn.SetMerchantCriteria(merchantCriteriaGpn)

	// 	//Add tag 51
	// 	emvqr.AddMerchantAccountInformation(mpm.ID("51"), merchantAccountInformationGpn)
	// }
	//============= End tag 51 =============

	// Tag 52 Merchant Category Code
	// merchantCategoryCode := providerMerchant.MerchantCategoryCode
	// emvqr.SetMerchantCategoryCode(merchantCategoryCode)
	//============= End tag 52 =============

	// Tag 53 Transaction Currency
	transactionCurrency := "360"
	emvqr.SetTransactionCurrency(transactionCurrency)
	//============= End tag 53 =============

	// Tag 54 Transaction Amount OFF jika Qris Statis
	//transactionAmount := req.Amount.StringFixed(2)
	//emvqr.SetTransactionAmount(transactionAmount)
	//============= End tag 54 =============

	// Tag 55 Tips Indicator, OFF jika Qris Statis
	//tipsIndicator := "01"
	//emvqr.SetTipOrConvenienceIndicator(tipsIndicator)
	//============= End tag 55 =============

	// Tag 58 Country Code
	countryCode := "ID"
	emvqr.SetCountryCode(countryCode)
	//============= End tag 58 =============

	// Tag 59 Merchant Name
	// merchantName := providerMerchant.MerchantName
	// emvqr.SetMerchantName(merchantName)
	//============= End tag 59 =============

	// Tag 60 Merchant City
	// merchantCity := providerMerchant.MerchantCity
	// emvqr.SetMerchantCity(merchantCity)
	//============= End tag 60 =============

	// Tag 61 Postal Code
	// postalCode := providerMerchant.PostalCode
	// emvqr.SetPostalCode(postalCode)
	//============= End tag 61 =============

	// Tag 62 Payment Template
	// tag62Value := providerMerchant.AdditionalData
	//tag62Value := "0708A0BG8535"
	// emvqr.SetManualTag62(tag62Value)
	//============= End tag 62 =============

	// Tag 63 CRC
	//crc := "FFFF"
	//emvqr.SetCRC(crc)
	//============= End tag 63 =============

	rawData, err := mpm.Encode(emvqr)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error encode QR code",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}

	s.opt.Logger.Info("Raw QRIS", zap.String("", rawData))

	//Generate image
	base64Encoding, err := s.generateImage(rawData)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error generate image",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}

	generateResp = dto.GenerateQrisResponse{
		RawData:        rawData,
		Base64Encoding: base64Encoding,
		// MerchantName:       merchantName,
		// NationalMerchantId: providerMerchant.NmidGpn,
	}

	return
}

func (s *qrisService) GenerateQrisXendit(ctx echo.Context, req *dto.GenerateQrisRequest) (generateResp dto.GenerateQrisResponse, err error) {

	actx, err := util.NewAppContext(ctx)
	if err != nil {
		return
	}

	user, err := s.opt.Repository.User.FindByID(actx, actx.GetUserID())
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error get user by ID",
			zap.Error(err),
		)
		err = util.ErrUnknownError("Gagal mendapatkan data user")
		return
	}
	if !user.StoreID.Valid {
		err = util.ErrUnknownError("Transaksi hanya dapat dilakukan oleh user toko")
		return
	}

	// Call create QR to xendit
	amount, _ := req.Amount.Float64()
	loc, _ := time.LoadLocation("Asia/Jakarta") //Makesure from TDN use GMT+7
	expiresAt := time.Now().In(loc).
		Add(time.Minute * time.Duration(s.opt.Config.XenditQrisSessionTimeoutInMinute))
	externalId := "qr_" + user.Store.StoreCode + "_" + time.Now().Format("20060102150405")
	resp, err := s.opt.XenditService.CreateQrCode(actx.Request().Context(), xendit.CreateQrCodeRequest{
		ReferenceId: time.Now().In(loc).Format("20060102150405"),
		Type:        xendit.QrisTypeDynamic,
		Currency:    xendit.QrisCurrency,
		//ExternalId:  externalId,
		//CallbackUrl: s.opt.Config.XenditQrisCallbackUrl,
		Amount:    amount,
		ExpiresAt: expiresAt.Format("2006-01-02T15:04:05.000Z"),
	})

	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Failed to create qr code",
			zap.Error(err),
		)
		err = util.ErrXenditError(err.Error())
		return
	}

	rawData := resp.QrString
	if !strings.EqualFold(s.opt.Config.AppEnv, dto.APP_ENV_PROD) {
		//Dev demo with dummy because xendit send data qr_string not format QRIS
		rawData = dto.QR_STRING_DEMO
	}

	//Decode qr for data needed
	emvqr, errDecode := mpm.Decode(rawData)
	if errDecode != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error decode QR",
			zap.Error(errDecode),
		)
		err = util.ErrXenditError(errDecode.Error())
		return
	}
	//Get merchant account information tag 26
	mai26 := emvqr.MerchantAccountInformation["26"]
	mid := mai26.Value.MID.Value
	//Get merchant account information tag 51
	mai51 := emvqr.MerchantAccountInformation["51"]
	nmid := mai51.Value.MID.Value
	merchantName := emvqr.MerchantName.Value

	//Save data QR to database
	data := model.QrisPayment{
		ID:              resp.ID,
		QrisType:        req.QrisType,
		QrisProvider:    "XENDIT",
		ChannelCode:     resp.ChannelCode,
		BusinessId:      resp.BusinessId,
		ExternalId:      externalId,
		ReferenceId:     resp.ReferenceId,
		Amount:          req.Amount,
		QrString:        resp.QrString,
		QrisStatus:      resp.Status,
		Metadata:        resp.Metadata,
		ExpiresAt:       resp.ExpiresAt,
		ProviderCreated: resp.Created,
		ProviderUpdated: resp.Updated,
		CreatedAt:       time.Now().In(loc),
		UpdatedAt:       time.Now().In(loc),
		Mid:             mid,
		Nmid:            nmid,
		MerchantName:    merchantName,
		LocalExpiresAt:  expiresAt,
	}
	err = s.opt.Repository.QrisPayment.CreateQrisPayment(actx, &data)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).
			Error("Error save QR to database",
				zap.Error(err),
			)
		err = util.ErrInternalServerError()
		return
	}

	//Generate image
	base64Encoding, err := s.generateImage(rawData)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(actx))).Error("Error generate image",
			zap.Error(err),
		)
		err = util.ErrInternalServerError()
		return
	}

	generateResp = dto.GenerateQrisResponse{
		QrisType:           req.QrisType,
		RawData:            rawData,
		Base64Encoding:     base64Encoding,
		MerchantId:         mid,
		MerchantName:       merchantName,
		NationalMerchantId: nmid,
		QrisPaymentId:      resp.ID,
		ExpiresAt:          resp.ExpiresAt,
		QrSessionInMinute:  s.opt.Config.XenditQrisSessionTimeoutInMinute,
	}

	return
}

func (s *qrisService) FindQRByID(ctx echo.Context, QrId string) (qrStatus dto.CheckQrCodeStatus, err error) {
	data, err := s.opt.Repository.QrisPayment.FindByID(ctx, QrId)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get QR by id",
			zap.Error(err),
			zap.String("QR ID", QrId),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan QR ID")
		}
		return
	}

	loc, _ := time.LoadLocation("Asia/Jakarta") //Maksure from TDN use GMT+7

	//Check apakah statusnya sudah di update by notifikasi
	if data.CallbackQrisStatus == "" {
		var errMessage string
		//cek session qr
		current_date := time.Now().In(loc)
		if isExpires := current_date.After(data.LocalExpiresAt); isExpires { //jika QR_ID sudah expires
			errMessage = fmt.Sprintf("QR ID %s sudah expire", data.ID)
			s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error(errMessage, zap.Error(err))
			err = util.ErrRequestValidation("Transaksi tidak dapat dilanjutkan, QR telah kadaluarsa")
			return
		}

		errMessage = fmt.Sprintf("Menunggu pembayaran QR ID %s", data.ID)
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error(errMessage, zap.Error(err))
		err = util.ErrRequestValidation("Transaksi tidak dapat dilanjutkan, menunggu pembayaran")
		return

	} else if !strings.EqualFold(data.CallbackQrisStatus, dto.QR_CALLBACK_STATUS_SUCCEEDED) { // status QR_ID Failed
		errMessage := fmt.Sprintf("Pembayaran QR ID %s gagal", data.ID)
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error(errMessage, zap.Error(err))
		err = util.ErrRequestValidation("Transaksi tidak dapat dilanjutkan, pembayaran gagal")
		return
	}

	qrStatus = dto.CheckQrCodeStatus{
		QrId:               data.ID,
		ReferenceId:        data.ReferenceId,
		ExternalId:         data.ExternalId,
		ChannelCode:        data.ChannelCode,
		ProviderCreated:    data.ProviderCreated,
		ProviderUpdated:    data.ProviderUpdated,
		CallbackQrisStatus: data.CallbackQrisStatus,
		CallbackQrString:   data.CallbackQrString,
		ReceiptId:          data.ReceiptId,
		PaymentSource:      data.PaymentSource,
		Mid:                data.Mid,
		MerchantName:       data.MerchantName,
		Nmid:               data.Nmid,
		ExpiresAt:          data.ExpiresAt,
	}

	return

}

func (s *qrisService) UpdateQrCodePayment(ctx echo.Context, req *dto.QrCodePaymentCallback) (err error) {
	//find data
	QrId := req.PaymentData.QrId
	data, err := s.opt.Repository.QrisPayment.FindByID(ctx, QrId)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Get QR by id",
			zap.Error(err),
			zap.String("QR id", QrId),
		)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrDataNotFound()
		} else {
			err = util.ErrUnknownError("Gagal menemukan QR melalui ID")
		}
		return
	}

	loc, _ := time.LoadLocation("Asia/Jakarta") //Maksure from TDN use GMT+7

	//Set data needed
	data.CallbackQrisStatus = req.PaymentData.CallbackQrStatus
	data.CallbackQrString = req.PaymentData.CallbackQrString
	data.ReceiptId = req.PaymentData.PaymentDetail.ReceiptId
	data.PaymentSource = req.PaymentData.PaymentDetail.PaymentSource
	data.UpdatedAt = time.Now().In(loc)
	data.CallbackQrId = req.PaymentData.ID
	data.CallbackBusinessId = req.PaymentData.BusinessId

	tx := s.opt.DB.Begin()
	if tx.Error != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error create db transaction",
			zap.Error(tx.Error),
		)
		err = util.ErrInternalServerError()
		return
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback().Error
			if errRollback != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error update qr payment",
					zap.Error(errRollback),
				)
			}
		} else {
			errCommit := tx.Commit().Error
			if errCommit != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error update qr payment",
					zap.Error(errCommit),
				)
			}
		}
	}()

	err = s.opt.Repository.QrisPayment.UpdateQrisPayment(ctx, data, tx)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error update QR ID",
			zap.Error(err),
			zap.String("QR id", QrId),
		)
		err = util.ErrUnknownError("Gagal menemukan QR ID")
		return
	}
	pendingTransaction, errGetPendingTransaction := s.opt.Repository.PendingTransaction.FindPendingTransactionByQrID(ctx, QrId, tx)
	if errGetPendingTransaction != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error get pending transaction",
			zap.Error(errGetPendingTransaction),
			zap.String("QR id", QrId),
		)
		if !errors.Is(errGetPendingTransaction, gorm.ErrRecordNotFound) {
			err = util.ErrUnknownError("Gagal mendapatkan data transaksi")
			return
		}
	} else {
		if req.PaymentData.CallbackQrStatus == dto.QR_CALLBACK_STATUS_SUCCEEDED && pendingTransaction.CallbackStatus == constant.PendingTransactionStatusPending {
			//	Update pending transaction status to success and insert to order table
			dataUpdate := model.PendingTransactions{
				CallbackStatus: constant.PendingTransactionCallbackStatusSuccess,
				Status:         constant.PendingTransactionStatusSuccess,
				UpdatedAt:      time.Now(),
			}
			err = s.opt.Repository.PendingTransaction.UpdatePendingTransaction(ctx, pendingTransaction.ID, dataUpdate, tx)
			if err != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error update pending transaction",
					zap.Error(err),
					zap.String("QR id", QrId),
				)
				err = util.ErrUnknownError("Gagal memperbaharui data transaksi")
			}

			err = s.createOrder(ctx, pendingTransaction, tx)
			if err != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Error create order",
					zap.Error(err),
					zap.String("QR id", QrId),
				)
				err = util.ErrUnknownError("Gagal menambahkan data transaksi")
			}
		}
	}

	return
}

func (s *qrisService) createOrder(ctx echo.Context, data *model.PendingTransactions, tx *gorm.DB) (err error) {
	var (
		inclusiveBillAmount  decimal.Decimal
		inclusiveTotalTax    decimal.Decimal
		nonTaxableBillAmount decimal.Decimal
		orderProducts        []model.OrderProducts
	)
	for _, op := range data.Products {
		if op.TaxValue != 0 {
			inclusiveBillAmount = inclusiveBillAmount.Add(op.TotalPrice.Sub(op.TotalDiscount).Sub(op.TotalTax))
			inclusiveTotalTax = inclusiveTotalTax.Add(op.TotalTax)
		} else {
			nonTaxableBillAmount = nonTaxableBillAmount.Add(op.TotalPrice.Sub(op.TotalDiscount))
		}
	}
	order := model.Orders{
		Total:                data.Total,
		TotalDiscount:        data.TotalDiscount,
		NetValue:             data.NetValue,
		TotalReceived:        data.TotalReceived,
		BalancePaid:          data.BalancePaid,
		PaymentMethodID:      data.PaymentMethodID,
		StoreID:              data.StoreID,
		ProviderMerchantID:   data.ProviderMerchantID,
		BankRefno:            data.BankRefno,
		QrisRaw:              data.QrisRaw,
		BankCardNo:           data.BankCardNo,
		QrID:                 data.QrID,
		CustomerPhoneNumber:  data.CustomerPhoneNumber,
		InclusiveBillAmount:  inclusiveBillAmount,
		InclusiveTotalTax:    inclusiveTotalTax,
		NonTaxableBillAmount: nonTaxableBillAmount,
		CreatedAt:            time.Now(),
		CreatedBy:            data.CreatedBy,
		PendingTransactionID: data.ID,
	}

	err = s.opt.Repository.Order.CreateOrder(ctx, &order, tx)
	if err != nil {
		return
	}
	for _, op := range data.Products {
		orderProducts = append(orderProducts, model.OrderProducts{
			OrderID:       order.ID,
			ItemCode:      op.ItemCode,
			Barcode:       op.Barcode,
			ItemShortName: op.ItemShortName,
			ItemLongName:  op.ItemLongName,
			SalesUnit:     op.SalesUnit,
			TaxCategory:   op.TaxCategory,
			TaxValue:      op.TaxValue,
			// SellingPrice:  op.SellingPrice,
			DiscountType:  op.DiscountType,
			DiscountPrice: op.DiscountPrice,
			Qty:           op.Qty,
			TotalPrice:    op.TotalPrice,
			TotalDiscount: op.TotalDiscount,
			TotalTax:      op.TotalTax,
		})
	}
	err = s.opt.Repository.Order.CreateOrderProducts(ctx, orderProducts, tx)
	return
}

func (s *qrisService) generateImage(rawData string) (base64Encoding string, err error) {
	//Generate image
	filePath := s.opt.Config.TempFilePath + "/qr_tdn.png"
	err = mpm.QRCodeGen(rawData, filePath)
	if err != nil {
		err = fmt.Errorf("failed generate image qr %s", err.Error())
		return
	}

	// Read the entire file into a byte slice
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		err = fmt.Errorf("failed read file %s", filePath)
		return
	}

	// Determine the content type of the image file
	mimeType := http.DetectContentType(bytes)

	// Prepend the appropriate URI scheme header depending
	// on the MIME type
	switch mimeType {
	case "image/jpeg":
		base64Encoding += "data:image/jpeg;base64,"
	case "image/png":
		base64Encoding += "data:image/png;base64,"
	}

	// Append the base64 encoded output
	base64Encoding += base64.StdEncoding.EncodeToString(bytes)

	return
}
