package handler

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"

	ic "gaokao-zhiyuan/internal/contract"
	"gaokao-zhiyuan/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PlanHandler struct {
	DB *gorm.DB
}

type createPlanReq struct {
	UserID      int64          `json:"userId"` // MVP：先让前端传；后续接账号体系
	ProvinceID  int64          `json:"provinceId"`
	Score       *float64       `json:"score"`
	Rank        *int           `json:"rank"`
	SubjectType string         `json:"subjectType"`
	Preferences map[string]any `json:"preferences"`
}

func (h PlanHandler) Create(c *gin.Context) {
	var req createPlanReq
	if err := c.ShouldBindJSON(&req); err != nil || req.ProvinceID == 0 || req.SubjectType == "" {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad request"})
		return
	}
	plan := model.VolunteerPlan{
		UserID:          req.UserID,
		ProvinceID:      req.ProvinceID,
		Score:           req.Score,
		Rank:            req.Rank,
		SubjectType:     req.SubjectType,
		PreferencesJSON: toJSON(req.Preferences),
	}
	if err := h.DB.Create(&plan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	c.JSON(http.StatusOK, ic.APIResponse[model.VolunteerPlan]{Code: 0, Message: "ok", Data: plan})
}

func (h PlanHandler) Get(c *gin.Context) {
	id := c.Param("id")
	var plan model.VolunteerPlan
	if err := h.DB.First(&plan, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, ic.APIResponse[any]{Code: 404, Message: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	var items []model.VolunteerPlanItem
	_ = h.DB.Order("sort_no ASC, id ASC").Find(&items, "plan_id = ?", plan.ID).Error

	type planWithItems struct {
		Plan  model.VolunteerPlan       `json:"plan"`
		Items []model.VolunteerPlanItem `json:"items"`
	}
	c.JSON(http.StatusOK, ic.APIResponse[planWithItems]{Code: 0, Message: "ok", Data: planWithItems{Plan: plan, Items: items}})
}

// Generate MVP：基于 admission_record 的 min_rank 近年中位数来做冲稳保。
// - 默认用最新年份（同省同科类）可用数据。
// - 缺 min_rank 的记录跳过（后续可降级用 min_score）。
func (h PlanHandler) Generate(c *gin.Context) {
	planID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || planID == 0 {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "bad plan id"})
		return
	}
	var plan model.VolunteerPlan
	if err := h.DB.First(&plan, "id = ?", planID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, ic.APIResponse[any]{Code: 404, Message: "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}
	if plan.Rank == nil || *plan.Rank <= 0 {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "rank required"})
		return
	}

	// 找到该省+科类的最新年份
	var latestYear int
	if err := h.DB.Model(&model.AdmissionRecord{}).
		Select("MAX(year)").
		Where("province_id = ? AND subject_type = ?", plan.ProvinceID, plan.SubjectType).
		Scan(&latestYear).Error; err != nil || latestYear == 0 {
		c.JSON(http.StatusBadRequest, ic.APIResponse[any]{Code: 400, Message: "no admission data"})
		return
	}

	// 取最新年份的记录（可按偏好筛选：此处MVP先取前 N 个学校维度记录）
	var recs []model.AdmissionRecord
	if err := h.DB.
		Where("province_id = ? AND subject_type = ? AND year = ? AND min_rank IS NOT NULL", plan.ProvinceID, plan.SubjectType, latestYear).
		Order("min_rank ASC").
		Limit(300).
		Find(&recs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
		return
	}

	userRank := *plan.Rank

	type cand struct {
		Rec      model.AdmissionRecord
		Risk     string
		Distance int // |min_rank - userRank|
	}
	cands := make([]cand, 0, len(recs))
	for _, r := range recs {
		if r.MinRank == nil {
			continue
		}
		minRank := *r.MinRank
		risk := riskLevel(userRank, minRank)
		dist := minRank - userRank
		if dist < 0 {
			dist = -dist
		}
		cands = append(cands, cand{Rec: r, Risk: risk, Distance: dist})
	}

	// 排序：优先“稳”附近，再“冲/保”
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].Risk != cands[j].Risk {
			priority := map[string]int{"wen": 0, "chong": 1, "bao": 2}
			return priority[cands[i].Risk] < priority[cands[j].Risk]
		}
		return cands[i].Distance < cands[j].Distance
	})

	// 生成前 30 条
	if len(cands) > 30 {
		cands = cands[:30]
	}

	// 清空旧 items
	_ = h.DB.Where("plan_id = ?", plan.ID).Delete(&model.VolunteerPlanItem{}).Error

	items := make([]model.VolunteerPlanItem, 0, len(cands))
	for i, cnd := range cands {
		reason := map[string]any{
			"year":     cnd.Rec.Year,
			"minRank":  cnd.Rec.MinRank,
			"minScore": cnd.Rec.MinScore,
			"rule":     "rank_based_v1_latest_year",
		}
		items = append(items, model.VolunteerPlanItem{
			PlanID:       plan.ID,
			UniversityID: cnd.Rec.UniversityID,
			MajorID:      cnd.Rec.MajorID,
			BatchCode:    cnd.Rec.BatchCode,
			RiskLevel:    cnd.Risk,
			ReasonJSON:   toJSON(reason),
			SortNo:       i + 1,
		})
	}

	if len(items) > 0 {
		if err := h.DB.Create(&items).Error; err != nil {
			c.JSON(http.StatusInternalServerError, ic.APIResponse[any]{Code: 500, Message: "db error"})
			return
		}
	}

	c.JSON(http.StatusOK, ic.APIResponse[[]model.VolunteerPlanItem]{Code: 0, Message: "ok", Data: items})
}

func riskLevel(userRank, minRank int) string {
	// 注意：位次越小越好
	// userRank <= minRank：更容易达到（保/稳）；userRank > minRank：更难（冲）
	if userRank <= minRank {
		// 余量越大越保
		if minRank-userRank > 5000 {
			return "bao"
		}
		return "wen"
	}
	return "chong"
}

func toJSON(v any) string {
	if v == nil {
		return ""
	}
	b, _ := json.Marshal(v)
	return string(b)
}
