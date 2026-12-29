package app

import (
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"iptvplayer/internal/model"
	"iptvplayer/internal/redact"
)

func configStatusLine(cfg model.Configuration) string {
	parts := []string{cfg.Type.Label()}
	if cfg.LastRefreshed != "" {
		parts = append(parts, "Updated "+model.FormatRelativeTime(cfg.LastRefreshed, time.Now()))
	} else {
		parts = append(parts, "Not loaded yet")
	}
	if cfg.AccountStatus != "" {
		parts = append(parts, cfg.AccountStatus)
	}
	if cfg.ExpirationDate != "" {
		parts = append(parts, "Expires "+model.FormatDate(cfg.ExpirationDate))
	}
	return strings.Join(parts, " · ")
}

func (a *App) themeMenu() ui.Element {
	return ui.MenuButton("Theme", func(m *ui.Menu) {
		options := []struct{ key, label string }{
			{themeSystem, "System default"},
			{themeLight, "Light mode"},
			{themeDark, "Dark mode"},
			{themeSoftDark, "Soft dark"},
		}
		for _, opt := range options {
			opt := opt
			m.Item(opt.label).Checked(a.themePref.Peek() == opt.key).OnClick(func() {
				a.setTheme(opt.key)
			})
		}
	}).Tooltip("Theme mode").Style(s.Height(32))
}

func (a *App) configsListPanel() {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background),
	).Children(func() {
		a.pageHeader("My Playlists", func() {
			a.themeMenu()
			a.iconButton(iconPlus, "New playlist", a.openCreateForm)
		})

		ui.Show(func() bool { return len(a.configs.Get()) == 0 }, func() {
			a.emptyState(iconTVOff, "No playlists yet",
				"Add an M3U link, a local file, or an Xtream account to start watching.",
				"Add playlist", a.openCreateForm, false)
		})
		ui.Show(func() bool { return len(a.configs.Get()) > 0 }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MaxWidth(860), s.Grow(1)).Children(func() {
					ui.Text("Choose a source to start browsing channels.").Style(
						s.FontSize(13), s.TextColor(func() s.Color { return a.pal().RowForeground }),
						s.Padding(16, 12, 16, 4),
					)
					ui.List(a.configs, func(c model.Configuration) string { return c.ID }, func(cfg model.Configuration, r ui.ListRow) {
						a.configCard(cfg)
					}).RowHeight(64).RowLabel(func(c model.Configuration) string { return c.Name }).
						RowStyle(s.Padding(0, 16, 0, 8)).Style(s.Grow(1), s.Width(s.Fill))
				})
			})
		})
	})
}

func (a *App) configCard(cfg model.Configuration) {
	index := a.configIndex(cfg.ID)
	total := len(a.configs.Peek())

	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Padding(8, 12), s.Gap(12), s.Align(s.Center), s.Radius(12),
		s.BorderWidth(1),
		s.Background(s.Palette.Surface),
		s.BorderColor(func() s.Color {
			p := a.pal()
			if !p.Dark {
				return p.Border
			}
			return p.CardEdge
		}),
		a.cardShadowAttr(),
	).OnClick(func() { a.selectConfig(cfg, false) }).Children(func() {
		ui.Box().Style(
			s.Width(40), s.Height(40), s.Radius(10), s.Background(s.Palette.SurfaceHover),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(configTypeIcon(cfg.Type)).Style(s.FontSize(18), s.TextColor(func() s.Color {
				return a.pal().RowForeground
			}))
		})
		ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
			ui.Text(cfg.Name).Style(
				s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text),
				s.MaxLines(1), s.Ellipsis("…"),
			)
			a.configMeta(cfg)
		})
		ui.MenuButton("⋯", func(m *ui.Menu) {
			m.Item("Edit").OnClick(func() { a.openEditForm(cfg) })
			m.Item("Refresh").OnClick(func() { a.refreshConfig(cfg) })
			m.Item("Clear cache").OnClick(func() { a.clearConfigCache(cfg) })
			m.Separator()
			m.Item("Move up").Disabled(index <= 0).OnClick(func() { a.moveConfig(cfg.ID, -1) })
			m.Item("Move down").Disabled(index < 0 || index >= total-1).OnClick(func() { a.moveConfig(cfg.ID, 1) })
			m.Separator()
			m.Item("Delete").Danger().OnClick(func() { a.requestDelete(cfg) })
		}).Label("More options").Tooltip("More options").Style(
			s.Width(32), s.Height(32), s.Padding(0), s.BorderWidth(0),
			s.Background(s.RGBA(0, 0, 0, 0)), s.Radius(7),
		)
	})
}

func (a *App) configMeta(cfg model.Configuration) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		updated := "Not loaded yet"
		if cfg.LastRefreshed != "" {
			if ts, err := model.ParseTimestamp(cfg.LastRefreshed); err == nil {
				updated = "Updated " + ts.Local().Format("Jan 2, 2006, 15:04")
			} else {
				updated = "Updated " + model.FormatRelativeTime(cfg.LastRefreshed, time.Now())
			}
		}
		ui.Text(updated).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.Ellipsis("…"))
		if cfg.Type == model.ConfigXtream && cfg.AccountStatus != "" {
			active := strings.EqualFold(cfg.AccountStatus, "active")
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				if active {
					ui.Icon(iconCheckCircle).Style(s.FontSize(14), s.TextColor(s.Palette.Success))
				} else {
					ui.Icon(iconError).Style(s.FontSize(14), s.TextColor(s.Palette.Danger))
				}
				color := s.Palette.Danger
				if active {
					color = s.Palette.Success
				}
				ui.Text(cfg.AccountStatus).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(color))
			})
		}
		if cfg.ExpirationDate != "" {
			color := s.Palette.TextMuted
			if ts, err := model.ParseTimestamp(cfg.ExpirationDate); err == nil && time.Until(ts) < 7*24*time.Hour {
				color = s.Palette.Danger
			}
			ui.Text("Expires "+model.FormatDate(cfg.ExpirationDate)).Style(s.FontSize(11.5), s.TextColor(color))
		}
	})
}

func (a *App) openCreateForm() {
	a.editingID = ""
	a.editingType = model.ConfigM3UNetwork
	a.formName.Set("")
	a.formType.Set(string(model.ConfigM3UNetwork))
	a.formURL.Set("")
	a.formServer.Set("")
	a.formUser.Set("")
	a.formPass.Set("")
	a.formFile.Set("")
	a.formError.Set("")
	a.formSaving.Set(false)
	a.formOpen.Set(true)
}

func (a *App) openEditForm(cfg model.Configuration) {
	creds, err := model.DecodeCredentials(cfg.Credentials)
	if err != nil {
		a.toast("Unable to read saved credentials: " + redact.Text(err.Error()))
		return
	}
	a.editingID = cfg.ID
	a.editingType = cfg.Type
	a.formName.Set(cfg.Name)
	a.formType.Set(string(cfg.Type))
	a.formURL.Set("")
	a.formServer.Set("")
	a.formUser.Set("")
	a.formPass.Set("")
	a.formFile.Set("")
	switch cfg.Type {
	case model.ConfigXtream:
		a.formServer.Set(creds.ServerURL)
		a.formUser.Set(creds.Username)
		a.formPass.Set(creds.Password)
	case model.ConfigM3ULocal:
		a.formFile.Set(creds.FilePath)
	default:
		a.formURL.Set(creds.URL)
	}
	a.formError.Set("")
	a.formSaving.Set(false)
	a.formOpen.Set(true)
}

func (a *App) configFormDialog() {
	labelStyle := func(text string) ui.Element {
		return ui.Text(text).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	}
	ui.Dialog(a.formOpen, func(panel ui.Element) {
		panel.Style(s.Width(520))
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Text(func() string {
				if a.editingID != "" {
					return "Edit Configuration"
				}
				return "Add Configuration"
			}).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))

			labelStyle("Type")
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				types := []struct {
					t     model.ConfigType
					label string
					icon  *ui.SVG
				}{
					{model.ConfigM3UNetwork, "URL", iconLink},
					{model.ConfigM3ULocal, "File", iconFile},
					{model.ConfigXtream, "Xtream", iconServer},
					{model.ConfigDirectLink, "Direct", iconPlayCircle},
				}
				for _, opt := range types {
					opt := opt
					selected := func() bool { return a.formType.Get() == string(opt.t) }
					ui.Row().Style(
						s.Height(34), s.Padding(0, 12), s.Radius(7), s.Gap(6), s.Align(s.Center),
						s.Cursor(s.CursorPointer), s.BorderWidth(1),
						s.BorderColor(func() s.Color {
							p := a.pal()
							if selected() {
								return p.Primary.Alpha(0.45)
							}
							return p.Border
						}),
						s.Background(func() s.Color {
							if selected() {
								return a.pal().Sel
							}
							return a.pal().Card
						}),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
					).Label(opt.label).OnClick(func() { a.formType.Set(string(opt.t)) }).Children(func() {
						ui.Icon(opt.icon).Style(s.FontSize(16), s.TextColor(func() s.Color { return a.pal().RowForeground }))
						ui.Text(opt.label).Style(
							s.FontSize(12.5),
							s.FontWeight(func() s.Weight {
								if selected() {
									return s.Medium
								}
								return s.Regular
							}),
							s.TextColor(s.Palette.Text),
						)
					})
				}
			})

			labelStyle("Name")
			ui.TextInput(a.formName).Placeholder("My playlist").Style(inputStyle())

			ui.Show(func() bool { return a.formType.Get() == string(model.ConfigXtream) }, func() {
				labelStyle("Server URL")
				ui.TextInput(a.formServer).Placeholder("http://server.example:8080").Style(inputStyle())
				labelStyle("Username")
				ui.TextInput(a.formUser).Placeholder("Username").Style(inputStyle())
				labelStyle("Password")
				ui.TextInput(a.formPass).Password(true).Placeholder("Password").Style(inputStyle())
			}, func() {
				ui.Show(func() bool { return a.formType.Get() == string(model.ConfigM3ULocal) }, func() {
					labelStyle("M3U file")
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.TextInput(a.formFile).Placeholder("/path/to/playlist.m3u").Style(inputStyle(), s.Grow(1)).Disabled(func() bool {
							return a.formSaving.Get()
						})
						ui.Button("Browse…").OnClick(a.browseM3UFile)
					})
				}, func() {
					labelStyle("URL")
					ui.TextInput(a.formURL).Placeholder("https://example.com/playlist.m3u").Style(inputStyle())
				})
			})

			ui.Show(func() bool { return a.formError.Get() != "" }, func() {
				ui.Text(a.formError).Style(s.TextColor(s.Palette.Danger), s.FontSize(11.5), s.MaxLines(3))
			})

			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Button("Cancel").Disabled(func() bool { return a.formSaving.Get() }).OnClick(func() {
					a.formOpen.Set(false)
				})
				ui.PrimaryButton(func() string {
					if a.formSaving.Get() {
						return "Saving…"
					}
					return "Save"
				}).Disabled(func() bool { return a.formSaving.Get() }).OnClick(a.saveConfigForm)
			})
		})
	})
}

func (a *App) browseM3UFile() {
	ctx := a.uiCtx
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:       "Choose M3U playlist",
			Filters:     []mygo.FileFilter{{Name: "M3U playlists", Extensions: []string{"m3u", "m3u8", "txt"}}},
			ButtonLabel: "Choose",
		})
		if ctx == nil {
			return
		}
		ctx.Post(func() {
			if err != nil {
				a.toast("Unable to open the file picker: " + redact.Text(err.Error()))
				return
			}
			if len(paths) == 0 {
				return
			}
			a.formFile.Set(paths[0])
		})
	}()
}

func (a *App) saveConfigForm() {
	if a.formSaving.Peek() {
		return
	}
	t, err := model.ParseConfigType(a.formType.Get())
	if err != nil {
		a.formError.Set(err.Error())
		return
	}
	name := strings.TrimSpace(a.formName.Get())
	creds := model.Credentials{
		ServerURL: a.formServer.Get(),
		Username:  a.formUser.Get(),
		Password:  a.formPass.Get(),
		URL:       a.formURL.Get(),
		FilePath:  a.formFile.Get(),
	}
	if err := model.ValidateConfiguration(name, t, creds); err != nil {
		a.formError.Set(err.Error())
		return
	}
	encoded, err := model.EncodeCredentials(t, creds)
	if err != nil {
		a.formError.Set(err.Error())
		return
	}

	editingID := a.editingID
	cfg := model.Configuration{ID: editingID, Name: name, Type: t, Credentials: encoded}
	if editingID != "" {
		if existing, ok := a.findConfig(editingID); ok {
			cfg = existing
			cfg.Name = name
			cfg.Type = t
			cfg.Credentials = encoded
		}
	} else {
		cfg.OrderIndex = len(a.configs.Peek())
	}

	a.formSaving.Set(true)
	a.formError.Set("")
	st := a.store
	ctx := a.dbCtx
	go func() {
		saved, err := st.SaveConfiguration(ctx, cfg)
		var configs []model.Configuration
		if err == nil {
			configs, err = st.ListConfigurations(ctx)
		}
		a.uiCtx.Post(func() {
			a.formSaving.Set(false)
			if err != nil {
				a.formError.Set(redact.Text(err.Error()))
				return
			}
			a.formOpen.Set(false)
			a.configs.Set(configs)
			if editingID == "" {
				a.selectConfig(saved, true)
			} else if saved.ID == a.selectedConfigID.Peek() {
				// Credentials or type may have changed: reload from the
				// source, which replaces the old cache in one transaction.
				a.loadChannels(saved, true)
			}
		})
	}()
}

func (a *App) requestDelete(cfg model.Configuration) {
	a.deleteID = cfg.ID
	a.deleteMessage.Set(`Are you sure you want to delete "` + cfg.Name + `"?`)
	a.deleteOpen.Set(true)
}

func (a *App) confirmDelete() {
	id := a.deleteID
	a.deleteOpen.Set(false)
	if id == "" {
		return
	}
	st := a.store
	ctx := a.dbCtx
	go func() {
		err := st.DeleteConfiguration(ctx, id)
		var configs []model.Configuration
		var favs []model.Channel
		var favIDs map[string]bool
		var history []model.HistoryEntry
		if err == nil {
			configs, err = st.ListConfigurations(ctx)
		}
		if err == nil {
			favs, _ = st.ListFavoriteChannels(ctx)
			favIDs, _ = st.FavoriteIDs(ctx)
			history, _ = st.ListHistory(ctx)
		}
		a.uiCtx.Post(func() {
			if err != nil {
				a.toast("Failed to delete playlist: " + redact.Text(err.Error()))
				return
			}
			a.configs.Set(configs)
			if favs != nil {
				a.favorites.Set(favs)
			} else {
				a.favorites.Set(nil)
			}
			if favIDs != nil {
				syncFavSet(a.favSet, favIDs)
			}
			if history != nil {
				a.history.Set(history)
			} else {
				a.history.Set(nil)
			}
			if a.selectedConfigID.Peek() == id {
				a.selectedConfigID.Set("")
				a.loadSeq++
				a.channels.Set([]model.Channel{})
				a.filtered.Set([]model.Channel{})
				a.categories.Set([]string{allCategories})
				a.category.Set(allCategories)
				a.query.Set("")
				a.favOnly.Set(false)
				a.loading.Set(false)
				a.loadError.Set("")
				if len(configs) > 0 {
					a.selectConfig(configs[0], false)
				}
			}
		})
	}()
}

func (a *App) clearConfigCache(cfg model.Configuration) {
	st := a.store
	ctx := a.dbCtx
	uiCtx := a.uiCtx
	go func() {
		err := st.ClearChannelCache(ctx, cfg.ID)
		uiCtx.Post(func() {
			if err != nil {
				a.toast("Failed to clear cache: " + redact.Text(err.Error()))
				return
			}
			a.toast("Cache cleared. Reopen this playlist to reload.")
		})
	}()
}

func (a *App) refreshConfig(cfg model.Configuration) {
	if cfg.ID == a.selectedConfigID.Peek() {
		a.loadChannels(cfg, true)
		return
	}
	a.clearConfigCache(cfg)
}

func (a *App) moveConfig(id string, delta int) {
	configs := append([]model.Configuration(nil), a.configs.Peek()...)
	idx := -1
	for i := range configs {
		if configs[i].ID == id {
			idx = i
			break
		}
	}
	target := idx + delta
	if idx < 0 || target < 0 || target >= len(configs) {
		return
	}
	configs[idx], configs[target] = configs[target], configs[idx]
	ids := make([]string, len(configs))
	for i := range configs {
		configs[i].OrderIndex = i
		ids[i] = configs[i].ID
	}
	a.configs.Set(configs)
	st := a.store
	ctx := a.dbCtx
	go func() {
		if err := st.UpdateConfigurationOrder(ctx, ids); err != nil {
			log.Printf("iptvplayer: reorder configurations: %v", err)
			ui := a.uiCtx
			ui.Post(func() { a.toast("Failed to reorder playlists: " + redact.Text(err.Error())) })
		}
	}()
}

// selectConfig makes cfg the active playlist and loads its channels. When
// switching playlists the previous list and filters are cleared first.
func (a *App) selectConfig(cfg model.Configuration, force bool) {
	a.tab.Set(tabPlaylists)
	if a.selectedConfigID.Peek() != cfg.ID {
		a.selectedConfigID.Set(cfg.ID)
		a.channels.Set([]model.Channel{})
		a.filtered.Set([]model.Channel{})
		a.categories.Set([]string{allCategories})
		a.category.Set(allCategories)
		a.query.Set("")
		a.favOnly.Set(false)
		a.selectionMode.Set(false)
		a.selectedSet.Clear()
	}
	a.loadChannels(cfg, force)
}

// loadChannels displays cached channels when available and otherwise fetches
// from the configured source in the background. force skips the cache.
func (a *App) loadChannels(cfg model.Configuration, force bool) {
	a.loadSeq++
	seq := a.loadSeq
	a.loading.Set(true)
	a.loadError.Set("")
	st := a.store
	ctx := a.dbCtx
	uiCtx := a.uiCtx
	go func() {
		if !force {
			cached, err := st.LoadChannels(ctx, cfg.ID)
			if err == nil && len(cached) > 0 {
				uiCtx.Post(func() {
					if seq != a.loadSeq {
						return
					}
					a.setChannels(cached)
					a.loading.Set(false)
				})
				return
			}
		}
		res, err := a.loader.Fetch(ctx, cfg)
		if err != nil {
			uiCtx.Post(func() {
				if seq != a.loadSeq {
					return
				}
				a.loading.Set(false)
				msg := "Failed to load channels: " + redact.Text(err.Error())
				a.loadError.Set(msg)
				a.toast(msg)
			})
			return
		}
		if err := st.SaveChannels(ctx, cfg.ID, res.Channels); err != nil {
			log.Printf("iptvplayer: save channel cache: %v", err)
		}
		if err := st.UpdateConfigurationMetadata(ctx, cfg.ID, res.LastRefreshed, res.ExpirationDate, res.AccountStatus); err != nil {
			log.Printf("iptvplayer: update configuration metadata: %v", err)
		}
		uiCtx.Post(func() {
			if seq != a.loadSeq {
				return
			}
			a.setChannels(res.Channels)
			a.loading.Set(false)
			a.loadError.Set("")
			updated := append([]model.Configuration(nil), a.configs.Peek()...)
			for i := range updated {
				if updated[i].ID == cfg.ID {
					updated[i].LastRefreshed = res.LastRefreshed
					updated[i].ExpirationDate = res.ExpirationDate
					updated[i].AccountStatus = res.AccountStatus
					a.configs.Set(updated)
					break
				}
			}
			a.reloadDerived()
		})
	}()
}

// reloadDerived refreshes favorites and history, which join against the
// channel cache and therefore change whenever a playlist is reloaded.
func (a *App) reloadDerived() {
	st := a.store
	ctx := a.dbCtx
	if st == nil || ctx == nil {
		return
	}
	uiCtx := a.uiCtx
	go func() {
		favs, favErr := st.ListFavoriteChannels(ctx)
		ids, idErr := st.FavoriteIDs(ctx)
		history, histErr := st.ListHistory(ctx)
		uiCtx.Post(func() {
			if favErr == nil {
				a.favorites.Set(favs)
			}
			if idErr == nil {
				syncFavSet(a.favSet, ids)
			}
			if histErr == nil {
				a.history.Set(history)
			}
		})
	}()
}
