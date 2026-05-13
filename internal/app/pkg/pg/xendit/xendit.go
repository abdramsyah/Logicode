package xendit

import (
	"context"
	"retail-pos-be/config"
	"time"

	"github.com/go-resty/resty/v2"
)

type IXenditService interface {
	CreateQrCode(ctx context.Context, req CreateQrCodeRequest) (resp CreateQrCodeResponse, err error)
}

type xenditService struct {
	cfg    *config.ConfigObject
	client *resty.Client
}

func NewXenditService(cfg *config.ConfigObject) IXenditService {
	client := resty.New().SetRetryCount(3).
		SetRetryWaitTime(5 * time.Second).
		SetRetryMaxWaitTime(60 * time.Second)

	return &xenditService{
		cfg:    cfg,
		client: client,
	}
}
