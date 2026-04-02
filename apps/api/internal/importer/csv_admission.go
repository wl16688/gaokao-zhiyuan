package importer

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"gaokao-zhiyuan/internal/model"

	"gorm.io/gorm"
)

// AdmissionCSVImporter 解析“统一列名”的 CSV 并写入 admission_record。
// 列名参考 docs：province, year, batch_name, subject_type, university_name 为必填；其余可选。
type AdmissionCSVImporter struct {
	DB *gorm.DB
}

type ImportResult struct {
	Total   int
	Success int
	Failed  int
	Errors  []string // 仅保留前 N 条，避免写太大
}

func (imp AdmissionCSVImporter) ImportFromFile(path string, sourceFileID int64, errorLimit int) (ImportResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return ImportResult{}, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.TrimLeadingSpace = true

	header, err := r.Read()
	if err != nil {
		return ImportResult{}, err
	}
	col := normalizeHeader(header)

	required := []string{"province", "year", "batch_name", "subject_type", "university_name"}
	for _, k := range required {
		if _, ok := col[k]; !ok {
			return ImportResult{}, fmt.Errorf("missing required column: %s", k)
		}
	}

	res := ImportResult{Errors: make([]string, 0, minInt(errorLimit, 200))}

	// 逐行处理（MVP）：先简单处理；后续可做批量 insert 与更强校验
	rowNo := 1 // 已读 header
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			res.Total++
			res.Failed++
			appendErr(&res, errorLimit, fmt.Sprintf("row %d: read error: %v", rowNo+1, err))
			continue
		}
		rowNo++
		res.Total++

		rec, err := imp.rowToAdmission(row, col, sourceFileID)
		if err != nil {
			res.Failed++
			appendErr(&res, errorLimit, fmt.Sprintf("row %d: %v", rowNo, err))
			continue
		}

		// 幂等：依赖 DB 的唯一约束；重复则忽略
		if err := imp.DB.Create(&rec).Error; err != nil {
			// 1062 duplicate
			if strings.Contains(err.Error(), "Duplicate entry") {
				res.Success++
				continue
			}
			res.Failed++
			appendErr(&res, errorLimit, fmt.Sprintf("row %d: db insert failed: %v", rowNo, err))
			continue
		}
		res.Success++
	}

	return res, nil
}

func (imp AdmissionCSVImporter) rowToAdmission(row []string, col map[string]int, sourceFileID int64) (model.AdmissionRecord, error) {
	get := func(key string) string {
		idx, ok := col[key]
		if !ok || idx < 0 || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}

	provinceName := get("province")
	if provinceName == "" {
		return model.AdmissionRecord{}, errors.New("province empty")
	}
	provinceID, err := imp.getOrCreateProvince(provinceName)
	if err != nil {
		return model.AdmissionRecord{}, fmt.Errorf("province(%s) upsert failed: %v", provinceName, err)
	}

	yearStr := get("year")
	year, err := strconv.Atoi(yearStr)
	if err != nil || year <= 0 {
		return model.AdmissionRecord{}, fmt.Errorf("invalid year: %s", yearStr)
	}

	batchName := get("batch_name")
	subjectType := get("subject_type")
	univName := get("university_name")
	if batchName == "" || subjectType == "" || univName == "" {
		return model.AdmissionRecord{}, fmt.Errorf("missing required fields: batch_name/subject_type/university_name (row=%v)", row)
	}

	universityID, err := imp.getOrCreateUniversity(univName, &provinceID)
	if err != nil {
		return model.AdmissionRecord{}, fmt.Errorf("university(%s) upsert failed: %v", univName, err)
	}

	var majorID *int64
	if v := get("major_name"); v != "" {
		mid, err := imp.getOrCreateMajor(v)
		if err != nil {
			return model.AdmissionRecord{}, fmt.Errorf("major(%s) upsert failed: %v", v, err)
		}
		majorID = &mid
	}

	batchCode := normalizeBatchCode(get("batch_code"), batchName)

	rec := model.AdmissionRecord{
		ProvinceID:         provinceID,
		Year:               year,
		BatchCode:          batchCode,
		BatchNameRaw:       batchName,
		SubjectType:        subjectType,
		SelectRequirements: get("select_requirements"),
		UniversityID:       universityID,
		MajorID:            majorID,
		GroupCode:          get("group_code"),
		DataQualityLevel:   computeQuality(get("min_rank"), get("min_score"), get("plan_count"), get("filed_score")),
		SourceFileID:       sourceFileID,
		CreatedAt:          time.Now(),
	}

	rec.MinScore = parseFloatPtr(get("min_score"))
	rec.MinRank = parseIntPtr(get("min_rank"))
	rec.AvgScore = parseFloatPtr(get("avg_score"))
	rec.PlanCount = parseIntPtr(get("plan_count"))
	rec.FiledScore = parseFloatPtr(get("filed_score"))

	return rec, nil
}

func (imp AdmissionCSVImporter) getOrCreateProvince(name string) (int64, error) {
	// MVP：code 简化用 name 的 sha1/拼音都可，先用 name 自身（去空格）作为 code
	code := strings.ReplaceAll(name, " ", "")
	var p struct {
		ID int64
	}
	err := imp.DB.Raw("SELECT id FROM province WHERE code = ? OR name = ? LIMIT 1", code, name).Scan(&p).Error
	if err != nil {
		return 0, err
	}
	if p.ID != 0 {
		return p.ID, nil
	}
	if err := imp.DB.Exec("INSERT INTO province(code, name) VALUES(?, ?)", code, name).Error; err != nil {
		return 0, err
	}
	// 再查一次
	err = imp.DB.Raw("SELECT id FROM province WHERE code = ? LIMIT 1", code).Scan(&p).Error
	return p.ID, err
}

func (imp AdmissionCSVImporter) getOrCreateUniversity(name string, provinceID *int64) (int64, error) {
	var u model.University
	if err := imp.DB.First(&u, "name = ?", name).Error; err == nil {
		return u.ID, nil
	}

	// alias 映射
	var ua model.UniversityAlias
	if err := imp.DB.First(&ua, "alias_name = ?", name).Error; err == nil && ua.UniversityID != 0 {
		return ua.UniversityID, nil
	}

	u = model.University{
		Name:       name,
		ProvinceID: provinceID,
	}
	if err := imp.DB.Create(&u).Error; err != nil {
		return 0, err
	}
	return u.ID, nil
}

func (imp AdmissionCSVImporter) getOrCreateMajor(name string) (int64, error) {
	var m model.Major
	if err := imp.DB.First(&m, "name = ?", name).Error; err == nil {
		return m.ID, nil
	}

	// alias 映射
	var ma model.MajorAlias
	if err := imp.DB.First(&ma, "alias_name = ?", name).Error; err == nil && ma.MajorID != 0 {
		return ma.MajorID, nil
	}
	m = model.Major{Name: name}
	if err := imp.DB.Create(&m).Error; err != nil {
		return 0, err
	}
	return m.ID, nil
}

func normalizeHeader(header []string) map[string]int {
	m := make(map[string]int, len(header))
	for i, h := range header {
		k := strings.ToLower(strings.TrimSpace(h))
		k = strings.ReplaceAll(k, " ", "")
		m[k] = i
	}
	return m
}

func parseIntPtr(s string) *int {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	// 去掉逗号分隔
	s = strings.ReplaceAll(s, ",", "")
	v, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &v
}

func parseFloatPtr(s string) *float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, ",", "")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}

func computeQuality(minRank, minScore, planCount, filedScore string) string {
	hasRank := strings.TrimSpace(minRank) != ""
	hasAny := strings.TrimSpace(minScore) != "" || strings.TrimSpace(planCount) != "" || strings.TrimSpace(filedScore) != ""
	if hasRank && hasAny {
		return "A"
	}
	if strings.TrimSpace(minScore) != "" {
		return "B"
	}
	return "C"
}

func normalizeBatchCode(batchCode, batchName string) string {
	batchCode = strings.TrimSpace(batchCode)
	if batchCode != "" {
		return strings.ToUpper(batchCode)
	}
	// 极简映射（MVP）：后续应由 province_rule 配置承接
	name := strings.TrimSpace(batchName)
	switch {
	case strings.Contains(name, "本科") && (strings.Contains(name, "一") || strings.Contains(name, "A")):
		return "UNDERGRAD_A"
	case strings.Contains(name, "本科") && (strings.Contains(name, "二") || strings.Contains(name, "B")):
		return "UNDERGRAD_B"
	case strings.Contains(name, "专科") || strings.Contains(name, "高职"):
		return "SPECIAL"
	default:
		return "UNKNOWN"
	}
}

func appendErr(res *ImportResult, limit int, msg string) {
	if limit <= 0 {
		return
	}
	if len(res.Errors) >= limit {
		return
	}
	res.Errors = append(res.Errors, msg)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
