//go:build windows

package platform

import (
	"runtime"
	"runtime/debug"

	"golang.org/x/sys/windows"
)

var (
	kernel32                     = windows.NewLazySystemDLL("kernel32.dll")
	procSetProcessWorkingSetSize = kernel32.NewProc("SetProcessWorkingSetSize")
)

func trimProcessMemory() {
	runtime.GC()
	debug.FreeOSMemory()
	h := windows.CurrentProcess()
	_, _, _ = procSetProcessWorkingSetSize.Call(uintptr(h), ^uintptr(0), ^uintptr(0))
}
