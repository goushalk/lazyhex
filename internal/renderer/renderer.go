package renderer

import (
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"
)

// Offset formater
func OffsetFormater(i int) string {

	hexOffset := strconv.FormatInt(int64(i), 16)
	return hexOffset
}

// Hex formater

func HexFormater(row []byte) string {

	hexString := fmt.Sprintf("% X", row)

	if len(hexString) > 23 {
		return hexString[:23] + " " + hexString[23:]
	}
	return hexString
}

// Ascii formater

func AsciiFormater(hexdata []byte) string {
	var asciiString string
	for _, b := range hexdata {
		if b < 32 || b > 126 {
			asciiString += "." //future :  TODO: need to use strings.Builder
		} else {
			asciiString += string(b)
		}
	}
	return asciiString
}

func Renderer(data []byte) error {

	row := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0) // used tabwriter to make it as a row and coloumn
	fmt.Fprintln(row, "Offset\tBytes\tAscii")              // row title

	for i := 0; i < len(data); i += 16 {

		rowEnd := i + 16 // End point of every Offset

		if rowEnd > len(data) { // if the end point of the row get bigger than the len(data)/file,
			rowEnd = len(data) //  then end point will the lenght  of the file.
		}

		hexToAscii := data[i:rowEnd]
		hexOffset := OffsetFormater(i) // convert the int offset to int64, so that int64 can be converted to base 16
		hexData := HexFormater(data[i:rowEnd])
		asciiData := AsciiFormater(hexToAscii)

		fmt.Fprintf(row, "%08s\t%s\t|%s|\n", hexOffset, hexData, asciiData)

	}
	return row.Flush()
}
