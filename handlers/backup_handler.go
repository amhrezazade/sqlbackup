package handlers

import (
	"net/http"
	"sqlbackup-api/services"

	"github.com/gin-gonic/gin"
)

type BackupHandler struct {
	service *services.BackupService
}

func NewBackupHandler(s *services.BackupService) *BackupHandler {
	return &BackupHandler{service: s}
}

func (h *BackupHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/", h.ListBackups)
	rg.GET("/:id", h.DownloadBackup)
	rg.POST("/run-now", h.RunBackupNow)
}

func (h *BackupHandler) ListBackups(c *gin.Context) {
	backups, err := h.service.ListBackups()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, backups)
}

func (h *BackupHandler) DownloadBackup(c *gin.Context) {
	id := c.Param("id")
	filePath, err := h.service.GetBackupByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}
	c.FileAttachment(filePath, id+".bak")
}

func (h *BackupHandler) RunBackupNow(c *gin.Context) {
	err := h.service.RunBackup()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Backup started successfully",
		"time":    "now",
	})
}
