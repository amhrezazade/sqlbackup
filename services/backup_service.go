package services

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sqlbackup-api/config"
	"sqlbackup-api/models"
	"time"

	_ "github.com/microsoft/go-mssqldb"
)

type BackupService struct {
	connString string
	backupPath string
	dbName     string
}

func NewBackupService() *BackupService {
	return &BackupService{
		connString: config.App.Backup.SqlConnection,
		backupPath: config.App.Backup.BackupPath,
		dbName:     config.App.Backup.DatabaseName,
	}
}

func (b *BackupService) RunBackup() error {
	now := time.Now()
	fileName := fmt.Sprintf("%s_%s.bak", b.dbName, now.Format("20060102_150405"))
	fullPath := filepath.Join(b.backupPath, fileName)

	sqlText := fmt.Sprintf(`
		BACKUP DATABASE [%s]
		TO DISK = N'%s'
		WITH FORMAT, INIT, NAME = N'Full Backup of %s';
	`, b.dbName, fullPath, b.dbName)

	db, err := sql.Open("sqlserver", b.connString)
	if err != nil {
		return err
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			
		}
	}(db)

	_, err = db.Exec(sqlText)
	if err != nil {
		return err
	}

	slog.Info("Backup created", "file", fullPath)
	return nil
}

func (b *BackupService) ListBackups() ([]models.BackupInfo, error) {
	files, err := filepath.Glob(filepath.Join(b.backupPath, "*.bak"))
	if err != nil {
		return nil, err
	}

	var backups []models.BackupInfo
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			continue
		}
		id := info.Name()[:len(info.Name())-4] // remove .bak
		backups = append(backups, models.BackupInfo{
			ID:          id,
			FileName:    info.Name(),
			CreatedTime: info.ModTime(),
		})
	}

	return backups, nil
}

func (b *BackupService) GetBackupByID(id string) (string, error) {
	file := filepath.Join(b.backupPath, id+".bak")
	if _, err := os.Stat(file); os.IsNotExist(err) {
		return "", err
	}
	return file, nil
}
