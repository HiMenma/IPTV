package app

import (
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"iptvplayer/internal/model"
	"iptvplayer/internal/player"
	"iptvplayer/internal/redact"
)

func (a *App) playChannel(ch model.Channel) {
	a.closeVideo()
	a.nowPlaying.Set(ch)
	a.page.Set(pagePlayer)
	a.historyRecorded = false
	a.pMsg.Set("")

	effects := a.machine.Start(ch.StreamURL, ch.Name)
	a.applyEffects(effects)
	a.syncPlayerState()
	a.syncWakeLock()
	a.startPlayerLoop()
}

func (a *App) startPlayerLoop() {
	a.playGen++
	gen := a.playGen
	a.schedulePoll(gen)
}

func (a *App) schedulePoll(gen int) {
	uiCtx := a.uiCtx
	if uiCtx == nil {
		return
	}
	uiCtx.After(250*time.Millisecond, func() {
		if gen != a.playGen || a.page.Peek() != pagePlayer {
			return
		}
		a.pollPlayback()
		a.schedulePoll(gen)
	})
}

// pollPlayback runs on the UI thread a few times a second while the player
// page is visible. It feeds the decoder's state into the watchdog and applies
// the effects the machine returns.
func (a *App) pollPlayback() {
	h := a.player.Peek()
	if h != nil {
		st := h.Status()
		if st.Err != "" {
			effects := a.machine.OnError(st.Err)
			a.applyEffects(effects)
		} else {
			// Ready means the first picture arrived; only then does the
			// connection timer stop and the stall watchdog arm.
			if st.Ready && st.Playing {
				a.machine.OnPlaying()
			}
			a.machine.SetBuffering(st.Buffering)
			effects := a.machine.Tick()
			a.applyEffects(effects)
		}
		a.pPlaying.Set(st.Playing)
		a.pBuffering.Set(st.Buffering)
	} else {
		a.pPlaying.Set(false)
		a.pBuffering.Set(false)
		effects := a.machine.Tick()
		a.applyEffects(effects)
	}

	a.syncPlayerState()
	if a.machine.State() == player.StatePlaying && !a.historyRecorded {
		a.historyRecorded = true
		a.recordWatched(a.nowPlaying.Peek())
	}
	a.syncWakeLock()
}

func (a *App) applyEffects(effects []player.Effect) {
	for _, effect := range effects {
		switch effect.Kind {
		case player.EffectClose:
			a.closeVideo()
		case player.EffectOpen:
			a.openVideo(effect.URL)
		}
	}
	a.syncPlayerState()
}

func (a *App) openVideo(url string) {
	a.closeVideo()
	openURL := url
	if a.relay != nil {
		openURL = a.relay.Wrap(url)
	}
	h, err := openVideoHandle(a, openURL)
	if err != nil {
		a.player.Set(nil)
		effects := a.machine.OnError(err.Error())
		a.applyEffects(effects)
		return
	}
	a.player.Set(h)
	a.pPlaying.Set(true)
	a.pBuffering.Set(false)
}

func (a *App) closeVideo() {
	h := a.player.Peek()
	if h != nil {
		h.Close()
		a.player.Set(nil)
	}
	a.pPlaying.Set(false)
	a.pBuffering.Set(false)
}

func (a *App) syncPlayerState() {
	st := int(a.machine.State())
	if a.pState.Peek() != st {
		a.pState.Set(st)
	}
	msg := a.machine.Message()
	if a.pMsg.Peek() != msg {
		a.pMsg.Set(msg)
	}
}

func (a *App) syncWakeLock() {
	need := a.page.Peek() == pagePlayer && a.machine.ShouldKeepAwake()
	if need && a.wakeRelease == nil {
		a.wakeRelease = mygo.Power.KeepAwake("Playing video in IPTV Player", true)
	} else if !need && a.wakeRelease != nil {
		a.releaseWakeLock()
	}
}

func (a *App) releaseWakeLock() {
	if a.wakeRelease != nil {
		release := a.wakeRelease
		a.wakeRelease = nil
		release()
	}
}

func (a *App) retryPlayback() {
	if a.machine.State() != player.StateFatal {
		return
	}
	a.historyRecorded = false
	a.pMsg.Set("")
	effects := a.machine.ManualRetry()
	a.applyEffects(effects)
	a.syncWakeLock()
	a.startPlayerLoop()
}

func (a *App) leavePlayer() {
	a.playGen++
	if a.machine.State() != player.StateIdle && a.machine.State() != player.StateStopped {
		effects := a.machine.Stop()
		a.applyEffects(effects)
	}
	a.closeVideo()
	a.releaseWakeLock()
	a.pState.Set(int(player.StateIdle))
	a.pMsg.Set("")
	a.nowPlaying.Set(model.Channel{})
	a.historyRecorded = false
	a.page.Set(pageHome)
}

func (a *App) recordWatched(ch model.Channel) {
	if ch.ID == "" {
		return
	}
	st := a.store
	ctx := a.dbCtx
	if st == nil || ctx == nil {
		return
	}
	uiCtx := a.uiCtx
	go func() {
		if err := st.RecordWatched(ctx, ch.ID); err != nil {
			return
		}
		history, err := st.ListHistory(ctx)
		if err != nil {
			return
		}
		uiCtx.Post(func() { a.history.Set(history) })
	}()
}

func playbackStateLabel(state player.State) string {
	switch state {
	case player.StatePreparing:
		return "Connecting…"
	case player.StatePlaying:
		return "Playing"
	case player.StateRetrying:
		return "Reconnecting…"
	case player.StateFatal:
		return "Error"
	}
	return ""
}

const (
	playerBG      = "#000000"
	playerFG      = "#EDEDF1"
	playerMuted   = "#B9B9C1"
	playerDim     = "#8B8B94"
	playerBorder  = "#333339"
	playerSpinner = "#C6C8CE"
	playerDanger  = "#F28B82"
)

func (a *App) playerView() {
	darkButton := s.Of(
		s.Background(s.RGBA(0, 0, 0, 0)), s.BorderWidth(1), s.BorderColor(s.Hex(playerBorder)),
		s.TextColor(s.Hex(playerFG)), s.Height(32), s.Radius(7), s.Padding(0, 10),
	)
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Hex(playerBG)), s.TextColor(s.Hex(playerFG)),
	).Children(func() {
		// The back bar lives outside the video stack, so it is never covered
		// by an overlay and stays clickable while connecting or after a fatal
		// error.
		ui.Row().Style(
			s.Width(s.Fill), s.Height(52), s.Padding(0, 12), s.Gap(8), s.Align(s.Center),
			s.Background(s.Hex(playerBG)), s.TextColor(s.Hex(playerFG)),
		).Children(func() {
			ui.Button("← Back").Style(
				s.Background(s.RGBA(0, 0, 0, 0)), s.BorderWidth(0),
				s.TextColor(s.Hex(playerFG)), s.Height(32), s.Padding(0, 8), s.Radius(7),
			).OnClick(a.leavePlayer)
			ui.Text(func() string {
				ch := a.nowPlaying.Get()
				if ch.Name == "" {
					return "Player"
				}
				return ch.Name
			}).Style(
				s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Hex(playerFG)),
				s.MaxLines(1), s.Ellipsis("…"), s.Grow(1),
			)
		})

		ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Background(s.Hex(playerBG))).Children(func() {
			ui.ZStack().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.DynamicOnFunc(func() videoHandle { return a.player.Get() }, func(h videoHandle) {
					if h == nil {
						return
					}
					h.View().Style(s.Width(s.Fill), s.Height(s.Fill))
				}, nil)

				ui.Show(func() bool { return a.pState.Get() == int(player.StatePreparing) }, func() {
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex(playerBG)),
						s.Gap(12), s.Align(s.Center), s.Justify(s.Center),
					).Children(func() {
						ui.Spinner().Style(s.FontSize(22), s.TextColor(s.Hex(playerSpinner)))
						ui.Text(func() string {
							return "Connecting to " + a.nowPlaying.Get().Name + "..."
						}).Style(
							s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Hex(playerFG)),
							s.TextAlign(s.Center), s.MaxLines(2), s.Ellipsis("…"),
						)
						ui.Button("Cancel").Style(
							s.Background(s.RGBA(0, 0, 0, 0)), s.BorderWidth(0),
							s.TextColor(s.Hex(playerMuted)), s.Height(32), s.Padding(0, 10),
						).OnClick(a.leavePlayer)
					})
				})

				ui.Show(func() bool { return a.pState.Get() == int(player.StateRetrying) }, func() {
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGBA(0, 0, 0, 0.62)),
						s.Gap(12), s.Align(s.Center), s.Justify(s.Center),
					).Children(func() {
						ui.Spinner().Style(s.FontSize(22), s.TextColor(s.Hex(playerSpinner)))
						ui.Text(func() string {
							msg := redact.Text(a.pMsg.Get())
							if msg == "" {
								return "Reconnecting..."
							}
							return msg
						}).Style(s.FontSize(13), s.TextColor(s.Hex(playerFG)), s.TextAlign(s.Center), s.MaxLines(3), s.Ellipsis("…"))
					})
				})

				ui.Show(func() bool { return a.pState.Get() == int(player.StateFatal) }, func() {
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGBA(0, 0, 0, 0.9)),
						s.Gap(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(32),
					).Children(func() {
						ui.Box().Style(
							s.Width(48), s.Height(48), s.Radius(12), s.BorderWidth(1),
							s.Background(s.RGBA(242, 139, 130, 0.14)), s.BorderColor(s.Hex(playerBorder)),
							s.Align(s.Center), s.Justify(s.Center),
						).Children(func() {
							ui.Icon(iconError).Style(s.FontSize(24), s.TextColor(s.Hex(playerDanger)))
						})
						ui.Box().Style(s.Height(16))
						ui.Text("Playback Error").Style(
							s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Hex(playerFG)),
						)
						ui.Box().Style(s.Height(8))
						ui.Text(func() string {
							msg := redact.Text(a.pMsg.Get())
							if msg == "" {
								msg = "Connection failed"
							}
							return msg
						}).Style(
							s.FontSize(13), s.TextColor(s.Hex(playerDim)), s.MaxLines(4),
							s.TextAlign(s.Center), s.MaxWidth(560), s.Ellipsis("…"),
						)
						ui.Box().Style(s.Height(24))
						ui.PrimaryButton("Retry Playback").Style(
							s.Width(200), s.Height(40), s.Radius(7),
							s.Background(s.Hex("#C6C8CE")), s.TextColor(s.Hex("#17181B")),
						).OnClick(a.retryPlayback)
						ui.Box().Style(s.Height(8))
						ui.Button("Back to List").Style(
							s.Width(200), s.Height(40), s.Radius(7),
							s.Background(s.RGBA(0, 0, 0, 0)), s.BorderWidth(1),
							s.BorderColor(s.Hex(playerBorder)), s.TextColor(s.Hex(playerFG)),
						).OnClick(a.leavePlayer)
					})
				})

				// A small spinner while the stream rebuffers mid-playback; the
				// watchdog reconnects automatically after 15 seconds of this.
				ui.Show(func() bool {
					if a.pState.Get() != int(player.StatePlaying) {
						return false
					}
					return a.pBuffering.Get()
				}, func() {
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGBA(0, 0, 0, 0.25)),
						s.Align(s.Center), s.Justify(s.Center),
					).Children(func() {
						ui.Spinner().Style(s.FontSize(20), s.TextColor(s.Hex(playerSpinner)))
					})
				})
			})
		})

		ui.Show(func() bool {
			return a.pState.Get() == int(player.StatePlaying) && a.player.Get() != nil
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Background(s.Hex(playerBG))).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Hex(playerBorder)))
				ui.Row().Style(
					s.Width(s.Fill), s.Padding(8, 12), s.Gap(10), s.Align(s.Center),
					s.Background(s.Hex(playerBG)), s.TextColor(s.Hex(playerFG)),
				).Children(func() {
					ui.Button(func() string {
						if a.pPlaying.Get() {
							return "Pause"
						}
						return "Play"
					}).Style(darkButton).OnClick(func() {
						h := a.player.Get()
						if h == nil {
							return
						}
						if a.pPlaying.Peek() {
							h.Pause()
							a.pPlaying.Set(false)
						} else {
							h.Play()
							a.pPlaying.Set(true)
						}
					})
					ui.Spacer().Style(s.Grow(1))
					ui.Text(func() string {
						ch := a.nowPlaying.Get()
						if ch.Category != "" {
							return ch.Category
						}
						return ""
					}).Style(s.FontSize(11.5), s.TextColor(s.Hex(playerDim)))
				})
			})
		})
	})
}
