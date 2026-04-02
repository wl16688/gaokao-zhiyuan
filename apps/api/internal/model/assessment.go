package model

import "time"

type AssessmentTemplate struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name       string    `json:"name" gorm:"type:varchar(64);not null"`
	Version    string    `json:"version" gorm:"type:varchar(32);not null"`
	SchemaJSON string    `json:"schemaJson" gorm:"type:json;not null"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (AssessmentTemplate) TableName() string { return "assessment_template" }

type AssessmentResult struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID     int64     `json:"userId" gorm:"not null"`
	TemplateID int64     `json:"templateId" gorm:"not null"`
	ResultJSON string    `json:"resultJson" gorm:"type:json;not null"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (AssessmentResult) TableName() string { return "assessment_result" }
