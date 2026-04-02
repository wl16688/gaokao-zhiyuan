package model

import "time"

type Major struct {
	ID          int64  `json:"id" gorm:"primaryKey;autoIncrement"`
	Code        string `json:"code" gorm:"type:varchar(32)"`
	Name        string `json:"name" gorm:"type:varchar(128);not null"`
	CategoryLv1 string `json:"categoryLv1" gorm:"type:varchar(64)"`
	CategoryLv2 string `json:"categoryLv2" gorm:"type:varchar(64)"`
	Intro       string `json:"intro"`
	CoreCourses string `json:"coreCourses"`
	Careers     string `json:"careers"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Major) TableName() string { return "major" }
