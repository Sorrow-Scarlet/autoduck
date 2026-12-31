package gui

import (
	"autoduck/assets"
	"autoduck/internal/platform"
	"log/slog"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var font rl.Font

func Init(startHidden bool) {
	flags := uint32(rl.FlagMsaa4xHint | rl.FlagWindowAlwaysRun)
	if startHidden {
		flags |= rl.FlagWindowHidden
	}
	rl.SetConfigFlags(flags)
	rl.InitWindow(720, 480, "Autoduck")
	rl.SetWindowMinSize(680, 450)
	rl.SetTargetFPS(15)
	// disalbe esc for exit program... that's why finish edit with esc will close program...
	rl.SetExitKey(0)
	if img := rl.LoadImageFromMemory(".png", assets.WindowIconPNG, int32(len(assets.WindowIconPNG))); img != nil {
		rl.SetWindowIcon(*img)
		rl.UnloadImage(img)
	} else {
		slog.Error("loading window icon")
	}
	SyncValue()

	fontPath, err := platform.FindSystemFont("arial.ttf")
	if err != nil {
		slog.Error("loading arial font", "err", err)
		font = rl.GetFontDefault()
		return
	} else {
		font = rl.LoadFontEx(fontPath, 32, nil)
	}

	rl.SetTextureFilter(font.Texture, rl.FilterBilinear)
}

func Draw(trayEvents <-chan platform.TrayEvent, startHidden, trayAvailable bool) {

	hidden := startHidden

	hideWindow := func() {
		if !hidden {
			rl.MinimizeWindow()
			rl.SetWindowState(rl.FlagWindowHidden)
			rl.PollInputEvents()
			platform.TrimProcessMemory()
			hidden = true
		}
	}
	showWindow := func() {
		if hidden {
			rl.ClearWindowState(rl.FlagWindowHidden)
			if rl.IsWindowMinimized() {
				rl.RestoreWindow()
			}
			hidden = false
		}
	}
	for {
	drainLoop:
		for {
			select {
			case e, ok := <-trayEvents:
				if !ok {
					slog.Warn("tray event channel closed unexpectedly")
					trayEvents = nil
					trayAvailable = false
					if hidden {
						return
					}
					break drainLoop
				}
				switch e {
				case platform.TE_Quit:
					slog.Debug("quit triggered")
					return
				case platform.TE_ToggleGui:
					slog.Debug("toggle gui triggered")
					if hidden {
						showWindow()
					} else {
						hideWindow()
					}
				}
			default:
				break drainLoop
			}
		}
		if hidden {
			e, ok := <-trayEvents
			if !ok {
				slog.Warn("tray died? why would you see this?")
				return
			}
			switch e {
			case platform.TE_Quit:
				return
			case platform.TE_ToggleGui:
				showWindow()
			}
			continue
		}
		if rl.WindowShouldClose() {
			if !trayAvailable {
				return
			}
			hideWindow()
			continue
		}
		rl.BeginDrawing()
		rl.ClearBackground(getCurrentTheme().Background)
		MonitorDarkModeState()
		DrawRoot()
		rl.EndDrawing()
	}

}

func Dispose() {
	rl.UnloadFont(font)
	rl.CloseWindow()
}
