//go:build windows

package platform

import (
	"runtime"
	"sync"

	"github.com/gogpu/systray"
)

type TrayEvent int

const (
	TE_ToggleGui TrayEvent = iota
	TE_Quit
	TE_None
)

type Tray struct {
	mu     sync.Mutex
	st     *systray.SystemTray
	events chan TrayEvent
	ready  chan error
}

func (t *Tray) Poll() TrayEvent {
	select {
	case e := <-t.events:
		return e
	default:
		return TE_None
	}
}

func (t *Tray) Events() <-chan TrayEvent {
	return t.events
}

func (t *Tray) Dispose() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.st != nil {
		t.st.Remove()
		t.st = nil
	}
}

func (t *Tray) push(e TrayEvent) {
	select {
	case t.events <- e:
	default:
	}
}
func (t *Tray) loop(tooltip string, iconPNG []byte) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	st, err := systray.New(nil)
	if err != nil {
		t.ready <- err
		return
	}

	menu := systray.NewMenu()
	menu.Add("toggle gui", func() { t.push(TE_ToggleGui) })
	menu.AddSeparator()
	menu.Add("exit", func() { t.push(TE_Quit) })
	st.SetTooltip(tooltip)
	st.SetMenu(menu)
	if len(iconPNG) > 0 {
		st.SetIcon(iconPNG)
	}
	st.OnClick(func() { t.push(TE_ToggleGui) })
	st.Show()
	t.mu.Lock()
	t.st = st
	t.mu.Unlock()
	t.ready <- nil
	_ = st.Run()
}

func newTray(tooltip string, iconPNG []byte) (*Tray, error) {

	t := &Tray{
		events: make(chan TrayEvent, 4),
		ready:  make(chan error, 1),
	}
	go t.loop(tooltip, iconPNG)

	return t, <-t.ready
}
