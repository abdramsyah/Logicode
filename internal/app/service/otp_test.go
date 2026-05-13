package service

import (
	"net/http"
	"net/http/httptest"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/model"
	"retail-pos-be/internal/app/repository"
	"retail-pos-be/internal/app/util"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type otpRepositoryMock struct {
	findLatestByUserIDFn       func(ctx echo.Context, userID string) (otp model.OTP, err error)
	invalidateActiveByUserIDFn func(ctx echo.Context, userID string, now time.Time, tx *gorm.DB) (err error)
	insertFn                   func(ctx echo.Context, otp *model.OTP, tx *gorm.DB) (err error)
	updateStatusFn             func(ctx echo.Context, id uint, status string, validatedAt *time.Time, tx *gorm.DB) (err error)
}

func (m *otpRepositoryMock) FindLatestByUserID(ctx echo.Context, userID string) (otp model.OTP, err error) {
	return m.findLatestByUserIDFn(ctx, userID)
}

func (m *otpRepositoryMock) InvalidateActiveByUserID(ctx echo.Context, userID string, now time.Time, tx *gorm.DB) (err error) {
	return m.invalidateActiveByUserIDFn(ctx, userID, now, tx)
}

func (m *otpRepositoryMock) Insert(ctx echo.Context, otp *model.OTP, tx *gorm.DB) (err error) {
	return m.insertFn(ctx, otp, tx)
}

func (m *otpRepositoryMock) UpdateStatus(ctx echo.Context, id uint, status string, validatedAt *time.Time, tx *gorm.DB) (err error) {
	return m.updateStatusFn(ctx, id, status, validatedAt, tx)
}

func newTestEchoContext() echo.Context {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec)
}

func newOTPServiceForTest(repo repository.IOTPRepository) IOTPService {
	repoObj := &repository.Repository{OTP: repo}
	return NewOTPService(Option{
		Options:    commons.Options{Logger: zap.NewNop()},
		Repository: repoObj,
	})
}

func TestOTPService_RequestSuccess(t *testing.T) {
	var capturedOTP *model.OTP
	service := newOTPServiceForTest(&otpRepositoryMock{
		invalidateActiveByUserIDFn: func(ctx echo.Context, userID string, now time.Time, tx *gorm.DB) error {
			if userID != "Robert" {
				t.Fatalf("unexpected user id: %s", userID)
			}
			return nil
		},
		insertFn: func(ctx echo.Context, otp *model.OTP, tx *gorm.DB) error {
			capturedOTP = otp
			return nil
		},
		findLatestByUserIDFn: func(ctx echo.Context, userID string) (otp model.OTP, err error) {
			return
		},
		updateStatusFn: func(ctx echo.Context, id uint, status string, validatedAt *time.Time, tx *gorm.DB) error {
			return nil
		},
	})

	resp, err := service.Request(newTestEchoContext(), &dto.OTPRequestRequest{UserID: "Robert"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.UserID != "Robert" {
		t.Fatalf("unexpected user id: %s", resp.UserID)
	}
	if len(resp.OTP) != 6 {
		t.Fatalf("expected 6-digit otp, got %s", resp.OTP)
	}
	if capturedOTP == nil {
		t.Fatal("expected otp to be inserted")
	}
	if capturedOTP.Status != constant.OTPStatusCreated {
		t.Fatalf("unexpected status: %s", capturedOTP.Status)
	}
	if capturedOTP.ExpiredAt.Before(time.Now()) {
		t.Fatal("expected expired_at to be in the future")
	}
}

func TestOTPService_ValidateSuccess(t *testing.T) {
	updated := false
	service := newOTPServiceForTest(&otpRepositoryMock{
		findLatestByUserIDFn: func(ctx echo.Context, userID string) (otp model.OTP, err error) {
			return model.OTP{
				ID:        1,
				UserID:    userID,
				OTPCode:   "61531",
				Status:    constant.OTPStatusCreated,
				ExpiredAt: time.Now().Add(time.Minute),
			}, nil
		},
		updateStatusFn: func(ctx echo.Context, id uint, status string, validatedAt *time.Time, tx *gorm.DB) error {
			updated = true
			if status != constant.OTPStatusValidated {
				t.Fatalf("unexpected status: %s", status)
			}
			if validatedAt == nil {
				t.Fatal("validated_at should be set")
			}
			return nil
		},
		invalidateActiveByUserIDFn: func(ctx echo.Context, userID string, now time.Time, tx *gorm.DB) error { return nil },
		insertFn:                   func(ctx echo.Context, otp *model.OTP, tx *gorm.DB) error { return nil },
	})

	resp, err := service.Validate(newTestEchoContext(), &dto.OTPValidateRequest{UserID: "Robert", OTP: "61531"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !updated {
		t.Fatal("expected otp status update")
	}
	if resp.Message != "OTP validated successfully." {
		t.Fatalf("unexpected message: %s", resp.Message)
	}
}

func TestOTPService_ExpiredOTP(t *testing.T) {
	expiredUpdated := false
	service := newOTPServiceForTest(&otpRepositoryMock{
		findLatestByUserIDFn: func(ctx echo.Context, userID string) (otp model.OTP, err error) {
			return model.OTP{
				ID:        1,
				UserID:    userID,
				OTPCode:   "61531",
				Status:    constant.OTPStatusCreated,
				ExpiredAt: time.Now().Add(-time.Minute),
			}, nil
		},
		updateStatusFn: func(ctx echo.Context, id uint, status string, validatedAt *time.Time, tx *gorm.DB) error {
			expiredUpdated = true
			if status != constant.OTPStatusExpired {
				t.Fatalf("unexpected status: %s", status)
			}
			return nil
		},
		invalidateActiveByUserIDFn: func(ctx echo.Context, userID string, now time.Time, tx *gorm.DB) error { return nil },
		insertFn:                   func(ctx echo.Context, otp *model.OTP, tx *gorm.DB) error { return nil },
	})

	_, err := service.Validate(newTestEchoContext(), &dto.OTPValidateRequest{UserID: "Robert", OTP: "61531"})
	if err == nil {
		t.Fatal("expected error")
	}
	if util.ExtractError(err).Code != "otp_expired" {
		t.Fatalf("expected otp_expired, got %s", util.ExtractError(err).Code)
	}
	if !expiredUpdated {
		t.Fatal("expected otp to be marked as expired")
	}
}

func TestOTPService_InvalidOTP(t *testing.T) {
	service := newOTPServiceForTest(&otpRepositoryMock{
		findLatestByUserIDFn: func(ctx echo.Context, userID string) (otp model.OTP, err error) {
			return model.OTP{
				ID:        1,
				UserID:    userID,
				OTPCode:   "11111",
				Status:    constant.OTPStatusCreated,
				ExpiredAt: time.Now().Add(time.Minute),
			}, nil
		},
		updateStatusFn:             func(ctx echo.Context, id uint, status string, validatedAt *time.Time, tx *gorm.DB) error { return nil },
		invalidateActiveByUserIDFn: func(ctx echo.Context, userID string, now time.Time, tx *gorm.DB) error { return nil },
		insertFn:                   func(ctx echo.Context, otp *model.OTP, tx *gorm.DB) error { return nil },
	})

	_, err := service.Validate(newTestEchoContext(), &dto.OTPValidateRequest{UserID: "Robert", OTP: "61531"})
	if err == nil {
		t.Fatal("expected error")
	}
	if util.ExtractError(err).Code != "invalid_otp" {
		t.Fatalf("expected invalid_otp, got %s", util.ExtractError(err).Code)
	}
}

func TestOTPService_AlreadyValidatedOTP(t *testing.T) {
	service := newOTPServiceForTest(&otpRepositoryMock{
		findLatestByUserIDFn: func(ctx echo.Context, userID string) (otp model.OTP, err error) {
			return model.OTP{
				ID:        1,
				UserID:    userID,
				OTPCode:   "61531",
				Status:    constant.OTPStatusValidated,
				ExpiredAt: time.Now().Add(time.Minute),
			}, nil
		},
		updateStatusFn:             func(ctx echo.Context, id uint, status string, validatedAt *time.Time, tx *gorm.DB) error { return nil },
		invalidateActiveByUserIDFn: func(ctx echo.Context, userID string, now time.Time, tx *gorm.DB) error { return nil },
		insertFn:                   func(ctx echo.Context, otp *model.OTP, tx *gorm.DB) error { return nil },
	})

	_, err := service.Validate(newTestEchoContext(), &dto.OTPValidateRequest{UserID: "Robert", OTP: "61531"})
	if err == nil {
		t.Fatal("expected error")
	}
	if util.ExtractError(err).Code != "otp_already_validated" {
		t.Fatalf("expected otp_already_validated, got %s", util.ExtractError(err).Code)
	}
}
