package app

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"iptvplayer/internal/model"
)

// view is the window's view function. MyGo runs it once per window; signals
// drive everything that changes afterwards.
func (a *App) view() {
	if a.initErr != "" {
		a.errorView()
		return
	}
	a.uiCtx = ui.Current()
	a.applyWindowTheme(a.themePref.Peek())
	if !a.bootScheduled {
		a.bootScheduled = true
		ctx := a.uiCtx
		ctx.After(10*time.Millisecond, func() { a.boot() })
	}

	ui.Box().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Background), s.TextColor(s.Palette.Text),
		s.FontSize(13), s.LineHeight(1.45),
	).Children(func() {
		// The filtered channel list is derived from the loaded channels, the
		// search query, the category filter and the favorites filter. The
		// compute step only reads signals; the apply step writes the list.
		ui.WatchFunc(a.computeFiltered, func(v, _ []model.Channel) {
			a.filtered.Set(v)
		}, func(x, y []model.Channel) bool { return slices.Equal(x, y) })

		ui.Show(func() bool { return a.page.Get() == pagePlayer }, func() {
			a.playerView()
		}, func() {
			a.shellView()
		})

		a.dialogs()
	})
}

func (a *App) computeFiltered() []model.Channel {
	chans := a.channels.Get()
	q := a.query.Get()
	q = lowerTrim(q)
	cat := a.category.Get()
	favOnly := a.favOnly.Get()
	out := make([]model.Channel, 0, len(chans))
	for _, ch := range chans {
		if cat != allCategories && ch.Category != cat {
			continue
		}
		if favOnly && !a.favSet.Has(ch.ID) {
			continue
		}
		if q != "" && !containsFold(ch.Name, q) {
			continue
		}
		out = append(out, ch)
	}
	return out
}

func (a *App) shellView() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		a.sidebar()
		ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border))
		ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			ui.Show(func() bool { return a.tab.Get() == tabPlaylists }, func() { a.playlistsTab() })
			ui.Show(func() bool { return a.tab.Get() == tabFavorites }, func() { a.favoritesTab() })
			ui.Show(func() bool { return a.tab.Get() == tabHistory }, func() { a.historyTab() })
		})
	})
}

func (a *App) sidebar() {
	ui.Column().Style(
		s.Width(196), s.Height(s.Fill), s.Padding(8),
		s.Background(s.Palette.Background),
	).Children(func() {
		// Brand: a 28px primary tile with the TV glyph, next to "IPTV".
		ui.Row().Style(s.Padding(8, 4, 8, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Box().Style(
				s.Width(28), s.Height(28), s.Radius(7), s.Background(s.Palette.Accent),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Icon(iconTV).Style(s.FontSize(18), s.TextColor(s.Palette.AccentText))
			})
			ui.Text("IPTV").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		})
		ui.Text("LIBRARY").Style(
			s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.Padding(8, 0),
		)
		ui.Box().Style(s.Height(4))

		a.navItem(tabPlaylists, "Playlists", iconTV)
		a.navItem(tabFavorites, "Favorites", iconHeart)
		a.navItem(tabHistory, "History", iconHistory)

		ui.Spacer().Style(s.Grow(1))
		ui.Divider()
		ui.Box().Style(s.Height(8))
		ui.Button("Playback headers").Style(s.Width(s.Fill)).Tooltip(func() string {
			return a.headersSummary()
		}).OnClick(a.openHeadersDialog)
		ui.Text(func() string {
			return a.userAgent.Get()
		}).Style(
			s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.Ellipsis("…"),
			s.Padding(4, 2),
		).Tooltip(func() string { return a.headersSummary() })
	})
}

func (a *App) navItem(tab, label string, icon *ui.SVG) {
	selected := func() bool { return a.tab.Get() == tab }
	ui.Row().Style(
		s.Width(s.Fill), s.Height(40), s.Padding(0, 10), s.Radius(7), s.Gap(8), s.Align(s.Center),
		s.Cursor(s.CursorPointer), s.BorderWidth(1),
		s.BorderColor(func() s.Color {
			if !selected() {
				return s.RGBA(0, 0, 0, 0)
			}
			p := a.pal()
			if !p.Dark {
				return p.CardEdge.Alpha(0.7)
			}
			return p.Foreground.Alpha(0.08)
		}),
		s.Background(func() s.Color {
			if selected() {
				return a.pal().Card
			}
			return s.RGBA(0, 0, 0, 0)
		}),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Label(label).OnClick(func() { a.setTab(tab) }).Children(func() {
		ui.Icon(icon).Style(s.FontSize(17), s.TextColor(func() s.Color {
			if selected() {
				return a.pal().Foreground
			}
			return a.pal().RowForeground
		}))
		ui.Text(label).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(func() s.Color {
			if selected() {
				return a.pal().Foreground
			}
			return a.pal().RowForeground
		}))
	})
}

func (a *App) setTab(tab string) {
	a.tab.Set(tab)
	if tab != tabPlaylists {
		a.selectionMode.Set(false)
		a.selectedSet.Clear()
	}
}

// emptyState renders the legacy AlmaEmptyState: a framed icon tile, a title,
// an optional message and an optional primary action.
func (a *App) emptyState(icon *ui.SVG, title, message, actionLabel string, onAction func(), isError bool) {
	ui.Column().Style(
		s.Width(s.Fill), s.Grow(1), s.Padding(24), s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(420), s.Align(s.Center)).Children(func() {
			ui.Box().Style(
				s.Width(48), s.Height(48), s.Radius(12), s.BorderWidth(1),
				s.BorderColor(s.Palette.Border), s.Align(s.Center), s.Justify(s.Center),
				s.Background(func() s.Color {
					if isError {
						return a.pal().Destructive.Alpha(0.10)
					}
					return a.pal().Secondary
				}),
			).Children(func() {
				ui.Icon(icon).Style(s.FontSize(24), s.TextColor(func() s.Color {
					if isError {
						return a.pal().Destructive
					}
					return a.pal().RowForeground
				}))
			})
			ui.Box().Style(s.Height(12))
			ui.Text(title).Style(
				s.FontSize(13), s.FontWeight(s.Medium), s.TextAlign(s.Center),
				s.TextColor(func() s.Color {
					if isError {
						return a.pal().Destructive
					}
					return a.pal().Foreground
				}),
			)
			if message != "" {
				ui.Box().Style(s.Height(8))
				ui.Text(message).Style(
					s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center),
					s.MaxLines(4), s.Ellipsis("…"),
				)
			}
			if actionLabel != "" && onAction != nil {
				ui.Box().Style(s.Height(16))
				ui.PrimaryButton(actionLabel).OnClick(onAction)
			}
		})
	})
}

func (a *App) dialogs() {
	a.configFormDialog()
	a.headersDialog()
	ui.AlertDialog(a.deleteOpen, "Delete playlist", a.deleteMessage,
		ui.AlertButton{Label: "Cancel", OnClick: func() { a.deleteOpen.Set(false) }},
		ui.AlertButton{Label: "Delete", Destructive: true, OnClick: a.confirmDelete},
	)
}
