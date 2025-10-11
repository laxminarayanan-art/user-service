// Business logic for students 
package services

import (
	"fmt"
	"user-service/internal/models"
	"user-service/internal/repositories"
	"user-service/internal/utils"

	"github.com/google/uuid"
)

type StudentService interface {
	CreateOrUpdateProfile(userID uuid.UUID, req *models.StudentProfileRequest) (*models.Student, error)
	GetProfileByUserID(userID uuid.UUID) (*models.Student, error)
	GetProfileByID(id uuid.UUID) (*models.Student, error)
	GetProfileStatus(userID uuid.UUID) (*models.ProfileStatusResponse, error)
	UpdateStudentFields(userID uuid.UUID, req *models.StudentUpdateRequest) error
}

type studentService struct {
	studentRepo repositories.StudentRepository
	collegeRepo repositories.CollegeRepository
	fileRepo    repositories.FileRepository
}

func NewStudentService(
	studentRepo repositories.StudentRepository,
	collegeRepo repositories.CollegeRepository,
	fileRepo repositories.FileRepository,
) StudentService {
	return &studentService{
		studentRepo: studentRepo,
		collegeRepo: collegeRepo,
		fileRepo:    fileRepo,
	}
}

func (s *studentService) CreateOrUpdateProfile(userID uuid.UUID, req *models.StudentProfileRequest) (*models.Student, error) {
	// Validate phone
	if err := utils.ValidatePhone(req.Phone); err != nil {
		return nil, err
	}

	// Validate email
	if err := utils.ValidateEmail(req.Email); err != nil {
		return nil, err
	}

	// Validate CGPA
	if err := utils.ValidateCGPA(req.CGPA); err != nil {
		return nil, err
	}

	// Validate year of study
	if err := utils.ValidateYearOfStudy(req.YearOfStudy); err != nil {
		return nil, err
	}

	// Check if email is unique (exclude current user)
	existingStudent, err := s.studentRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if existingStudent != nil && existingStudent.UserID != userID {
		return nil, fmt.Errorf("email already exists")
	}

	// Check if student profile exists
	student, err := s.studentRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	if student == nil {
		// Create new profile - College ID must be provided somehow
		// This is a limitation - you need to pass college_id in the request
		// or determine it from another source (like user registration)
		return nil, fmt.Errorf("cannot create student profile without college association. Please ensure student is linked to a college during registration")
	}

	// Check roll number uniqueness within college
	existingRoll, err := s.studentRepo.FindByRollNumberAndCollege(req.RollNumber, student.CollegeID)
	if err != nil {
		return nil, err
	}
	if existingRoll != nil && existingRoll.UserID != userID {
		return nil, fmt.Errorf("roll number already exists in this college")
	}

	// Update existing profile
	student.RollNumber = req.RollNumber
	student.Name = req.Name
	student.Email = req.Email
	student.Phone = req.Phone
	student.Branch = req.Branch
	student.Department = req.Department
	student.YearOfStudy = req.YearOfStudy
	student.CGPA = req.CGPA
	student.Skills = req.Skills
	student.LinkedIn = req.LinkedIn
	student.GitHub = req.GitHub
	student.Portfolio = req.Portfolio

	// Check if profile is complete
	resumeCount, _ := s.fileRepo.CountResumesByUserID(userID)
	hasResume := resumeCount > 0
	isComplete, _, _ := utils.CheckProfileCompleteness(
		student.Name,
		student.Email,
		student.Phone,
		student.Branch,
		student.Department,
		student.YearOfStudy,
		student.CGPA,
		hasResume,
	)
	student.IsComplete = isComplete

	if err := s.studentRepo.Update(student); err != nil {
		return nil, err
	}

	return student, nil
}

func (s *studentService) GetProfileByUserID(userID uuid.UUID) (*models.Student, error) {
	return s.studentRepo.FindByUserID(userID)
}

func (s *studentService) GetProfileByID(id uuid.UUID) (*models.Student, error) {
	return s.studentRepo.FindByID(id)
}

func (s *studentService) GetProfileStatus(userID uuid.UUID) (*models.ProfileStatusResponse, error) {
	student, err := s.studentRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}
	if student == nil {
		return &models.ProfileStatusResponse{
			IsComplete:           false,
			MissingFields:        []string{"profile_not_created"},
			HasResume:            false,
			CompletionPercentage: 0,
		}, nil
	}

	resumeCount, err := s.fileRepo.CountResumesByUserID(userID)
	if err != nil {
		return nil, err
	}
	hasResume := resumeCount > 0

	isComplete, missingFields, completionPercentage := utils.CheckProfileCompleteness(
		student.Name,
		student.Email,
		student.Phone,
		student.Branch,
		student.Department,
		student.YearOfStudy,
		student.CGPA,
		hasResume,
	)

	return &models.ProfileStatusResponse{
		IsComplete:           isComplete,
		MissingFields:        missingFields,
		HasResume:            hasResume,
		CompletionPercentage: completionPercentage,
	}, nil
}

func (s *studentService) UpdateStudentFields(userID uuid.UUID, req *models.StudentUpdateRequest) error {
	// Students can only update: name, phone, email, skills, linkedin, github
	updates := make(map[string]interface{})

	if req.Name != "" {
		updates["name"] = req.Name
	}

	if req.Phone != "" {
		if err := utils.ValidatePhone(req.Phone); err != nil {
			return err
		}
		updates["phone"] = req.Phone
	}

	if req.Email != "" {
		if err := utils.ValidateEmail(req.Email); err != nil {
			return err
		}
		// Check email uniqueness
		existingStudent, err := s.studentRepo.FindByEmail(req.Email)
		if err != nil {
			return err
		}
		if existingStudent != nil && existingStudent.UserID != userID {
			return fmt.Errorf("email already exists")
		}
		updates["email"] = req.Email
	}

	if req.Skills != nil {
		updates["skills"] = req.Skills
	}

	if req.LinkedIn != "" {
		updates["linkedin"] = req.LinkedIn
	}

	if req.GitHub != "" {
		updates["github"] = req.GitHub
	}

	if len(updates) == 0 {
		return fmt.Errorf("no fields to update")
	}

	return s.studentRepo.UpdateStudentFields(userID, updates)
}