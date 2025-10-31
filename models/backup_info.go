package models

import "time"

type BackupInfo struct {
	ID          string    `json:"id"`
	FileName    string    `json:"fileName"`
	CreatedTime time.Time `json:"createdTime"`
}
