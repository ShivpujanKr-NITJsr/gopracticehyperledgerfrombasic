package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/models"
	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/service"
	"github.com/gin-gonic/gin"
)

type StudentHandlerInterface interface {
	CreateStudent(c *gin.Context)
	GetStudentById(c *gin.Context)
	GetStudents(c *gin.Context)
}

type StudentHandler struct {
	St service.StudentService
}

func NewStudentHandler(st service.StudentService) *StudentHandler {

	return &StudentHandler{St: st}
}

func (st *StudentHandler) CreateStudent(c *gin.Context) {
	var student models.Student

	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	id, err := st.St.CreateStudent(student.Name, student.Email, student.Age)
	if err != nil {
		if errors.Is(err, service.ErrInvalidStudent) {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to create student"})
		return
	}
	student.Id = int(id)
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": student})
}

func (st *StudentHandler) GetStudentById(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "invalid student id"})
		return
	}

	student, err := st.St.GetStudentById(id)
	if err != nil {
		if errors.Is(err, service.ErrStudentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "student not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to get student"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": student})
}

func (st *StudentHandler) GetStudents(c *gin.Context) {
	students, err := st.St.GetStudents()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to get students"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": students})
}
