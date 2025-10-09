// GORM model for file 
package models

import (
	"time"

	"github.com/google/uuid"
)

type File struct {
	FileID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"file_id"`
	UserID          uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
	OriginalName    string    `json:"original_file_name"`
	FileName        string    `json:"file_name"`
	FileType        string    `json:"file_type"` // e.g., resume, transcript
	FileSize        int64     `json:"file_size"`
	FileURL         string    `json:"file_url"`
	UploadedAt      time.Time `json:"uploaded_at"`

	// Relationship
	Student Student `gorm:"foreignKey:UserID;references:UserID" json:"student,omitempty"`
}
