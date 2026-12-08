package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/config"
	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/handler"
	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/repository/sqlite"
	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/router"
	"github.com/ShivpujanKr-NITJsr/gopractice2/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	// make database connection here
	DbStore, err := sqlite.NewSqlite(cfg)
	if err != nil {
		log.Fatal("initialize database: ", err)
	}
	defer DbStore.Close()

	// create and setup router and handler
	if cfg.HTTPServer.Mode == "debug" {
		gin.SetMode(gin.DebugMode)
		slog.Info("Running in ", slog.String("mode", gin.DebugMode), slog.String("port", cfg.HTTPServer.Port))
	}
	/***app := gin.Default()

	app.GET("/HEALTH", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"Success": true,
			"Message": "Service is running",
		})
	})***/

	studentService := service.NewStudentService(DbStore)
	studentHandler := handler.NewStudentHandler(*studentService)
	handlers := &router.Handlers{StudentHandler: studentHandler}
	router := router.SetUpRouter(handlers)
	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(done)
	// setup server
	server := &http.Server{
		Addr:    cfg.HTTPServer.Port,
		Handler: router,
	}

	serverErr := make(chan error, 1)

	// start server in go routine
	go func() {
		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}
		serverErr <- nil
	}()

	var (
		sErr         error
		serverExited bool
	)
	select {
	case sErr = <-serverErr:
		serverExited = true
		if sErr != nil {
			slog.Error("Server error:", slog.Any("error", sErr))
		}
	case <-done:
		slog.Info("Server is shutting down...")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var shutdownErr error

	if err := server.Shutdown(ctx); err != nil {
		shutdownErr = err
		slog.Error("Server Shutdown Failed:", slog.Any("error", err))

		if err := server.Close(); err != nil {
			shutdownErr = errors.Join(shutdownErr, err)
			slog.Error("Server forcefully Close Failed:", slog.Any("error", err))
		}
	}
	if !serverExited {
		sErr = <-serverErr
		if sErr != nil {
			slog.Error("Server error:", slog.Any("error", sErr))
		}
	}

	if sErr != nil || shutdownErr != nil {
		slog.Error("Server stopped with errors", slog.Any("server", sErr), slog.Any("shutdown", shutdownErr))
	} else {
		slog.Info("Server shutdown completed gracefully")
	}
}
