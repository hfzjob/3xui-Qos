package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
)

type clientQoSLimit struct {
	UploadMbps   int64 `json:"uploadMbps,omitempty"`
	DownloadMbps int64 `json:"downloadMbps,omitempty"`
}

type clientQoSRuntimeConfig struct {
	Version int                       `json:"version"`
	Clients map[string]clientQoSLimit `json:"clients"`
}

// syncClientQoSConfig writes only accounts with at least one configured rate.
// The patched Xray process reads this file once at startup. A content hash is
// attached to the in-memory Xray config so a QoS edit forces a core restart.
func (s *XrayService) syncClientQoSConfig(cfg *xray.Config) error {
	var rows []model.ClientRecord
	if err := database.GetDB().
		Select("email", "upload_mbps", "download_mbps").
		Where("upload_mbps > ? OR download_mbps > ?", 0, 0).
		Find(&rows).Error; err != nil {
		return err
	}

	runtimeConfig := clientQoSRuntimeConfig{
		Version: 1,
		Clients: make(map[string]clientQoSLimit, len(rows)),
	}
	for _, row := range rows {
		if row.Email == "" || (row.UploadMbps <= 0 && row.DownloadMbps <= 0) {
			continue
		}
		runtimeConfig.Clients[row.Email] = clientQoSLimit{
			UploadMbps:   maxInt64(row.UploadMbps, 0),
			DownloadMbps: maxInt64(row.DownloadMbps, 0),
		}
	}

	data, err := json.Marshal(runtimeConfig)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	cfg.QoSHash = hex.EncodeToString(sum[:])

	path := xray.GetQoSConfigPath()
	if existing, readErr := os.ReadFile(path); readErr == nil && string(existing) == string(data) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create QoS config directory: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".client-qos-*.tmp")
	if err != nil {
		return fmt.Errorf("create QoS config temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		// Windows does not replace an existing destination with os.Rename.
		// The Xray process already has its startup config in memory, so removing
		// the old runtime file immediately before rename is safe on this path.
		if runtime.GOOS != "windows" {
			return fmt.Errorf("replace QoS config file: %w", err)
		}
		if removeErr := os.Remove(path); removeErr != nil && !os.IsNotExist(removeErr) {
			return fmt.Errorf("remove old QoS config file: %w", removeErr)
		}
		if retryErr := os.Rename(tmpPath, path); retryErr != nil {
			return fmt.Errorf("replace QoS config file: %w", retryErr)
		}
	}
	return nil
}

func maxInt64(value, floor int64) int64 {
	if value < floor {
		return floor
	}
	return value
}
