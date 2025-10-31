package main

import (
	"log/slog"
	"sqlbackup-api/config"
	"sqlbackup-api/handlers"
	"sqlbackup-api/middleware"
	"sqlbackup-api/services"

	"github.com/gin-gonic/gin"
)

func main() {
	slog.Info("Starting SQL Backup API...")

	config.LoadConfig()

	backupService := services.NewBackupService()
	services.StartBackupScheduler(backupService)

	r := gin.Default()
	r.Use(middleware.ApiKeyAuth())

	api := r.Group("/api/backups")
	backupHandler := handlers.NewBackupHandler(backupService)
	backupHandler.RegisterRoutes(api)

	slog.Info("Server running on :8080")
	if err := r.Run(":8080"); err != nil {
		slog.Error("Server failed", "error", err)
	}
}
