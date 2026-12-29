package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// videoStatus is the engine state the playback watchdog polls.
type videoStatus struct {
	// Err is a non-empty playback error message from the engine.
	Err string
	// Ready reports the stream produced its first picture (or prepared).
	Ready bool
	// Playing reports the engine is actively playing.
	Playing bool
	// Buffering reports the engine waits for data while it should play.
	Buffering bool
}

// videoHandle is an open playback session. Desktop wraps ui.VideoPlayer
// (ui/video); Android and iOS wrap plugins/videoplayer (MediaPlayer and
// AVPlayer), which is MyGo's player for phones and tablets.
type videoHandle interface {
	Play()
	Pause()
	Close()
	Status() videoStatus
	View() ui.Element
}

// mobileStallGrace is how long a mobile stream's position may stay still
// before it counts as buffering. videoplayer.State has no buffering flag:
// a stalled stream keeps Ready true while Position stops advancing.
const mobileStallGrace = 2 * time.Second

// mobileState is the subset of videoplayer.State the watchdog uses. Keeping
// it a plain struct lets the mapping be unit-tested on every platform.
type mobileState struct {
	Ready    bool
	Playing  bool
	Ended    bool
	Position time.Duration
	Error    string
}

// mobileStatus maps a mobile player state to the watchdog's videoStatus and
// advances the position-progress tracker.
func mobileStatus(st mobileState, wantPlay bool, lastPos time.Duration, lastMove, now time.Time) (videoStatus, time.Duration, time.Time) {
	vs := videoStatus{
		Err:     st.Error,
		Ready:   st.Ready,
		Playing: st.Playing && !st.Ended && st.Error == "",
	}
	if vs.Err != "" {
		return vs, lastPos, lastMove
	}
	if !wantPlay || !st.Ready || st.Ended {
		return vs, lastPos, now
	}
	if st.Position != lastPos {
		lastPos, lastMove = st.Position, now
	}
	if now.Sub(lastMove) >= mobileStallGrace {
		vs.Buffering = true
	}
	return vs, lastPos, lastMove
}
