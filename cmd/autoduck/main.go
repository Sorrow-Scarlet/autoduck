// Package main is entry of program
package main

import (
	"autoduck/assets"
	"autoduck/internal/gui"
	"autoduck/internal/persistence"
	"autoduck/internal/platform"
	"autoduck/internal/themechanger"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func main() {
	Run()
}

func Run() {
	// log最先初始化，最后关闭
	log := initLogger()
	defer log.Close()
	// 初始化配置文件并传入scheduler
	cfg, loadStatus := persistence.Init()
	if loadStatus == persistence.LoadCorruptBackup {
		// config损坏
		gui.SetConfigWarning("config.json is invalid, defaults loaded. Original file saved as config.json.bak — check Settings and save to fix it.")
	}
	sch := themechanger.NewScheduler(cfg.Sunset, cfg.Sunrise, true)
	// 向sch添加回调,回调类型是签名，不能直接调用!因此使用labmda
	themechanger.SetOnChange(func(next persistence.Config) {
		sch.UpdateConfig(next.Sunset, next.Sunrise, true)
	})
	// 创建独立生命周期
	ctx, cancel := context.WithCancel(context.Background())

	themechanger.Init(cfg)

	var wg sync.WaitGroup

	// go func() {
	//      defer wg.Done()
	//      sch.Start(ctx)
	// }()
	wg.Go(func() {
		sch.Start(ctx)
	})
	defer wg.Wait()
	defer cancel()
	trayAvailable := false
	var trayEvents <-chan platform.TrayEvent
	tray, err := platform.NewTray("autoduck", assets.TrayIconPNG)
	if err != nil {
		slog.Error("init tray", "err", err)
	} else {
		trayAvailable = true
		trayEvents = tray.Events()
		defer tray.Dispose()
	}
	startHidden := cfg.SilentStart
	if loadStatus == persistence.LoadCorruptBackup {
		startHidden = false
	}
	if !trayAvailable {
		startHidden = false
	}
	gui.Init(startHidden)
	defer gui.Dispose()
	gui.Draw(trayEvents, startHidden, trayAvailable)

}

func initLogger() *os.File {
	// get config.json path
	path, err := persistence.DefaultConfigPath()
	if err != nil {
		slog.Error("getting config file path at logger init", "err", err)
		path = "."
	} else {
		// overwrite it with data folder path
		path = filepath.Dir(path)
	}

	// ./data/logs
	logDir := filepath.Join(path, "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		slog.Warn("creating logs dir", "err", err)
	}

	timeStr := time.Now().Format("2006-01-02_15-04-05")
	logFilePath := filepath.Join(path, "logs", fmt.Sprintf("autoduck-%s.log", timeStr))

	file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		slog.Error("opening log file", "err", err, "logFilePath", logFilePath)
	}
	multiWriter := io.MultiWriter(file, os.Stderr)
	opts := &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
	}
	logger := slog.New(slog.NewTextHandler(multiWriter, opts))
	slog.SetDefault(logger)
	return file
}
