package sqlite

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/config"
	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Sqlite struct {
	Db *gorm.DB
}

func NewSqlite(cfg *config.Config) (*Sqlite, error) {
	if dir := filepath.Dir(cfg.StoragePath); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}

	db, err := gorm.Open(sqlite.Open(cfg.StoragePath), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&models.Student{}); err != nil {
		return nil, err
	}
	return &Sqlite{
		Db: db,
	}, nil

}

func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {
	student := models.Student{Name: name, Email: email, Age: age}
	if err := s.Db.Create(&student).Error; err != nil {
		return 0, err
	}
	return int64(student.Id), nil
}

func (s *Sqlite) GetStudentById(id int64) (models.Student, error) {
	var student models.Student
	if err := s.Db.First(&student, id).Error; err != nil {
		return models.Student{}, err
	}
	return student, nil
}

func (s *Sqlite) GetStudents() ([]models.Student, error) {
	students := make([]models.Student, 0)
	if err := s.Db.Find(&students).Error; err != nil {
		return nil, err
	}
	return students, nil
}

func (s *Sqlite) Close() error {
	sqlDB, err := s.Db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
