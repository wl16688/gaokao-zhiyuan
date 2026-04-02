package model

import "time"

type UniversityAlias struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	AliasName    string    `json:"aliasName" gorm:"type:varchar(128);not null;unique"`
	UniversityID int64     `json:"universityId" gorm:"not null"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (UniversityAlias) TableName() string { return "university_alias" }

type MajorAlias struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	AliasName string    `json:"aliasName" gorm:"type:varchar(128);not null;unique"`
	MajorID   int64     `json:"majorId" gorm:"not null"`
	CreatedAt time.Time `json:"createdAt"`
}

func (MajorAlias) TableName() string { return "major_alias" }
