package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"

	"iptvplayer/internal/m3u"
	"iptvplayer/internal/model"
	"iptvplayer/internal/redact"
)

func lowerTrim(v string) string {
	return strings.ToLower(strings.TrimSpace(v))
}

func containsFold(haystack, loweredQuery string) bool {
	return loweredQuery == "" || strings.Contains(strings.ToLower(haystack), loweredQuery)
}

// playlistsTab shows the channel browser once a playlist is selected and the
// playlist manager otherwise. The condition is a bound function so selecting
// a playlist switches the panel without rebuilding the whole shell.
func (a *App) playlistsTab() {
	ui.Show(func() bool {
		id := a.selectedConfigID.Get()
		if id == "" {
			return false
		}
		for _, cfg := range a.configs.Get() {
			if cfg.ID == id {
				return true
			}
		}
		return false
	}, func() {
		a.channelsPanel()
	}, func() {
		a.configsListPanel()
	})
}

// backToPlaylists deselects the current playlist and returns to the manager.
func (a *App) backToPlaylists() {
	a.selectedConfigID.Set("")
	a.loadSeq++
	a.channels.Set([]model.Channel{})
	a.filtered.Set([]model.Channel{})
	a.categories.Set([]string{allCategories})
	a.category.Set(allCategories)
	a.query.Set("")
	a.favOnly.Set(false)
	a.selectionMode.Set(false)
	a.selectedSet.Clear()
	a.loading.Set(false)
	a.loadError.Set("")
}

func (a *App) channelsPanel() {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background),
	).Children(func() {
		cfg, ok := a.selectedConfig()
		if !ok {
			a.emptyState(iconTVOff, "No playlist selected",
				"Choose a playlist from the Playlists tab, or add a new one.", "", nil, false)
			return
		}

		a.channelsHeader()

		ui.Show(func() bool { return !a.selectionMode.Get() }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16, 12, 16, 8), s.Gap(8)).Children(func() {
				ui.SearchField(a.query).Placeholder("Search channels...").Style(
					s.Width(s.Fill), s.Background(s.Palette.SurfaceHover),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(7),
				)
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(func() string {
						shown := len(a.filtered.Get())
						total := len(a.channels.Get())
						if shown == total {
							return fmt.Sprintf("%d channels", total)
						}
						return fmt.Sprintf("%d of %d channels", shown, total)
					}).Style(
						s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.Grow(1),
						s.MaxLines(1), s.Ellipsis("…"),
					)
					a.chip("Favorites", func() bool { return a.favOnly.Get() }, func() {
						a.favOnly.Set(!a.favOnly.Peek())
					})
					a.chip("Select", func() bool { return false }, func() {
						a.selectionMode.Set(true)
					})
				})
				ui.Show(func() bool { return len(a.categories.Get()) > 1 }, func() {
					ui.Row().Style(
						s.Width(s.Fill), s.Height(34), s.Gap(4), s.Align(s.Center),
						s.Overflow(s.ScrollX), s.NoWrap(true),
					).Children(func() {
						ui.For(a.categories, func(cat string) string { return cat }, func(cat string) {
							label := cat
							if cat == allCategories {
								label = "All"
							}
							a.chip(label, func() bool { return a.category.Get() == cat }, func() {
								if cat == allCategories || a.category.Peek() == cat {
									a.category.Set(allCategories)
								} else {
									a.category.Set(cat)
								}
							})
						})
					})
				})
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))

		ui.Show(func() bool { return a.loadError.Get() != "" }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Background(s.Palette.SurfaceHover)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(a.loadError).Style(
						s.TextColor(s.Palette.Danger), s.FontSize(11.5), s.MaxLines(2), s.Ellipsis("…"), s.Grow(1),
					)
					ui.Button("Retry").OnClick(func() { a.loadChannels(cfg, true) })
				})
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
			})
		})

		ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Show(func() bool {
				return a.loading.Get() && len(a.filtered.Get()) == 0
			}, func() {
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Spinner().Style(s.FontSize(20), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.Show(func() bool {
				return !a.loading.Get() && len(a.filtered.Get()) == 0
			}, func() {
				if len(a.channels.Peek()) == 0 && a.loadError.Peek() == "" {
					a.emptyState(iconTVOff, "No channels in this playlist", "", "", nil, false)
				} else {
					a.emptyState(iconSearchOff, "No channels match these filters", "",
						"Clear search", a.clearFilters, false)
				}
			})
			ui.Show(func() bool { return len(a.filtered.Get()) > 0 }, func() {
				ui.Show(func() bool { return a.viewMode.Get() == "grid" }, func() {
					ui.GridView(a.filtered, func(ch model.Channel) string { return ch.ID }, func(ch model.Channel, r ui.ListRow) {
						a.channelCard(ch)
					}).CellSize(150, 208).ItemLabel(func(ch model.Channel) string { return ch.Name }).
						Style(s.Grow(1), s.Width(s.Fill), s.Padding(16))
				}, func() {
					ui.List(a.filtered, func(ch model.Channel) string { return ch.ID }, func(ch model.Channel, r ui.ListRow) {
						a.channelRow(ch)
					}).RowHeight(62).RowLabel(func(ch model.Channel) string { return ch.Name }).
						RowStyle(s.Padding(0, 12, 4, 4)).Style(s.Grow(1), s.Width(s.Fill))
				})
			})
		})
	})
}

func (a *App) channelsHeader() {
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(52), s.Padding(0, 12), s.Align(s.Center), s.Gap(8),
			s.Background(s.Palette.Background),
		).Children(func() {
			ui.Show(func() bool { return a.selectionMode.Get() }, func() {
				a.iconButton(iconClose, "Done", a.exitSelectionMode)
			}, func() {
				a.iconButton(iconBack, "All playlists", a.backToPlaylists)
			})
			ui.Text(func() string {
				if a.selectionMode.Get() {
					return fmt.Sprintf("%d Selected", a.selectedSet.Len())
				}
				a.configs.Get()
				if cfg, ok := a.selectedConfig(); ok {
					return cfg.Name
				}
				return ""
			}).Style(
				s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text),
				s.MaxLines(1), s.Ellipsis("…"), s.Grow(1),
			)
			ui.Show(func() bool { return a.selectionMode.Get() }, func() {
				a.iconButton(iconCheck, "Select all", a.toggleSelectAll)
				a.iconButton(iconDownload, "Export to M3U", a.exportSelected)
			}, func() {
				a.iconButtonFunc(func() *ui.SVG {
					if a.viewMode.Get() == "grid" {
						return iconList
					}
					return iconGrid
				}, func() string {
					if a.viewMode.Get() == "grid" {
						return "List View"
					}
					return "Grid View"
				}, func() {
					if a.viewMode.Peek() == "grid" {
						a.viewMode.Set("list")
					} else {
						a.viewMode.Set("grid")
					}
				})
				a.iconButton(iconRefresh, "Reload channels", func() {
					if cfg, ok := a.selectedConfig(); ok {
						a.loadChannels(cfg, true)
					}
				})
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
	})
}

func (a *App) clearFilters() {
	a.query.Set("")
	a.category.Set(allCategories)
	a.favOnly.Set(false)
}

func (a *App) toggleSelectAll() {
	chans := a.filtered.Peek()
	if a.selectedSet.Len() == len(chans) {
		a.selectedSet.Clear()
		return
	}
	a.selectedSet.Clear()
	for _, ch := range chans {
		a.selectedSet.Add(ch.ID)
	}
}

func (a *App) exitSelectionMode() {
	a.selectionMode.Set(false)
	a.selectedSet.Clear()
}

func (a *App) activateChannel(ch model.Channel) {
	if a.selectionMode.Peek() {
		if a.selectedSet.Has(ch.ID) {
			a.selectedSet.Delete(ch.ID)
		} else {
			a.selectedSet.Add(ch.ID)
		}
		return
	}
	a.playChannel(ch)
}

func (a *App) channelRow(ch model.Channel) {
	id := ch.ID
	selected := func() bool { return a.selectionMode.Get() && a.selectedSet.Has(id) }
	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Padding(8), s.Gap(12), s.Align(s.Center), s.Radius(7),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color {
			p := a.pal()
			if selected() {
				return p.Primary.Alpha(0.42)
			}
			return p.Border
		}),
		s.Background(func() s.Color {
			if selected() {
				return a.pal().Sel
			}
			return a.pal().Card
		}),
		a.cardShadowAttr(),
	).OnClick(func() { a.activateChannel(ch) }).Children(func() {
		a.channelLogo(ch, 42)
		ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
			ui.Text(ch.Name).Style(
				s.FontSize(13),
				s.FontWeight(func() s.Weight {
					if selected() {
						return s.Medium
					}
					return s.Regular
				}),
				s.TextColor(s.Palette.Text), s.MaxLines(1), s.Ellipsis("…"),
			)
			if ch.Category != "" {
				ui.Text(ch.Category).Style(
					s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.Ellipsis("…"),
				)
			}
		})
		if selected() {
			ui.Box().Style(s.Width(32), s.Height(32), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(iconCheck).Style(s.FontSize(18), s.TextColor(s.Palette.Accent))
			})
		} else {
			a.favoriteIconButton(ch)
		}
	})
}

func (a *App) favoriteIconButton(ch model.Channel) {
	id := ch.ID
	fav := func() bool { return a.favSet.Has(id) }
	ui.Row().Style(
		s.Width(32), s.Height(32), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Label(func() string {
		if fav() {
			return "Unfavorite " + ch.Name
		}
		return "Favorite " + ch.Name
	}).Tooltip(func() string {
		if fav() {
			return "Remove from favorites"
		}
		return "Add to favorites"
	}).OnClick(func() { a.toggleFavorite(ch) }).Children(func() {
		ui.Icon(func() *ui.SVG {
			if fav() {
				return iconHeartFilled
			}
			return iconHeart
		}).Style(s.FontSize(18), s.TextColor(func() s.Color {
			if fav() {
				return a.pal().Primary
			}
			return a.pal().MutedForeground
		}))
	})
}

func (a *App) channelCard(ch model.Channel) {
	id := ch.ID
	selected := func() bool { return a.selectionMode.Get() && a.selectedSet.Has(id) }
	ui.ZStack().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Radius(12),
			s.BorderWidth(1),
			s.BorderColor(func() s.Color {
				p := a.pal()
				if selected() {
					return p.Primary.Alpha(0.55)
				}
				return p.Border
			}),
			s.Background(func() s.Color {
				if selected() {
					return a.pal().Sel
				}
				return a.pal().Card
			}),
			a.cardShadowAttr(),
		).OnClick(func() { a.activateChannel(ch) }).Children(func() {
			ui.Box().Style(
				s.Width(s.Fill), s.Height(104), s.Background(s.Palette.SurfaceHover),
				s.Align(s.Center), s.Justify(s.Center), s.Radius(11),
			).Children(func() {
				if strings.TrimSpace(ch.LogoURL) != "" {
					netimage.Image(ch.LogoURL, netimage.Options{MaxSide: 200, Fit: ui.Contain}).Style(
						s.Width(120), s.Height(80),
					)
					return
				}
				ui.Icon(iconTV).Style(s.FontSize(30), s.TextColor(s.Palette.TextMuted))
			})
			ui.Column().Style(
				s.Width(s.Fill), s.Height(104), s.Padding(8), s.Gap(2),
				s.Justify(s.Center), s.Align(s.Start),
			).Children(func() {
				ui.Text(ch.Name).Style(
					s.FontSize(13), s.TextColor(s.Palette.Text), s.MaxLines(2), s.Ellipsis("…"),
				)
				if ch.Category != "" {
					ui.Text(ch.Category).Style(
						s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.Ellipsis("…"),
					)
				}
			})
		})
		// Favorite button floats in the top-right corner of the card.
		ui.Row().Style(
			s.Position(s.Absolute), s.Top(4), s.Right(4),
			s.Width(32), s.Height(32), s.Radius(10), s.BorderWidth(1),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		).Label(func() string {
			if a.favSet.Has(id) {
				return "Unfavorite " + ch.Name
			}
			return "Favorite " + ch.Name
		}).Tooltip("Toggle favorite").OnClick(func() { a.toggleFavorite(ch) }).Children(func() {
			ui.Icon(func() *ui.SVG {
				if a.favSet.Has(id) {
					return iconHeartFilled
				}
				return iconHeart
			}).Style(s.FontSize(17), s.TextColor(func() s.Color {
				if a.favSet.Has(id) {
					return a.pal().Primary
				}
				return a.pal().MutedForeground
			}))
		})
		if selected() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(8), s.Left(8),
				s.Width(22), s.Height(22), s.Radius(7),
				s.Background(s.Palette.Accent), s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Icon(iconCheck).Style(s.FontSize(14), s.TextColor(s.Palette.AccentText))
			})
		}
	})
}

func (a *App) channelLogo(ch model.Channel, size float32) {
	ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(7),
		s.Background(s.Palette.SurfaceHover), s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		if strings.TrimSpace(ch.LogoURL) != "" {
			netimage.Image(ch.LogoURL, netimage.Options{MaxSide: int(size * 2), Fit: ui.Contain}).Style(
				s.Width(size), s.Height(size), s.Radius(7),
			)
			return
		}
		ui.Icon(iconTV).Style(s.FontSize(size*0.48), s.TextColor(s.Palette.TextMuted))
	})
}

func (a *App) toggleFavorite(ch model.Channel) {
	on := !a.favSet.Has(ch.ID)
	if on {
		a.favSet.Add(ch.ID)
	} else {
		a.favSet.Delete(ch.ID)
	}
	st := a.store
	ctx := a.dbCtx
	uiCtx := a.uiCtx
	go func() {
		var err error
		if on {
			err = st.AddFavorite(ctx, ch.ID)
		} else {
			err = st.RemoveFavorite(ctx, ch.ID)
		}
		if err != nil {
			uiCtx.Post(func() { a.toast("Failed to update favorite: " + redact.Text(err.Error())) })
		}
		favs, ferr := st.ListFavoriteChannels(ctx)
		ids, ierr := st.FavoriteIDs(ctx)
		uiCtx.Post(func() {
			if ferr == nil {
				a.favorites.Set(favs)
			}
			if ierr == nil {
				syncFavSet(a.favSet, ids)
			}
		})
	}()
}

func (a *App) exportSelected() {
	selected := make([]model.Channel, 0, a.selectedSet.Len())
	for _, ch := range a.channels.Peek() {
		if a.selectedSet.Has(ch.ID) {
			selected = append(selected, ch)
		}
	}
	if len(selected) == 0 {
		a.toast("Select at least one channel to export.")
		return
	}
	content := m3u.Export(selected)
	uiCtx := a.uiCtx
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       "Export M3U playlist",
			DefaultPath: "playlist.m3u",
			Filters:     []mygo.FileFilter{{Name: "M3U playlists", Extensions: []string{"m3u"}}},
		})
		if err != nil {
			uiCtx.Post(func() { a.toast("Export failed: " + redact.Text(err.Error())) })
			return
		}
		if path == "" {
			uiCtx.Post(func() {
				uiCtx.WriteClipboard(content)
				a.toast(fmt.Sprintf("Copied %d channels to clipboard", len(selected)))
			})
			return
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			uiCtx.Post(func() { a.toast("Export failed: " + redact.Text(err.Error())) })
			return
		}
		uiCtx.Post(func() {
			uiCtx.WriteClipboard(content)
			a.toast(fmt.Sprintf("Exported %d channels to %s", len(selected), filepath.Base(path)))
		})
	}()
}

func (a *App) favoritesTab() {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background),
	).Children(func() {
		a.pageHeader("Favorites", func() {
			a.iconButton(iconRefresh, "Refresh", a.reloadDerived)
		})
		ui.Show(func() bool { return len(a.favorites.Get()) == 0 }, func() {
			a.emptyState(iconHeart, "No favorites yet", "Mark channels as favorites to see them here",
				"Browse playlists", func() { a.setTab(tabPlaylists) }, false)
		})
		ui.Show(func() bool { return len(a.favorites.Get()) > 0 }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MaxWidth(960), s.Grow(1)).Children(func() {
					ui.List(a.favorites, func(ch model.Channel) string { return ch.ID }, func(ch model.Channel, r ui.ListRow) {
						a.favoriteRow(ch)
					}).RowHeight(64).RowLabel(func(ch model.Channel) string { return ch.Name }).
						RowStyle(s.Padding(0, 12, 4, 12)).Style(s.Grow(1), s.Width(s.Fill))
				})
			})
		})
	})
}

func (a *App) favoriteRow(ch model.Channel) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Padding(8), s.Gap(12), s.Align(s.Center), s.Radius(12),
		s.BorderWidth(1), s.Background(s.Palette.Surface),
		s.BorderColor(func() s.Color {
			p := a.pal()
			if !p.Dark {
				return p.Border
			}
			return p.CardEdge
		}),
		a.cardShadowAttr(),
	).OnClick(func() { a.playChannel(ch) }).Children(func() {
		a.channelLogo(ch, 42)
		ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
			ui.Text(ch.Name).Style(
				s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text),
				s.MaxLines(1), s.Ellipsis("…"),
			)
			if ch.Category != "" {
				ui.Text(ch.Category).Style(
					s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.Ellipsis("…"),
				)
			}
		})
		a.favoriteIconButton(ch)
		a.iconButton(iconPlay, "Play "+ch.Name, func() { a.playChannel(ch) })
	})
}

func (a *App) historyTab() {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background),
	).Children(func() {
		a.pageHeader("History", func() {
			a.iconButton(iconRefresh, "Refresh", a.reloadDerived)
			ui.Show(func() bool { return len(a.history.Get()) > 0 }, func() {
				a.iconButton(iconTrash, "Clear history", a.confirmClearHistory)
			})
		})
		ui.Show(func() bool { return len(a.history.Get()) == 0 }, func() {
			a.emptyState(iconHistory, "No history yet", "Channels you watch will appear here",
				"Browse playlists", func() { a.setTab(tabPlaylists) }, false)
		})
		ui.Show(func() bool { return len(a.history.Get()) > 0 }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MaxWidth(960), s.Grow(1)).Children(func() {
					ui.List(a.history, func(e model.HistoryEntry) string { return e.Channel.ID }, func(entry model.HistoryEntry, r ui.ListRow) {
						a.historyRow(entry)
					}).RowHeight(70).RowLabel(func(e model.HistoryEntry) string { return e.Channel.Name }).
						RowStyle(s.Padding(0, 12, 4, 12)).Style(s.Grow(1), s.Width(s.Fill))
				})
			})
		})
	})
}

func (a *App) historyRow(entry model.HistoryEntry) {
	ch := entry.Channel
	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Padding(8, 12), s.Gap(12), s.Align(s.Center), s.Radius(12),
		s.BorderWidth(1), s.Background(s.Palette.Surface),
		s.BorderColor(func() s.Color {
			p := a.pal()
			if !p.Dark {
				return p.Border
			}
			return p.CardEdge
		}),
		a.cardShadowAttr(),
	).OnClick(func() { a.playChannel(ch) }).Children(func() {
		a.channelLogo(ch, 44)
		ui.Column().Style(s.Grow(1), s.Gap(0)).Children(func() {
			ui.Text(ch.Name).Style(
				s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text),
				s.MaxLines(1), s.Ellipsis("…"),
			)
			if ch.Category != "" {
				ui.Text(ch.Category).Style(
					s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.Ellipsis("…"),
				)
			}
			ui.Text(model.FormatRelativeTime(entry.WatchedAt, time.Now())).Style(
				s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.Ellipsis("…"),
			)
		})
		a.iconButtonColored(iconPlay, "Play "+ch.Name, func() s.Color { return a.pal().Primary }, func() {
			a.playChannel(ch)
		})
	})
}

func (a *App) confirmClearHistory() {
	uiCtx := a.uiCtx
	st := a.store
	ctx := a.dbCtx
	go func() {
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Type:               mygo.MessageWarning,
			Title:              "Clear history",
			Message:            "Are you sure you want to clear all browse history?",
			Buttons:            []string{"Cancel", "Clear"},
			CancelButton:       0,
			DestructiveButtons: []int{1},
		})
		if err != nil {
			uiCtx.Post(func() { a.toast("Unable to show confirmation: " + redact.Text(err.Error())) })
			return
		}
		if result.Button != 1 {
			return
		}
		if err := st.ClearHistory(ctx); err != nil {
			uiCtx.Post(func() { a.toast("Failed to clear history: " + redact.Text(err.Error())) })
			return
		}
		uiCtx.Post(func() {
			a.history.Set([]model.HistoryEntry{})
			a.toast("History cleared")
		})
	}()
}
