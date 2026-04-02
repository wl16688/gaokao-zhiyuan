package handler

import (
	"net/http"
	"strconv"
	"strings"

	ic "gaokao-zhiyuan/internal/contract"
	"gaokao-zhiyuan/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdmissionHandler struct {
	DB *gorm.DB
}

type AdmissionDTO struct {
	model.AdmissionRecord
	UniversityName string  `json:"universityName"`
	MajorName      *string `json:"majorName"`
}

// GET /api/admissions/query
// params:
// - provinceId (required)
// - year (optional)
// - batchCode (optional)
// - subjectType (optional)
// - universityId (optional)
// - majorId (optional)
func (h AdmissionHandler) Query(c *gin.Context) {
	page, pageSize := getPage(c)
	provinceID, err := strconv.ParseInt(c.Query("provinceId"), 10, 64)
	if err != nil || provinceID == 0 {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "provinceId required"})
		return
	}

	var (
		items []AdmissionDTO
		total int64
	)

	q := h.DB.Table("admission_record ar").
		Select("ar.*, u.name AS university_name, m.name AS major_name").
		Joins("JOIN university u ON u.id = ar.university_id").
		Joins("LEFT JOIN major m ON m.id = ar.major_id").
		Where("ar.province_id = ?", provinceID)
	if v := c.Query("year"); v != "" {
		if year, err := strconv.Atoi(v); err == nil {
			q = q.Where("ar.year = ?", year)
		}
	}
	if v := c.Query("batchCode"); v != "" {
		q = q.Where("ar.batch_code = ?", v)
	}
	if v := c.Query("subjectType"); v != "" {
		q = q.Where("ar.subject_type = ?", v)
	}
	if v := c.Query("universityId"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			q = q.Where("ar.university_id = ?", id)
		}
	}
	if v := c.Query("majorId"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			q = q.Where("ar.major_id = ?", id)
		}
	}

	if err := q.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	if err := q.Order("ar.year DESC, ar.min_rank ASC, ar.min_score ASC, ar.id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}

	c.JSON(http.StatusOK, ic.APIResponse[ic.PageResponse[AdmissionDTO]]{
		Code:    0,
		Message: "ok",
		Data: ic.PageResponse[AdmissionDTO]{
			List:     items,
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	})
}

// GET /api/universities/:id/admissions
func (h AdmissionHandler) UniversityAdmissions(c *gin.Context) {
	univID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || univID == 0 {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad university id"})
		return
	}
	provinceID, err := strconv.ParseInt(c.Query("provinceId"), 10, 64)
	if err != nil || provinceID == 0 {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "provinceId required"})
		return
	}

	q := h.DB.Model(&model.AdmissionRecord{}).Where("province_id = ? AND university_id = ?", provinceID, univID)
	if v := c.Query("subjectType"); v != "" {
		q = q.Where("subject_type = ?", v)
	}
	if v := c.Query("batchCode"); v != "" {
		q = q.Where("batch_code = ?", v)
	}
	if v := c.Query("years"); v != "" {
		years := parseCSVInts(v)
		if len(years) > 0 {
			q = q.Where("year IN ?", years)
		}
	}

	var items []model.AdmissionRecord
	if err := q.Order("year DESC, major_id ASC, min_rank ASC, min_score ASC").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[[]model.AdmissionRecord]{Code: 0, Message: "ok", Data: items})
}

// GET /api/majors/:id/admissions
func (h AdmissionHandler) MajorAdmissions(c *gin.Context) {
	majorID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || majorID == 0 {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad major id"})
		return
	}
	provinceID, err := strconv.ParseInt(c.Query("provinceId"), 10, 64)
	if err != nil || provinceID == 0 {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "provinceId required"})
		return
	}

	q := h.DB.Model(&model.AdmissionRecord{}).Where("province_id = ? AND major_id = ?", provinceID, majorID)
	if v := c.Query("subjectType"); v != "" {
		q = q.Where("subject_type = ?", v)
	}
	if v := c.Query("batchCode"); v != "" {
		q = q.Where("batch_code = ?", v)
	}
	if v := c.Query("years"); v != "" {
		years := parseCSVInts(v)
		if len(years) > 0 {
			q = q.Where("year IN ?", years)
		}
	}

	var items []model.AdmissionRecord
	if err := q.Order("year DESC, university_id ASC, min_rank ASC, min_score ASC").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[[]model.AdmissionRecord]{Code: 0, Message: "ok", Data: items})
}

func parseCSVInts(s string) []int {
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		v, err := strconv.Atoi(p)
		if err != nil {
			continue
		}
		out = append(out, v)
	}
	return out
}
