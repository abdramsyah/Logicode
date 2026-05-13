package constant

const (
	ProductTaxPpn11  = "PPN 11%"
	ProductTaxNonPpn = "NON PPN"

	NULLValue = "NULL"
)

var MapProductTag = map[string]int{
	ProductTaxPpn11:  11,
	ProductTaxNonPpn: 0,
}
