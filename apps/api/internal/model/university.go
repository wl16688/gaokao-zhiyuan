package model

import "time"

type University struct {
	ID         int64  `json:"id" gorm:"primaryKey;autoIncrement"`
	Name       string `json:"name" gorm:"type:varchar(128);not null"`
	ShortName  string `json:"shortName" gorm:"type:varchar(64)"`
	ProvinceID *int64 `json:"provinceId"`
	City       string `json:"city" gorm:"type:varchar(64)"`
	LevelTags  string `json:"levelTags" gorm:"type:varchar(255)"`
	Website    string `json:"website" gorm:"type:varchar(255)"`
	Intro      string `json:"intro"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (University) TableName() string { return "university" }
