package persistence

import (
	"autoduck/internal/persistence/config"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

type Config struct {
	Version     int              `json:"version"`
	Sunrise     config.TimeOfDay `json:"sunrise"`
	Sunset      config.TimeOfDay `json:"sunset"`
	AutoMode    config.AutoMode  `json:"autoMode"`
	SilentStart bool             `json:"silent"`
}

type LoadStatus int

const (
	LoadOK LoadStatus = iota
	LoadCreatedDefault
	LoadCorruptBackup
)

func Init() (Config, LoadStatus) {
	path, err := DefaultConfigPath()
	if err != nil {
		slog.Error("searching default config path", "err", err)
		path = "config.json"
	}
	cfg, err := LoadConfig(path)
	if err == nil {
		return cfg, LoadOK
	}
	if errors.Is(err, os.ErrNotExist) {
		slog.Info("config file not found, using defaults", "path", path)
		return DefaultConfig(), LoadCreatedDefault
	}
	bak := path + ".bak"
	rename := func() error { return os.Rename(path, bak) }
	if err := rename(); err != nil {
		if rmErr := os.Remove(bak); rmErr != nil {
			slog.Error("backing up corrupt config, original left untouched", "path", path, "bak", bak, "err", err, "rmOldBak", rmErr)
			return DefaultConfig(), LoadCorruptBackup
		}
		if err := rename(); err != nil {
			slog.Error("backing up corrupt config, original left untouched", "path", path, "bak", bak, "err", err)
			return DefaultConfig(), LoadCorruptBackup
		}
	}
	slog.Warn("corrupt config backed up, using defaults", "path", bak, "err", err)
	return DefaultConfig(), LoadCorruptBackup
}

func DefaultConfigPath() (string, error) {
	programPath, err := os.Executable()
	if err != nil {
		return "", err
	}
	baseDir := filepath.Dir(programPath)
	dir := filepath.Join(baseDir, "data", "config.json")
	slog.Debug("getting base dir", "programPath", programPath, "baseDir", baseDir, "dir", dir)
	return dir, nil
}
func DefaultConfig() Config {
	return Config{
		Version: 2,
		Sunrise: config.TimeOfDay{
			Hour:   6,
			Minute: 0,
		},
		Sunset: config.TimeOfDay{
			Hour:   18,
			Minute: 0,
		},
		AutoMode:    config.BasedOnTime,
		SilentStart: false,
	}
}

func ValidateConfig(cfg Config) error {
	if cfg.Version < 1 {
		return fmt.Errorf("invalid config version: %d", cfg.Version)
	}
	if !cfg.Sunrise.Validate() {
		return fmt.Errorf("invalid sunrise time %v", cfg.Sunrise)
	}
	if !cfg.Sunset.Validate() {
		return fmt.Errorf("invalid sunset time %v", cfg.Sunset)
	}
	switch cfg.AutoMode {
	case config.BasedOnTime, config.BasedOnPosition, config.BasedOnSystem, config.Off:
	default:
		return fmt.Errorf("invalid auto mode: %d", cfg.AutoMode)
	}
	return nil
}

func LoadConfig(path string) (Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, err
	}

	if len(bytes.TrimSpace(data)) == 0 {
		return Config{}, errors.New("config file is empty")
	}

	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return Config{}, err
	}

	err = ValidateConfig(cfg)
	if err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func SaveConfig(configFilePath string, cfg Config) error {
	err := ValidateConfig(cfg)
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	dir := filepath.Dir(configFilePath)
	err = os.MkdirAll(dir, 0755)
	if err != nil {
		return err
	}

	tmpFile, err := os.CreateTemp(dir, "config-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()

	cleanup := true

	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	_, err = tmpFile.Write(data)
	if err != nil {
		_ = tmpFile.Close()
		return err
	}
	err = tmpFile.Sync()
	if err != nil {
		_ = tmpFile.Close()
		return err
	}
	err = tmpFile.Close()
	if err != nil {
		return err
	}
	// os.Rename: If newpath already exists and is not a directory, Rename replaces it.
	err = os.Rename(tmpPath, configFilePath)
	if err != nil {
		return err
	}
	cleanup = false
	return nil
}

func Save(path string, cfg Config) {
	err := SaveConfig(path, cfg)
	if err != nil {
		slog.Error("saving config file", "err", err)
		return
	}
}
