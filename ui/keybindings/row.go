package keybindings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/keybindingscore"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderRow(env *panelEnv, st *State, filteredMemo *ui.Memo[*filteredSnapshot], rowKey string) {
	c := env.c

	entryMemo := ui.NewMemoFunc(func() *rowEntry {
		value := filteredMemo.Get().byRowKey[rowKey]
		return &value
	}, nil)

	initEntry := entryMemo.Peek()
	rec := st.rowRecorder(initEntry.slotKey)
	scopeSig := ui.NewSignal(initEntry.item.Scope)

	// Keep per-row chord and scope signals synced when host data changes.
	readers.WatchUint64(func() uint64 {
		return packChord(entryMemo.Get().item.Chord)
	}, func(next, _ uint64) {
		rec.chordSig.Set(unpackChord(next))
	})
	ui.Watch(func() string {
		return entryMemo.Get().item.Scope
	}, func(next, _ string) {
		scopeSig.Set(next)
	})

	chordReadOnlyMemo := ui.NewMemo(func() bool {
		return entryMemo.Get().invalid || env.o.OnChordChange == nil
	})
	scopeDisabledMemo := ui.NewMemo(func() bool {
		return entryMemo.Get().invalid || env.o.OnScopeChange == nil
	})

	// Cancel stale pending conflicts if the host removed or changed the conflicting item.
	var staleRev uint64
	readers.WatchUint64(func() uint64 {
		e := entryMemo.Get()
		bi := env.meta.Get().bindingIndex
		pending, ok := rec.state.Conflict()
		cand := rec.state.Candidate()
		ro := env.effDisabled.Get() || chordReadOnlyMemo.Get()
		if !ok {
			return staleRev
		}
		cur := bi.FirstConflict(cand, e.item.ID, e.item.Scope)
		if ro || cur == nil || cur.ID != pending.ID || cur.Scope != pending.Scope {
			staleRev++
		}
		return staleRev
	}, func(next, _ uint64) {
		if next > 0 {
			rec.state.Cancel()
		}
	})

	handleChordChange := func(detail shortcut.ChangeDetail) {
		if env.disabledNow() || chordReadOnlyMemo.Peek() {
			rec.chordSig.Set(entryMemo.Peek().item.Chord)
			return
		}
		curItem := entryMemo.Peek().item
		if detail.Reason == shortcut.ChangeReset && !env.o.ReplaceOnConflict {
			if conflicts := FindConflicts(env.data.Peek().Items, curItem.ID, curItem.Scope, detail.Current, env.o.ScopesOverlap); len(conflicts) > 0 {
				rec.chordSig.Set(curItem.Chord)
				if env.o.OnConflict != nil {
					env.o.OnConflict(curItem.ID, conflicts[0])
				}
				return
			}
		}
		env.o.OnChordChange(curItem.ID, detail)
	}

	handleScopeChange := func(nextScope string) {
		curItem := entryMemo.Peek().item
		if env.disabledNow() || scopeDisabledMemo.Peek() {
			scopeSig.Set(curItem.Scope)
			return
		}
		if nextScope == curItem.Scope {
			return
		}
		items := env.data.Peek().Items
		if idx := keybindingscore.FindNewScopeConflict(len(items), curItem.ID, curItem.Scope, nextScope, toCoreChord(curItem.Chord), env.o.ScopesOverlap, func(i int) (string, string, shortcutcore.Chord) {
			other := items[i]
			return other.ID, other.Scope, toCoreChord(other.Chord)
		}); idx >= 0 {
			scopeSig.Set(curItem.Scope)
			if env.o.OnConflict != nil {
				env.o.OnConflict(curItem.ID, items[idx])
			}
			return
		}
		rec.state.Cancel()
		env.o.OnScopeChange(curItem.ID, nextScope)
	}

	recOpts := shortcut.RecorderOptions{
		BindingID: func() string {
			e := entryMemo.Get()
			if e.invalid {
				return ""
			}
			return e.item.ID
		},
		Scope:              func() string { return entryMemo.Get().item.Scope },
		Label:              func() string { return entryMemo.Get().item.Title },
		Platform:           env.o.Platform,
		Compact:            true,
		AutoHideActions:    true,
		HideConflictBanner: true,
		HideActionButtons:  true,
		Clearable:          true,
		HasReset:           func() bool { return !entryMemo.Get().item.Custom },
		ResetValue:         func() shortcut.Chord { return entryMemo.Get().item.Default },
		BindingIndex:       func() *shortcut.BindingIndex { return env.meta.Get().bindingIndex },
		ScopesOverlap:      env.o.ScopesOverlap,
		OnChange:           handleChordChange,
	}

	whenChoices := func() []picker.SelectOption { return env.meta.Get().whenChoices }

	row := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			tok := env.tokens.Get()
			narrow := env.isNarrow.Get()
			padX, padY, rowGap := float32(18), float32(7), float32(6)
			if narrow {
				padX, padY, rowGap = 14, 9, 7
			}
			attrs := []s.Attr{
				s.Padding(padY, padX),
				s.Gap(rowGap),
			}
			if entryMemo.Get().pos > 0 {
				attrs = append(attrs,
					s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
					s.BorderColor(tok.Border.Hairline),
				)
			} else {
				attrs = append(attrs, s.BorderWidth(0, 0, 0, 0))
			}
			if !narrow && !rec.state.HasConflict() {
				attrs = append(attrs, s.Background(s.Color{}), s.Hover(s.Background(tok.Surface.Hover)))
			} else {
				attrs = append(attrs, s.Background(s.Color{}))
			}
			return s.Of(attrs...)
		}),
	)

	renderTitleContent := func() {
		ui.Text(func() string { return entryMemo.Get().item.Title }).Style(
			s.MinWidth(0),
			s.FontWeight(500),
			paintutil.PrimaryBody(env.tokens),
		)
		ui.Show(func() bool {
			return entryMemo.Get().item.Custom
		}, func() {
			ui.Box().Style(
				s.NoShrink(true),
				s.Padding(1, 6),
				kbPillSurface(env.tokens),
			).Children(func() {
				ui.Text(kbText(c, "CustomBadge")).Style(
					s.SingleLine(true),
					paintutil.MicroCaption(env.tokens),
				)
			})
		})
	}

	renderWhenSelect := func() {
		ui.Show(func() bool {
			return len(whenChoices()) > 0
		}, func() {
			sel := picker.Select(scopeSig, whenChoices, picker.SelectOptions{
				Variant: picker.SelectMinimal,
				Label:   func() string { return entryMemo.Get().item.Title + " " + kbTextIn(c, "WhenLabel") },
				OnChange: func() {
					handleScopeChange(scopeSig.Peek())
				},
			}).Disabled(scopeDisabledMemo.Get)
			sel.Tooltip(func() string {
				return kbTextIn(c, "WhenLabel") + ": " + entryMemo.Get().item.Scope
			}).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(
					s.Font(tok.Typography.MonoFont),
					s.FontSize(tok.Typography.Micro),
					s.Radius(tok.Radius.Small),
					s.Background(tok.Surface.Inset),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(tok.Border.Hairline),
					s.TextColor(tok.Text.Muted),
					s.Hover(
						s.Background(tok.Surface.Hover),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(tok.Border.Control),
						s.TextColor(tok.Text.Primary),
					),
					s.FocusWithin(
						s.Background(tok.Surface.Hover),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(tok.Border.Control),
						s.TextColor(tok.Text.Primary),
					),
				)
			}))
		}, func() {
			ui.Show(func() bool {
				return entryMemo.Get().item.Scope != ""
			}, func() {
				ui.Box().Tooltip(func() string {
					return kbTextIn(c, "WhenLabel") + ": " + entryMemo.Get().item.Scope
				}).Style(
					s.NoShrink(true),
					s.Padding(1, 5),
					kbPillSurface(env.tokens),
				).Children(func() {
					ui.Text(func() string { return entryMemo.Get().item.Scope }).Style(
						s.SingleLine(true),
						s.Font(func() string { return env.tokens.Get().Typography.MonoFont }),
						paintutil.MicroSize(env.tokens),
						paintutil.MutedText(env.tokens),
					)
				})
			})
		})
	}

	rowHovered := ui.NewSignal(false)
	row.OnHover(func(in bool) { rowHovered.Set(in) })

	showReset := ui.NewMemo(func() bool {
		it := entryMemo.Get().item
		return !it.Custom && !it.Chord.Equal(it.Default)
	})
	showClear := ui.NewMemo(func() bool {
		return !entryMemo.Get().item.Chord.IsZero()
	})
	editable := ui.NewMemo(func() bool {
		return !env.effDisabled.Get() && !chordReadOnlyMemo.Get() && !rec.state.Recording()
	})
	hasConflict := ui.NewMemo(func() bool { return rec.state.HasConflict() })

	renderAction := func(label prop.Text, icon *ui.SVG, size float32, reason shortcut.ChangeReason) {
		btn := button.Button(label, button.Options{
			Icon: func() *ui.SVG { return icon },
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Small,
				IconOnly: true,
			},
		}).Disabled(chordReadOnlyMemo.Get).Tooltip(label).Style(
			s.NoShrink(true),
			s.Width(size),
			s.Height(size),
			kbMutedActionStyle(),
		)
		bindButtonClick(btn, env, chordReadOnlyMemo.Peek, func() {
			it := entryMemo.Peek().item
			rec.state.Cancel()
			detail := shortcut.ChangeDetail{
				ID:       it.ID,
				Scope:    it.Scope,
				Previous: it.Chord,
				Reason:   reason,
			}
			if reason == shortcut.ChangeReset {
				detail.Current = it.Default
			}
			handleChordChange(detail)
		})
	}

	row.Children(func() {
		// Keep a single recorder mounted while the title, scope and actions
		// move between lines. The recorder owns focus and any active capture.
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				if env.isNarrow.Get() {
					return s.Gap(8)
				}
				return s.Gap(12)
			}),
		).Children(func() {
			ui.Show(env.isNarrow, func() {
				ui.Row().Style(
					s.Grow(1), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(6),
				).Children(renderTitleContent)
			}, func() {
				ui.Row().Style(
					s.Grow(1), s.Basis(0), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(8),
				).Children(func() {
					ui.Row().Style(s.MinWidth(176), s.Align(s.Center), s.Gap(6)).Children(renderTitleContent)
					renderWhenSelect()
				})
			})
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Show(func() bool {
					return !env.isNarrow.Get() && editable.Get() && showReset.Get()
				}, func() {
					renderAction(i18n.Live(c, "shortcutReset"), icons.RotateCcw(), 26, shortcut.ChangeReset)
				})
				ui.Show(func() bool {
					return !env.isNarrow.Get() && editable.Get() && showClear.Get() && (rowHovered.Get() || row.FocusWithin())
				}, func() {
					renderAction(i18n.Live(c, "shortcutClear"), icons.X(), 26, shortcut.ChangeCleared)
				})
				shortcut.Recorder(rec.chordSig, &rec.state, recOpts).Disabled(chordReadOnlyMemo.Get).Style(s.NoShrink(true))
			})
		})
		ui.Show(env.isNarrow, func() {
			ui.Row().Style(
				s.Width(s.Fill), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(8),
			).Children(func() {
				ui.Row().Style(
					s.Grow(1), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(6),
				).Children(renderWhenSelect)
				ui.Show(func() bool {
					return editable.Get() && (showReset.Get() || showClear.Get())
				}, func() {
					ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(2)).Children(func() {
						ui.Show(showReset, func() {
							renderAction(kbText(c, "ResetModified"), icons.RotateCcw(), 28, shortcut.ChangeReset)
						})
						ui.Show(showClear, func() {
							renderAction(kbText(c, "ClearBinding"), icons.X(), 28, shortcut.ChangeCleared)
						})
					})
				})
			})
		})
		ui.Show(hasConflict, func() {
			shortcut.ConflictBanner(rec.chordSig, &rec.state, recOpts).Disabled(chordReadOnlyMemo.Get)
		})
	})
}
