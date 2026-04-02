package handler

import (
	"net/http"
	"time"

	ic "gaokao-zhiyuan/internal/contract"
	"gaokao-zhiyuan/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ArticleHandler struct {
	DB *gorm.DB
}

// AdminList 与 List 类似，但默认不过滤 status（即 all）。
func (h ArticleHandler) AdminList(c *gin.Context) {
	page, pageSize := getPage(c)
	typ := c.Query("type")
	keyword := c.Query("keyword")
	status := c.DefaultQuery("status", "all") // published/draft/review/all

	var (
		items []model.ContentArticle
		total int64
	)

	q := h.DB.Model(&model.ContentArticle{})
	if typ != "" {
		q = q.Where("type = ?", typ)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("title LIKE ?", like)
	}
	if status != "" && status != "all" {
		q = q.Where("status = ?", status)
	}

	if err := q.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}

	if err := q.Order("published_at DESC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}

	c.JSON(http.StatusOK, ic.APIResponse[ic.PageResponse[model.ContentArticle]]{
		Code:    0,
		Message: "ok",
		Data: ic.PageResponse[model.ContentArticle]{
			List:     items,
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	})
}

func (h ArticleHandler) AdminGet(c *gin.Context) {
	// 管理端允许读取 draft/review/published 全状态
	h.Get(c)
}

func (h ArticleHandler) List(c *gin.Context) {
	page, pageSize := getPage(c)
	typ := c.Query("type")
	keyword := c.Query("keyword")
	status := c.DefaultQuery("status", "published") // published/draft/review/all

	var (
		items []model.ContentArticle
		total int64
	)

	q := h.DB.Model(&model.ContentArticle{})
	if typ != "" {
		q = q.Where("type = ?", typ)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("title LIKE ?", like)
	}
	if status != "" && status != "all" {
		q = q.Where("status = ?", status)
	}

	if err := q.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}

	if err := q.Order("published_at DESC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}

	c.JSON(http.StatusOK, ic.APIResponse[ic.PageResponse[model.ContentArticle]]{
		Code:    0,
		Message: "ok",
		Data: ic.PageResponse[model.ContentArticle]{
			List:     items,
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	})
}

func (h ArticleHandler) Get(c *gin.Context) {
	id := c.Param("id")
	var item model.ContentArticle
	if err := h.DB.First(&item, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, ic.APIResponse[any]{Code: 404, Message: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.ContentArticle]{Code: 0, Message: "ok", Data: item})
}

func (h ArticleHandler) AdminCreate(c *gin.Context) {
	var req model.ContentArticle
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}
	req.ID = 0
	if err := h.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.ContentArticle]{Code: 0, Message: "ok", Data: req})
}

func (h ArticleHandler) AdminUpdate(c *gin.Context) {
	id := c.Param("id")
	var req model.ContentArticle
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}

	if err := h.DB.Model(&model.ContentArticle{}).Where("id = ?", id).Updates(map[string]any{
		"type":        req.Type,
		"title":       req.Title,
		"summary":     req.Summary,
		"content_md":  req.ContentMD,
		"cover_image": req.CoverImage,
		"status":      req.Status,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}

func (h ArticleHandler) AdminDelete(c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.Delete(&model.ContentArticle{}, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}

func (h ArticleHandler) AdminSubmitReview(c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.Model(&model.ContentArticle{}).
		Where("id = ?", id).
		Update("status", "review").Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}

func (h ArticleHandler) AdminPublish(c *gin.Context) {
	id := c.Param("id")
	now := time.Now()
	if err := h.DB.Model(&model.ContentArticle{}).
		Where("id = ?", id).
		Updates(map[string]any{"status": "published", "published_at": &now}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}
