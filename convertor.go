package xlsxtojson

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

func Run() {

	// open xlsx file
	f, err := excelize.OpenFile("input/20260413_090848_H8DkGf.xlsx")
	if err != nil {
		fmt.Println(err)
		return
	}

	defer func() {
		if err := f.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	rows, err := f.GetRows("Sheet1")
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, row := range rows {
		for _, colCell := range row {
			fmt.Println(colCell, "\t")
		}
		fmt.Println()
	}

	// read sheet

	// map columns to json fields

	// if json object found in a column
	// we map that object to filed name and type

	// write .json to output
}
