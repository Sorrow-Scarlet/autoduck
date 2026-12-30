package themechanger

import (
	"autoduck/internal/persistence"
	"autoduck/internal/persistence/config"
	"autoduck/internal/platform"
	"log/slog"
	"sync/atomic"
)

var cfgt = persistence.Config{}
var configFilePath = ""

// #region 回调，更新并通知调度器立即检查...byd我就说怎么不起作用

var onChange func(persistence.Config)

// 给main用的注册方法
func SetOnChange(fn func(persistence.Config)) {
	onChange = fn
}
func save() {
	persistence.Save(configFilePath, cfgt)
}

func saveAndNotify() {
	save()
	if onChange == nil {
		return
	}
	onChange(cfgt)
}

// #endregion

func Init(cfg persistence.Config) {
	cfgt = cfg
	path, err := persistence.DefaultConfigPath()
	if err != nil {
		slog.Error("initializing config with themechanger", "err", err)
		configFilePath = "config.json"
		return
	}
	configFilePath = path
}

func GetAutoMode() config.AutoMode { return cfgt.AutoMode }

func SetAutoMode(mode config.AutoMode) {
	cfgt.AutoMode = mode
	saveAndNotify()
}

func GetSunrise() config.TimeOfDay {
	return cfgt.Sunrise
}
func GetSunset() config.TimeOfDay {
	return cfgt.Sunset
}

func SetSunrise(t config.TimeOfDay) {
	if cfgt.Sunrise == t {
		return
	}
	cfgt.Sunrise = t
	saveAndNotify()
}
func SetSunset(t config.TimeOfDay) {
	if cfgt.Sunset == t {
		return
	}
	cfgt.Sunset = t
	saveAndNotify()
}

var cachedDarkMode atomic.Bool

func IsDarkMode() bool {
	return cachedDarkMode.Load()
}

func refreshDarkModeState() {
	result, err := platform.GetThemeState()
	if err != nil {
		slog.Error("themechanger: getting theme state", "err", err)
		return
	}
	cachedDarkMode.Store(result)
}

var autostartCache atomic.Bool

func IsSilentStart() bool {
	return autostartCache.Load()
}

func RefreshAutostartCache() {
	on, err := platform.IsAutoStartEnabled()
	if err != nil {
		slog.Error("checking autostart state", "err", err)
		return
	}
	autostartCache.Store(on)
}

func GetSilentStart() bool { return cfgt.SilentStart }

func SetSilentStart(v bool) {
	if cfgt.SilentStart == v {
		return
	}
	cfgt.SilentStart = v
	save()
}
