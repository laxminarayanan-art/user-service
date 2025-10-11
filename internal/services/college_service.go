// Business logic for colleges 
package services

import (
	"fmt"
	"user-service/internal/models"
	"user-service/internal/repositories"
	"user-service/internal/utils"

	"github.com/google/uuid"
)

type CollegeService interface {
	CreateOrUpdateProfile(userID uuid.UUID, req *models.CollegeProfileRequest) (*models.College, error)
	GetProfileByUserID(userID uuid.UUID) (*models.College, error)
	GetProfileByID(id uuid.UUID) (*models.College, error)
	ListColleges(limit, offset int) ([]models.College, int64, error)
	ListStudents(collegeID uuid.UUID, limit, offset int) ([]models.Student, int64, error)
	UpdateCollegeFields(userID uuid.UUID, updates map[string]interface{}) error
}

type collegeService struct {
	collegeRepo repositories.CollegeRepository
	studentRepo repositories.StudentRepository
}

func NewCollegeService(
	collegeRepo repositories.CollegeRepository,
	studentRepo repositories.StudentRepository,
) CollegeService {
	return &collegeService{
		collegeRepo: collegeRepo,
		studentRepo: studentRepo,
	}
}

func (s *collegeService) CreateOrUpdateProfile(userID uuid.UUID, req *models.CollegeProfileRequest) (*models.College, error) {
	// Validate phone
	if err := utils.ValidatePhone(req.Phone); err != nil {
		return nil, err
	}

	// Validate email
	if err := utils.ValidateEmail(req.Email); err != nil {
		return nil, err
	}

	// Check if email is unique (exclude current user)
	existingCollege, err := s.collegeRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if existingCollege != nil && existingCollege.UserID != userID {
		return nil, fmt.Errorf("email already exists")
	}

	// Check if college profile exists
	college, err := s.collegeRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	if college == nil {
		// Create new profile
		// Generate college code
		collegeCode := utils.GenerateCollegeCode(req.Name)
		
		// Check if college code already exists, if yes, append number
		existingCode, _ := s.collegeRepo.FindByCollegeCode(collegeCode)
		counter := 1
		originalCode := collegeCode
		for existingCode != nil {
			collegeCode = fmt.Sprintf("%s%d", originalCode, counter)
			existingCode, _ = s.collegeRepo.FindByCollegeCode(collegeCode)
			counter++
		}

		college = &models.College{
			UserID:          userID,
			CollegeCode:     collegeCode,
			Name:            req.Name,
			Address:         req.Address,
			City:            req.City,
			State:           req.State,
			Country:         req.Country,
			Phone:           req.Phone,
			Email:           req.Email,
			Website:         req.Website,
			EstablishedYear: req.EstablishedYear,
			Branches:        req.Branches,
		}

		if err := s.collegeRepo.Create(college); err != nil {
			return nil, err
		}
	} else {
		// Update existing profile (cannot update college code)
		college.Name = req.Name
		college.Address = req.Address
		college.City = req.City
		college.State = req.State
		college.Country = req.Country
		college.Phone = req.Phone
		college.Email = req.Email
		college.Website = req.Website
		college.EstablishedYear = req.EstablishedYear
		college.Branches = req.Branches

		if err := s.collegeRepo.Update(college); err != nil {
			return nil, err
		}
	}

	return college, nil
}

func (s *collegeService) GetProfileByUserID(userID uuid.UUID) (*models.College, error) {
	return s.collegeRepo.FindByUserID(userID)
}

func (s *collegeService) GetProfileByID(id uuid.UUID) (*models.College, error) {
	return s.collegeRepo.FindByID(id)
}

func (s *collegeService) ListColleges(limit, offset int) ([]models.College, int64, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return s.collegeRepo.FindAll(limit, offset)
}

func (s *collegeService) ListStudents(collegeID uuid.UUID, limit, offset int) ([]models.Student, int64, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return s.studentRepo.FindByCollegeID(collegeID, limit, offset)
}

func (s *collegeService) UpdateCollegeFields(userID uuid.UUID, updates map[string]interface{}) error {
	// Colleges can update all fields except college_code
	if _, exists := updates["college_code"]; exists {
		return fmt.Errorf("college_code cannot be updated")
	}

	// Validate phone if present
	if phone, ok := updates["phone"].(string); ok && phone != "" {
		if err := utils.ValidatePhone(phone); err != nil {
			return err
		}
	}

	// Validate email if present
	if email, ok := updates["email"].(string); ok && email != "" {
		if err := utils.ValidateEmail(email); err != nil {
			return err
		}
		// Check email uniqueness
		existingCollege, err := s.collegeRepo.FindByEmail(email)
		if err != nil {
			return err
		}
		if existingCollege != nil && existingCollege.UserID != userID {
			return fmt.Errorf("email already exists")
		}
	}

	return s.collegeRepo.UpdateCollegeFields(userID, updates)
}