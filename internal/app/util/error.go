package util

import (
	"fmt"
	"net/http"
	"retail-pos-be/internal/app/constant"

	"github.com/joomcode/errorx"
)

var (
	ErrLoginDefault = func() error {
		return ErrorCreationWithTitle("Gagal Masuk!", "Username atau kata sandi salah", "01", http.StatusBadRequest, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrLogoutDefault = func() error {
		return ErrorCreationWithTitle("Gagal", "Gagal keluar, silahkan coba lagi nanti", "02", http.StatusInternalServerError, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrInternalServerError = func() error {
		return ErrorCreationWithTitle("Gagal", "Kegagalan sistem, silahkan coba lagi nanti", "03", http.StatusInternalServerError, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrBindRequest = func() error {
		return ErrorCreationWithTitle("Gagal", "Gagal menautkan permintaan", "04", http.StatusBadRequest, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrDataNotFound = func() error {
		return ErrorCreationWithTitle("Gagal", "Data tidak ditemukan", "05", http.StatusNotFound, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrCacheKeyNotFound = func() error {
		return ErrorCreationWithTitle("Gagal", "Cache key tidak ditemukan", "06", http.StatusNotFound, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrUnauthorized = func() error {
		return ErrorCreationWithTitle("Gagal", "Tidak dikenal: akses ditolak karena credential tidak valid", "07", http.StatusUnauthorized, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrFailedFetchData = func() error {
		return ErrorCreationWithTitle("Gagal", "Gagal menarik data", "11", http.StatusInternalServerError, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrFailedGetDataCount = func() error {
		return ErrorCreationWithTitle("Gagal", "Gagal mendapatkan perhitungan data", "12", http.StatusInternalServerError, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrFailedCreateData = func() error {
		return ErrorCreationWithTitle("Gagal", "Gagal membuat data", "13", http.StatusInternalServerError, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrFailedUpdateData = func() error {
		return ErrorCreationWithTitle("Gagal", "Gagal memperbaharui data", "14", http.StatusInternalServerError, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrFailedDeleteData = func() error {
		return ErrorCreationWithTitle("Gagal", "Gagal menghapus data", "15", http.StatusInternalServerError, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrInvalidToken = func() error {
		return ErrorCreationWithTitle("Gagal", "Token tidak valid atau kadaluarsa", "16", http.StatusUnauthorized, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrRequestValidation = func(message string) error {
		return ErrorCreationWithTitle("Gagal", message, "17", http.StatusBadRequest, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	//Kesalahan tidak diketahui
	ErrUnknownError = func(message string) error {
		return ErrorCreationWithTitle("Gagal", fmt.Sprintf("Kesalahan tidak diketahui : %s", message), "99", http.StatusInternalServerError, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrRequestTooLarge = func(limit string) error {
		return ErrorCreationWithTitle("Gagal", "Ukuran permintaan terlalu besar, ukuran maksimal "+limit, "18", http.StatusRequestEntityTooLarge, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrUserDontHavePermission = func() error {
		return ErrorCreationWithTitle("Gagal", "Akun anda tidak memiliki akses ke resource ini", "19", http.StatusForbidden, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrDataRelatedToOtherData = func() error {
		return ErrorCreationWithTitle("Gagal", "Data tidak dapat dihapus karena terkait dengan data lainnya", "20", http.StatusUnprocessableEntity, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}

	ErrDeletionFailedTokoAktif = func() error {
		return ErrorCreationWithTitle("Gagal", "Data tidak dapat dihapus karena toko masih aktif", "20", http.StatusUnprocessableEntity, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL, // Pastikan Anda memiliki konstanta constant.ErrIconURL yang sesuai.
		})
	}

	ErrDeletionFailedProviderMerchantAktif = func() error {
		return ErrorCreationWithTitle("Gagal", "Data tidak dapat dihapus karena provider merchant masih aktif", "20", http.StatusUnprocessableEntity, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL, // Pastikan Anda memiliki konstanta constant.ErrIconURL yang sesuai.
		})
	}

	ErrXenditError = func(message string) error {
		return ErrorCreationWithTitle("Gagal", fmt.Sprintf("Error from xendit : %s", message), "50", http.StatusBadRequest, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrOTPNotFound = func() error {
		return ErrorCreationWithTitle("Failed", "OTP Not Found", "otp_not_found", http.StatusNotFound, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrOTPExpired = func() error {
		return ErrorCreationWithTitle("Failed", "OTP has expired", "otp_expired", http.StatusBadRequest, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrOTPAlreadyValidated = func() error {
		return ErrorCreationWithTitle("Failed", "OTP already validated", "otp_already_validated", http.StatusConflict, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
	ErrInvalidOTP = func() error {
		return ErrorCreationWithTitle("Failed", "Invalid OTP", "invalid_otp", http.StatusBadRequest, errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		})
	}
)

type ErrorDescription struct {
	Code        string
	HttpCode    int
	Title       string
	Message     string
	FullMessage string
	Source      string
	ErrorData   errorData
}

type errorData struct {
	Icon          string
	PrimaryText   string
	SecondaryText string
	PrimaryLink   string
	SecondaryLink string
	DismissedLink string
}

var (
	ErrNamespace        = errorx.NewNamespace("retail-pos-be")
	ErrBase             = errorx.NewType(ErrNamespace, "base")
	ErrCodeProperty     = errorx.RegisterProperty("code")
	ErrHttpCodeProperty = errorx.RegisterProperty("httpcode")
	ErrSourceProperty   = errorx.RegisterProperty("source")
	ErrTitle            = errorx.RegisterProperty("title")
	ErrMessage          = errorx.RegisterProperty("message")
	ErrData             = errorx.RegisterProperty("error_data")
)

func ErrorCreation(message string, errCodeProperty string, errHttpCodeProperty int, errData errorData) error {
	return ErrBase.New(message).
		WithProperty(ErrCodeProperty, errCodeProperty).
		WithProperty(ErrHttpCodeProperty, errHttpCodeProperty).
		WithProperty(ErrData, errData)
}

func ErrorCreationWithTitle(title, message, errCodeProperty string, errHttpCodeProperty int, errData errorData) error {
	return ErrBase.New(message).
		WithProperty(ErrTitle, title).
		WithProperty(ErrCodeProperty, errCodeProperty).
		WithProperty(ErrHttpCodeProperty, errHttpCodeProperty).
		WithProperty(ErrData, errData)
}

func ExtractError(err error) ErrorDescription {
	var (
		e, ok = err.(*errorx.Error)
	)

	if ok {
		if ErrNamespace.IsNamespaceOf(e.Type()) {
			code, source, httpcode := "0", "internal", 0
			c, ok := errorx.ExtractProperty(e, ErrCodeProperty)

			if ok {
				code = c.(string)
			} else {
				code = "99"
			}

			hc, ok := errorx.ExtractProperty(e, ErrHttpCodeProperty)

			if ok {
				httpcode = hc.(int)
			} else {
				httpcode = http.StatusInternalServerError
			}

			s, ok := errorx.ExtractProperty(e, ErrSourceProperty)

			if ok {
				source = s.(string)
			}

			var title string
			if s, ok := errorx.ExtractProperty(e, ErrTitle); ok && s != nil {
				title = s.(string)
			}

			var errData errorData
			if s, ok := errorx.ExtractProperty(e, ErrData); ok && s != nil {
				errData = s.(errorData)
			}

			return ErrorDescription{
				Code:        code,
				HttpCode:    httpcode,
				Title:       title,
				Message:     e.Message(),
				FullMessage: e.Error(),
				Source:      source,
				ErrorData:   errData,
			}
		}
	}

	return ErrorDescription{
		Code:        "99",
		HttpCode:    http.StatusInternalServerError,
		Message:     "internal server error",
		FullMessage: err.Error(),
		Source:      "internal",
		ErrorData: errorData{
			PrimaryText: "OK",
			Icon:        constant.ErrIconURL,
		},
	}
}
