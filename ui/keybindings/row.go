package keybindings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/keybindingscore"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
		if e := env.meta.Get().rows[rowKey]; e != nil {
			return e
		}
		return &rowEntry{invalid: true, item: &Item{}}
	}, func(a, b *rowEntry) bool { return a == b })

	initEntry := entryMemo.Peek()
	rec := st.rowRecorder(initEntry.slotKey)
	// The picker writes its candidate before OnChange validates it.
	scope := ui.NewSignal(initEntry.item.Scope)
	scopeSig := ui.NewSignal(env.meta.Peek().selectedScope(initEntry.item.Scope))
	currentItem := func() Item {
		it := *entryMemo.Peek().item
		it.Scope, it.Chord = scope.Peek(), rec.chordSig.Peek()
		return it
	}

	// Each published row is authoritative, including unchanged fields when
	// the host rejected or normalized an optimistic edit.
	readers.WatchChange(func() any { return entryMemo.Get() }, func() {
		it := entryMemo.Peek().item
		rec.chordSig.Set(it.Chord)
		scope.Set(it.Scope)
		scopeSig.Set(env.meta.Peek().selectedScope(it.Scope))
	})

	chordReadOnlyMemo := ui.NewMemo(func() bool {
		return entryMemo.Get().invalid || env.o.OnChordChange == nil
	})
	scopeDisabledMemo := ui.NewMemo(func() bool {
		return entryMemo.Get().invalid || env.o.OnScopeChange == nil
	})

	policy := shortcutcore.PanelFor(&rec.state)
	policy.Enabled, policy.Transfer = true, env.o.ReplaceOnConflict
	lookup := func(ch shortcut.Chord, id, when string) *shortcut.Conflict {
		conflicts := env.meta.Get().bindingIndex.Conflicts(ch, id, when)
		return conflictBanner(conflicts)
	}

	handleChordChange := func(detail shortcut.ChangeDetail) {
		if env.disabledNow() || chordReadOnlyMemo.Peek() {
			rec.chordSig.Set(entryMemo.Peek().item.Chord)
			return
		}
		curItem := currentItem()
		if detail.Reason == shortcut.ChangeUseAnyway {
			// The aggregate identifies the prompt, but the host expects a binding ID.
			detail.Conflict = env.meta.Peek().bindingIndex.FirstConflict(detail.Current, curItem.ID, detail.Scope)
		}
		rec.chordSig.Set(detail.Current)
		env.o.OnChordChange(curItem.ID, detail)
	}

	handleScopeChange := func(nextScope string) {
		curItem := currentItem()
		if env.disabledNow() || scopeDisabledMemo.Peek() {
			scopeSig.Set(env.meta.Peek().selectedScope(curItem.Scope))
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
			scopeSig.Set(env.meta.Peek().selectedScope(curItem.Scope))
			if env.o.OnConflict != nil {
				env.o.OnConflict(curItem.ID, items[idx])
			}
			return
		}
		rec.state.Cancel()
		scope.Set(nextScope)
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
		Scope:              scope.Get,
		Label:              func() string { return entryMemo.Get().item.Title },
		Platform:           env.o.Platform,
		Compact:            true,
		AutoHideActions:    true,
		HideConflictBanner: true,
		HideActionButtons:  true,
		Clearable:          true,
		HasReset:           func() bool { return !entryMemo.Get().item.Custom },
		ResetValue:         func() shortcut.Chord { return entryMemo.Get().item.Default },
		ConflictFunc:       lookup,
		ActiveConflicts: func() []shortcut.Conflict {
			return env.meta.Get().bindingIndex.Conflicts(rec.chordSig.Get(), entryMemo.Get().item.ID, scope.Get())
		},
		ScopesOverlap: env.o.ScopesOverlap,
		OnChange:      handleChordChange,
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
			if !filteredMemo.Get().first[rowKey] {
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
				Variant:       picker.SelectMinimal,
				MissingLabels: missingScopeLabels(scopeSig),
				Label:         func() string { return entryMemo.Get().item.Title + " " + kbTextIn(c, "WhenLabel") },
				OnChange: func() {
					handleScopeChange(pickerScope(scopeSig.Peek()))
				},
			}).Disabled(scopeDisabledMemo.Get)
			sel.Tooltip(func() string {
				return kbTextIn(c, "WhenLabel") + ": " + scope.Get()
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
				return scope.Get() != ""
			}, func() {
				ui.Box().Tooltip(func() string {
					return kbTextIn(c, "WhenLabel") + ": " + scope.Get()
				}).Style(
					s.NoShrink(true),
					s.Padding(1, 5),
					kbPillSurface(env.tokens),
				).Children(func() {
					ui.Text(scope.Get).Style(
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
		scopeChanged := !scopeDisabledMemo.Get() && scope.Get() != it.DefaultScope
		return !it.Custom && (scopeChanged || !rec.chordSig.Get().Equal(it.Default))
	})
	showClear := ui.NewMemo(func() bool {
		return !rec.chordSig.Get().IsZero()
	})
	editable := ui.NewMemo(func() bool {
		return !env.effDisabled.Get() && !chordReadOnlyMemo.Get() && !rec.state.Recording()
	})
	hasConflict := ui.NewMemo(func() bool { return rec.state.HasConflict() })

	var actionFocus mount.HandoffOnRemoval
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
		// Pointer actions stay available, but Tab must enter the prompt first.
		readers.WatchBool(hasConflict.Get, func(pending, _ bool) { btn.TabStop(!pending) })
		actionFocus.Watch(btn)
		bindPanelAction(btn, env, chordReadOnlyMemo.Peek, func() func() bool {
			prev := currentItem()
			return func() bool {
				next := currentItem()
				if reason == shortcut.ChangeReset {
					return sameReset(prev, next)
				}
				return prev.ID == next.ID && prev.Scope == next.Scope && prev.Chord.Equal(next.Chord)
			}
		}, func() {
			it := currentItem()
			rec.state.Cancel()
			if reason == shortcut.ChangeReset {
				if !showReset.Peek() || policy.RequestReset == nil {
					return
				}
				target := it.DefaultScope
				if env.o.OnScopeChange == nil {
					target = it.Scope
				}
				policy.RequestReset(shortcutcore.RowReset{
					Scope: target,
					Valid: func() bool {
						row := entryMemo.Get()
						return !row.invalid && !row.item.Custom && row.item.Default.Equal(it.Default) && row.item.DefaultScope == it.DefaultScope
					},
					Confirm: func(confirmed shortcutcore.Conflict) {
						if !sameReset(it, currentItem()) || !showReset.Peek() || env.disabledNow() {
							return
						}
						applyRowReset(env, it, target, confirmed, rec.chordSig)
					},
				})
				return
			}
			handleChordChange(shortcut.ChangeDetail{ID: it.ID, Scope: it.Scope, Previous: it.Chord, Reason: reason})
		})
	}

	resetLabel := func() string {
		if !scopeDisabledMemo.Get() && scope.Get() != entryMemo.Get().item.DefaultScope {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutResetBinding", nil)
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutReset", nil)
	}
	renderSlots := func(size float32, reset, clear prop.Text, showActions func() bool) {
		ui.Row().Style(s.NoShrink(true), s.Size(s.Px(size), s.Px(size))).Children(func() {
			ui.Show(func() bool { return editable.Get() && showReset.Get() }, func() { renderAction(reset, icons.RotateCcw(), size, shortcut.ChangeReset) })
		})
		ui.Row().Style(s.NoShrink(true), s.Size(s.Px(size), s.Px(size))).Children(func() {
			ui.Show(func() bool { return editable.Get() && showClear.Get() && showActions() }, func() { renderAction(clear, icons.X(), size, shortcut.ChangeCleared) })
		})
	}

	row.Children(func() {
		// Reorder the same selector and recorder at the breakpoint so both
		// retain keyboard focus and any open popup or active capture.
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Dynamic(func() s.Attr {
			if env.isNarrow.Get() {
				return s.Of(s.Columns(s.Tracks(s.Fr(1), s.FitContent())), s.Gap(8))
			}
			return s.Gap(12)
		})).Children(func() {
			ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(6), s.Wrap(true), s.Dynamic(func() s.Attr {
				if env.isNarrow.Get() {
					return s.Width(s.Fill)
				}
				return s.MinWidth(176)
			})).Children(renderTitleContent)
			ui.Row().Style(s.MinWidth(0), s.Grow(1), s.Wrap(true), s.Align(s.Center), s.Dynamic(func() s.Attr {
				if env.isNarrow.Get() {
					return s.Of(s.ColumnStart(1), s.RowStart(2))
				}
				if len(whenChoices()) > 0 {
					// Keep space for both the text trigger and its disclosure.
					return s.Of(s.Basis(s.Auto), s.MinWidth(100))
				}
				return s.Basis(s.Auto)
			})).Children(renderWhenSelect)
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.End), s.ColumnStart(2), s.RowStart(1), s.Gap(4)).Children(func() {
				shortcut.Recorder(rec.chordSig, &rec.state, recOpts).Disabled(chordReadOnlyMemo.Get).Style(s.NoShrink(true))
				actionFocus.Bind(policy.Trigger)
				ui.Show(func() bool { return !env.isNarrow.Get() }, func() {
					renderSlots(26, resetLabel, i18n.Live(c, "shortcutClear"), func() bool { return rowHovered.Get() || row.FocusWithin() })
				})
			})
			ui.Show(env.isNarrow, func() {
				ui.Row().Style(s.ColumnStart(2), s.RowStart(2), s.Justify(s.End), s.Align(s.Center)).Children(func() {
					ui.Show(func() bool {
						return editable.Get() && (showReset.Get() || showClear.Get())
					}, func() {
						ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(2)).Children(func() {
							label := kbText(c, "ResetModified")
							if env.o.OnResetAll != nil {
								label = resetLabel
							}
							renderSlots(28, label, kbText(c, "ClearBinding"), func() bool { return true })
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

func sameReset(a, b Item) bool {
	return a.ID == b.ID && a.Scope == b.Scope && a.Chord.Equal(b.Chord) && a.DefaultScope == b.DefaultScope && a.Default.Equal(b.Default) && !b.Custom
}

func applyRowReset(env *panelEnv, it Item, target string, confirmed shortcutcore.Conflict, chord *ui.Signal[shortcut.Chord]) {
	index := env.meta.Peek().bindingIndex
	current := conflictBanner(index.Conflicts(it.Default, it.ID, target))
	detail := shortcut.ChangeDetail{ID: it.ID, Scope: target, Previous: it.Chord, Current: it.Default, Reason: shortcut.ChangeReset}
	if current != nil {
		if current.ID != confirmed.ID || current.Scope != confirmed.Scope || current.Label != confirmed.Label {
			return
		}
		detail.Reason = shortcut.ChangeUseAnyway
		detail.Conflict = index.FirstConflict(it.Default, it.ID, target)
	}
	// Hosts may publish both edits together after the callbacks return.
	if it.Scope != target {
		env.o.OnScopeChange(it.ID, target)
	}
	if current != nil || !it.Chord.Equal(it.Default) {
		chord.Set(it.Default)
		env.o.OnChordChange(it.ID, detail)
	}
}
