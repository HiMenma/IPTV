//go:build android || ios

package app

import (
	"errors"
	"time"

	"github.com/egoist/mygo/plugins/videoplayer"
	"github.com/egoist/mygo/ui"
)

// mobileVideoHandle wraps plugins/videoplayer: AVPlayer on iOS and MediaPlayer
// on Android. ui/video's engine does not support Android and its iOS build
// has no mobile playback path, so phones use MyGo's mobile plugin instead.
type mobileVideoHandle struct {
	p        *videoplayer.Player
	wantPlay bool
	lastPos  time.Duration
	lastMove time.Time
}

func openVideoHandle(a *App, openURL string) (videoHandle, error) {
	if a.win == nil {
		return nil, errors.New("video: window is not ready")
	}
	p, err := videoplayer.New(a.win, openURL, videoplayer.Options{AutoPlay: true})
	if err != nil {
		return nil, err
	}
	p.SetVolume(1)
	return &mobileVideoHandle{p: p, wantPlay: true, lastMove: time.Now()}, nil
}

func (h *mobileVideoHandle) Play() {
	h.wantPlay = true
	h.lastMove = time.Now()
	h.p.Play()
}

func (h *mobileVideoHandle) Pause() {
	h.wantPlay = false
	h.p.Pause()
}

func (h *mobileVideoHandle) Close() {
	h.p.Destroy()
}

func (h *mobileVideoHandle) Status() videoStatus {
	st := h.p.State()
	vs, lastPos, lastMove := mobileStatus(mobileState{
		Ready:    st.Ready,
		Playing:  st.Playing,
		Ended:    st.Ended,
		Position: st.Position,
		Error:    st.Error,
	}, h.wantPlay, h.lastPos, h.lastMove, time.Now())
	h.lastPos, h.lastMove = lastPos, lastMove
	return vs
}

func (h *mobileVideoHandle) View() ui.Element {
	return ui.WebView(h.p)
}
