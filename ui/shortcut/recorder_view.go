package shortcut

import (
	"slices"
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
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderRecorderView(st *recorderController) {
	c := st.c
	outer := st.outer

	small := st.o.Size == button.Small
	capSize := CapMedium
	if small || st.o.Compact {
		capSize = CapSmall
	}
	controlHeight := st.o.Size.Height()
	if st.o.Compact && st.o.Size == button.Medium {
		controlHeight = 30
	}
	actionSize := float32(26)
	if small {
		actionSize = 24
	}
	leadingActions := st.o.Compact && st.o.AutoHideActions

	readEffectiveDisabled := func() bool {
		return st.dupSig.Get() || st.effDisabled.Get()
	}
	readCurrent := func() Chord {
		return boundChordTracked(st.displayValue)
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
			prop.ReadText(st.o.BindingID),
			prop.ReadText(st.o.Scope),
			st.o,
		)
	})

	outer.Children(func() {
		barHovered := ui.NewSignal(false).OwnedWrite()
		triggerHovered := ui.NewSignal(false).OwnedWrite()
		triggerFocused := ui.NewSignal(false).OwnedWrite()

		var bar, trigger ui.Element

		readBarActive := func() bool {
			return barHovered.Get() || (bar.Valid() && bar.FocusWithin())
		}

		var barSurfaceAttr s.Attr
		if st.o.Compact {
			barSurfaceAttr = s.Of(
				s.Width(s.Auto),
				s.MinHeight(0),
				s.Padding(0),
				s.BorderWidth(0),
				s.Background(s.Transparent),
				s.BorderColor(s.Transparent),
				s.Justify(s.End),
			)
		} else {
			barSurfaceAttr = s.Of(
				s.Width(s.Fill),
				s.MinHeight(controlHeight),
				s.Padding(0, 4, 0, 10),
				s.BorderWidth(theme.BorderWidthBase),
				s.Justify(s.Start),
				s.Dynamic(func() s.Attr {
					tok := st.tokReader.Get()
					bg, edge := resolveRecorderSurfaceColors(
						*tok,
						false,
						small,
						readEffectiveDisabled(),
						readCurrent(),
						readRecording(),
						readHasConflict(),
						triggerHovered.Get(),
						triggerFocused.Get(),
					)
					return s.Of(
						s.Radius(tok.Radius.Control),
						s.Background(bg),
						s.BorderColor(edge),
					)
				}),
			)
		}

		bar = ui.Row().
			Style(
				s.MinWidth(0),
				s.Align(s.Center),
				s.Gap(theme.SpaceMicro),
				barSurfaceAttr,
			).
			Disabled(st.dupSig).
			OnHover(func(in bool) { barHovered.Set(in) })

		bar.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if st.o.Compact || !triggerFocused.Peek() || st.isPaintUnavailable(p) || !st.winActive.Peek() {
				return
			}
			tok := paintutil.PaintTokens(st.tokReader.Peek(), p.Theme())
			tok.PaintFocusRing(p, r, tok.Radius.Control, false)
		})

		isDisabledNow := func() bool { return st.isDisabledNow() }
		identityKey := func() actionSnapshot { return st.identityKey() }

		mountActionButton := func(key, labelKey string, icon *ui.SVG, onClick func()) {
			hoveredSig := ui.NewSignal(false).OwnedWrite()
			focusedSig := ui.NewSignal(false).OwnedWrite()
			btn := button.Button(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
			}, button.Options{
				Icon: func() *ui.SVG { return icon },
				Style: button.Style{
					Variant:  button.Quiet,
					Size:     button.Small,
					IconOnly: true,
				},
			}).Key(key).
				Style(
					s.NoShrink(true),
					s.Width(actionSize),
					s.Height(actionSize),
					s.Dynamic(func() s.Attr {
						if !hoveredSig.Get() && !focusedSig.Get() {
							return s.TextColor(st.tokReader.Get().Text.Muted)
						}
						return s.Attr{}
					}),
				).
				Tooltip(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
				}).
				OnHover(func(in bool) { hoveredSig.Set(in) }).
				OnFocus(func(in bool) { focusedSig.Set(in) })

			blocked := bindActionGuard(btn, isDisabledNow, func() actionSnapshot {
				snap := st.identityKey()
				if key == "reset" {
					readers.Untrack(func() { snap.reset = readResetChord(st.o.ResetValue).Normalized() })
				}
				return snap
			})
			btn.OnClick(func() {
				if blocked() || !st.alive || st.duplicateMount || !st.identityMatchesLive() || !st.isInteractive() {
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
				Icon: icons.X,
				Style: button.Style{
					Variant:  button.Quiet,
					Size:     button.Small,
					IconOnly: true,
				},
			}).Key("cancel-rec").
				Style(
					s.NoShrink(true),
					s.Width(actionSize),
					s.Height(actionSize),
				).
				Tooltip(cancelLabel).TabStop(false).KeepFocus()

			blocked := bindActionGuard(btn, isDisabledNow, identityKey)
			btn.OnClick(func() {
				if blocked() || !st.alive || st.duplicateMount || st.isUnavailable() {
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
			readers.Untrack(func() { next = readResetChord(st.o.ResetValue) })
			st.commit(next, ChangeReset, nil, true)
		}
		clearChord := func() { st.commit(Chord{}, ChangeCleared, nil, true) }
		showActions := func() bool {
			return !st.dupSig.Get() && !readRecording() && !st.o.HideActionButtons
		}
		showReset := func() bool {
			return showActions() && prop.ReadBool(st.o.HasReset) && !readCurrent().Equal(readResetChord(st.o.ResetValue))
		}
		showClear := func() bool { return showActions() && st.o.Clearable && !readCurrent().IsZero() }
		mountReset := func() { mountActionButton("reset", "shortcutReset", icons.RotateCcw(), reset) }
		mountClear := func() { mountActionButton("clear", "shortcutClear", icons.X(), clearChord) }

		bar.Children(func() {
			if leadingActions {
				ui.Show(func() bool { return !readEffectiveDisabled() && readRecording() }, mountCancelRecButton)
				ui.Show(showReset, mountReset)
				ui.Show(func() bool { return showClear() && readBarActive() }, mountClear)
				if small {
					ui.Show(func() bool { return showClear() && !readBarActive() }, func() {
						ui.Box().Key("clear-space").
							Style(s.NoShrink(true), s.Width(actionSize), s.Height(actionSize)).
							AccessHidden(true)
					})
				}
			}

			// Leading compact conflict badge.
			if st.o.Compact {
				ui.Show(func() bool {
					return activeConflictMemo.Get() != ""
				}, func() {
					renderActiveConflictBadge(st.tokReader, small, activeConflictMemo.Get)
				})
			}

			// Trigger button.
			var triggerStyle s.Attr
			if !st.o.Compact {
				triggerStyle = s.Of(
					s.MinHeight(controlHeight-2),
					s.MinWidth(0),
					s.Grow(1),
					s.Padding(2, 6, 2, 0),
					s.Justify(s.Start),
					s.BorderWidth(0),
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.Cursor(s.CursorPointer),
					s.Disabled(s.Cursor(s.CursorDefault)),
				)
			} else {
				padY := float32(3)
				recMinW := float32(120)
				emptyMinW := float32(72)
				if small {
					padY = 2
					recMinW = 112
					emptyMinW = 60
				}
				triggerStyle = s.Of(
					s.MinHeight(controlHeight),
					s.Grow(0),
					s.Justify(s.Center),
					s.BorderWidth(theme.BorderWidthBase),
					s.Dynamic(func() s.Attr {
						tok := st.tokReader.Get()
						dis := readEffectiveDisabled()
						cursor := s.CursorPointer
						if dis {
							cursor = s.CursorDefault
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
							s.MinWidth(minW),
							s.Padding(padY, padX),
							s.Radius(tok.Radius.Control),
							s.Background(bg),
							s.BorderColor(edge),
						)
					}),
				)
			}

			trigger = ui.Row().Key("trigger").
				Style(
					s.Align(s.Center),
					s.Gap(theme.SpaceInline),
					triggerStyle,
				).
				Focusable().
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
						return base + readCurrent().Spoken(st.o.Platform)
					}
				}).
				Description(func() string {
					cur := st.stateSig.Get()
					if cur != nil && cur.Recording() {
						cur.trackMods()
						env := hostEnv()
						held := cur.core.SyncHeldModifiers(toCoreMods(c.Modifiers()), env)
						if held != 0 {
							return shortcutcore.ModifierSpoken(held, toCorePlatform(st.o.Platform), env)
						}
						return ""
					}
					return activeConflictMemo.Get()
				}).
				Disabled(st.dupSig)

			st.trigger = trigger

			trigger.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if !st.o.Compact || !triggerFocused.Peek() || st.isPaintUnavailable(p) || !st.winActive.Peek() {
					return
				}
				tok := paintutil.PaintTokens(st.tokReader.Peek(), p.Theme())
				tok.PaintFocusRing(p, r, tok.Radius.Control, false)
			})

			triggerBlocked := bindActionGuard(trigger, isDisabledNow, identityKey)
			trigger.OnHover(func(in bool) { triggerHovered.Set(in) })
			endRecording := func() {
				if st.alive && !st.duplicateMount && st.mountedState != nil && st.mountedState.recordingPeek() {
					st.mountedState.Cancel()
				}
			}
			outer.OnPressOutside(endRecording)
			trigger.OnFocus(func(in bool) {
				triggerFocused.Set(in)
				if bar.Valid() {
					bar.Repaint()
				}
				if trigger.Valid() {
					trigger.Repaint()
				}
				if !in {
					st.handledKey = ui.KeyUnknown
					endRecording()
				}
			})
			trigger.OnClick(func() {
				if triggerBlocked() || !st.alive || st.duplicateMount || !st.identityMatchesLive() || !st.isInteractive() {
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
			mount.ObserveInput(bar, func(ev ui.InputEvent) {
				if ui.Untrack(trigger.Focused) {
					st.observeInput(ev)
				}
			})
			trigger.OnKey(func(ev ui.KeyEvent) bool { return st.handleTriggerKey(ev) })

			renderRecorderTriggerBody(st, trigger, capSize, readCurrent, readRecording, readEffectiveDisabled)

			// Trailing conflict badge (non-compact).
			if !st.o.Compact {
				ui.Show(func() bool {
					return activeConflictMemo.Get() != ""
				}, func() {
					renderActiveConflictBadge(st.tokReader, small, activeConflictMemo.Get)
				})
			}

			if !leadingActions {
				ui.Show(func() bool { return !readEffectiveDisabled() && readRecording() }, mountCancelRecButton)
				ui.Show(showClear, mountClear)
				// A second press on Clear must not restore the binding.
				if !st.o.Compact && st.o.Clearable {
					ui.Show(func() bool { return showClear() && prop.ReadBool(st.o.HasReset) && !showReset() }, func() {
						ui.Box().Style(s.NoShrink(true), s.Width(actionSize)).AccessHidden(true)
					})
				}
				ui.Show(showReset, mountReset)
			}
		})

		// Inline conflict banner when HideConflictBanner is false.
		if !st.o.HideConflictBanner {
			ui.Show(readHasConflict, func() {
				renderConflictBanner(c, st.mountedState, st.o, conflictBannerEnv{
					tokReader:     st.tokReader,
					isDisabledNow: func() bool { return st.isDisabledNow() },
					identityKey:   identityKey,
					matchesLive: func(cur *RecorderState) bool {
						return st.alive && !st.duplicateMount && st.mountedState == cur && st.identityMatchesLive()
					},
				})
			})
		}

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
			readToneColor := func() s.Color {
				tok := st.tokReader.Get()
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
						s.TextColor(readToneColor),
					).AccessHidden(true)
					ui.Text(readNoteText).Style(
						s.MinWidth(0),
						paintutil.CaptionSize(st.tokReader),
						s.TextColor(readToneColor),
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
	capSize CapSize,
	readCurrent func() Chord,
	readRecording func() bool,
	readEffectiveDisabled func() bool,
) {
	c := st.c
	pulsePace := motion.PaceOf(motion.CadenceAmbient)

	dotSize := float32(7)
	modsGap := float32(5)
	if capSize == CapSmall {
		dotSize = 6
		modsGap = 4
	}

	heldMods := func() []string {
		if !readRecording() {
			return nil
		}
		cur := st.stateSig.Get()
		if cur == nil {
			return nil
		}
		cur.trackMods()
		env := hostEnv()
		held := cur.core.SyncHeldModifiers(toCoreMods(c.Modifiers()), env)
		if held == 0 {
			return nil
		}
		return shortcutcore.AppendModifierParts(nil, held, toCorePlatform(st.o.Platform), env)
	}
	mods := ui.NewMemoFunc(func() *[]string { return new(heldMods()) }, func(a, b *[]string) bool { return slices.Equal(*a, *b) })

	trigger.Children(func() {
		ui.Show(readRecording, func() {
			ui.Row().Key("recording-body").
				Style(s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceInline)).
				Children(func() {
					dot := ui.Box().
						Style(s.NoShrink(true), s.Width(dotSize), s.Height(dotSize)).
						AccessHidden(true)

					dotInView := dot.InView(ui.InViewOptions{})
					pacer := mount.NewFramePacer(c, dot)
					dotAlive := true
					ui.OnCleanup(func() { dotAlive = false })

					dot.Draw(func(p *ui.Painter, r ui.Rect) {
						tok := paintutil.PaintTokens(st.tokReader.Peek(), p.Theme())
						emphasis := paintutil.Color(p.Theme(), tok.Action.InlineText)
						recNow := st.mountedState != nil && st.mountedState.recordingPeek()
						visible := paintutil.VisibleOverlap(r, p.Visible())
						active := dotAlive && recNow && !st.isPaintUnavailable(p) &&
							!st.reduced.Peek() && !c.Instant() && st.winActive.Peek() && visible

						alpha := float32(1)
						if active {
							wave := paintutil.CosinePulse(p.Now().Truncate(time.Millisecond), time.Second)
							alpha = 0.42 + 0.58*wave
							pacer.Request(p, pulsePace.Peek())
						} else {
							pacer.Cancel()
						}
						p.Fill(r, emphasis.Alpha(alpha), min(r.W, r.H)/2)
					})

					type dotSnap struct {
						red, act, hid, inV, dis bool
						stamp                   uint64
					}
					readers.WatchAny(func() any {
						return dotSnap{
							red:   st.reduced.Get(),
							act:   st.winActive.Get(),
							hid:   st.winHidden.Get(),
							inV:   dotInView.Get(),
							dis:   readEffectiveDisabled(),
							stamp: paintutil.TokenStamp(st.tokReader.Get()),
						}
					}, func(nextRaw, prevRaw any) {
						if !dotAlive {
							return
						}
						next := nextRaw.(dotSnap)
						if next.red || !next.act || next.hid || !next.inV || next.dis {
							pacer.Cancel()
						}
						if prevRaw != nil && dot.Valid() {
							dot.Repaint()
						}
					})

					inlineTextColor := func() s.Color { return st.tokReader.Get().Action.InlineText }

					ui.Show(func() bool { return len(*mods.Get()) > 0 }, func() {
						ui.Row().Style(
							s.Align(s.Center),
							s.NoShrink(st.o.Compact), s.MinWidth(0), s.Wrap(!st.o.Compact),
							s.Gap(modsGap),
						).Children(func() {
							mount.ForStrings(func() []string { return *mods.Get() }, func(part string) {
								mountKbd(capText{static: part}, KbdOptions{
									Size:    capSize,
									Pressed: prop.True,
								}, true, st.tokReader)
							})
							ui.Text("…").Style(
								s.SingleLine(true),
								paintutil.CaptionSize(st.tokReader),
								s.TextColor(inlineTextColor),
							).AccessHidden(true)
						})
					})

					ui.Show(func() bool { return len(*mods.Get()) == 0 }, func() {
						ui.Text(st.readRecordingPrompt).Style(
							s.SingleLine(true),
							s.FontWeight(s.Medium),
							paintutil.CaptionSize(st.tokReader),
							s.TextColor(inlineTextColor),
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
			caps := mountKeyCaps(readCurrent, KeysOptions{
				Platform: st.o.Platform,
				Size:     capSize,
				Muted:    readEffectiveDisabled,
			}, true, st.tokReader).Key("bound-body")
			if !st.o.Compact {
				caps.Style(s.NoShrink(false), s.MinWidth(0), s.Wrap(true))
			}
		})
	})
}
