package handler

import (
	"encoding/json"
	"net/http"
	"sort"
	"time"

	ic "gaokao-zhiyuan/internal/contract"
	"gaokao-zhiyuan/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AssessmentHandler struct {
	DB *gorm.DB
}

// --- Public ---

func (h AssessmentHandler) ListTemplates(c *gin.Context) {
	type item struct {
		ID      int64  `json:"id"`
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	var items []item
	if err := h.DB.Model(&model.AssessmentTemplate{}).
		Select("id, name, version").
		Order("id DESC").
		Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[[]item]{Code: 0, Message: "ok", Data: items})
}

func (h AssessmentHandler) GetTemplate(c *gin.Context) {
	id := c.Param("id")
	var tpl model.AssessmentTemplate
	if err := h.DB.First(&tpl, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, ic.APIResponse[any]{Code: 404, Message: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.AssessmentTemplate]{Code: 0, Message: "ok", Data: tpl})
}

// submit
type submitAssessmentReq struct {
	UserID     int64 `json:"userId"`
	TemplateID int64 `json:"templateId"`
	Answers    []struct {
		QuestionID string `json:"questionId"`
		OptionID   string `json:"optionId"`
	} `json:"answers"`
}

type assessmentSchema struct {
	Title string `json:"title"`
	// dimensions: {"tech":"技术倾向", ...}
	Dimensions map[string]string `json:"dimensions"`
	Questions  []struct {
		ID      string `json:"id"`
		Title   string `json:"title"`
		Options []struct {
			ID     string         `json:"id"`
			Text   string         `json:"text"`
			Scores map[string]int `json:"scores"` // dimension -> score
		} `json:"options"`
	} `json:"questions"`
	// directions: dimension -> direction list
	Directions map[string][]struct {
		Name        string   `json:"name"`
		MajorTags   []string `json:"majorTags"`
		Explanation string   `json:"explanation"`
	} `json:"directions"`
}

type submitAssessmentResp struct {
	Scores        map[string]int `json:"scores"`
	TopDimensions []struct {
		Key   string `json:"key"`
		Name  string `json:"name"`
		Score int    `json:"score"`
	} `json:"topDimensions"`
	TopDirections []struct {
		DimensionKey  string   `json:"dimensionKey"`
		DimensionName string   `json:"dimensionName"`
		DirectionName string   `json:"directionName"`
		MajorTags     []string `json:"majorTags"`
		Explanation   string   `json:"explanation"`
	} `json:"topDirections"`
}

func (h AssessmentHandler) Submit(c *gin.Context) {
	var req submitAssessmentReq
	if err := c.ShouldBindJSON(&req); err != nil || req.TemplateID == 0 || len(req.Answers) == 0 {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}

	var tpl model.AssessmentTemplate
	if err := h.DB.First(&tpl, "id = ?", req.TemplateID).Error; err != nil {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "template not found"})
		return
	}

	var schema assessmentSchema
	if err := json.Unmarshal([]byte(tpl.SchemaJSON), &schema); err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "schema invalid"})
		return
	}

	// build answer map
	ans := map[string]string{}
	for _, a := range req.Answers {
		if a.QuestionID != "" && a.OptionID != "" {
			ans[a.QuestionID] = a.OptionID
		}
	}

	scores := map[string]int{}
	for dim := range schema.Dimensions {
		scores[dim] = 0
	}

	for _, q := range schema.Questions {
		oid, ok := ans[q.ID]
		if !ok {
			continue
		}
		for _, opt := range q.Options {
			if opt.ID != oid {
				continue
			}
			for dim, s := range opt.Scores {
				scores[dim] += s
			}
		}
	}

	type dimScore struct {
		Key   string
		Name  string
		Score int
	}
	dims := make([]dimScore, 0, len(schema.Dimensions))
	for k, name := range schema.Dimensions {
		dims = append(dims, dimScore{Key: k, Name: name, Score: scores[k]})
	}
	sort.Slice(dims, func(i, j int) bool { return dims[i].Score > dims[j].Score })
	if len(dims) > 3 {
		dims = dims[:3]
	}

	resp := submitAssessmentResp{
		Scores: scores,
		TopDimensions: make([]struct {
			Key   string `json:"key"`
			Name  string `json:"name"`
			Score int    `json:"score"`
		}, 0, len(dims)),
		TopDirections: make([]struct {
			DimensionKey  string   `json:"dimensionKey"`
			DimensionName string   `json:"dimensionName"`
			DirectionName string   `json:"directionName"`
			MajorTags     []string `json:"majorTags"`
			Explanation   string   `json:"explanation"`
		}, 0, 6),
	}

	for _, d := range dims {
		resp.TopDimensions = append(resp.TopDimensions, struct {
			Key   string `json:"key"`
			Name  string `json:"name"`
			Score int    `json:"score"`
		}{Key: d.Key, Name: d.Name, Score: d.Score})

		if list, ok := schema.Directions[d.Key]; ok {
			for i := 0; i < len(list) && i < 2; i++ {
				resp.TopDirections = append(resp.TopDirections, struct {
					DimensionKey  string   `json:"dimensionKey"`
					DimensionName string   `json:"dimensionName"`
					DirectionName string   `json:"directionName"`
					MajorTags     []string `json:"majorTags"`
					Explanation   string   `json:"explanation"`
				}{
					DimensionKey:  d.Key,
					DimensionName: d.Name,
					DirectionName: list[i].Name,
					MajorTags:     list[i].MajorTags,
					Explanation:   list[i].Explanation,
				})
			}
		}
	}

	resultJSON, _ := json.Marshal(resp)
	ar := model.AssessmentResult{
		UserID:     req.UserID,
		TemplateID: req.TemplateID,
		ResultJSON: string(resultJSON),
		CreatedAt:  time.Now(),
	}
	_ = h.DB.Create(&ar).Error

	c.JSON(http.StatusOK, ic.APIResponse[submitAssessmentResp]{Code: 0, Message: "ok", Data: resp})
}

// --- Admin ---

func (h AssessmentHandler) AdminCreateTemplate(c *gin.Context) {
	var req model.AssessmentTemplate
	if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" || req.Version == "" || req.SchemaJSON == "" {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}
	req.ID = 0
	if err := h.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.AssessmentTemplate]{Code: 0, Message: "ok", Data: req})
}

func (h AssessmentHandler) AdminListTemplates(c *gin.Context) {
	page, pageSize := getPage(c)
	keyword := c.Query("keyword")

	var (
		items []model.AssessmentTemplate
		total int64
	)
	q := h.DB.Model(&model.AssessmentTemplate{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR version LIKE ?", like, like)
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
	c.JSON(http.StatusOK, ic.APIResponse[ic.PageResponse[model.AssessmentTemplate]]{
		Code:    0,
		Message: "ok",
		Data: ic.PageResponse[model.AssessmentTemplate]{
			List:     items,
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	})
}

func (h AssessmentHandler) AdminGetTemplate(c *gin.Context) {
	id := c.Param("id")
	var tpl model.AssessmentTemplate
	if err := h.DB.First(&tpl, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, ic.APIResponse[any]{Code: 404, Message: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.AssessmentTemplate]{Code: 0, Message: "ok", Data: tpl})
}

func (h AssessmentHandler) AdminUpdateTemplate(c *gin.Context) {
	id := c.Param("id")
	var req model.AssessmentTemplate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}
	if err := h.DB.Model(&model.AssessmentTemplate{}).Where("id = ?", id).Updates(map[string]any{
		"name":        req.Name,
		"version":     req.Version,
		"schema_json": req.SchemaJSON,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}

func (h AssessmentHandler) AdminDeleteTemplate(c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.Delete(&model.AssessmentTemplate{}, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[any]{Code: 0, Message: "ok"})
}
