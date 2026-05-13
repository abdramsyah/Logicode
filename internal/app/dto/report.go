package dto

type ReportAllResponse struct {
	ID          uint   `json:"id"`
	ProductCode string `json:"product_code"`
	ProductName string `json:"product_name"`
	Pcs         string `json:"quantity"`
	Pack        string `json:"pack"`
	Carton      string `json:"carton"`
}
