# xlsx to json

Modeled and written to convert `input/20260413_090848_H8DkGf.xlsx` to `output/data.json`.

## Usage

1. Install package

```sh
go get github.com/daware-sapat26/xlsx-to-json
```

2. Call exported functions

```go
func main() {

    // Open file and pass it to functions
    f, err := os.Open(filepath); if err != nil {...}

    // Call ToJSON()
    j, err := xlsxtojson.ToJSON(f); if err != nil {...}

    // Export to .json file
    exErr := xlsxtojson.ExportToJSON(f, output); if exErr != nil {...}
}
```
