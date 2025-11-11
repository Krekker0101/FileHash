package excel

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/xuri/excelize/v2"
)

// BuildAndSave creates an Excel file with headers from keys and rows aligned by index.
// Returns a path relative to uploads root like: uploads/<month folder>/excel_dynamic_<ts>.xlsx
func BuildAndSave(root string, monthFolder string, prefix string, data map[string][]any) (string, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	sheet := "Sheet1"
	f.SetSheetName("Sheet1", sheet)

	// headers
	colIdx := 1
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	// stable order
	for i := 0; i < len(keys)-1; i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	for _, k := range keys {
		cell, _ := excelize.CoordinatesToCellName(colIdx, 1)
		f.SetCellValue(sheet, cell, k)
		colIdx++
	}
	// compute rows
	rows := 0
	if len(keys) > 0 {
		rows = len(data[keys[0]])
	}
	for r := 0; r < rows; r++ {
		colIdx = 1
		for _, k := range keys {
			cell, _ := excelize.CoordinatesToCellName(colIdx, r+2)
			arr := data[k]
			var val any
			if r < len(arr) {
				val = arr[r]
			}
			f.SetCellValue(sheet, cell, val)
			colIdx++
		}
	}
	dir := filepath.Join(root, monthFolder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	filename := fmt.Sprintf("%s_%d.xlsx", prefix, time.Now().Unix())
	full := filepath.Join(dir, filename)
	if err := f.SaveAs(full); err != nil {
		return "", err
	}
	rel, err := filepath.Rel(".", full)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}


