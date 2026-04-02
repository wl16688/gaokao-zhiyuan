package handler

import (
	"net/http"

	ic "gaokao-zhiyuan/internal/contract"
	"gaokao-zhiyuan/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MajorHandler struct {
	DB *gorm.DB
}

// AdminList 与公开 List 一致（保留统一的分页与搜索逻辑）。
func (h MajorHandler) AdminList(c *gin.Context) { h.List(c) }

func (h MajorHandler) List(c *gin.Context) {
	page, pageSize := getPage(c)
	keyword := c.Query("keyword")
	categoryLv1 := c.Query("categoryLv1")
	categoryLv2 := c.Query("categoryLv2")

	var (
		items []model.Major
		total int64
	)

	q := h.DB.Model(&model.Major{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR code LIKE ?", like, like)
	}
	if categoryLv1 != "" {
		q = q.Where("category_lv1 = ?", categoryLv1)
	}
	if categoryLv2 != "" {
		q = q.Where("category_lv2 = ?", categoryLv2)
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

	c.JSON(http.StatusOK, ic.APIResponse[ic.PageResponse[model.Major]]{
		Code:    0,
		Message: "ok",
		Data: ic.PageResponse[model.Major]{
			List:     items,
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	})
}

func (h MajorHandler) Get(c *gin.Context) {
	id := c.Param("id")
	var item model.Major
	if err := h.DB.First(&item, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, ic.APIResponse[any]{Code: 404, Message: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.Major]{Code: 0, Message: "ok", Data: item})
}

func (h MajorHandler) AdminCreate(c *gin.Context) {
	var req model.Major
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}
	req.ID = 0
	if err := h.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.Major]{Code: 0, Message: "ok", Data: req})
}

func (h MajorHandler) AdminUpdate(c *gin.Context) {
	id := c.Param("id")
	var req model.Major
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}
	req.ID = 0
	if err := h.DB.Model(&model.Major{}).Where("id = ?", id).Updates(map[string]any{
		"code":         req.Code,
		"name":         req.Name,
		"category_lv1": req.CategoryLv1,
		"category_lv2": req.CategoryLv2,
		"intro":        req.Intro,
		"core_courses": req.CoreCourses,
		"careers":      req.Careers,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}

func (h MajorHandler) AdminDelete(c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.Delete(&model.Major{}, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}
