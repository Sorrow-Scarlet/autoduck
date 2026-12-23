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
