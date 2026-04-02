package importer

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ImportFromXLSXFile 解析 xlsx 的第一个 sheet（默认）并导入 admission_record。
// 要求首行是表头，列名与 CSV 版本一致。
func (imp AdmissionCSVImporter) ImportFromXLSXFile(path string, sourceFileID int64, errorLimit int) (ImportResult, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return ImportResult{}, err
	}
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return ImportResult{}, fmt.Errorf("xlsx has no sheets")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return ImportResult{}, err
	}
	if len(rows) < 1 {
		return ImportResult{}, fmt.Errorf("xlsx empty")
	}

	header := rows[0]
	col := normalizeHeader(header)

	required := []string{"province", "year", "batch_name", "subject_type", "university_name"}
	for _, k := range required {
		if _, ok := col[k]; !ok {
			return ImportResult{}, fmt.Errorf("missing required column: %s", k)
		}
	}

	res := ImportResult{Errors: make([]string, 0, minInt(errorLimit, 200))}

	for i := 1; i < len(rows); i++ {
		row := rows[i]
		// 跳过全空行
		empty := true
		for _, v := range row {
			if strings.TrimSpace(v) != "" {
				empty = false
				break
			}
		}
		if empty {
			continue
		}

		res.Total++
		rec, err := imp.rowToAdmission(row, col, sourceFileID)
		if err != nil {
			res.Failed++
			appendErr(&res, errorLimit, fmt.Sprintf("row %d: %v", i+1, err))
			continue
		}

		if err := imp.DB.Create(&rec).Error; err != nil {
			if strings.Contains(err.Error(), "Duplicate entry") {
				res.Success++
				continue
			}
			res.Failed++
			appendErr(&res, errorLimit, fmt.Sprintf("row %d: db insert failed: %v", i+1, err))
			continue
		}
		res.Success++
	}

	return res, nil
}
