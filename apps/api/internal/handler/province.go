package handler

import (
	"net/http"

	ic "gaokao-zhiyuan/internal/contract"
	"gaokao-zhiyuan/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProvinceHandler struct {
	DB *gorm.DB
}

func (h ProvinceHandler) List(c *gin.Context) {
	var items []model.Province
	if err := h.DB.Order("id ASC").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[[]model.Province]{Code: 0, Message: "ok", Data: items})
}
