package service

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/util"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type IOTPService interface {
	Request(ctx echo.Context, req *dto.OTPRequestRequest) (resp dto.OTPRequestResponse, err error)
	Validate(ctx echo.Context, req *dto.OTPValidateRequest) (resp dto.OTPValidateResponse, err error)
}

type otpService struct {
	opt Option
}

func NewOTPService(opt Option) IOTPService {
	return &otpService{opt: opt}
}

func (s *otpService) Request(ctx echo.Context, req *dto.OTPRequestRequest) (resp dto.OTPRequestResponse, err error) {
	now := time.Now()
	otpCode, err := s.runRequestFlow(ctx, req.UserID, now)
	if err != nil {
		return
	}

	resp = dto.OTPRequestResponse{UserID: req.UserID, OTP: otpCode}
	return
}

func (s *otpService) Validate(ctx echo.Context, req *dto.OTPValidateRequest) (resp dto.OTPValidateResponse, err error) {
	now := time.Now()
	err = s.runValidateFlow(ctx, req, now)
	if err != nil {
		return
	}

	resp = dto.OTPValidateResponse{
		UserID:  req.UserID,
		Message: "OTP validated successfully.",
	}
	return
}

func (s *otpService) runRequestFlow(ctx echo.Context, userID string, now time.Time) (otpCode string, err error) {
	// Concurrency note for OTP request flow:
	// This implementation keeps logic simple (invalidate old OTP, then insert new OTP)
	// and is sufficient for interview scope / moderate traffic.
	//
	// If this endpoint receives high concurrent requests for the same user_id,
	// consider one of these hardening strategies:
	// 1) Distributed lock by user_id (Redis lock):
	//    serialize request per user across multiple app instances.
	// 2) Pessimistic DB locking (SELECT ... FOR UPDATE):
	//    lock relevant rows in a transaction to avoid race conditions.
	// 3) Optimistic locking (version column / compare-and-swap):
	//    detect write conflicts and retry safely.
	//
	// For production, distributed lock + short DB transaction is a common pattern.

	err = s.opt.Repository.OTP.InvalidateActiveByUserID(ctx, userID, now, nil)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to invalidate active otp", zap.Error(err))
		err = util.ErrUnknownError("Failed to request OTP")
		return
	}

	otpCode, err = generateNumericOTP(6)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to generate otp", zap.Error(err))
		err = util.ErrUnknownError("Failed to request OTP")
		return
	}

	otp := &model.OTP{
		UserID:    userID,
		OTPCode:   otpCode,
		Status:    constant.OTPStatusCreated,
		ExpiredAt: now.Add(time.Duration(constant.OTPExpirationDurationMinutes) * time.Minute),
	}

	err = s.opt.Repository.OTP.Insert(ctx, otp, nil)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to save otp", zap.Error(err))
		err = util.ErrUnknownError("Failed to request OTP")
		return
	}

	return
}

func (s *otpService) runValidateFlow(ctx echo.Context, req *dto.OTPValidateRequest, now time.Time) (err error) {
	record, err := s.opt.Repository.OTP.FindLatestByUserID(ctx, req.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = util.ErrOTPNotFound()
			return
		}
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to get otp", zap.Error(err))
		err = util.ErrUnknownError("Failed to validate OTP")
		return
	}

	err = s.validateOTPBusinessRule(ctx, record, req.OTP, now)
	if err != nil {
		return
	}

	err = s.opt.Repository.OTP.UpdateStatus(ctx, record.ID, constant.OTPStatusValidated, &now, nil)
	if err != nil {
		s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Error("Failed to update otp status", zap.Error(err))
		err = util.ErrUnknownError("Failed to validate OTP")
		return
	}

	return
}

func (s *otpService) validateOTPBusinessRule(ctx echo.Context, record model.OTP, inputOTP string, now time.Time) (err error) {
	if record.OTPCode != inputOTP {
		err = util.ErrInvalidOTP()
		return
	}

	if strings.EqualFold(record.Status, constant.OTPStatusValidated) {
		err = util.ErrOTPAlreadyValidated()
		return
	}

	if strings.EqualFold(record.Status, constant.OTPStatusExpired) || now.After(record.ExpiredAt) {
		if strings.EqualFold(record.Status, constant.OTPStatusCreated) && now.After(record.ExpiredAt) {
			updateErr := s.opt.Repository.OTP.UpdateStatus(ctx, record.ID, constant.OTPStatusExpired, nil, nil)
			if updateErr != nil {
				s.opt.Logger.With(zap.String("RequestID", util.GetRequestID(ctx))).Warn("Failed to update expired otp status", zap.Error(updateErr))
			}
		}
		err = util.ErrOTPExpired()
		return
	}

	if !strings.EqualFold(record.Status, constant.OTPStatusCreated) {
		err = util.ErrInvalidOTP()
		return
	}

	return
}

func generateNumericOTP(length int) (string, error) {
	if length < 1 {
		return "", errors.New("invalid otp length")
	}

	var b strings.Builder
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		b.WriteString(fmt.Sprintf("%d", n.Int64()))
	}
	return b.String(), nil
}
