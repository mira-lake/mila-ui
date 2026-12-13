package shortcut

import (
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderRecorderView(st *recorderController) {
	c := st.c
	outer := st.outer

	readSmall := func() bool {
		return st.readSize() == button.Small
	}
	readCapSize := func() CapSize {
		if readSmall() || st.readCompact() {
			return CapSmall
		}
		return CapMedium
	}
	readControlHeight := func() float32 {
		sz := st.readSize()
		if st.readCompact() && sz == button.Medium {
			return 30
		}
		return sz.Height()
	}
	readEffectiveDisabled := func() bool {
		return st.dupSig.Get() || st.readOwnDis()
	}
	readCurrent := func() Chord {
		_ = st.bindingGenSig.Get()
		if st.dupSig.Get() {
			return boundChordTracked(st.readValue())
		}
		return boundChordTracked(st.mountedValue)
	}
	readRecording := func() bool {
		cur := st.stateSig.Get()
		return cur != nil && cur.Recording()
	}
	readHasConflict := func() bool {
		cur := st.stateSig.Get()
		return cur != nil && cur.HasConflict()
	}
	readNotice := func() RecorderNotice {
		cur := st.stateSig.Get()
		if cur == nil {
			return NoticeNone
		}
		return cur.Notice()
	}

	activeConflictMemo := ui.NewMemo(func() string {
		if readRecording() || readHasConflict() {
			return ""
		}
		cur := readCurrent()
		if cur.IsZero() {
			return ""
		}
		return activeConflictsText(
			c,
			cur,
			st.readID(),
			st.readScope(),
			st.o,
			st.readActiveConflicts(),
			st.readBindingIndex(),
			st.readBindings(),
		)
	})

	outer.Children(func() {
		ui.For(func() []string {
			return []string{"shortcut-bar-" + strconv.FormatUint(st.bindingGenSig.Get(), 10)}
		}, func(k string) string { return k }, func(string) {
			gen := st.bindingGenSig.Peek()
			barHovered := ui.NewSignal(false).OwnedWrite()
			triggerHovered := ui.NewSignal(false).OwnedWrite()
			triggerFocused := ui.NewSignal(false).OwnedWrite()

			var bar, trigger ui.Element

			readBarActive := func() bool {
				return barHovered.Get() || (bar.Valid() && bar.FocusWithin())
			}

			bar = ui.Row().
				Style(
					s.MinWidth(0),
					s.Align(s.Center),
					s.Gap(theme.SpaceMicro),
					s.Dynamic(func() s.Attr {
						tok := st.tokReader.Get()
						if st.readCompact() {
							return s.Of(
								s.Width(s.Auto),
								s.MinHeight(0),
								s.Padding(0),
								s.BorderWidth(0),
								s.Background(s.Transparent),
								s.BorderColor(s.Transparent),
								s.Justify(s.End),
							)
						}
						bg, edge := resolveRecorderSurfaceColors(
							*tok,
							false,
							readSmall(),
							readEffectiveDisabled(),
							readCurrent(),
							readRecording(),
							readHasConflict(),
							triggerHovered.Get(),
							triggerFocused.Get(),
						)
						return s.Of(
							s.Width(s.Fill),
							s.MinHeight(readControlHeight()),
							s.Padding(0, 4, 0, 10),
							s.Radius(tok.Radius.Control),
							s.BorderWidth(theme.BorderWidthBase),
							s.Background(bg),
							s.BorderColor(edge),
							s.Justify(s.Start),
						)
					}),
				).
				Disabled(readEffectiveDisabled).
				OnHover(func(in bool) { barHovered.Set(in) })

			bar.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if ui.Untrack(st.readCompact) || !triggerFocused.Peek() || st.isUnavailable() || !st.winActive.Peek() || p.Disabled() {
					return
				}
				tok := paintutil.PaintTokens(st.tokReader.Peek(), p.Theme())
				tok.PaintFocusRing(p, r, tok.Radius.Control, false)
			})

			st.bar = bar

			readActionSize := func() float32 {
				if readSmall() {
					return 24
				}
				return 26
			}

			mountActionButton := func(key, labelKey string, icon *ui.SVG, onClick func()) {
				hoveredSig := ui.NewSignal(false).OwnedWrite()
				focusedSig := ui.NewSignal(false).OwnedWrite()
				btn := button.Button(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
				}, button.Options{
					Icon: icon,
					Style: button.Style{
						Variant:          button.Quiet,
						Size:             button.Small,
						IconOnly:         true,
						ReduceMotionFunc: st.reduced.Get,
					},
				}).Key(key).
					Style(
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							sz := readActionSize()
							attrs := []s.Attr{s.Width(sz), s.Height(sz)}
							if !hoveredSig.Get() && !focusedSig.Get() {
								tok := st.tokReader.Get()
								attrs = append(attrs, s.TextColor(tok.Text.Muted))
							}
							return s.Of(attrs...)
						}),
					).
					Tooltip(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
					}).
					OnHover(func(in bool) { hoveredSig.Set(in) }).
					OnFocus(func(in bool) { focusedSig.Set(in) })

				blocked := mount.GuardSelfRelease(btn, st.probe)
				btn.OnClick(func() {
					if blocked() || !st.alive || st.duplicateMount || gen != st.localMount.gen || !st.bindingMatchesLive() || !st.isInteractive() {
						return
					}
					onClick()
				})
			}

			mountCancelRecButton := func() {
				cancelLabel := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutCancelRecording", nil)
				}
				btn := button.Button(cancelLabel, button.Options{
					Icon: icons.X(),
					Style: button.Style{
						Variant:          button.Quiet,
						Size:             button.Small,
						IconOnly:         true,
						ReduceMotionFunc: st.reduced.Get,
					},
				}).Key("cancel-rec").
					Style(
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							sz := readActionSize()
							return s.Of(s.Width(sz), s.Height(sz))
						}),
					).
					Tooltip(cancelLabel).
					KeepFocus()

				blocked := mount.GuardSelfRelease(btn, st.probe)
				btn.OnClick(func() {
					if blocked() || !st.alive || st.duplicateMount || gen != st.localMount.gen || st.isUnavailable() {
						return
					}
					if st.mountedState != nil && st.mountedState.recordingPeek() {
						st.mountedState.cancelRestoreFocus()
						st.applyPendingFocus()
					}
				})
			}

			reset := func() {
				var next Chord
				readers.Untrack(func() { next = st.readResetValue() })
				st.commit(next, ChangeReset, nil, true)
			}
			clearChord := func() { st.commit(Chord{}, ChangeCleared, nil, true) }
			showActions := func() bool {
				return !readEffectiveDisabled() && !readRecording() && !st.readHideActions()
			}
			showReset := func() bool { return showActions() && st.readHasReset() && !readCurrent().Equal(st.readResetValue()) }
			showClear := func() bool { return showActions() && st.readClearable() && !readCurrent().IsZero() }
			mountReset := func() { mountActionButton("reset", "shortcutReset", icons.RotateCcw(), reset) }
			mountClear := func() { mountActionButton("clear", "shortcutClear", icons.X(), clearChord) }
			readLeadingActions := func() bool {
				return st.readCompact() && st.readAutoHide()
			}

			bar.Children(func() {
				ui.Show(func() bool { return readLeadingActions() && !readEffectiveDisabled() && readRecording() }, mountCancelRecButton)
				ui.Show(func() bool { return readLeadingActions() && showReset() }, mountReset)
				ui.Show(func() bool { return readLeadingActions() && showClear() && readBarActive() }, mountClear)
				ui.Show(func() bool { return readLeadingActions() && showClear() && !readBarActive() && readSmall() }, func() {
					ui.Box().Key("clear-space").
						Style(
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								sz := readActionSize()
								return s.Of(s.Width(sz), s.Height(sz))
							}),
						).
						AccessHidden(true)
				})

				// Leading compact conflict badge.
				ui.Show(func() bool {
					return st.readCompact() && activeConflictMemo.Get() != ""
				}, func() {
					renderActiveConflictBadge(st.tokReader, readSmall, activeConflictMemo.Get)
				})

				// Trigger button.
				trigger = ui.Row().Key("trigger").
					Style(
						s.Align(s.Center),
						s.Gap(theme.SpaceInline),
						s.Dynamic(func() s.Attr {
							tok := st.tokReader.Get()
							dis := readEffectiveDisabled()
							cursor := s.CursorPointer
							if dis {
								cursor = s.CursorDefault
							}
							compact := st.readCompact()
							small := readSmall()
							ch := readControlHeight()
							if !compact {
								return s.Of(
									s.Cursor(cursor),
									s.MinHeight(ch-2),
									s.MinWidth(0),
									s.Grow(1),
									s.Padding(2, 6, 2, 0),
									s.Justify(s.Start),
									s.BorderWidth(0),
									s.Background(s.Transparent),
									s.BorderColor(s.Transparent),
								)
							}
							padY := float32(3)
							recMinW := float32(120)
							emptyMinW := float32(72)
							if small {
								padY = 2
								recMinW = 112
								emptyMinW = 60
							}
							cur := readCurrent()
							rec := readRecording()
							var padX, minW float32
							switch {
							case rec:
								padX, minW = 10, recMinW
							case cur.IsZero():
								padX, minW = 8, emptyMinW
							default:
								padX, minW = 5, 0
							}
							bg, edge := resolveRecorderSurfaceColors(
								*tok,
								true,
								small,
								dis,
								cur,
								rec,
								readHasConflict(),
								triggerHovered.Get(),
								triggerFocused.Get(),
							)
							return s.Of(
								s.Cursor(cursor),
								s.MinHeight(ch),
								s.MinWidth(minW),
								s.Grow(0),
								s.Padding(padY, padX),
								s.Justify(s.Center),
								s.Radius(tok.Radius.Control),
								s.BorderWidth(theme.BorderWidthBase),
								s.Background(bg),
								s.BorderColor(edge),
							)
						}),
					).
					Focusable().
					Disabled(readEffectiveDisabled).
					FocusRing(false).
					Role(ui.RoleButton).
					Checked(readRecording).
					Label(func() string {
						base := st.readLabel() + ": "
						switch {
						case readRecording():
							return base + st.readRecordingPrompt()
						case readCurrent().IsZero():
							return base + st.readPlaceholder()
						default:
							return base + readCurrent().Spoken(st.readPlatform())
						}
					}).
					Description(func() string {
						curState := st.stateSig.Get()
						if curState != nil && curState.Recording() {
							curState.trackMods()
							env := hostEnv()
							held := curState.core.SyncHeldModifiers(toCoreMods(c.Modifiers()), env)
							if held != 0 {
								return shortcutcore.ModifierSpoken(held, toCorePlatform(st.readPlatform()), env)
							}
							return ""
						}
						return activeConflictMemo.Get()
					})

				st.trigger = trigger

				trigger.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if !ui.Untrack(st.readCompact) || !triggerFocused.Peek() || st.isUnavailable() || !st.winActive.Peek() || p.Disabled() {
						return
					}
					tok := paintutil.PaintTokens(st.tokReader.Peek(), p.Theme())
					tok.PaintFocusRing(p, r, tok.Radius.Control, false)
				})

				triggerBlocked := mount.GuardSelfRelease(trigger, st.probe)
				trigger.OnHover(func(in bool) { triggerHovered.Set(in) })
				trigger.OnFocus(func(in bool) {
					triggerFocused.Set(in)
					if bar.Valid() {
						bar.Repaint()
					}
					if trigger.Valid() {
						trigger.Repaint()
					}
					if !in && st.alive && !st.duplicateMount && st.mountedState != nil && st.mountedState.recordingPeek() {
						if !st.mountedState.core.TakeFocusTrigger(true) {
							st.mountedState.Cancel()
						}
					}
				})
				trigger.OnClick(func() {
					if triggerBlocked() || !st.alive || st.duplicateMount || gen != st.localMount.gen || !st.bindingMatchesLive() || !st.isInteractive() {
						return
					}
					curState := st.mountedState
					if curState == nil || curState.recordingPeek() {
						return
					}
					curState.pendingUI = nil
					curState.core.StartImmediate()
					curState.bump()
					trigger.Focus()
					c.Announce(i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutRecordingAnnounce", nil))
				})
				bar.ObserveInput(func(ev ui.InputEvent) {
					if ui.Untrack(trigger.Focused) {
						st.observeInput(ev)
					}
				})
				trigger.OnKey(st.handleTriggerKey)

				renderRecorderTriggerBody(st, trigger, readCapSize, readCurrent, readRecording, readEffectiveDisabled)

				// Trailing conflict badge (non-compact).
				ui.Show(func() bool {
					return !st.readCompact() && activeConflictMemo.Get() != ""
				}, func() {
					renderActiveConflictBadge(st.tokReader, readSmall, activeConflictMemo.Get)
				})

				ui.Show(func() bool { return !readLeadingActions() && !readEffectiveDisabled() && readRecording() }, mountCancelRecButton)
				ui.Show(func() bool { return !readLeadingActions() && showClear() }, mountClear)
				ui.Show(func() bool { return !readLeadingActions() && showReset() }, mountReset)
			})
		})

		type inlineBannerKey struct {
			show  bool
			state *RecorderState
		}
		// Inline conflict banner when HideConflictBanner is false.
		mount.Keyed(func() inlineBannerKey {
			if st.readHideBanner() || !readHasConflict() {
				return inlineBannerKey{}
			}
			return inlineBannerKey{show: true, state: st.stateSig.Get()}
		}, func(k inlineBannerKey) {
			if !k.show || k.state == nil {
				return
			}
			renderConflictBanner(c, k.state, st.o, conflictBannerReaders{
				tokReader:    st.tokReader,
				probe:        st.probe,
				readOwnDis:   st.readOwnDis,
				readPlatform: st.readPlatform,
				readSize:     st.readSize,
				readSuppress: st.readSuppressReserved,
				reduced:      st.reduced,
				matchesLive: func(cur *RecorderState) bool {
					return st.alive && !st.duplicateMount && st.mountedState == cur && st.bindingMatchesLive()
				},
			})
		})

		// Inline validation / reserved-shortcut notice when not in conflict.
		ui.Show(func() bool {
			return !readHasConflict() && readNotice() != NoticeNone
		}, func() {
			readNoteText := func() string {
				switch readNotice() {
				case NoticeModifierRequired:
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutModifierRequired", nil)
				case NoticeReservedSystem:
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutReservedSystem", nil)
				case NoticeReservedBrowser:
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutReservedBrowser", nil)
				default:
					return ""
				}
			}
			readToneColor := func(tok *theme.Tokens) s.Color {
				switch readNotice() {
				case NoticeModifierRequired, NoticeReservedSystem:
					return tok.Status.Warning.Text
				default:
					return tok.Text.Muted
				}
			}
			ui.Row().Key("notice").
				Style(s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).
				Role(ui.RoleStatus).
				Children(func() {
					ui.Icon(icons.CircleAlert()).Style(
						s.Width(theme.IconSmall),
						s.Height(theme.IconSmall),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							tok := st.tokReader.Get()
							return s.TextColor(readToneColor(tok))
						}),
					).AccessHidden(true)
					ui.Text(readNoteText).Style(
						s.MinWidth(0),
						s.Dynamic(func() s.Attr {
							tok := st.tokReader.Get()
							return s.Of(
								s.FontSize(tok.Typography.Caption),
								s.TextColor(readToneColor(tok)),
							)
						}),
					)
				})
		})
	})
}

func resolveRecorderSurfaceColors(
	tok theme.Tokens,
	compact, small, disabled bool,
	activeCurrent Chord,
	recording, hasConflict, triggerHovered, triggerFocused bool,
) (bg, edge s.Color) {
	if compact {
		if activeCurrent.IsZero() && !recording && !hasConflict {
			edge = tok.Border.Control
			if small {
				bg = tok.Surface.Inset
			}
		}
	} else {
		bg = tok.Surface.Inset
		edge = tok.Border.Control
	}
	if !disabled {
		if triggerHovered {
			if compact {
				bg = tok.Surface.Hover
			}
			edge = tok.Border.Strong
		}
		if triggerFocused {
			edge = tok.Focus.Ring
		}
	}
	if hasConflict {
		edge = tok.Status.Warning.Border
		bg = tok.Status.Warning.Surface
	}
	if recording {
		edge = tok.Selection.Border
		bg = tok.Selection.Surface
	}
	return bg, edge
}

func renderRecorderTriggerBody(
	st *recorderController,
	trigger ui.Element,
	readCapSize func() CapSize,
	readCurrent func() Chord,
	readRecording func() bool,
	readEffectiveDisabled func() bool,
) {
	c := st.c
	pulsePace := motion.PaceOf(motion.CadenceAmbient)

	heldMods := func() []string {
		if !readRecording() {
			return nil
		}
		curState := st.stateSig.Get()
		if curState == nil {
			return nil
		}
		curState.trackMods()
		env := hostEnv()
		held := curState.core.SyncHeldModifiers(toCoreMods(c.Modifiers()), env)
		if held == 0 {
			return nil
		}
		return shortcutcore.AppendModifierParts(nil, held, toCorePlatform(st.readPlatform()), env)
	}
	mods := ui.NewMemoFunc(func() *[]string { return new(heldMods()) }, func(a, b *[]string) bool { return slices.Equal(*a, *b) })

	trigger.Children(func() {
		ui.Show(readRecording, func() {
			ui.Row().Key("recording-body").
				Style(s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceInline)).
				Children(func() {
					dot := ui.Box().
						Style(
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								sz := float32(7)
								if readCapSize() == CapSmall {
									sz = 6
								}
								return s.Of(s.Width(sz), s.Height(sz))
							}),
						).
						AccessHidden(true)

					dotInView := dot.InView(ui.InViewOptions{})
					dotAlive := true
					var stopTimer func()
					timerArmed := false

					cancelPulse := func() {
						if stopTimer != nil {
							stopTimer()
							stopTimer = nil
						}
						timerArmed = false
					}
					ui.OnCleanup(func() {
						dotAlive = false
						cancelPulse()
					})

					dot.Draw(func(p *ui.Painter, r ui.Rect) {
						tok := paintutil.PaintTokens(st.tokReader.Peek(), p.Theme())
						emphasis := paintutil.Color(p.Theme(), tok.Action.InlineText)
						recNow := st.mountedState != nil && st.mountedState.recordingPeek()
						visible := paintutil.VisibleOverlap(r, p.Visible())
						active := dotAlive && recNow && !p.Disabled() && !st.isUnavailable() &&
							!st.reduced.Peek() && !c.Instant() && !st.winHidden.Peek() && st.winActive.Peek() && visible

						alpha := float32(1)
						if active {
							wave := paintutil.CosinePulse(p.Now().Truncate(time.Millisecond), time.Second)
							alpha = 0.42 + 0.58*wave
							if !timerArmed {
								fps := pulsePace.Peek().EffectiveFPS(p.Accelerated())
								interval, _ := motion.FrameInterval(fps)
								timerArmed = true
								stopTimer = c.After(motion.FrameDelayOrDefault(interval), func() {
									timerArmed = false
									stopTimer = nil
									if dotAlive && dot.Valid() {
										dot.Repaint()
									}
								})
							}
						} else {
							cancelPulse()
						}
						p.Fill(r, emphasis.Alpha(alpha), min(r.W, r.H)/2)
					})

					type dotGateSnap struct {
						reduced   bool
						winActive bool
						winHidden bool
						inView    bool
						disabled  bool
						tok       *theme.Tokens
					}
					dotInit := false
					readers.WatchSnapshot(func() dotGateSnap {
						return dotGateSnap{
							reduced:   st.reduced.Get(),
							winActive: st.winActive.Get(),
							winHidden: st.winHidden.Get(),
							inView:    dotInView.Get(),
							disabled:  readEffectiveDisabled(),
							tok:       st.tokReader.Get(),
						}
					}, func(next, _ dotGateSnap) {
						if !dotAlive {
							return
						}
						if next.reduced || !next.winActive || next.winHidden || !next.inView || next.disabled {
							cancelPulse()
						}
						if !dotInit {
							dotInit = true
							return
						}
						if dot.Valid() {
							dot.Repaint()
						}
					})

					ui.Show(func() bool { return len(*mods.Get()) > 0 }, func() {
						ui.Row().Style(
							s.Align(s.Center),
							s.NoShrink(true),
							s.Gap(func() float32 {
								if readCapSize() == CapSmall {
									return 4
								}
								return 5
							}),
						).Children(func() {
							ui.For(func() []string { return *mods.Get() }, func(part string) string { return part }, func(part string) {
								mountKbd(capText{static: part}, KbdOptions{
									SizeFunc: readCapSize,
									Pressed:  true,
								}, true, st.tokReader)
							})
							ui.Text("…").Style(
								s.SingleLine(true),
								s.Dynamic(func() s.Attr {
									tok := st.tokReader.Get()
									return s.Of(
										s.FontSize(tok.Typography.Caption),
										s.TextColor(tok.Action.InlineText),
									)
								}),
							).AccessHidden(true)
						})
					})

					ui.Show(func() bool { return len(*mods.Get()) == 0 }, func() {
						ui.Text(st.readRecordingPrompt).Style(
							s.SingleLine(true),
							s.FontWeight(s.Medium),
							s.Dynamic(func() s.Attr {
								tok := st.tokReader.Get()
								return s.Of(
									s.FontSize(tok.Typography.Caption),
									s.TextColor(tok.Action.InlineText),
								)
							}),
						).AccessHidden(true)
					})
				})
		})

		ui.Show(func() bool { return !readRecording() && readCurrent().IsZero() }, func() {
			ui.Text(st.readPlaceholder).Key("empty-body").Style(
				s.SingleLine(true),
				paintutil.Caption(st.tokReader),
			).AccessHidden(true)
		})

		ui.Show(func() bool { return !readRecording() && !readCurrent().IsZero() }, func() {
			mountKeyCaps(readCurrent, KeysOptions{
				PlatformFunc: st.readPlatform,
				SizeFunc:     readCapSize,
				MutedFunc:    readEffectiveDisabled,
			}, true, st.tokReader).Key("bound-body")
		})
	})
}
