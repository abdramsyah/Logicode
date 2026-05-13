package constant

const (
	// Jika actionnya adalah add maka jumlah yg sebelumnya akan ditambahkan dengan jumlah yg baru
	UpdateProductCountActionAdd = "add"
	// Jika actionnya adalah update maka jumlah yg sebelumnya akan diubah dengan jumlah yg baru
	UpdateProductCountActionUpdate = "update"
)

const (
	StockOpnameStatusFirstCalculation  = "first_calculation"
	StockOpnameStatusSecondCalculation = "second_calculation"
	StockOpnameStatusDone              = "done"

	StockOpnameCalculationSessionFirst  = "first"
	StockOpnameCalculationSessionSecond = "second"

	StockOpnameCalculationLocationDisplay = "display"
	StockOpnameCalculationLocationStorage = "storage"
	StockOpnameCalculationLocationOnline  = "online"

	StockOpnameProductStatusNol    = "NOL"
	StockOpnameProductStatusPlus   = "PLUS"
	StockOpnameProductStatusMinus  = "MINUS"
	StockOpnameProductStatusAdjIn  = "ADJ IN"
	StockOpnameProductStatusAdjOut = "ADJ OUT"
)

var MapStockOpnameStatusToCalculationSession = map[string]string{
	StockOpnameStatusFirstCalculation:  StockOpnameCalculationSessionFirst,
	StockOpnameStatusSecondCalculation: StockOpnameCalculationSessionSecond,
}

var MapCalculationSessionToStockOpnameStatus = map[string]string{
	StockOpnameCalculationSessionFirst:  StockOpnameStatusFirstCalculation,
	StockOpnameCalculationSessionSecond: StockOpnameStatusSecondCalculation,
}
