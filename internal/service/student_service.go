package service

import (
	"errors"
	"strings"

	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/models"
	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/repository"
	"gorm.io/gorm"
)

var (
	ErrInvalidStudent  = errors.New("invalid student")
	ErrStudentNotFound = errors.New("student not found")
)

type StudentService struct {
	repo repository.Storage
}

func NewStudentService(repo repository.Storage) *StudentService {
	return &StudentService{repo: repo}
}

func (ss *StudentService) CreateStudent(name string, email string, age int) (int64, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if name == "" || email == "" || age < 1 {
		return 0, ErrInvalidStudent
	}
	return ss.repo.CreateStudent(name, email, age)
}

func (ss *StudentService) GetStudentById(id int64) (models.Student, error) {
	student, err := ss.repo.GetStudentById(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Student{}, ErrStudentNotFound
	}
	return student, err
}

func (ss *StudentService) GetStudents() ([]models.Student, error) {
	return ss.repo.GetStudents()
}
