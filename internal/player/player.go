// Package player implements the playback watchdog as a pure state machine,
// independent of MyGo's UI and video packages.
//
// Two timers guard playback:
//
//   - The connection timer gives the first attempt 15 seconds to reach the
//     playing state. If it does not, playback fails with
//     ConnectTimeoutMessage and the user can retry or go back. A retry attempt
//     that times out consumes another automatic retry instead.
//   - The stall watchdog starts once playback is playing and the decoder
//     reports buffering. After 15 continuous seconds of buffering it triggers
//     an automatic reconnect. Playback errors follow the same reconnect path.
//
// Automatic reconnects close the current player, wait 3 seconds, and open the
// stream again, up to 3 times per streak. Reaching the playing state resets
// the streak. When retries are exhausted the machine stops in StateFatal and
// exposes the last error; ManualRetry starts a fresh streak.
package player

import (
	"fmt"
	"time"
)

const (
	// ConnectTimeout is how long an attempt may stay in preparing.
	ConnectTimeout = 15 * time.Second
	// StallTimeout is how long continuous buffering may last while playing.
	StallTimeout = 15 * time.Second
	// MaxRetries is the number of automatic reconnects before giving up.
	MaxRetries = 3
	// RetryDelay is the pause between closing a failed player and reopening.
	RetryDelay = 3 * time.Second

	// ConnectTimeoutMessage is shown when the first connection times out.
	ConnectTimeoutMessage = "Connection timed out. Check the source and try again."
	// StallMessage is the error recorded when playback stalls.
	StallMessage = "Playback stalled"
)

// State is the phase of a playback session.
type State int

const (
	StateIdle State = iota
	StatePreparing
	StatePlaying
	StateRetrying
	StateFatal
	StateStopped
)

// String returns a stable name for the state, useful in tests and logs.
func (s State) String() string {
	switch s {
	case StateIdle:
		return "idle"
	case StatePreparing:
		return "preparing"
	case StatePlaying:
		return "playing"
	case StateRetrying:
		return "retrying"
	case StateFatal:
		return "fatal"
	case StateStopped:
		return "stopped"
	}
	return fmt.Sprintf("state(%d)", int(s))
}

// EffectKind tells the UI adapter what to do with the video player.
type EffectKind int

const (
	// EffectNone does nothing.
	EffectNone EffectKind = iota
	// EffectOpen opens URL in a fresh player. The adapter closes any
	// previous player and shows the new one.
	EffectOpen
	// EffectClose closes the current player, if any.
	EffectClose
)

// Effect is an action returned by the machine after a transition.
type Effect struct {
	Kind    EffectKind
	URL     string
	Attempt int
}

// Machine is the playback watchdog state machine. It must be driven from the
// UI thread (or protected by the caller); all methods are cheap and do no I/O.
type Machine struct {
	now func() time.Time

	state       State
	url         string
	title       string
	attemptDue  time.Time // deadline for the current connect attempt
	retryDue    time.Time // non-zero while waiting RetryDelay before reopening
	retryCount  int
	buffering   bool
	bufferSince time.Time
	lastError   string
	message     string
}

// New returns an idle machine. now defaults to time.Now; tests inject a clock.
func New(now func() time.Time) *Machine {
	if now == nil {
		now = time.Now
	}
	return &Machine{now: now, state: StateIdle}
}

// State returns the current state.
func (m *Machine) State() State { return m.state }

// Message returns the status or fatal error text to show in the player
// overlay. It is empty while connecting or playing normally.
func (m *Machine) Message() string { return m.message }

// LastError returns the last playback error recorded for this streak.
func (m *Machine) LastError() string { return m.lastError }

// RetryCount returns how many automatic reconnects have run in this streak.
func (m *Machine) RetryCount() int { return m.retryCount }

// URL returns the stream URL of the current session.
func (m *Machine) URL() string { return m.url }

// Title returns the channel name of the current session.
func (m *Machine) Title() string { return m.title }

// IsRetrying reports whether the session is in the automatic reconnect flow.
func (m *Machine) IsRetrying() bool { return m.state == StateRetrying }

// Active reports whether a playback session is in progress or failed and
// waiting for the user.
func (m *Machine) Active() bool {
	switch m.state {
	case StatePreparing, StatePlaying, StateRetrying, StateFatal:
		return true
	}
	return false
}

// ShouldKeepAwake reports whether the display and system should be kept awake.
// Preparing, playing and reconnecting hold the wake lock; idle, stopped and
// fatal release it so a screen is never pinned awake by an error screen.
func (m *Machine) ShouldKeepAwake() bool {
	switch m.state {
	case StatePreparing, StatePlaying, StateRetrying:
		return true
	}
	return false
}

// Start begins a fresh session for url/title and returns the open effect.
// The caller is responsible for having stopped any previous session (the
// adapter closes the old player when applying EffectOpen).
func (m *Machine) Start(url, title string) []Effect {
	now := m.now()
	m.url = url
	m.title = title
	m.state = StatePreparing
	m.attemptDue = now.Add(ConnectTimeout)
	m.retryDue = time.Time{}
	m.retryCount = 0
	m.buffering = false
	m.bufferSince = time.Time{}
	m.lastError = ""
	m.message = ""
	return []Effect{{Kind: EffectOpen, URL: url}}
}

// ManualRetry starts a fresh attempt after a fatal error, resetting the retry
// streak. It returns the open effect.
func (m *Machine) ManualRetry() []Effect {
	now := m.now()
	m.state = StatePreparing
	m.attemptDue = now.Add(ConnectTimeout)
	m.retryDue = time.Time{}
	m.retryCount = 0
	m.buffering = false
	m.bufferSince = time.Time{}
	m.lastError = ""
	m.message = ""
	return []Effect{{Kind: EffectOpen, URL: m.url}}
}

// Stop cancels the session and closes the player.
func (m *Machine) Stop() []Effect {
	if m.state == StateIdle || m.state == StateStopped {
		return nil
	}
	m.state = StateStopped
	m.attemptDue = time.Time{}
	m.retryDue = time.Time{}
	m.buffering = false
	m.bufferSince = time.Time{}
	m.message = ""
	return []Effect{{Kind: EffectClose}}
}

// Tick advances the timers. The UI calls it periodically (every few hundred
// milliseconds) while the player page is visible. It returns any effects the
// adapter must apply.
func (m *Machine) Tick() []Effect {
	now := m.now()
	switch m.state {
	case StatePreparing:
		if !m.attemptDue.IsZero() && !now.Before(m.attemptDue) {
			return m.fail(ConnectTimeoutMessage)
		}
	case StateRetrying:
		if !m.retryDue.IsZero() {
			if !now.Before(m.retryDue) {
				m.retryDue = time.Time{}
				m.attemptDue = now.Add(ConnectTimeout)
				return []Effect{{Kind: EffectOpen, URL: m.url, Attempt: m.retryCount}}
			}
			return nil
		}
		if !m.attemptDue.IsZero() && !now.Before(m.attemptDue) {
			return m.scheduleRetry(now, ConnectTimeoutMessage)
		}
	case StatePlaying:
		if m.buffering && !m.bufferSince.IsZero() && now.Sub(m.bufferSince) >= StallTimeout {
			return m.scheduleRetry(now, StallMessage)
		}
	}
	return nil
}

// OnPlaying records that the stream has produced a picture and is playing.
// Reaching this state clears the retry streak and any buffering timer. Calls
// while already playing are ignored so the stall watchdog keeps its start
// time.
func (m *Machine) OnPlaying() {
	if m.state == StatePlaying {
		return
	}
	if m.state != StatePreparing && m.state != StateRetrying {
		return
	}
	m.state = StatePlaying
	m.attemptDue = time.Time{}
	m.retryDue = time.Time{}
	m.retryCount = 0
	m.buffering = false
	m.bufferSince = time.Time{}
	m.lastError = ""
	m.message = ""
}

// SetBuffering records the decoder's buffering flag. Continuous buffering
// while playing is what starts the stall watchdog; false resets it.
func (m *Machine) SetBuffering(buffering bool) {
	if !buffering {
		m.buffering = false
		m.bufferSince = time.Time{}
		return
	}
	if m.buffering {
		return
	}
	m.buffering = true
	if m.state == StatePlaying {
		m.bufferSince = m.now()
	}
}

// OnError handles a playback failure. If the session can retry, it closes the
// player and schedules another attempt after RetryDelay; otherwise it enters
// StateFatal with the last error message.
func (m *Machine) OnError(message string) []Effect {
	switch m.state {
	case StatePreparing, StatePlaying, StateRetrying:
	default:
		return nil
	}
	return m.scheduleRetry(m.now(), message)
}

func (m *Machine) fail(message string) []Effect {
	m.state = StateFatal
	m.attemptDue = time.Time{}
	m.retryDue = time.Time{}
	m.buffering = false
	m.bufferSince = time.Time{}
	m.lastError = message
	m.message = message
	return []Effect{{Kind: EffectClose}}
}

func (m *Machine) scheduleRetry(now time.Time, reason string) []Effect {
	m.buffering = false
	m.bufferSince = time.Time{}
	m.attemptDue = time.Time{}
	if reason == "" {
		reason = "Playback failed"
	}
	m.lastError = reason
	if m.retryCount >= MaxRetries {
		m.state = StateFatal
		m.retryDue = time.Time{}
		m.message = m.lastError
		return []Effect{{Kind: EffectClose}}
	}
	m.retryCount++
	m.state = StateRetrying
	m.message = fmt.Sprintf("Connection error. Retrying (%d/%d)...", m.retryCount, MaxRetries)
	m.retryDue = now.Add(RetryDelay)
	return []Effect{{Kind: EffectClose}}
}
