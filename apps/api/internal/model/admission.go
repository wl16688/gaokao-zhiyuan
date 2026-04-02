package model

import "time"

type AdmissionRecord struct {
	ID                 int64  `json:"id" gorm:"primaryKey;autoIncrement"`
	ProvinceID         int64  `json:"provinceId" gorm:"not null"`
	Year               int    `json:"year" gorm:"not null"`
	BatchCode          string `json:"batchCode" gorm:"type:varchar(32);not null"`
	BatchNameRaw       string `json:"batchNameRaw" gorm:"type:varchar(64)"`
	SubjectType        string `json:"subjectType" gorm:"type:varchar(32);not null"`
	SelectRequirements string `json:"selectRequirements" gorm:"type:varchar(255)"`

	UniversityID int64  `json:"universityId" gorm:"not null"`
	MajorID      *int64 `json:"majorId"`
	GroupCode    string `json:"groupCode" gorm:"type:varchar(64)"`

	MinScore   *float64 `json:"minScore"`
	MinRank    *int     `json:"minRank"`
	AvgScore   *float64 `json:"avgScore"`
	PlanCount  *int     `json:"planCount"`
	FiledScore *float64 `json:"filedScore"`

	DataQualityLevel string `json:"dataQualityLevel" gorm:"type:char(1);not null;default:C"`
	SourceFileID     int64  `json:"sourceFileId" gorm:"not null"`

	CreatedAt time.Time `json:"createdAt"`
}

func (AdmissionRecord) TableName() string { return "admission_record" }
