package http

import (
	"net/http"

	"gaokao-zhiyuan/internal/config"
	ic "gaokao-zhiyuan/internal/contract"
	"gaokao-zhiyuan/internal/handler"
	"gaokao-zhiyuan/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Deps struct {
	Config config.Config
	DB     *gorm.DB
}

func NewRouter(deps Deps) *gin.Engine {
	if deps.Config.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())

	r.Use(cors.New(cors.Config{
		AllowOrigins: deps.Config.CORS.AllowOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Authorization", "Content-Type", "X-Request-Id"},
	}))

	r.GET("/healthz", func(c *gin.Context) {
		// 尽量做轻量检查：DB可用性 + 服务存活
		if deps.DB != nil {
			if sqlDB, err := deps.DB.DB(); err != nil {
				c.JSON(http.StatusServiceUnavailable, ic.APIResponse[any]{Code: 1, Message: "db error"})
				return
			} else if err := sqlDB.Ping(); err != nil {
				c.JSON(http.StatusServiceUnavailable, ic.APIResponse[any]{Code: 1, Message: "db ping failed"})
				return
			}
		}
		c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
	})

	// ===== Public APIs =====
	api := r.Group("/api")
	{
		ph := handler.ProvinceHandler{DB: deps.DB}
		uh := handler.UniversityHandler{DB: deps.DB}
		mh := handler.MajorHandler{DB: deps.DB}
		ah := handler.ArticleHandler{DB: deps.DB}
		adh := handler.AdmissionHandler{DB: deps.DB}
		ash := handler.AssessmentHandler{DB: deps.DB}

		api.GET("/provinces", ph.List)

		api.GET("/universities", uh.List)
		api.GET("/universities/:id", uh.Get)
		api.GET("/universities/:id/admissions", adh.UniversityAdmissions)

		api.GET("/majors", mh.List)
		api.GET("/majors/:id", mh.Get)
		api.GET("/majors/:id/admissions", adh.MajorAdmissions)

		api.GET("/articles", ah.List)
		api.GET("/articles/:id", ah.Get)

		api.GET("/admissions/query", adh.Query)

		// 志愿方案（MVP）
		ph2 := handler.PlanHandler{DB: deps.DB}
		api.POST("/plans", ph2.Create)
		api.GET("/plans/:id", ph2.Get)
		api.POST("/plans/:id/generate", ph2.Generate)

		// 测评（MVP）
		api.GET("/assessments/templates", ash.ListTemplates)
		api.GET("/assessments/templates/:id", ash.GetTemplate)
		api.POST("/assessments/submit", ash.Submit)
	}

	// ===== Admin APIs (MVP: token) =====
	admin := r.Group("/api/admin")
	admin.Use(middleware.AdminAuth(deps.Config))
	{
		uh := handler.UniversityHandler{DB: deps.DB}
		mh := handler.MajorHandler{DB: deps.DB}
		ah := handler.ArticleHandler{DB: deps.DB}
		imh := handler.ImportHandler{DB: deps.DB}
		alh := handler.AliasHandler{DB: deps.DB}
		ash := handler.AssessmentHandler{DB: deps.DB}
		sh := handler.SeedHandler{DB: deps.DB}

		admin.POST("/universities", uh.AdminCreate)
		admin.GET("/universities", uh.AdminList)
		admin.PUT("/universities/:id", uh.AdminUpdate)
		admin.DELETE("/universities/:id", uh.AdminDelete)

		admin.POST("/majors", mh.AdminCreate)
		admin.GET("/majors", mh.AdminList)
		admin.PUT("/majors/:id", mh.AdminUpdate)
		admin.DELETE("/majors/:id", mh.AdminDelete)

		admin.POST("/articles", ah.AdminCreate)
		admin.GET("/articles", ah.AdminList)
		admin.GET("/articles/:id", ah.AdminGet)
		admin.PUT("/articles/:id", ah.AdminUpdate)
		admin.DELETE("/articles/:id", ah.AdminDelete)
		admin.POST("/articles/:id/submit-review", ah.AdminSubmitReview)
		admin.POST("/articles/:id/publish", ah.AdminPublish)

		// 导入骨架（MVP：文件上传/URL登记 + 任务占位）
		admin.POST("/source-files/upload", imh.AdminUploadSourceFile)
		admin.POST("/source-files/register", imh.AdminRegisterSourceFile)
		admin.GET("/source-files", imh.AdminListSourceFiles)
		admin.POST("/import-jobs", imh.AdminCreateImportJob)
		admin.GET("/import-jobs", imh.AdminListImportJobs)
		admin.GET("/import-jobs/:id", imh.AdminGetImportJob)
		admin.POST("/import-jobs/:id/run", imh.AdminRunImportJob)

		// 别名映射（用于导入纠错）
		admin.GET("/aliases/universities", alh.ListUniversityAliases)
		admin.POST("/aliases/universities", alh.CreateUniversityAlias)
		admin.DELETE("/aliases/universities/:id", alh.DeleteUniversityAlias)
		admin.GET("/aliases/majors", alh.ListMajorAliases)
		admin.POST("/aliases/majors", alh.CreateMajorAlias)
		admin.DELETE("/aliases/majors/:id", alh.DeleteMajorAlias)

		// 测评模板（后台）
		admin.GET("/assessments/templates", ash.AdminListTemplates)
		admin.GET("/assessments/templates/:id", ash.AdminGetTemplate)
		admin.POST("/assessments/templates", ash.AdminCreateTemplate)
		admin.PUT("/assessments/templates/:id", ash.AdminUpdateTemplate)
		admin.DELETE("/assessments/templates/:id", ash.AdminDeleteTemplate)

		// 数据抓取 seed（抓取入口页）
		admin.GET("/seeds", sh.AdminList)
		admin.POST("/seeds", sh.AdminCreate)
		admin.DELETE("/seeds/:id", sh.AdminDelete)
	}

	return r
}
