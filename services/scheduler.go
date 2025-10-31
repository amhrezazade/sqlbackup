package services

import (
	"fmt"
	"log/slog"

	"sqlbackup-api/config"

	"github.com/robfig/cron/v3"
)

func StartBackupScheduler(backupService *BackupService) {
	hour, minute := config.ParseJobTime()
	spec := fmt.Sprintf("CRON_TZ=Local %d %d * * *", minute, hour) // daily

	c := cron.New(cron.WithSeconds())
	_, err := c.AddFunc(spec, func() {
		slog.Info("Running scheduled backup...")
		if err := backupService.RunBackup(); err != nil {
			slog.Error("Scheduled backup failed", "error", err)
		}
	})
	if err != nil {
		slog.Error("Failed to schedule backup job", "error", err)
		return
	}

	c.Start()
	slog.Info("Backup scheduler started", "time", config.App.Backup.JobTime)
}
