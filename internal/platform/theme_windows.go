//go:build windows

package platform

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	personalizeKeyPath = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`

	hwndBroadcast   = uintptr(0xFFFF) // HWND_BROADCAST
	wmSettingChange = uintptr(0x001A) // WM_SETTINGCHANGE
	smtoAbortIfHung = uintptr(0x0002) // SMTO_ABORTIFHUNG
)

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procSendMessageTimeoutW = user32.NewProc("SendMessageTimeoutW")
)

func getThemeState() (isDarkMode bool, err error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, personalizeKeyPath, registry.QUERY_VALUE)

	if err != nil {
		return false, err
	}
	defer k.Close()

	val, _, err := k.GetIntegerValue("AppsUseLightTheme")
	if err != nil {
		return false, err
	}
	return val == 0, nil
}

func setThemeState(wantDark bool) error {
	var value uint32 = 1
	if wantDark {
		value = 0
	}
	key, _, err := registry.CreateKey(
		registry.CURRENT_USER,
		personalizeKeyPath,
		registry.SET_VALUE,
	)
	if err != nil {
		return fmt.Errorf("open personalize registry key: %w", err)
	}
	defer key.Close()

	if err := key.SetDWordValue("AppsUseLightTheme", value); err != nil {
		return fmt.Errorf("set AppsUseLightTheme: %w", err)
	}
	if err := key.SetDWordValue("SystemUsesLightTheme", value); err != nil {
		return fmt.Errorf("set SystemUsesLightTheme: %w", err)
	}
	if err := broadcastThemeChange(); err != nil {
		return fmt.Errorf("broadcast theme change: %w", err)
	}
	return nil
}

func broadcastThemeChange() error {
	param, err := windows.UTF16PtrFromString("ImmersiveColorSet")
	if err != nil {
		return err
	}

	var result uintptr

	ret, _, callErr := procSendMessageTimeoutW.Call(
		hwndBroadcast,
		wmSettingChange,
		0,
		uintptr(unsafe.Pointer(param)),
		smtoAbortIfHung,
		2000,
		uintptr(unsafe.Pointer(&result)),
	)
	runtime.KeepAlive(param)

	if ret == 0 {
		if callErr != nil && !errors.Is(callErr, windows.ERROR_SUCCESS) {
			return callErr
		}
		if callErr == windows.ERROR_TIMEOUT {
			return nil
		}
		return errors.New("SendMessageTimeoutW failed")
	}
	return nil
}
