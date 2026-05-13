package handler

import (
	"reflect"
	"retail-pos-be/internal/app/dto"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestAuthHandler_Login(t *testing.T) {
	type fields struct {
		HandlerOption HandlerOption
	}
	type args struct {
		c echo.Context
	}
	tests := []struct {
		name     string
		fields   fields
		args     args
		wantResp dto.HttpResponse
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := AuthHandler{
				HandlerOption: tt.fields.HandlerOption,
			}
			if gotResp := h.Login(tt.args.c); !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("AuthHandler.Login() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}
