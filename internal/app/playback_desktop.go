//go:build !android && !ios

package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
)

// desktopVideoHandle wraps ui.VideoPlayer, the desktop and browser engine.
type desktopVideoHandle struct {
	p *ui.VideoPlayer
}

func openVideoHandle(_ *App, openURL string) (videoHandle, error) {
	p, err := video.OpenURL(openURL)
	if err != nil {
		return nil, err
	}
	p.SetVolume(1)
	p.Play()
	return &desktopVideoHandle{p: p}, nil
}

func (h *desktopVideoHandle) Play()  { h.p.Play() }
func (h *desktopVideoHandle) Pause() { h.p.Pause() }
func (h *desktopVideoHandle) Close() { h.p.Close() }

func (h *desktopVideoHandle) Status() videoStatus {
	vs := videoStatus{
		Ready:     h.p.Ready(),
		Playing:   h.p.Playing(),
		Buffering: h.p.Buffering(),
	}
	if err := h.p.Err(); err != nil {
		vs.Err = err.Error()
	}
	return vs
}

func (h *desktopVideoHandle) View() ui.Element {
	return ui.Video(h.p).Fit(ui.Contain).Element
}
