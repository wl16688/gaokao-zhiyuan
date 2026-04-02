package model

import "time"

type SourceFile struct {
	ID           int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	ProvinceID   *int64     `json:"provinceId"`
	Year         *int       `json:"year"`
	SourceURL    string     `json:"sourceUrl" gorm:"type:varchar(512)"`
	FileType     string     `json:"fileType" gorm:"type:varchar(16);not null"`    // pdf/xlsx/csv/html
	FileHash     string     `json:"fileHash" gorm:"type:varchar(64);not null"`    // sha256
	StoredPath   string     `json:"storedPath" gorm:"type:varchar(255);not null"` // 本地/对象存储 key
	FetchedAt    *time.Time `json:"fetchedAt"`
	UploadedBy   *int64     `json:"uploadedBy"`
	ParseStatus  string     `json:"parseStatus" gorm:"type:varchar(16);not null;default:pending"`
	ParseVersion string     `json:"parseVersion" gorm:"type:varchar(32);not null;default:v1"`
	Notes        string     `json:"notes" gorm:"type:varchar(255)"`
	CreatedAt    time.Time  `json:"createdAt"`
}

func (SourceFile) TableName() string { return "source_file" }

type ImportJob struct {
	ID           int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	SourceFileID int64      `json:"sourceFileId" gorm:"not null"`
	Status       string     `json:"status" gorm:"type:varchar(16);not null;default:pending"` // pending/running/success/failed
	TotalRows    int        `json:"totalRows" gorm:"not null;default:0"`
	SuccessRows  int        `json:"successRows" gorm:"not null;default:0"`
	FailRows     int        `json:"failRows" gorm:"not null;default:0"`
	ErrorLog     string     `json:"errorLog"`
	StartedAt    *time.Time `json:"startedAt"`
	FinishedAt   *time.Time `json:"finishedAt"`
	CreatedAt    time.Time  `json:"createdAt"`
}

func (ImportJob) TableName() string { return "import_job" }
