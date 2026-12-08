package router

import (
	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/handler"
	"github.com/gin-gonic/gin"
)

func RegisterStudentRoutes(handlers *handler.StudentHandler, api *gin.RouterGroup) {

	students := api.Group("/students")

	{
		students.POST("", handlers.CreateStudent)
		students.GET("/:id", handlers.GetStudentById)
		students.GET("", handlers.GetStudents)
	}

}
