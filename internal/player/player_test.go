package player

import (
	"testing"
	"time"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestMachine() (*Machine, *fakeClock) {
	clk := &fakeClock{t: time.Date(2026, 3, 9, 12, 0, 0, 0, time.UTC)}
	return New(clk.now), clk
}

func requireEffects(t *testing.T, got []Effect, kinds ...EffectKind) {
	t.Helper()
	if len(got) != len(kinds) {
		t.Fatalf("effects = %+v, want kinds %v", got, kinds)
	}
	for i, k := range kinds {
		if got[i].Kind != k {
			t.Fatalf("effect[%d] = %v, want %v (all: %+v)", i, got[i].Kind, k, got)
		}
	}
}

func TestInitialConnectTimeoutIsFatal(t *testing.T) {
	m, clk := newTestMachine()
	effects := m.Start("http://stream/1", "One")
	requireEffects(t, effects, EffectOpen)
	if effects[0].URL != "http://stream/1" {
		t.Fatalf("open URL = %q", effects[0].URL)
	}
	if m.State() != StatePreparing || !m.ShouldKeepAwake() || m.Message() != "" {
		t.Fatalf("unexpected start state: %s keep=%v msg=%q", m.State(), m.ShouldKeepAwake(), m.Message())
	}

	clk.advance(ConnectTimeout - time.Millisecond)
	requireEffects(t, m.Tick())
	if m.State() != StatePreparing {
		t.Fatalf("timed out early: %s", m.State())
	}

	clk.advance(time.Millisecond)
	requireEffects(t, m.Tick(), EffectClose)
	if m.State() != StateFatal {
		t.Fatalf("state = %s, want fatal", m.State())
	}
	if m.Message() != ConnectTimeoutMessage {
		t.Fatalf("message = %q", m.Message())
	}
	if m.ShouldKeepAwake() {
		t.Fatal("fatal state must release the wake lock")
	}
	// Fatal ignores late player errors until the user retries.
	requireEffects(t, m.OnError("late error"))
	requireEffects(t, m.Tick())
}

func TestManualRetryResetsStreakAndReopens(t *testing.T) {
	m, clk := newTestMachine()
	m.Start("http://stream/1", "One")
	clk.advance(ConnectTimeout)
	m.Tick()
	if m.State() != StateFatal {
		t.Fatalf("state = %s", m.State())
	}
	effects := m.ManualRetry()
	requireEffects(t, effects, EffectOpen)
	if m.State() != StatePreparing || m.RetryCount() != 0 || m.LastError() != "" || m.Message() != "" {
		t.Fatalf("manual retry did not reset: state=%s retries=%d err=%q msg=%q", m.State(), m.RetryCount(), m.LastError(), m.Message())
	}
	if !m.ShouldKeepAwake() {
		t.Fatal("manual retry should hold the wake lock again")
	}
	clk.advance(ConnectTimeout)
	requireEffects(t, m.Tick(), EffectClose)
	if m.State() != StateFatal || m.Message() != ConnectTimeoutMessage {
		t.Fatalf("second connect timeout: %s %q", m.State(), m.Message())
	}
}

func TestStallAutoReconnectAndResetOnPlaying(t *testing.T) {
	m, clk := newTestMachine()
	m.Start("http://stream/1", "One")
	clk.advance(time.Second)
	m.OnPlaying()
	if m.State() != StatePlaying || m.Message() != "" || !m.ShouldKeepAwake() {
		t.Fatalf("unexpected playing state: %s %q", m.State(), m.Message())
	}
	m.SetBuffering(true)

	clk.advance(StallTimeout - time.Millisecond)
	requireEffects(t, m.Tick())
	if m.State() != StatePlaying {
		t.Fatalf("stalled early: %s", m.State())
	}

	clk.advance(time.Millisecond)
	requireEffects(t, m.Tick(), EffectClose)
	if m.State() != StateRetrying || m.RetryCount() != 1 {
		t.Fatalf("state=%s retries=%d", m.State(), m.RetryCount())
	}
	if m.Message() != "Connection error. Retrying (1/3)..." {
		t.Fatalf("retry message = %q", m.Message())
	}
	if !m.IsRetrying() || !m.ShouldKeepAwake() {
		t.Fatal("retrying should be active and keep awake")
	}

	// Wait out the retry delay, then reopen.
	clk.advance(RetryDelay - time.Millisecond)
	requireEffects(t, m.Tick())
	clk.advance(time.Millisecond)
	effects := m.Tick()
	requireEffects(t, effects, EffectOpen)
	if effects[0].Attempt != 1 || effects[0].URL != "http://stream/1" {
		t.Fatalf("unexpected reopen effect: %+v", effects[0])
	}
	if m.State() != StateRetrying || !m.ShouldKeepAwake() {
		t.Fatalf("retry attempt state = %s", m.State())
	}

	// Reaching playing resets the retry streak and clears the error.
	m.OnPlaying()
	if m.State() != StatePlaying || m.RetryCount() != 0 || m.LastError() != "" || m.Message() != "" {
		t.Fatalf("playing did not reset: state=%s retries=%d err=%q msg=%q", m.State(), m.RetryCount(), m.LastError(), m.Message())
	}
	// A later stall starts again at 1/3.
	m.SetBuffering(true)
	clk.advance(StallTimeout)
	requireEffects(t, m.Tick(), EffectClose)
	if m.RetryCount() != 1 || m.Message() != "Connection error. Retrying (1/3)..." {
		t.Fatalf("new streak retries=%d msg=%q", m.RetryCount(), m.Message())
	}
}

func TestBufferingMustBeContinuousAndWhilePlaying(t *testing.T) {
	m, clk := newTestMachine()
	m.Start("http://stream/1", "One")
	// Buffering during preparing does not start the stall timer.
	m.SetBuffering(true)
	clk.advance(5 * time.Second)
	requireEffects(t, m.Tick())
	m.OnPlaying()

	m.SetBuffering(true)
	clk.advance(10 * time.Second)
	requireEffects(t, m.Tick())
	m.SetBuffering(false)
	// Resuming playback resets the stall timer.
	clk.advance(10 * time.Second)
	requireEffects(t, m.Tick())
	if m.State() != StatePlaying {
		t.Fatalf("non-continuous buffering triggered retry: %s", m.State())
	}
	m.SetBuffering(true)
	clk.advance(StallTimeout - time.Second)
	requireEffects(t, m.Tick())
	clk.advance(time.Second)
	requireEffects(t, m.Tick(), EffectClose)
	if m.State() != StateRetrying || m.RetryCount() != 1 {
		t.Fatalf("continuous buffering did not trigger retry: %s %d", m.State(), m.RetryCount())
	}
}

func TestErrorsRetryThenBecomeFatal(t *testing.T) {
	m, clk := newTestMachine()
	m.Start("http://stream/1", "One")
	m.OnPlaying()

	for attempt := 1; attempt <= MaxRetries; attempt++ {
		requireEffects(t, m.OnError("decoder failed"), EffectClose)
		if m.State() != StateRetrying || m.RetryCount() != attempt {
			t.Fatalf("attempt %d: state=%s retries=%d", attempt, m.State(), m.RetryCount())
		}
		wantMsg := "Connection error. Retrying (" + string(rune('0'+attempt)) + "/3)..."
		if m.Message() != wantMsg {
			t.Fatalf("attempt %d message = %q, want %q", attempt, m.Message(), wantMsg)
		}
		clk.advance(RetryDelay)
		effects := m.Tick()
		requireEffects(t, effects, EffectOpen)
		if effects[0].Attempt != attempt {
			t.Fatalf("open attempt = %d, want %d", effects[0].Attempt, attempt)
		}
	}

	// The fourth failure exhausts the three automatic retries.
	requireEffects(t, m.OnError("decoder failed"), EffectClose)
	if m.State() != StateFatal {
		t.Fatalf("state = %s, want fatal", m.State())
	}
	if m.Message() != "decoder failed" || m.LastError() != "decoder failed" {
		t.Fatalf("fatal message = %q lastError = %q", m.Message(), m.LastError())
	}
	if m.ShouldKeepAwake() {
		t.Fatal("fatal after retries must release the wake lock")
	}
}

func TestRetryAttemptConnectTimeoutConsumesRetry(t *testing.T) {
	m, clk := newTestMachine()
	m.Start("http://stream/1", "One")
	requireEffects(t, m.OnError("boom"), EffectClose)
	clk.advance(RetryDelay)
	requireEffects(t, m.Tick(), EffectOpen)

	// The reconnect attempt never becomes ready.
	clk.advance(ConnectTimeout)
	requireEffects(t, m.Tick(), EffectClose)
	if m.State() != StateRetrying || m.RetryCount() != 2 {
		t.Fatalf("state=%s retries=%d", m.State(), m.RetryCount())
	}
	if m.Message() != "Connection error. Retrying (2/3)..." {
		t.Fatalf("message = %q", m.Message())
	}
	clk.advance(RetryDelay)
	effects := m.Tick()
	requireEffects(t, effects, EffectOpen)
	if effects[0].Attempt != 2 {
		t.Fatalf("attempt = %d, want 2", effects[0].Attempt)
	}
}

func TestStopCancelsEverything(t *testing.T) {
	m, clk := newTestMachine()
	m.Start("http://stream/1", "One")
	m.OnPlaying()
	requireEffects(t, m.Stop(), EffectClose)
	if m.State() != StateStopped || m.ShouldKeepAwake() {
		t.Fatalf("state=%s keep=%v", m.State(), m.ShouldKeepAwake())
	}
	clk.advance(time.Hour)
	requireEffects(t, m.Tick())
	requireEffects(t, m.OnError("ignored"))
	requireEffects(t, m.Stop())
}

func TestIdleMachineDoesNothing(t *testing.T) {
	m, clk := newTestMachine()
	clk.advance(time.Hour)
	requireEffects(t, m.Tick())
	requireEffects(t, m.OnError("ignored"))
	requireEffects(t, m.Stop())
	if m.State() != StateIdle || m.ShouldKeepAwake() || m.Active() {
		t.Fatalf("idle machine changed state: %s", m.State())
	}
}
