package handler

import (
	"net/http"

	ic "gaokao-zhiyuan/internal/contract"
	"gaokao-zhiyuan/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UniversityHandler struct {
	DB *gorm.DB
}

// AdminList 与公开 List 一致（保留统一的分页与搜索逻辑）。
func (h UniversityHandler) AdminList(c *gin.Context) { h.List(c) }

func (h UniversityHandler) List(c *gin.Context) {
	page, pageSize := getPage(c)
	keyword := c.Query("keyword")

	var (
		items []model.University
		total int64
	)

	q := h.DB.Model(&model.University{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR short_name LIKE ?", like, like)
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

	c.JSON(http.StatusOK, ic.APIResponse[ic.PageResponse[model.University]]{
		Code:    0,
		Message: "ok",
		Data: ic.PageResponse[model.University]{
			List:     items,
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	})
}

func (h UniversityHandler) Get(c *gin.Context) {
	id := c.Param("id")
	var item model.University
	if err := h.DB.First(&item, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, ic.APIResponse[any]{Code: 404, Message: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.University]{Code: 0, Message: "ok", Data: item})
}

func (h UniversityHandler) AdminCreate(c *gin.Context) {
	var req model.University
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}
	req.ID = 0
	if err := h.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.University]{Code: 0, Message: "ok", Data: req})
}

func (h UniversityHandler) AdminUpdate(c *gin.Context) {
	id := c.Param("id")
	var req model.University
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}
	req.ID = 0
	if err := h.DB.Model(&model.University{}).Where("id = ?", id).Updates(map[string]any{
		"name":        req.Name,
		"short_name":  req.ShortName,
		"province_id": req.ProvinceID,
		"city":        req.City,
		"level_tags":  req.LevelTags,
		"website":     req.Website,
		"intro":       req.Intro,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}

func (h UniversityHandler) AdminDelete(c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.Delete(&model.University{}, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}
