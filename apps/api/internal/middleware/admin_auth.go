package middleware

import (
	"net/http"

	"gaokao-zhiyuan/internal/config"
	ic "gaokao-zhiyuan/internal/contract"

	"github.com/gin-gonic/gin"
)

// AdminAuth 是 MVP 阶段的极简管理鉴权：
// 通过请求头 X-Admin-Token 与环境变量 ADMIN_TOKEN 匹配来放行。
func AdminAuth(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("X-Admin-Token")
		if token == "" || token != cfg.AdminToken {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ic.APIResponse[any]{
				Code:    401,
				Message: "unauthorized",
			})
			return
		}
		c.Next()
	}
}
