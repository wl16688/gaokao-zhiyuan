package handler

import (
	"net/http"

	ic "gaokao-zhiyuan/internal/contract"
	"gaokao-zhiyuan/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SeedHandler struct {
	DB *gorm.DB
}

func (h SeedHandler) AdminList(c *gin.Context) {
	page, pageSize := getPage(c)
	var (
		items []model.SourceSeed
		total int64
	)
	q := h.DB.Model(&model.SourceSeed{})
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
	c.JSON(http.StatusOK, ic.APIResponse[ic.PageResponse[model.SourceSeed]]{
		Code:    0,
		Message: "ok",
		Data: ic.PageResponse[model.SourceSeed]{
			List:     items,
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	})
}

type createSeedReq struct {
	ProvinceID *int64 `json:"provinceId"`
	Year       *int   `json:"year"`
	SeedURL    string `json:"seedUrl"`
	Notes      string `json:"notes"`
}

func (h SeedHandler) AdminCreate(c *gin.Context) {
	var req createSeedReq
	if err := c.ShouldBindJSON(&req); err != nil || req.SeedURL == "" {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}
	item := model.SourceSeed{
		ProvinceID: req.ProvinceID,
		Year:       req.Year,
		SeedURL:    req.SeedURL,
		Notes:      req.Notes,
	}
	if err := h.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.SourceSeed]{Code: 0, Message: "ok", Data: item})
}

func (h SeedHandler) AdminDelete(c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.Delete(&model.SourceSeed{}, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}
