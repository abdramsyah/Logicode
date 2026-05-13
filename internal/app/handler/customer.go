package handler

import (
	"net/http"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/spf13/cast"
	"go.uber.org/zap"
)

type CustomerHandler struct {
	HandlerOption
}

func (h CustomerHandler) FindAll(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.CustomerFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	customers, err := h.Services.Customer.FindAll(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	customerResp := []dto.CustomerResponse{}
	if len(customers) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua pelanggan", customerResp)
		return
	}

	for _, data := range customers {
		customerResp = append(customerResp, dto.CustomerResponse{
			ID:                 data.ID,
			Kode:               data.Kode,       // Assuming 'Kode' corresponds to 'Code' in your DTO
			Nama:               data.Nama,       // Assuming 'Name' corresponds to 'Nama' in your DTO
			Alamat:             data.Alamat,     // Assuming 'Alamat' is available in your customer struct
			MaxPiutang:         data.MaxPiutang, // Conversion from sql.NullFloat64 if necessary
			Area:               data.Area,
			Email:              data.Email,
			Telp:               data.Telp,
			Kota:               data.Kota,
			Sales:              data.Sales,
			KodeSales:          data.KodeSales,
			NIK:                data.NIK,
			Nonpwp:             data.Nonpwp,
			Nofax:              data.Nofax,
			NamaToko:           data.NamaToko,
			PelangganKenaPajak: data.PelangganKenaPajak,
			NamaPemilik:        data.NamaPemilik,

			// Assuming UserCreate and UserUpdate are available in your customer struct as well.
			CreatedAt: data.CreatedAt.Format(constant.FeDatetimeFormat),
			CreatedBy: dto.UserAct{
				ID:       data.UserCreate.ID,
				FullName: data.UserCreate.FullName,
				Status:   data.UserCreate.Status,
			},
			UpdatedAt: data.UpdatedAt.Format(constant.FeDatetimeFormat),
			UpdatedBy: dto.UserAct{
				ID:       data.UserUpdate.ID,
				FullName: data.UserUpdate.FullName,
				Status:   data.UserUpdate.Status,
			},
		})
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan pelanggan", customerResp)
	return
}

func (h CustomerHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.CustomerFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	customers, count, err := h.Services.Customer.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	customerResp := []dto.CustomerResponse{}
	res := commons.PaginateResponse{
		List:  customerResp,
		Count: count,
	}

	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua pelanggan", res)
		return
	}

	for _, data := range customers {
		customerResp = append(customerResp, dto.CustomerResponse{
			ID:                 data.ID,
			Kode:               data.Kode,       // Assuming 'Kode' corresponds to 'Code' in your DTO
			Nama:               data.Nama,       // Assuming 'Name' corresponds to 'Nama' in your DTO
			Alamat:             data.Alamat,     // Assuming 'Alamat' is available in your customer struct
			MaxPiutang:         data.MaxPiutang, // Conversion from sql.NullFloat64 if necessary
			Area:               data.Area,
			Email:              data.Email,
			Telp:               data.Telp,
			Kota:               data.Kota,
			Sales:              data.Sales,
			KodeSales:          data.KodeSales,
			NIK:                data.NIK,
			Nonpwp:             data.Nonpwp,
			Nofax:              data.Nofax,
			NamaToko:           data.NamaToko,
			PelangganKenaPajak: data.PelangganKenaPajak,
			NamaPemilik:        data.NamaPemilik,

			// Assuming UserCreate and UserUpdate are available in your customer struct as well.
			CreatedAt: data.CreatedAt.Format(constant.FeDatetimeFormat),
			CreatedBy: dto.UserAct{
				ID:       data.UserCreate.ID,
				FullName: data.UserCreate.FullName,
				Status:   data.UserCreate.Status,
			},
			UpdatedAt: data.UpdatedAt.Format(constant.FeDatetimeFormat),
			UpdatedBy: dto.UserAct{
				ID:       data.UserUpdate.ID,
				FullName: data.UserUpdate.FullName,
				Status:   data.UserUpdate.Status,
			},
		})
	}

	res.List = customerResp
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan pelanggan", res)
	return
}

func (h CustomerHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pelanggan tidak valid"), nil)
		return
	}

	customer, err := h.Services.Customer.FindByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	customerResp := dto.CustomerResponse{
		ID:                 customer.ID,
		Kode:               customer.Kode,       // Assuming 'Kode' corresponds to 'Code' in your DTO
		Nama:               customer.Nama,       // Assuming 'Name' corresponds to 'Nama' in your DTO
		Alamat:             customer.Alamat,     // Assuming 'Alamat' is available in your customer struct
		MaxPiutang:         customer.MaxPiutang, // Conversion from sql.NullFloat64 if necessary
		Area:               customer.Area,
		Email:              customer.Email,
		Telp:               customer.Telp,
		Kota:               customer.Kota,
		Sales:              customer.Sales,
		KodeSales:          customer.KodeSales,
		NIK:                customer.NIK,
		Nonpwp:             customer.Nonpwp,
		Nofax:              customer.Nofax,
		NamaToko:           customer.NamaToko,
		PelangganKenaPajak: customer.PelangganKenaPajak,
		NamaPemilik:        customer.NamaPemilik,

		// Assuming UserCreate and UserUpdate are available in your customer struct as well.
		CreatedAt: customer.CreatedAt.Format(constant.FeDatetimeFormat),
		CreatedBy: dto.UserAct{
			ID:       customer.UserCreate.ID,
			FullName: customer.UserCreate.FullName,
			Status:   customer.UserCreate.Status,
		},
		UpdatedAt: customer.UpdatedAt.Format(constant.FeDatetimeFormat),
		UpdatedBy: dto.UserAct{
			ID:       customer.UserUpdate.ID,
			FullName: customer.UserUpdate.FullName,
			Status:   customer.UserUpdate.Status,
		}}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan pelanggan", customerResp)
	return
}

func (h CustomerHandler) Create(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateCustomerRequest)
	if err = c.Bind(req); err != nil {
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

	err = h.Services.Customer.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil membuat pelanggan", nil)
	return
}

func (h CustomerHandler) Update(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateCustomerRequest)
	if err = c.Bind(req); err != nil {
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

	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pelanggan tidak valid"), nil)
		return
	}

	err = h.Services.Customer.Update(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui pelanggan", nil)
	return
}

func (h CustomerHandler) Delete(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pelanggan tidak valid"), nil)
		return
	}

	err = h.Services.Customer.Delete(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menghapus pelanggan", nil)
	return
}

func (h CustomerHandler) FindForTransaction(c echo.Context) (resp dto.HttpResponse) {
	paymentMethods, err := h.Services.Customer.FindForTransaction(c)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan pelanggan", paymentMethods)
	return
}
