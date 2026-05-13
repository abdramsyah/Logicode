package handler

import (
	"github.com/labstack/echo/v4"
	"net/http"
	"retail-pos-be/internal/app/dto"
)

type PermissionGroupHandler struct {
	HandlerOption
}

func (h PermissionGroupHandler) FindPermissionGroups(c echo.Context) (resp dto.HttpResponse) {
	groups, err := h.Services.PermissionGroup.FindPermissionGroups(c)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	pGroup := []dto.PermissionGroupResponse{}
	if len(groups) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan permission group ", pGroup)
		return
	}

	for _, data := range groups {
		permissions := []dto.PermissionResponse{}
		for _, p := range data.Permissions {
			permissions = append(permissions, dto.PermissionResponse{
				ID:          p.ID,
				Name:        p.Name,
				Description: p.Description.String,
			})
		}
		pGroup = append(pGroup, dto.PermissionGroupResponse{
			ID:          data.ID,
			Name:        data.Name,
			Description: data.Description.String,
			Permissions: permissions,
		})
	}
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan permission group ", pGroup)
	return
}
