package timer

import (
	"fmt"
	"tui-pomodoro/config"
)

type SessionType int

const (
	SessionWork SessionType = iota
	SessionShortBreak
	SessionLongBreak
)

func (s SessionType) String() string {
	switch s {
	case SessionWork:
		return "FOCUS"
	case SessionShortBreak:
		return "SHORT BREAK"
	case SessionLongBreak:
		return "LONG BREAK"
	default:
		return "UNKNOWN"
	}
}

type State int

const (
	StateIdle State = iota
	StateRunning
	StatePaused
)

type Model struct {
	SessionType           SessionType
	State                 State
	TotalDuration         int // in seconds
	TimeRemaining         int // in seconds
	CompletedWorkSessions int // total completed focus sessions
	Config                config.Config
}

func NewModel(cfg config.Config) Model {
	m := Model{
		SessionType:           SessionWork,
		State:                 StateIdle,
		TotalDuration:         cfg.WorkDuration * 60,
		TimeRemaining:         cfg.WorkDuration * 60,
		CompletedWorkSessions: 0,
		Config:                cfg,
	}
	return m
}

func (m *Model) CurrentCycle() int {
	return (m.CompletedWorkSessions % m.Config.LongBreakInterval) + 1
}

func (m *Model) TogglePause() {
	switch m.State {
	case StateIdle, StatePaused:
		m.State = StateRunning
	case StateRunning:
		m.State = StatePaused
	}
}

func (m *Model) Reset() {
	m.State = StateIdle
	m.TimeRemaining = m.getDurationForSession(m.SessionType)
	m.TotalDuration = m.TimeRemaining
}

// StartShortBreak manually forces immediate Short Break session
func (m *Model) StartShortBreak() {
	m.SessionType = SessionShortBreak
	m.TotalDuration = m.Config.ShortBreakDuration * 60
	m.TimeRemaining = m.TotalDuration
	m.State = StateRunning
}

// StartLongBreak manually forces immediate Long Break session
func (m *Model) StartLongBreak() {
	m.SessionType = SessionLongBreak
	m.TotalDuration = m.Config.LongBreakDuration * 60
	m.TimeRemaining = m.TotalDuration
	m.State = StateRunning
}

// StartWork manually forces immediate Focus session
func (m *Model) StartWork() {
	m.SessionType = SessionWork
	m.TotalDuration = m.Config.WorkDuration * 60
	m.TimeRemaining = m.TotalDuration
	m.State = StateRunning
}

// AdjustTime adds or removes seconds from remaining timer
func (m *Model) AdjustTime(seconds int) {
	m.TimeRemaining += seconds
	if m.TimeRemaining < 0 {
		m.TimeRemaining = 0
	}
	if m.TimeRemaining > m.TotalDuration {
		m.TotalDuration = m.TimeRemaining
	}
}

// Skip advances manually to next session state
func (m *Model) Skip() (completedSession SessionType, ended bool) {
	completedSession = m.SessionType
	m.nextState(false)
	return completedSession, true
}

// Tick decrements 1 second from timer. Returns if session ended.
func (m *Model) Tick() (completedSession SessionType, ended bool) {
	if m.State != StateRunning {
		return m.SessionType, false
	}

	if m.TimeRemaining > 0 {
		m.TimeRemaining--
	}

	if m.TimeRemaining <= 0 {
		completedSession = m.SessionType
		m.nextState(true)
		return completedSession, true
	}

	return m.SessionType, false
}

func (m *Model) nextState(completedNaturally bool) {
	if m.SessionType == SessionWork && completedNaturally {
		m.CompletedWorkSessions++
	}

	switch m.SessionType {
	case SessionWork:
		if m.CompletedWorkSessions > 0 && m.CompletedWorkSessions%m.Config.LongBreakInterval == 0 {
			m.SessionType = SessionLongBreak
			m.TotalDuration = m.Config.LongBreakDuration * 60
			if m.Config.AutoStartBreak {
				m.State = StateRunning
			} else {
				m.State = StateIdle
			}
		} else {
			m.SessionType = SessionShortBreak
			m.TotalDuration = m.Config.ShortBreakDuration * 60
			if m.Config.AutoStartBreak {
				m.State = StateRunning
			} else {
				m.State = StateIdle
			}
		}

	case SessionShortBreak, SessionLongBreak:
		m.SessionType = SessionWork
		m.TotalDuration = m.Config.WorkDuration * 60
		if m.Config.AutoStartWork {
			m.State = StateRunning
		} else {
			m.State = StateIdle
		}
	}

	m.TimeRemaining = m.TotalDuration
}

func (m *Model) getDurationForSession(st SessionType) int {
	switch st {
	case SessionWork:
		return m.Config.WorkDuration * 60
	case SessionShortBreak:
		return m.Config.ShortBreakDuration * 60
	case SessionLongBreak:
		return m.Config.LongBreakDuration * 60
	default:
		return 25 * 60
	}
}

func (m *Model) FormatRemaining() string {
	minutes := m.TimeRemaining / 60
	seconds := m.TimeRemaining % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

func (m *Model) PercentComplete() float64 {
	if m.TotalDuration <= 0 {
		return 0
	}
	elapsed := m.TotalDuration - m.TimeRemaining
	return float64(elapsed) / float64(m.TotalDuration)
}
