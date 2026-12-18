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

func GetHour() int {
	return 10
}

func SetHour(hour int) error { return nil }

func GetMinute() int {
	return 10
}

func SetMinute(minute int) error { return nil }
