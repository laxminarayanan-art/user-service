// Business logic for files (AWS S3) 
package services

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"user-service/config"
	"user-service/internal/models"
	"user-service/internal/repositories"
	"user-service/internal/utils"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/google/uuid"
)

type FileService interface {
	UploadFile(userID uuid.UUID, file *multipart.FileHeader, fileType, rollNumber string) (*models.File, error)
	GetFile(fileID uuid.UUID) (*models.File, error)
	ListFiles(userID uuid.UUID, fileType string) ([]models.File, error)
	DeleteFile(fileID, userID uuid.UUID) error
}

type fileService struct {
	fileRepo    repositories.FileRepository
	studentRepo repositories.StudentRepository
	s3Client    *s3.S3
	cfg         *config.Config
}

func NewFileService(
	fileRepo repositories.FileRepository,
	studentRepo repositories.StudentRepository,
	cfg *config.Config,
) FileService {
	// Initialize AWS S3 client
	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String(cfg.AWSRegion),
		Credentials: credentials.NewStaticCredentials(
			cfg.AWSAccessKey,
			cfg.AWSSecretKey,
			"",
		),
	}))

	return &fileService{
		fileRepo:    fileRepo,
		studentRepo: studentRepo,
		s3Client:    s3.New(sess),
		cfg:         cfg,
	}
}

func (s *fileService) UploadFile(userID uuid.UUID, file *multipart.FileHeader, fileType, rollNumber string) (*models.File, error) {
	// Validate file
	if err := utils.ValidateFileUpload(file, s.cfg.MaxFileSize, s.cfg.AllowedFileTypes); err != nil {
		return nil, err
	}

	// If roll number not provided, get from student profile
	if rollNumber == "" {
		student, err := s.studentRepo.FindByUserID(userID)
		if err != nil {
			return nil, err
		}
		if student == nil {
			return nil, fmt.Errorf("student profile not found")
		}
		rollNumber = student.RollNumber
	}

	// Generate unique filename
	fileName := utils.GenerateFileName(rollNumber, file.Filename)

	// Open file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %v", err)
	}
	defer src.Close()

	// Read file content
	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(src); err != nil {
		return nil, fmt.Errorf("failed to read file: %v", err)
	}

	// Upload to S3
	s3Key := fmt.Sprintf("%s/%s/%s", fileType, userID.String(), fileName)
	_, err = s.s3Client.PutObject(&s3.PutObjectInput{
		Bucket:      aws.String(s.cfg.S3BucketName),
		Key:         aws.String(s3Key),
		Body:        bytes.NewReader(buf.Bytes()),
		ContentType: aws.String(file.Header.Get("Content-Type")),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to upload to S3: %v", err)
	}

	// Generate S3 URL
	s3URL := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s",
		s.cfg.S3BucketName, s.cfg.AWSRegion, s3Key)

	// Save file metadata to database
	fileModel := &models.File{
		UserID:           userID,
		OriginalFileName: file.Filename,
		FileName:         fileName,
		FileType:         fileType,
		MimeType:         file.Header.Get("Content-Type"),
		FileSize:         file.Size,
		S3Key:            s3Key,
		S3URL:            s3URL,
	}

	if err := s.fileRepo.Create(fileModel); err != nil {
		// Try to delete from S3 if database save fails
		s.s3Client.DeleteObject(&s3.DeleteObjectInput{
			Bucket: aws.String(s.cfg.S3BucketName),
			Key:    aws.String(s3Key),
		})
		return nil, fmt.Errorf("failed to save file metadata: %v", err)
	}

	// If this is a resume, update student profile completeness
	if fileType == "resume" {
		s.updateStudentCompleteness(userID)
	}

	return fileModel, nil
}

func (s *fileService) GetFile(fileID uuid.UUID) (*models.File, error) {
	return s.fileRepo.FindByID(fileID)
}

func (s *fileService) ListFiles(userID uuid.UUID, fileType string) ([]models.File, error) {
	return s.fileRepo.FindByUserIDAndType(userID, fileType)
}

func (s *fileService) DeleteFile(fileID, userID uuid.UUID) error {
	// Get file metadata
	file, err := s.fileRepo.FindByID(fileID)
	if err != nil {
		return err
	}
	if file == nil {
		return fmt.Errorf("file not found")
	}

	// Check ownership
	if file.UserID != userID {
		return fmt.Errorf("unauthorized to delete this file")
	}

	// Delete from S3
	_, err = s.s3Client.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(s.cfg.S3BucketName),
		Key:    aws.String(file.S3Key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete from S3: %v", err)
	}

	// Delete from database
	if err := s.fileRepo.Delete(fileID); err != nil {
		return fmt.Errorf("failed to delete file metadata: %v", err)
	}

	// If this was a resume, update student profile completeness
	if file.FileType == "resume" {
		s.updateStudentCompleteness(userID)
	}

	return nil
}

// Helper function to update student profile completeness
func (s *fileService) updateStudentCompleteness(userID uuid.UUID) {
	student, err := s.studentRepo.FindByUserID(userID)
	if err != nil || student == nil {
		return
	}

	resumeCount, err := s.fileRepo.CountResumesByUserID(userID)
	if err != nil {
		return
	}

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

	updates := map[string]interface{}{
		"is_complete": isComplete,
	}
	s.studentRepo.UpdateStudentFields(userID, updates)
}