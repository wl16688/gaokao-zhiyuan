package model

import "time"

type ContentArticle struct {
	ID          int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	Type        string     `json:"type" gorm:"type:varchar(32);not null"`
	Title       string     `json:"title" gorm:"type:varchar(255);not null"`
	Summary     string     `json:"summary" gorm:"type:varchar(512)"`
	ContentMD   string     `json:"contentMd" gorm:"type:mediumtext;not null"`
	CoverImage  string     `json:"coverImage" gorm:"type:varchar(255)"`
	Status      string     `json:"status" gorm:"type:varchar(16);not null;default:draft"` // draft/review/published
	AuthorID    *int64     `json:"authorId"`
	PublishedAt *time.Time `json:"publishedAt"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (ContentArticle) TableName() string { return "content_article" }
