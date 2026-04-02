package scraper

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"gaokao-zhiyuan/internal/importer"
	"gaokao-zhiyuan/internal/model"

	"github.com/PuerkitoBio/goquery"
	"gorm.io/gorm"
)

type ScrapeOptions struct {
	AutoImport bool // 对 csv/xlsx 自动入库 admission_record
	MaxLinks   int  // 每个 seed 处理的最大链接数（0=不限制）
}

type Service struct {
	DB     *gorm.DB
	Client *http.Client
}

func New(db *gorm.DB) *Service {
	return &Service{
		DB: db,
		Client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

type ScrapeReport struct {
	Seeds          int
	Discovered     int
	Downloaded     int
	Registered     int
	DuplicatedHash int
	Imported       int
	Errors         []string
}

// ScrapeAllSeeds 从 source_seed 表抓取入口页，发现文件链接，下载并登记 source_file。
func (s *Service) ScrapeAllSeeds(opts ScrapeOptions) (ScrapeReport, error) {
	var seeds []model.SourceSeed
	if err := s.DB.Order("id ASC").Find(&seeds).Error; err != nil {
		return ScrapeReport{}, err
	}
	rep := ScrapeReport{Seeds: len(seeds), Errors: make([]string, 0, 50)}
	for _, seed := range seeds {
		r, err := s.ScrapeSeed(seed, opts)
		if err != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("seed %d: %v", seed.ID, err))
			continue
		}
		rep.Discovered += r.Discovered
		rep.Downloaded += r.Downloaded
		rep.Registered += r.Registered
		rep.DuplicatedHash += r.DuplicatedHash
		rep.Imported += r.Imported
		rep.Errors = append(rep.Errors, r.Errors...)
	}
	return rep, nil
}

type SeedReport struct {
	Discovered     int
	Downloaded     int
	Registered     int
	DuplicatedHash int
	Imported       int
	Errors         []string
}

func (s *Service) ScrapeSeed(seed model.SourceSeed, opts ScrapeOptions) (SeedReport, error) {
	if seed.SeedURL == "" {
		return SeedReport{}, errors.New("seed_url empty")
	}
	u, err := url.Parse(seed.SeedURL)
	if err != nil {
		return SeedReport{}, err
	}

	req, _ := http.NewRequest("GET", seed.SeedURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; gaokao-zhiyuan-bot/0.1)")
	resp, err := s.Client.Do(req)
	if err != nil {
		return SeedReport{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return SeedReport{}, fmt.Errorf("seed http status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return SeedReport{}, err
	}

	links := make([]string, 0, 200)
	doc.Find("a[href]").Each(func(_ int, sel *goquery.Selection) {
		href, _ := sel.Attr("href")
		href = strings.TrimSpace(href)
		if href == "" {
			return
		}
		abs := resolveURL(u, href)
		if abs == "" {
			return
		}
		if isSupportedFile(abs) {
			links = append(links, abs)
		}
	})

	// 去重
	seen := map[string]struct{}{}
	uniq := make([]string, 0, len(links))
	for _, l := range links {
		if _, ok := seen[l]; ok {
			continue
		}
		seen[l] = struct{}{}
		uniq = append(uniq, l)
	}
	links = uniq

	// 一些考试院页面直接在 HTML 表格里给出“投档线/分数线”，没有附件链接。
	// 若没有发现任何可下载文件链接，则尝试把最大表格导出为 CSV 并登记为 source_file。
	if len(links) == 0 {
		sfID, err := s.exportLargestTableAsCSV(seed, doc)
		if err == nil && sfID > 0 {
			r := SeedReport{Discovered: 0, Downloaded: 1, Registered: 1, Imported: 0, Errors: []string{}}
			if opts.AutoImport {
				var sf model.SourceFile
				if err := s.DB.First(&sf, "id = ?", sfID).Error; err == nil {
					if sf.FileType == "csv" {
						if err := s.autoImportAdmission(sf); err != nil {
							r.Errors = append(r.Errors, fmt.Sprintf("auto import source_file %d: %v", sf.ID, err))
						} else {
							r.Imported++
						}
					}
				}
			}
			return r, nil
		}
		// 忽略该错误，继续返回 “无链接”
	}

	if opts.MaxLinks > 0 && len(links) > opts.MaxLinks {
		links = links[:opts.MaxLinks]
	}

	r := SeedReport{Discovered: len(links), Errors: make([]string, 0, 20)}
	for _, fileURL := range links {
		sfID, downloaded, duplicated, err := s.downloadAndRegister(seed, fileURL)
		if err != nil {
			r.Errors = append(r.Errors, fmt.Sprintf("download %s: %v", fileURL, err))
			continue
		}
		if duplicated {
			r.DuplicatedHash++
			continue
		}
		if downloaded {
			r.Downloaded++
		}
		r.Registered++

		if opts.AutoImport {
			// 仅对 csv/xlsx 自动导入 admission_record
			var sf model.SourceFile
			if err := s.DB.First(&sf, "id = ?", sfID).Error; err == nil {
				if sf.FileType == "csv" || sf.FileType == "xlsx" {
					if err := s.autoImportAdmission(sf); err != nil {
						r.Errors = append(r.Errors, fmt.Sprintf("auto import source_file %d: %v", sf.ID, err))
					} else {
						r.Imported++
					}
				}
			}
		}
	}

	return r, nil
}

func (s *Service) autoImportAdmission(sf model.SourceFile) error {
	imp := importer.AdmissionCSVImporter{DB: s.DB}
	if sf.FileType == "xlsx" {
		_, err := imp.ImportFromXLSXFile(sf.StoredPath, sf.ID, 50)
		return err
	}
	_, err := imp.ImportFromFile(sf.StoredPath, sf.ID, 50)
	return err
}

func (s *Service) downloadAndRegister(seed model.SourceSeed, fileURL string) (sourceFileID int64, downloaded bool, duplicated bool, err error) {
	ft := detectFileType(fileURL)
	if ft == "" {
		return 0, false, false, fmt.Errorf("unsupported file url: %s", fileURL)
	}

	// download
	req, _ := http.NewRequest("GET", fileURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; gaokao-zhiyuan-bot/0.1)")
	resp, err := s.Client.Do(req)
	if err != nil {
		return 0, false, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, false, false, fmt.Errorf("file http status %d", resp.StatusCode)
	}

	dir := filepath.Join("tmp", "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, false, false, err
	}

	filename := safeFilename(fileURL)
	tmpPath := filepath.Join(dir, fmt.Sprintf("dl_%d_%s", time.Now().UnixNano(), filename))
	f, err := os.Create(tmpPath)
	if err != nil {
		return 0, false, false, err
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(io.MultiWriter(f, hasher), resp.Body); err != nil {
		_ = os.Remove(tmpPath)
		return 0, false, false, err
	}
	sum := hex.EncodeToString(hasher.Sum(nil))

	finalPath := filepath.Join(dir, sum+"_"+filename)
	_ = os.Rename(tmpPath, finalPath)

	now := time.Now()
	rec := model.SourceFile{
		ProvinceID:   seed.ProvinceID,
		Year:         seed.Year,
		SourceURL:    fileURL,
		FileType:     ft,
		FileHash:     sum,
		StoredPath:   finalPath,
		FetchedAt:    &now,
		ParseStatus:  "pending",
		ParseVersion: "v1",
		Notes:        "scraped:" + seed.SeedURL,
	}

	if err := s.DB.Create(&rec).Error; err != nil {
		// hash unique -> duplicated
		if strings.Contains(err.Error(), "Duplicate entry") {
			duplicated = true
			_ = os.Remove(finalPath)
			var exist model.SourceFile
			if err2 := s.DB.First(&exist, "file_hash = ?", sum).Error; err2 == nil {
				return exist.ID, true, true, nil
			}
			return 0, true, true, nil
		}
		return 0, true, false, err
	}
	return rec.ID, true, false, nil
}

func (s *Service) exportLargestTableAsCSV(seed model.SourceSeed, doc *goquery.Document) (int64, error) {
	type tableData struct {
		headers []string
		rows    [][]string
	}
	var best tableData

	doc.Find("table").Each(func(_ int, t *goquery.Selection) {
		rows := make([][]string, 0, 2000)
		t.Find("tr").Each(func(_ int, tr *goquery.Selection) {
			cells := make([]string, 0, 16)
			// 同时处理 th/td
			tr.Find("th,td").Each(func(_ int, td *goquery.Selection) {
				txt := strings.TrimSpace(td.Text())
				txt = strings.ReplaceAll(txt, "\u00a0", " ")
				cells = append(cells, txt)
			})
			// 跳过空行
			nonEmpty := false
			for _, c := range cells {
				if strings.TrimSpace(c) != "" {
					nonEmpty = true
					break
				}
			}
			if nonEmpty && len(cells) > 1 {
				rows = append(rows, cells)
			}
		})
		if len(rows) < 2 {
			return
		}
		// 取第一行做 header
		headers := rows[0]
		body := rows[1:]
		// 以 “单元格总数” 作为最大表格近似指标
		score := len(headers) * len(body)
		bestScore := len(best.headers) * len(best.rows)
		if score > bestScore {
			best = tableData{headers: headers, rows: body}
		}
	})

	if len(best.headers) == 0 || len(best.rows) == 0 {
		return 0, errors.New("no table to export")
	}

	dir := filepath.Join("tmp", "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}

	filename := fmt.Sprintf("table_%d.csv", time.Now().UnixNano())
	tmpPath := filepath.Join(dir, "tmp_"+filename)
	f, err := os.Create(tmpPath)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	_ = w.Write(best.headers)
	for _, r := range best.rows {
		_ = w.Write(r)
	}
	w.Flush()
	if err := w.Error(); err != nil {
		_ = os.Remove(tmpPath)
		return 0, err
	}

	// 计算 hash
	b, err := os.ReadFile(tmpPath)
	if err != nil {
		_ = os.Remove(tmpPath)
		return 0, err
	}
	sum := sha256.Sum256(b)
	hash := hex.EncodeToString(sum[:])
	finalPath := filepath.Join(dir, hash+"_"+filename)
	_ = os.Rename(tmpPath, finalPath)

	now := time.Now()
	rec := model.SourceFile{
		ProvinceID:   seed.ProvinceID,
		Year:         seed.Year,
		SourceURL:    seed.SeedURL,
		FileType:     "csv",
		FileHash:     hash,
		StoredPath:   finalPath,
		FetchedAt:    &now,
		ParseStatus:  "pending",
		ParseVersion: "v1",
		Notes:        "scraped_table:" + seed.SeedURL,
	}
	if err := s.DB.Create(&rec).Error; err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			_ = os.Remove(finalPath)
			var exist model.SourceFile
			if err2 := s.DB.First(&exist, "file_hash = ?", hash).Error; err2 == nil {
				return exist.ID, nil
			}
			return 0, nil
		}
		return 0, err
	}
	return rec.ID, nil
}

func resolveURL(base *url.URL, href string) string {
	u, err := url.Parse(href)
	if err != nil {
		return ""
	}
	return base.ResolveReference(u).String()
}

func isSupportedFile(u string) bool {
	ext := strings.ToLower(path.Ext(strings.Split(u, "?")[0]))
	switch ext {
	case ".pdf", ".xlsx", ".xls", ".csv":
		return true
	default:
		return false
	}
}

func detectFileType(u string) string {
	ext := strings.ToLower(path.Ext(strings.Split(u, "?")[0]))
	switch ext {
	case ".csv":
		return "csv"
	case ".xlsx", ".xls":
		return "xlsx"
	case ".pdf":
		return "pdf"
	default:
		return ""
	}
}

func safeFilename(u string) string {
	pu, err := url.Parse(u)
	if err != nil {
		return "file"
	}
	name := filepath.Base(pu.Path)
	name = strings.TrimSpace(name)
	if name == "" || name == "/" || name == "." {
		name = "file"
	}
	// windows/posix 兼容
	name = strings.NewReplacer("\\", "_", "/", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_").Replace(name)
	if len(name) > 120 {
		name = name[:120]
	}
	if filepath.Ext(name) == "" {
		// 兜底：补上扩展名
		ft := detectFileType(u)
		if ft == "csv" {
			name += ".csv"
		} else if ft == "xlsx" {
			name += ".xlsx"
		} else if ft == "pdf" {
			name += ".pdf"
		}
	}
	return name
}
