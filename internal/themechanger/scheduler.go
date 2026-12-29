package themechanger

import (
	"autoduck/internal/persistence/config"
	"autoduck/internal/platform"
	"context"
	"log/slog"
	"sync"
	"time"
)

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
	s.mu.Unlock()

	if alreadyApplied {
		slog.Debug("already in darkmode, skip")
		return
	}
	slog.Debug("Not in darkmode yet!")
	err := platform.SetThemeState(wantDark)

	if err != nil {
		slog.Error("applying theme", "err", err)
		return
	}
	refreshDarkModeState()

	s.mu.Lock()
	if s.enabled {
		s.lastDarkMode = wantDark
		s.hasApplied = true
	}
	s.mu.Unlock()
}
