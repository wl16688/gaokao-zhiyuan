package model

import "time"

type VolunteerPlan struct {
	ID              int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID          int64     `json:"userId" gorm:"not null"`
	ProvinceID      int64     `json:"provinceId" gorm:"not null"`
	Score           *float64  `json:"score"`
	Rank            *int      `json:"rank"`
	SubjectType     string    `json:"subjectType" gorm:"type:varchar(32);not null"`
	PreferencesJSON string    `json:"preferencesJson" gorm:"type:json"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

func (VolunteerPlan) TableName() string { return "volunteer_plan" }

type VolunteerPlanItem struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	PlanID       int64     `json:"planId" gorm:"not null"`
	UniversityID int64     `json:"universityId" gorm:"not null"`
	MajorID      *int64    `json:"majorId"`
	BatchCode    string    `json:"batchCode" gorm:"type:varchar(32);not null"`
	RiskLevel    string    `json:"riskLevel" gorm:"type:varchar(8);not null"` // chong/wen/bao
	ReasonJSON   string    `json:"reasonJson" gorm:"type:json"`
	SortNo       int       `json:"sortNo" gorm:"not null;default:0"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (VolunteerPlanItem) TableName() string { return "volunteer_plan_item" }
