package handler

import (
	"fmt"
	"net/http"
	"strings"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type QrisHandler struct {
	HandlerOption
}

func (h QrisHandler) Generate(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := dto.GenerateQrisRequest{}
	if err = c.Bind(&req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind request",
			zap.Error(err),
		)
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}

	err = req.Validate()
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation(err.Error()), nil)
		return
	}
	var generateResp dto.GenerateQrisResponse
	switch strings.ToLower(req.QrisType) {
	case strings.ToLower(dto.QRIS_TYPE_STATIC): //qris_type static
		generateResp, err = h.Services.Qris.Generate(c, &req)
	case strings.ToLower(dto.QRIS_TYPE_DYNAMIC): //qris_type dynamic
		generateResp, err = h.Services.Qris.GenerateQrisXendit(c, &req)
	default:
		err = fmt.Errorf("tipe qris %s belum ada", req.QrisType)
		err = util.ErrRequestValidation(err.Error())
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := dto.QrisResponse{
		Base64Image:        generateResp.Base64Encoding,
		RawData:            generateResp.RawData,
		QrisType:           req.QrisType,
		MerchantId:         generateResp.MerchantId,
		MerchantName:       generateResp.MerchantName,
		NationalMerchantId: generateResp.NationalMerchantId,
		QrId:               generateResp.QrisPaymentId,
		ExpiresAt:          generateResp.ExpiresAt,
		QrSessionInMinute:  generateResp.QrSessionInMinute,
	}
	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil generate QRIS", respData)
	return
}

func (h QrisHandler) XenditQrCodeCallback(c echo.Context) (resp dto.XenditHttpResponse) {

	req := new(dto.QrCodePaymentCallback)
	if err := c.Bind(&req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind request",
			zap.Error(err),
		)
		resp = dto.XenditHttpResponse{
			Event:        req.Event,
			Created:      req.Created,
			BusinessId:   req.BusinessId,
			ErrorCode:    "SERVER_ERROR",
			ErrorMessage: err.Error(),
			PaymentData:  nil,
			HttpStatus:   http.StatusInternalServerError,
		}
		return
	}

	err := h.Services.Qris.UpdateQrCodePayment(c, req)
	if err != nil {
		h.HandlerOption.Options.Logger.Error("Error update qr code payment",
			zap.Error(err),
		)
		resp = dto.XenditHttpResponse{
			Event:        req.Event,
			Created:      req.Created,
			BusinessId:   req.BusinessId,
			ErrorCode:    "API_VALIDATION_ERROR",
			ErrorMessage: err.Error(),
			PaymentData:  nil,
			HttpStatus:   http.StatusBadRequest,
		}
		return
	}

	resp = dto.XenditHttpResponse{
		Event:       req.Event,
		Created:     req.Created,
		BusinessId:  req.BusinessId,
		PaymentData: &req.PaymentData,
	}

	return
}

func (h QrisHandler) XenditQrCodeCheckStatus(c echo.Context) (resp dto.HttpResponse) {

	paramID := c.Param("ID")
	data, err := h.Services.Qris.FindQRByID(c, paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := dto.CheckQrCodeStatus{
		QrId:               data.QrId,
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
		Nmid:               data.Nmid,
		MerchantName:       data.MerchantName,
		ExpiresAt:          data.ExpiresAt,
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "QR Code status sukses", respData)
	return
}
