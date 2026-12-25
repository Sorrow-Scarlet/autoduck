# ROUND1

## Overview

我正在设计golang应用，现在需要使用`系统托盘`这个功能。

## Requirements

- CGO=0
- 允许采用第三方库
- 支持windows，但架构存在平台抽象层，搜集三方库时应首选跨平台选项

若需更多信息，直接向我询问。

# ROUND2

## 补充信息

- 虽无计划，但最好支持，要求CGO=0
- 存在主窗口Raylib，托盘仅用于scheduler(核心循环)保活的同时给予用户隐藏主窗口的能力(节约系统资源)
- 已经在使用go 1.27.5
- 需要
- 不是刚需，可有可无

# ROUND3

## 补充信息

- go.mod

```txt
module autoduck

go 1.27.5

require (
	github.com/gen2brain/raylib-go/raygui v0.63.0
	github.com/gen2brain/raylib-go/raylib v0.63.0
	golang.org/x/sys v0.51.0
)

require (
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/jupiterrider/ffi v0.8.0 // indirect
)

```

- PAL

```txt
internal/platform/
    accent_windows.go
    doc.go
    font_windows.go
    platform.go
    theme_windows.go

```

```go
// platform.go
package platform

func GetAccentColor() (r, g, b uint8, err error) {
	return getAccentColor()
}

func GetThemeState() (isDarkMode bool, err error) {
	return getThemeState()
}

func FindSystemFont(name string) (fontPath string, err error) {
	return findSystemFont(name)
}

func SetThemeState(wantDark bool) error {
	return setThemeState(wantDark)
}
```

- main入口

```go
// main仅调用Run,无任何其他功能
func Run() {
	// log最先初始化，最后关闭
	log := initLogger()
	defer log.Close()
	// 初始化配置文件并传入scheduler
	cfg := persistence.Init()
	sch := themechanger.NewScheduler(cfg.Sunset, cfg.Sunrise, true)
	// 向sch添加回调,回调类型是签名，不能直接调用!因此使用labmda
	themechanger.SetOnChange(func(next persistence.Config) {
		sch.UpdateConfig(next.Sunset, next.Sunrise, true)
	})
	// 创建独立生命周期
	ctx, cancel := context.WithCancel(context.Background())

	themechanger.Init(cfg)

	var wg sync.WaitGroup

	// go func() {
	// 	defer wg.Done()
	// 	sch.Start(ctx)
	// }()
	wg.Go(func() {
		sch.Start(ctx)
	})
	defer wg.Wait()
	defer cancel()
	gui.Init()
	defer gui.Dispose()

	gui.Draw()

}
```

- raylib主循环

```go
var IsGuiAlive = false
var font rl.Font

func Init() {
	// TODO: resize effect is not ideal, comment for future optimization (probably never)
	// rl.SetConfigFlags(rl.FlagWindowResizable)
	rl.SetConfigFlags(rl.FlagMsaa4xHint)
	rl.InitWindow(720, 480, "Autoduck")
	rl.SetWindowMinSize(680, 450)
	rl.SetTargetFPS(60)
	// disalbe esc for exit program... that's why finish edit with esc will close program...
	rl.SetExitKey(0)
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

func Draw() {

	for !rl.WindowShouldClose() {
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

```

- scheduler编排

```go
func toMinutes(t TimeOfDay) int {
	return t.Hour*60 + t.Minute
}

type Scheduler struct {
	mu           sync.Mutex
	darkStart    TimeOfDay
	lightStart   TimeOfDay
	enabled      bool
	hasApplied   bool
	lastDarkMode bool

	triggerCh chan struct{}
}

func NewScheduler(dark, light TimeOfDay, enabled bool) *Scheduler {
	return &Scheduler{
		darkStart:  dark,
		lightStart: light,
		enabled:    enabled,
		triggerCh:  make(chan struct{}, 1),
	}
}

func (s *Scheduler) UpdateConfig(darkStart, lightStart TimeOfDay, enabled bool) {
	slog.Debug("triggering config update")
	s.mu.Lock()
	s.darkStart = darkStart
	s.lightStart = lightStart
	s.enabled = enabled
	s.hasApplied = false
	s.mu.Unlock()

	select {
	case s.triggerCh <- struct{}{}:
		slog.Debug("sending signal to checks")
	default:
		slog.Debug("nothing happened in UpdateConfig")
	}
}

func (s *Scheduler) ShouldBeDark(now time.Time) bool {
	s.mu.Lock()
	start := toMinutes(s.darkStart)
	end := toMinutes(s.lightStart)
	s.mu.Unlock()

	current := now.Hour()*60 + now.Minute()

	if start == end {
		return false
	}
	if start < end {
		// Sameday
		return current >= start && current < end
	}
	// Overnight
	return current >= start || current < end
}

func (s *Scheduler) Start(ctx context.Context) {
	if ctx.Err() != nil {
		slog.Error("begin core program of scheduler", "err", ctx.Err(), "comment", "why would you see this error??? ")
		return
	}

	// reset program state
	s.mu.Lock()
	s.hasApplied = false
	s.mu.Unlock()

	// first get dark state and do one check immediately
	refreshDarkModeState()
	s.checkAndApply()

	// init a counting time. ticked killed after S.Start end...
	// since S.Start() triggered in seperated goroutine(wg.Go())
	// it is fine and ideal to cleanup at here
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	// main loop for receiving signals
	for {
		select {
		case <-ctx.Done():
			slog.Info("ctx ended and exit now")
			return
		case <-ticker.C:
			slog.Debug("ticker arrived, triggering checks now")
			refreshDarkModeState()
			s.checkAndApply()
		case _, ok := <-s.triggerCh:
			if !ok {
				s.triggerCh = nil
				continue
			}
			slog.Info("signal received, triggering checks now")
			s.checkAndApply()
		}
	}
}
```
