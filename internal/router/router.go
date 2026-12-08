package router

import (
	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/handler"
	"github.com/gin-gonic/gin"
)

type Handlers struct {
	StudentHandler *handler.StudentHandler
}

func SetUpRouter(handler *Handlers) *gin.Engine {
	router := gin.Default()

	api := router.Group("/api/v1")
	// register all router

	RegisterStudentRoutes(handler.StudentHandler, api)

	return router
}
