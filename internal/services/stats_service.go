package services

import (
	"user-service/internal/repositories"

	"github.com/google/uuid"
)

type StatsService interface {
	// Admin stats
	GetTotalStudentCount() (int64, error)
	GetStudentCountByCollege() (map[uuid.UUID]int64, error)
	GetTotalCollegeCount() (int64, error)
	
	// College stats
	GetCollegeStudentCount(collegeID uuid.UUID) (int64, error)
	GetStudentCountByDepartment(collegeID uuid.UUID) (map[string]int64, error)
	GetStudentCountByYear(collegeID uuid.UUID) (map[int]int64, error)
}

type statsService struct {
	studentRepo repositories.StudentRepository
	collegeRepo repositories.CollegeRepository
}

func NewStatsService(
	studentRepo repositories.StudentRepository,
	collegeRepo repositories.CollegeRepository,
) StatsService {
	return &statsService{
		studentRepo: studentRepo,
		collegeRepo: collegeRepo,
	}
}

// Admin stats
func (s *statsService) GetTotalStudentCount() (int64, error) {
	return s.studentRepo.CountAll()
}

func (s *statsService) GetStudentCountByCollege() (map[uuid.UUID]int64, error) {
	return s.studentRepo.CountByAllColleges()
}

func (s *statsService) GetTotalCollegeCount() (int64, error) {
	return s.collegeRepo.CountAll()
}

// College stats
func (s *statsService) GetCollegeStudentCount(collegeID uuid.UUID) (int64, error) {
	return s.studentRepo.CountByCollegeID(collegeID)
}

func (s *statsService) GetStudentCountByDepartment(collegeID uuid.UUID) (map[string]int64, error) {
	return s.studentRepo.CountByDepartment(collegeID)
}

func (s *statsService) GetStudentCountByYear(collegeID uuid.UUID) (map[int]int64, error) {
	return s.studentRepo.CountByYear(collegeID)
}