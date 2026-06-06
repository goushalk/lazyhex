package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/goushalk/lazyhex/internal/reader"
	// "github.com/goushalk/lazyhex/internal/renderer"
)

func main() {
	filename := flag.String("f", "", "file name for hex editing")
	flag.Parse()

	data, err := reader.FileReader(*filename)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	count := 0

	for i := 0; i > len(data); i += 16 {
		count += 16
	}

	fmt.Println(len(data))
	fmt.Println(count)
	// Offset := renderer.Offset(data)
	// fmt.Println(Offset)

}
