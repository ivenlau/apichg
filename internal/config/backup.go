package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// BackupDir returns the path to the backups directory.
func BackupDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".config", "apichg", "backups")
	return dir, os.MkdirAll(dir, 0700)
}

// Backup copies the given file to the backups directory with a timestamp.
func Backup(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	dir, err := BackupDir()
	if err != nil {
		return err
	}

	base := filepath.Base(filePath)
	ts := time.Now().Format("20060102_150405")
	backupPath := filepath.Join(dir, fmt.Sprintf("%s.%s.bak", base, ts))

	return os.WriteFile(backupPath, data, 0600)
}
