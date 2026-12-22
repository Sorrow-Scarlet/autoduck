package themechanger

import (
	"encoding/json"
	"fmt"
)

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

func (a AutoMode) MarshalJSON() ([]byte, error) {
	switch a {
	case BasedOnTime:
		return json.Marshal("time")
	case BasedOnPosition:
		return json.Marshal("position")
	case BasedOnSystem:
		return json.Marshal("system")
	default:
		return nil, fmt.Errorf("invalid auto mode: %d", a)
	}
}
func (a *AutoMode) UnmarshalJSON(data []byte) error {
	var text string
	err := json.Unmarshal(data, &text)
	if err != nil {
		return err
	}

	switch text {
	case "time":
		*a = BasedOnTime
		return nil
	case "position":
		*a = BasedOnPosition
		return nil
	case "system":
		*a = BasedOnSystem
		return nil
	default:
		return fmt.Errorf("unknown auto mode: %s", text)
	}
}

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
