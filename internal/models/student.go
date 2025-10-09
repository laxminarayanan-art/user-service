// GORM model for student 
package models

import (
	"time"

	"github.com/google/uuid"
)

type Student struct {
	UserID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	FullName        string    `json:"full_name"`
	Email           string    `json:"email"`
	Phone           string    `json:"phone"`
	DateOfBirth     time.Time `json:"date_of_birth"`
	Gender          string    `json:"gender"`
	CollegeCode     string    `json:"college_code"` // FK → Colleges.college_code
	Department      string    `json:"department"`
	Degree          string    `json:"degree"`
	YearOfStudy     int       `json:"year_of_study"`
	CGPA            float64   `json:"cgpa"`
	Skills          string    `gorm:"type:text" json:"skills"` // store as comma-separated or JSON
	LinkedInURL     string    `json:"linkedin_url"`
	GitHubURL       string    `json:"github_url"`
	PortfolioURL    string    `json:"portfolio_url"`
	Bio             string    `json:"bio"`
	ProfileCompleted bool     `json:"profile_completed"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	// Relationships
	College College `gorm:"foreignKey:CollegeCode;references:CollegeCode" json:"college,omitempty"`
	Files   []File  `gorm:"foreignKey:UserID;references:UserID" json:"files,omitempty"`
}
