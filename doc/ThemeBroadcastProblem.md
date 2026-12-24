# ROUND1

## TASK

检查下列golang代码, 修复问题，若有其他代码或信息需要，直接问我

## PROBLEM

- 当raylibgo正常关闭窗口时，系统的主题被广播成白色
- 发生时系统主题手动置为深色，但系统时间早于sunset time

## CODE

```go
func (s *Scheduler) Start(ctx context.Context) {
	s.checkAndApply()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.checkAndApply()
		case <-s.triggerCh:
			s.checkAndApply()
		}
	}
}

func (s *Scheduler) checkAndApply() {
	s.mu.Lock()
	enabled := s.enabled
	s.mu.Unlock()

	if !enabled {
		slog.Debug("not enabled, returned!")
		return
	}

	wantDark := s.ShouldBeDark(time.Now())

	s.mu.Lock()
	alreadyApplied := s.hasApplied && (s.lastDarkMode == wantDark)
	if !alreadyApplied {
		s.lastDarkMode = wantDark
		s.hasApplied = true
	}
	s.mu.Unlock()

	if !alreadyApplied {
		err := platform.SetThemeState(wantDark)
		if err != nil {
			slog.Error("setting theme", "errr", err)
			return
		}
	}
}
```

# ROUND2

## 窗口循环与退出清理代码

```go
var IsGuiAlive = false
var font rl.Font = rl.GetFontDefault()

func Init() {
	// TODO: resize effect is not ideal, comment for future optimization (probably never)
	// rl.SetConfigFlags(rl.FlagWindowResizable)
	rl.SetConfigFlags(rl.FlagMsaa4xHint)
	rl.InitWindow(720, 480, "Autoduck")
	rl.SetWindowMinSize(680, 450)
	rl.SetTargetFPS(60)

	fontPath, err := platform.FindSystemFont("arial.ttf")
	if err != nil {
		slog.Error("loading arial font", "err", err)
		return
	}
	font = rl.LoadFontEx(fontPath, 32, nil)
	rl.SetTextureFilter(font.Texture, rl.FilterBilinear)
	SyncValue()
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

## Scheduler其余代码

```go
type TimeOfDay = config.TimeOfDay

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
	s.mu.Lock()
	s.darkStart = darkStart
	s.lightStart = lightStart
	s.enabled = enabled
	s.hasApplied = false
	s.mu.Unlock()

	select {
	case s.triggerCh <- struct{}{}:
	default:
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

```

## platform.SetThemeState的实现

```go
// 仅发现在scheduler.go中调用，且在checkAndApply()中调用
func SetThemeState(wantDark bool) error {
	return setThemeState(wantDark)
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
		return fmt.Errorf("open personalize registry key: %s", err)
	}
	defer key.Close()

	if err := key.SetDWordValue("AppsUseLightTheme", value); err != nil {
		return fmt.Errorf("set AppsUseLightTheme: %s", err)
	}
	if err := key.SetDWordValue("SystemUsesLightTheme", value); err != nil {
		return fmt.Errorf("set SystemUsesLightTheme: %s", err)
	}
	if err := broadcastThemeChange(); err != nil {
		return fmt.Errorf("broadcast theme change: %s", err)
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
		return errors.New("SendMessageTimeoutW failed or timed out")
	}
	return nil
}

```

## LOG

```log
time=2026-12-24T09:36:34.409+08:00 level=DEBUG source=D:/Github/autoduck/internal/themechanger/scheduler.go:91 msg="asigning value" s.enabled=true
time=2026-12-24T09:36:34.410+08:00 level=DEBUG source=D:/Github/autoduck/internal/themechanger/scheduler.go:104 msg="asigned value" alreadyApplied=false
time=2026-12-24T09:36:34.414+08:00 level=DEBUG source=D:/Github/autoduck/internal/themechanger/scheduler.go:112 msg="applying darkmode" wantDark=false
```

## 补充信息

- OS: win11 25h2

# ROUND3

## 调用点

cmd/autoduck/main.go

```go
func Run() {
	log := initLogger()
	defer log.Close()
	cfg := persistence.Init()
	sch := themechanger.NewScheduler(cfg.Sunset, cfg.Sunrise, true)
	ctx, cancel := context.WithCancel(context.Background())

	themechanger.Init(cfg)
	gui.Init()
	defer gui.Dispose()
	gui.Draw()

	var wg sync.WaitGroup
	go func() {
		defer wg.Done()
		sch.Start(ctx)
	}()
	cancel()
	wg.Wait()
}
```

## Scheduler 创建启动更新所在位置

仅在cmd/autoduck/main.go

## SyncValue MonitorDarkModeState

SyncValue, 位于internal/gui/pagetimer.go

```go
func SyncValue() {
	sunriseState.hourText = strconv.Itoa(themechanger.GetSunriseHour())
	sunriseState.minText = strconv.Itoa(themechanger.GetSunriseMinute())

	sunsetState.hourText = strconv.Itoa(themechanger.GetSunsetHour())
	sunsetState.minText = strconv.Itoa(themechanger.GetSunsetMinute())
}
```

MonitorDarkModeState, 位于internal/gui/color.go

```go
// will modify isDarkMode, pure effect
func MonitorDarkModeState() {
	result, err := platform.GetThemeState()
	if err != nil {
		slog.Error("gui: getting theme state", "err", err)
		return
	}
	isDarkMode = result
}

```
