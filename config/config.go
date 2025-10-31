package config

import (
	"log/slog"
	"time"

	"github.com/spf13/viper"
)

type BackupSettings struct {
	SqlConnection string
	BackupPath    string
	DatabaseName  string
	JobTime       string
}

type Config struct {
	Backup BackupSettings
	ApiKey string
}

var App Config

func LoadConfig() {
	viper.SetConfigName("appsettings")
	viper.SetConfigType("json")
	viper.AddConfigPath(".")
	err := viper.ReadInConfig()
	if err != nil {
		slog.Error("Failed to read config", "error", err)
		panic(err)
	}

	App.Backup.SqlConnection = viper.GetString("BackupSettings.SqlConnection")
	App.Backup.BackupPath = viper.GetString("BackupSettings.BackupPath")
	App.Backup.DatabaseName = viper.GetString("BackupSettings.DatabaseName")
	App.Backup.JobTime = viper.GetString("BackupSettings.JobTime")
	App.ApiKey = viper.GetString("ApiKey")

	slog.Info("Configuration loaded successfully")
}

// ParseJobTime returns the time of day for backup job
func ParseJobTime() (hour, min int) {
	t, err := time.Parse("15:04", App.Backup.JobTime)
	if err != nil {
		return 2, 0 // fallback 2AM
	}
	return t.Hour(), t.Minute()
}
