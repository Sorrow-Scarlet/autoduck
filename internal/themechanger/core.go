package themechanger

type AutoMode int

const (
	BasedOnTime AutoMode = iota
	BasedOnPosition
	BasedOnSystem
)

var (
	mode      = BasedOnTime
	autoStart = true
)

func GetAutoMode() AutoMode {

	return mode
}

func SetAutoMode(mode AutoMode) {

}

func GetSunriseHour() int    { return 0 }
func SetSunriseHour(h int)   {}
func GetSunriseMinute() int  { return 0 }
func SetSunriseMinute(m int) {}

func GetSunsetHour() int    { return 0 }
func SetSunsetHour(h int)   {}
func GetSunsetMinute() int  { return 0 }
func SetSunsetMinute(m int) {}
