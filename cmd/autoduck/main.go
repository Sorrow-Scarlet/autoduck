// Package autoduck is entry of real program
package autoduck

import (
	"autoduck/internal/gui"
	"autoduck/internal/persistence"
	"autoduck/internal/themechanger"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

func Run() {
	log := initLogger()
	defer log.Close()
	cfg := persistence.Init()
	themechanger.Init(cfg)
	gui.Init()
	defer gui.Dispose()
	gui.Draw()
}

func initLogger() *os.File {
	path, err := persistence.DefaultConfigPath()
	if err != nil {
		slog.Error("getting program path", "err", err)
		os.Exit(114)
	}
	path = filepath.Dir(path)
	_, err = os.Stat(path)
	if err != nil {
		slog.Warn("checking logs dir", "err", err)
		err = os.MkdirAll(filepath.Join(path, "logs"), 0755)
		if err != nil {
			slog.Error("creating log dir", "err", err)
		}
	}

	timeStr := time.Now().Format("2006-01-02_15-04-05")
	logFilePath := filepath.Join(path, "logs", fmt.Sprintf("autoduck-%s.log", timeStr))

	file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		slog.Error("opening log file", "err", err, "logFilePath", logFilePath)
		os.Exit(114)
	}
	multiWriter := io.MultiWriter(os.Stderr, file)
	opts := &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
	}
	logger := slog.New(slog.NewJSONHandler(multiWriter, opts))
	slog.SetDefault(logger)
	return file
}
