package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/goushalk/lazyhex/internal/reader"
	"github.com/goushalk/lazyhex/internal/renderer"
	// "github.com/rivo/tview"
)

func main() {

	filename := flag.String("f", "", "file name for hex editing")
	flag.Parse()

	data, err := reader.FileReader(*filename)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	
	
	renderer.Renderer(data)
}
