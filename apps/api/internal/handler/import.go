package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	ic "gaokao-zhiyuan/internal/contract"
	"gaokao-zhiyuan/internal/importer"
	"gaokao-zhiyuan/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ImportHandler struct {
	DB *gorm.DB
}

func (h ImportHandler) AdminListSourceFiles(c *gin.Context) {
	page, pageSize := getPage(c)
	fileType := c.Query("fileType")

	var (
		items []model.SourceFile
		total int64
	)

	q := h.DB.Model(&model.SourceFile{})
	if fileType != "" {
		q = q.Where("file_type = ?", fileType)
	}
	if err := q.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	if err := q.Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[ic.PageResponse[model.SourceFile]]{
		Code:    0,
		Message: "ok",
		Data: ic.PageResponse[model.SourceFile]{
			List:     items,
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	})
}

func (h ImportHandler) AdminListImportJobs(c *gin.Context) {
	page, pageSize := getPage(c)
	status := c.Query("status")

	var (
		items []model.ImportJob
		total int64
	)

	q := h.DB.Model(&model.ImportJob{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	if err := q.Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[ic.PageResponse[model.ImportJob]]{
		Code:    0,
		Message: "ok",
		Data: ic.PageResponse[model.ImportJob]{
			List:     items,
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	})
}

// AdminUploadSourceFile 上传官方文件（PDF/Excel/CSV等），保存到本地 tmp/uploads（MVP），并写入 source_file 记录。
// form-data:
// - file: 文件
// - provinceId/year/sourceUrl/fileType/notes: 可选
func (h ImportHandler) AdminUploadSourceFile(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "file required"})
		return
	}

	// 读取文件计算 hash
	src, err := fh.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "open file failed"})
		return
	}
	defer src.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, src); err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "hash failed"})
		return
	}
	sum := hex.EncodeToString(hasher.Sum(nil))

	// 重新打开以保存
	src2, err := fh.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "open file failed"})
		return
	}
	defer src2.Close()

	dir := filepath.Join("tmp", "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "mkdir failed"})
		return
	}
	storedName := sum + "_" + filepath.Base(fh.Filename)
	storedPath := filepath.Join(dir, storedName)

	dst, err := os.Create(storedPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "save failed"})
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src2); err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "save failed"})
		return
	}

	var (
		provinceID *int64
		year       *int
	)
	if v := c.PostForm("provinceId"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			provinceID = &id
		}
	}
	if v := c.PostForm("year"); v != "" {
		if y, err := strconv.Atoi(v); err == nil {
			year = &y
		}
	}

	fileType := c.PostForm("fileType")
	if fileType == "" {
		ext := filepath.Ext(fh.Filename)
		switch ext {
		case ".csv":
			fileType = "csv"
		case ".xlsx", ".xls":
			fileType = "xlsx"
		case ".pdf":
			fileType = "pdf"
		default:
			fileType = "unknown"
		}
	}

	now := time.Now()
	rec := model.SourceFile{
		ProvinceID:   provinceID,
		Year:         year,
		SourceURL:    c.PostForm("sourceUrl"),
		FileType:     fileType,
		FileHash:     sum,
		StoredPath:   storedPath,
		FetchedAt:    &now,
		ParseStatus:  "pending",
		ParseVersion: "v1",
		Notes:        c.PostForm("notes"),
	}

	if err := h.DB.Create(&rec).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.SourceFile]{Code: 0, Message: "ok", Data: rec})
}

type registerSourceFileReq struct {
	ProvinceID *int64 `json:"provinceId"`
	Year       *int   `json:"year"`
	SourceURL  string `json:"sourceUrl"`
	FileType   string `json:"fileType"` // html/pdf/xlsx/csv（登记URL时一般是 html/pdf）
	Notes      string `json:"notes"`
}

// AdminRegisterSourceFile 仅登记官方来源 URL（不上传文件）。
func (h ImportHandler) AdminRegisterSourceFile(c *gin.Context) {
	var req registerSourceFileReq
	if err := c.ShouldBindJSON(&req); err != nil || req.SourceURL == "" || req.FileType == "" {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}

	// URL登记没有实体文件，stored_path 用占位；hash 用 url 的 sha256 作为幂等键
	sum := sha256.Sum256([]byte(req.SourceURL))
	hash := hex.EncodeToString(sum[:])

	rec := model.SourceFile{
		ProvinceID:   req.ProvinceID,
		Year:         req.Year,
		SourceURL:    req.SourceURL,
		FileType:     req.FileType,
		FileHash:     hash,
		StoredPath:   "url:" + req.SourceURL,
		ParseStatus:  "pending",
		ParseVersion: "v1",
		Notes:        req.Notes,
	}

	if err := h.DB.Create(&rec).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.SourceFile]{Code: 0, Message: "ok", Data: rec})
}

type createImportJobReq struct {
	SourceFileID int64 `json:"sourceFileId"`
}

func (h ImportHandler) AdminCreateImportJob(c *gin.Context) {
	var req createImportJobReq
	if err := c.ShouldBindJSON(&req); err != nil || req.SourceFileID == 0 {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}

	job := model.ImportJob{
		SourceFileID: req.SourceFileID,
		Status:       "pending",
	}
	if err := h.DB.Create(&job).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}

	// MVP：这里只创建任务占位；后续可接入 asynq 触发解析与入库

	c.JSON(http.StatusOK, ic.APIResponse[model.ImportJob]{Code: 0, Message: "ok", Data: job})
}

func (h ImportHandler) AdminGetImportJob(c *gin.Context) {
	id := c.Param("id")
	var job model.ImportJob
	if err := h.DB.First(&job, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, ic.APIResponse[any]{Code: 404, Message: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.ImportJob]{Code: 0, Message: "ok", Data: job})
}

// AdminRunImportJob 运行导入任务（MVP：仅支持 source_file.file_type=csv 且 stored_path 为本地文件）
// POST /api/admin/import-jobs/:id/run
func (h ImportHandler) AdminRunImportJob(c *gin.Context) {
	id := c.Param("id")
	var job model.ImportJob
	if err := h.DB.First(&job, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, ic.APIResponse[any]{Code: 404, Message: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}

	var sf model.SourceFile
	if err := h.DB.First(&sf, "id = ?", job.SourceFileID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "source file not found"})
		return
	}
	if sf.FileType != "csv" {
		if sf.FileType != "xlsx" {
			c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "only csv/xlsx supported in MVP"})
			return
		}
	}
	if strings.HasPrefix(sf.StoredPath, "url:") {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "url source cannot be imported directly in MVP"})
		return
	}
	if sf.StoredPath == "" {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "storedPath empty"})
		return
	}

	now := time.Now()
	_ = h.DB.Model(&model.ImportJob{}).Where("id = ?", job.ID).Updates(map[string]any{
		"status":     "running",
		"started_at": &now,
	}).Error

	imp := importer.AdmissionCSVImporter{DB: h.DB}
	var result importer.ImportResult
	var err error
	if sf.FileType == "xlsx" {
		result, err = imp.ImportFromXLSXFile(sf.StoredPath, sf.ID, 100)
	} else {
		result, err = imp.ImportFromFile(sf.StoredPath, sf.ID, 100)
	}
	if err != nil {
		failNow := time.Now()
		_ = h.DB.Model(&model.ImportJob{}).Where("id = ?", job.ID).Updates(map[string]any{
			"status":      "failed",
			"finished_at": &failNow,
			"error_log":   err.Error(),
		}).Error
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "import failed: " + err.Error()})
		return
	}

	errJSON, _ := json.Marshal(result.Errors)
	finished := time.Now()
	_ = h.DB.Model(&model.ImportJob{}).Where("id = ?", job.ID).Updates(map[string]any{
		"status":       "success",
		"total_rows":   result.Total,
		"success_rows": result.Success,
		"fail_rows":    result.Failed,
		"error_log":    string(errJSON),
		"finished_at":  &finished,
	}).Error

	_ = h.DB.Model(&model.SourceFile{}).Where("id = ?", sf.ID).Updates(map[string]any{
		"parse_status": "success",
	}).Error

	// 返回最新 job
	_ = h.DB.First(&job, "id = ?", job.ID).Error
	c.JSON(http.StatusOK, ic.APIResponse[model.ImportJob]{Code: 0, Message: "ok", Data: job})
}
