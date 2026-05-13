package util

import (
	"errors"
	"fmt"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"reflect"
	"retail-pos-be/internal/app/constant"
	"time"
)

func IsValidDateFormat(value interface{}) error {
	return checkTimeFormat(value, constant.FeDateFormat)
}

func IsValidDateWithFormat(dateFormat string) validation.RuleFunc {
	return func(value interface{}) error {
		return checkTimeFormat(value, dateFormat)
	}
}

func IsValidDateTimeFormat(value interface{}) error {
	return checkTimeFormat(value, constant.FeDatetimeFormat)
}

func checkTimeFormat(value interface{}, format string) error {
	var (
		dateStr string
		ok      bool
	)
	if dateStr, ok = value.(string); !ok {
		return errors.New("Tipe data tidak valid")
	}
	_, err := time.Parse(format, dateStr)
	if err != nil {
		return errors.New(fmt.Sprintf("Format tidak valid (%s)", format))
	}
	return nil
}

func NilFields(args interface{}) bool {
	rv := reflect.ValueOf(args)
	rv = rv.Elem()

	for i := 0; i < rv.NumField(); i++ {
		if f := rv.Field(i); f.IsValid() && !f.IsNil() {
			return false
		}
	}
	return true
}
