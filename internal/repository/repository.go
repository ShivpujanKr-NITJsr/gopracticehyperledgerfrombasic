package repository

import (
	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/models"
)

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudentById(id int64) (models.Student, error)
	GetStudents() ([]models.Student, error)
}
