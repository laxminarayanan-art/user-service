// GORM model for college 
package models

import (
	"time"

	"github.com/google/uuid"
)

type College struct {
	UserID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	CollegeName   string    `json:"college_name"`
	CollegeCode   string    `gorm:"uniqueIndex;not null" json:"college_code"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone"`
	Address       string    `json:"address"`
	City          string    `json:"city"`
	State         string    `json:"state"`
	Pincode       string    `json:"pincode"`
	EstablishedYr int       `json:"established_year"`
	Website       string    `json:"website"`
	Description   string    `json:"description"`
	IsVerified    bool      `json:"is_verified"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// Relationships
	Students []Student `gorm:"foreignKey:CollegeCode;references:CollegeCode" json:"students,omitempty"`
}
