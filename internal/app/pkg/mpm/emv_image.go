package mpm

import ( // barcode scale
	// Build the QRcode for the text
	"image/png"
	"os"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
)

func QRCodeGen(t string, filepath string) error {

	// Create the barcode
	qrCode, _ := qr.Encode(t, qr.M, qr.Auto)

	// Scale the barcode to 150x150 pixels
	qrCode, _ = barcode.Scale(qrCode, 1500, 1500)

	// create the output file
	file, err := os.Create(filepath)
	if err != nil {
		return err
	} // encode the barcode as png

	defer file.Close()

	png.Encode(file, qrCode)

	return err
}
