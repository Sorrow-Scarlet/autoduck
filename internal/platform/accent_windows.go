//go:build windows

package platform

import (
	"golang.org/x/sys/windows/registry"
)

func getAccentColor() (r, g, b uint8, err error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\DWM`, registry.QUERY_VALUE)
	if err != nil {
		return 0, 0, 0, err
	}
	defer k.Close()

	val, _, err := k.GetIntegerValue("AccentColor")
	if err != nil {
		return 0, 0, 0, err
	}

	r = uint8(val & 0xFF)
	g = uint8((val >> 8) & 0xFF)
	b = uint8((val >> 16) & 0xFF)
	return r, g, b, nil
}
