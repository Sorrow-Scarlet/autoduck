package themechanger

import (
	"autoduck/internal/persistence"
	"autoduck/internal/persistence/config"
	"log/slog"
)

var cfgt = persistence.Config{}
var configFilePath = ""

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
	persistence.Save(configFilePath, cfgt)
}

func GetSunriseHour() int { return cfgt.Sunrise.Hour }
func SetSunriseHour(h int) {
	cfgt.Sunrise.Hour = h
	persistence.Save(configFilePath, cfgt)
}
func GetSunriseMinute() int { return cfgt.Sunrise.Minute }
func SetSunriseMinute(m int) {
	cfgt.Sunrise.Minute = m
	persistence.Save(configFilePath, cfgt)
}

func GetSunsetHour() int { return cfgt.Sunset.Hour }
func SetSunsetHour(h int) {
	cfgt.Sunset.Hour = h
	persistence.Save(configFilePath, cfgt)
}
func GetSunsetMinute() int { return cfgt.Sunset.Minute }
func SetSunsetMinute(m int) {
	cfgt.Sunset.Minute = m
	persistence.Save(configFilePath, cfgt)
}
