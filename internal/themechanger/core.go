package themechanger

import (
	"autoduck/internal/persistence"
	"autoduck/internal/persistence/config"
)

var (
	mode      = config.BasedOnTime
	autoStart = true
)

func Init(cfg persistence.Config) {

}

func GetAutoMode() config.AutoMode {

	return mode
}

func SetAutoMode(mode config.AutoMode) {

}

func GetSunriseHour() int    { return 0 }
func SetSunriseHour(h int)   {}
func GetSunriseMinute() int  { return 0 }
func SetSunriseMinute(m int) {}

func GetSunsetHour() int    { return 0 }
func SetSunsetHour(h int)   {}
func GetSunsetMinute() int  { return 0 }
func SetSunsetMinute(m int) {}
