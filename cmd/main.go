package main

import (
	"fmt"
	"os"

	xlsxtojson "github.com/daware-sapat26/xlsx-to-json"
)

func main() {

	var inputPath = "input/20260413_090848_H8DkGf.xlsx"
	var outputPath = "output/data.json"

	f, err := os.Open(inputPath)
	if err != nil {
		fmt.Printf("failed to open file: %v", err)
	}
	// j, err := xlsxtojson.ToJSON(f)
	// if err != nil {
	//	panic(err)
	// }
	// fmt.Println(string(j))

	exErr := xlsxtojson.ExportToJSON(f, outputPath)
	if err != nil {
		fmt.Printf("Error: %v\n", exErr)
	} else {
		fmt.Println("Successfully created and wrote to the file output/data.json ")
	}
}
