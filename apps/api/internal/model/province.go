package model

import "time"

type Province struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Code      string    `json:"code" gorm:"type:varchar(32);not null;unique"`
	Name      string    `json:"name" gorm:"type:varchar(64);not null"`
	CreatedAt time.Time `json:"createdAt"`
}

func (Province) TableName() string { return "province" }
