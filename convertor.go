package xlsxtojson

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Maps columns and nested fields
type Record struct {
	ID           string          `json:"id,omitempty"`
	Conversion   bool            `json:"conversion,omitempty"`
	CreatedBy    string          `json:"created_by,omitempty"`
	CreatedOn    int64           `json:"created_on,omitempty"`
	Description  string          `json:"description,omitempty"`
	Dislikes     int             `json:"dislikes,omitempty"`
	DocumentType string          `json:"document_type,omitempty"`
	FeedId       string          `json:"feed_id,omitempty"`
	FeedName     string          `json:"feed_name,omitempty"`
	FileKey      string          `json:"file_key,omitempty"`
	IsDelete     bool            `json:"is_delete,omitempty"`
	IsReply      bool            `json:"is_reply,omitempty"`
	IsPrivate    bool            `json:"is_private,omitempty"`
	MediaType    string          `json:"media_type,omitempty"`
	Likes        int             `json:"likes,omitempty"`
	MediaURL     json.RawMessage `json:"media_url,omitempty"`
	ThumbnailURL json.RawMessage `json:"thumbnail_url,omitempty"`
	UploadedBy   string          `json:"uploaded_by,omitempty"`
	Title        string          `json:"title,omitempty"`
}

// Core function responseible to map excel cell values to pre-modeled struct
func mapToStruct(r io.Reader) ([]Record, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("failed to open xlsx file: %v", err)
	}
	defer f.Close()

	sheetName := f.GetSheetList()[0]
	rows, err := f.Rows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to read rows: %v", err)
	}

	var records []Record
	isHeader := true

	for rows.Next() {
		if isHeader {
			isHeader = false
			continue
		}

		cols, err := rows.Columns()
		if err != nil {
			return nil, err
		}

		getVal := func(idx int) string {
			if idx < len(cols) {
				return strings.TrimSpace(cols[idx])
			}
			return ""
		}

		rec := Record{
			ID:           getVal(0),
			Conversion:   parseBool(getVal(1)),
			CreatedBy:    getVal(2),
			CreatedOn:    parseInt(getVal(3)),
			Description:  getVal(4),
			Dislikes:     int(parseInt(getVal(5))),
			DocumentType: getVal(6),
			FeedId:       getVal(7),
			FeedName:     getVal(9),
			FileKey:      getVal(11),
			IsDelete:     parseBool(getVal(13)),
			IsReply:      parseBool(getVal(15)),
			IsPrivate:    parseBool(getVal(16)),
			MediaType:    getVal(17),
			Likes:        int(parseInt(getVal(18))),
			UploadedBy:   getVal(24),
			Title:        getVal(25),
		}

		if mUrl := getVal(20); mUrl != "" && mUrl != "{}" {
			rec.MediaURL = json.RawMessage(mUrl)
		}
		if tUrl := getVal(23); tUrl != "" && tUrl != "{}" {
			rec.ThumbnailURL = json.RawMessage(tUrl)
		}

		records = append(records, rec)
	}

	return records, nil
}

// Returns json
func ToJSON(r io.Reader) ([]byte, error) {
	s, err := mapToStruct(r)
	if err != nil {
		return nil, err
	}

	return json.MarshalIndent(s, "", " ")
}

// Write json to output file
func ExportToJSON(r io.Reader, output string) error {
	recs, err := mapToStruct(r)
	if err != nil {
		return fmt.Errorf("failed to map: %w", err)
	}

	f, err := os.Create(output)
	if err != nil {
		return fmt.Errorf("failed to created file: %w", err)
	}
	defer f.Close()

	encoder := json.NewEncoder(f)

	encoder.SetIndent("", " ")

	err = encoder.Encode(recs)
	if err != nil {
		return fmt.Errorf("failed to encode json to file %w", err)
	}

	return nil

}

// Helpers

func parseBool(v string) bool {
	b, _ := strconv.ParseBool(v)
	return b
}

func parseInt(v string) int64 {
	i, _ := strconv.ParseInt(v, 10, 64)
	return i
}
