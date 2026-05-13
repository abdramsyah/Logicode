package xendit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
)

func (x xenditService) CreateQrCode(ctx context.Context, req CreateQrCodeRequest) (resp CreateQrCodeResponse, err error) {
	resp = CreateQrCodeResponse{}
	xenError := &XenditApiError{}
	request := x.client.R().
		SetHeader("Content-Type", "application/json").
		SetHeader("api-version", x.cfg.XenditApiVersion).
		SetBasicAuth(x.cfg.XenditApiKeySecret, "").
		SetBody(&req).
		SetResult(&resp).
		SetError(&xenError)

	jsonReq, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		fmt.Println(err)
	}
	log.Printf("Request to XENDIT: %s", string(jsonReq))

	response, err := request.Post(x.cfg.XenditUrl + x.cfg.XenditCreteQrCodePath)

	if err != nil {
		err = errors.New("failed to make connection to xendit. err: " + err.Error())
		return
	}

	if !response.IsSuccess() {

		if xenError != nil {
			var errMessage string = ""
			if len(xenError.Errors) > 0 {
				errMessage = xenError.Errors[0].Message
			}
			err = fmt.Errorf("[%d] failed to request create qr code: external id %s, %s",
				response.StatusCode(), req.ReferenceId, errMessage)
			return
		}

		err = fmt.Errorf("[%d] failed to request create qr code: external id %s",
			response.StatusCode(), req.ReferenceId)
		return
	}

	log.Printf("Response from XENDIT: %v", response)

	return
}
