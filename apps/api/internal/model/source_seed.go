package model

import "time"

type SourceSeed struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	ProvinceID *int64    `json:"provinceId"`
	Year       *int      `json:"year"`
	SeedURL    string    `json:"seedUrl" gorm:"type:varchar(512);not null;unique"`
	Notes      string    `json:"notes" gorm:"type:varchar(255)"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (SourceSeed) TableName() string { return "source_seed" }
