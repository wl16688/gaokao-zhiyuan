package handler

import (
	"net/http"

	ic "gaokao-zhiyuan/internal/contract"
	"gaokao-zhiyuan/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AliasHandler struct {
	DB *gorm.DB
}

// --- University alias ---

func (h AliasHandler) ListUniversityAliases(c *gin.Context) {
	var items []model.UniversityAlias
	if err := h.DB.Order("id DESC").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[[]model.UniversityAlias]{Code: 0, Message: "ok", Data: items})
}

type createUniversityAliasReq struct {
	AliasName    string `json:"aliasName"`
	UniversityID int64  `json:"universityId"`
}

func (h AliasHandler) CreateUniversityAlias(c *gin.Context) {
	var req createUniversityAliasReq
	if err := c.ShouldBindJSON(&req); err != nil || req.AliasName == "" || req.UniversityID == 0 {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}
	item := model.UniversityAlias{AliasName: req.AliasName, UniversityID: req.UniversityID}
	if err := h.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.UniversityAlias]{Code: 0, Message: "ok", Data: item})
}

func (h AliasHandler) DeleteUniversityAlias(c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.Delete(&model.UniversityAlias{}, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}

// --- Major alias ---

func (h AliasHandler) ListMajorAliases(c *gin.Context) {
	var items []model.MajorAlias
	if err := h.DB.Order("id DESC").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[[]model.MajorAlias]{Code: 0, Message: "ok", Data: items})
}

type createMajorAliasReq struct {
	AliasName string `json:"aliasName"`
	MajorID   int64  `json:"majorId"`
}

func (h AliasHandler) CreateMajorAlias(c *gin.Context) {
	var req createMajorAliasReq
	if err := c.ShouldBindJSON(&req); err != nil || req.AliasName == "" || req.MajorID == 0 {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}
	item := model.MajorAlias{AliasName: req.AliasName, MajorID: req.MajorID}
	if err := h.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.MajorAlias]{Code: 0, Message: "ok", Data: item})
}

func (h AliasHandler) DeleteMajorAlias(c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.Delete(&model.MajorAlias{}, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}
