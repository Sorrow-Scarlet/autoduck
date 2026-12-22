package config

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

type TimeOfDay struct {
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
}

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
