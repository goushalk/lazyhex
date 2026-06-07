package renderer

import (
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"
)

func Renderer(data []byte) error {

	start := 0 //start of the []Byte
	end := 16  // end of the []Byte

	row := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0) // used tabwriter to make it as a row and coloumn
	fmt.Fprintln(row, "Offset\tBytes\tAscii")              // row title

	for i := 0; i < len(data); i += 16 {
		if end >= len(data) {
			break
		} else {
			hexOffset := strconv.FormatInt(int64(i), 16)                              // convert the int offset to int64, so that int64 can be converted to base 16
			fmt.Fprintf(row, "%08s\t%X\t%s\n", hexOffset, data[start:end], "goushal") // prints offset and hex data
			start = end                                                               // updates the start
			end += 16                                                                 // updates the end
		}
	}
	return row.Flush()
}

// All the above code is Temp
