package calendar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type triggerOptions struct {
	session      func() (bool, uint64)
	label        prop.Text
	buttonLabel  prop.Text
	leadingIcon  func() *ui.SVG
	triggerStyle s.Attr
	textAttr     s.Attr
	clearLabel   prop.Text
	clearable    bool
	hasValue     func() bool
	captureClear func() func() bool
	readOnly     prop.Bool
}

type triggerMount struct {
	anchor   ui.Element
	row      ui.Element
	tokens   ui.Reader[*theme.Tokens]
	disabled ui.Reader[bool]
}

// mountDateTrigger renders the shared caption, trigger button, and optional
// inline clear button inside a caller-created root column without touching the
// returned trigger's native Disabled binding or ObserveInput slot.
func mountDateTrigger(
	root ui.Element,
	o triggerOptions,
	display ui.Reader[*fieldDisplay],
	onToggle func(),
	onClear func(),
) triggerMount {
	tokens := paintutil.ObserveTheme(root)
	captionSig := ui.NewSignal(ui.Element{}).OwnedWrite()
	disSig := ui.NewSignal(false).OwnedWrite()
	var anchor, triggerRow, disSentinel ui.Element
	var anchorDis ui.Reader[bool]

	effDis := readers.Pair[bool]{
		Read: disSig.Get,
		Sample: func() bool {
			if anchor.Valid() && disSentinel.Valid() && paintutil.DisabledNow(anchor, disSentinel) {
				return true
			}
			if anchorDis != nil {
				return anchorDis.Peek()
			}
			return disSig.Peek()
		},
	}

	root.Children(func() {
		if o.label != nil {
			hasLabel := ui.NewMemo(func() bool { return o.label() != "" })
			ui.Show(hasLabel, func() {
				el := ui.Text(o.label).Style(paintutil.BodySize(tokens), s.FontWeight(s.Medium))
				captionSig.Set(el)
				ui.OnCleanup(func() {
					if captionSig.Peek() == el {
						captionSig.Set(ui.Element{})
					}
				})
			})
		}

		showClearMemo := ui.NewMemo(func() bool {
			return o.clearable && o.hasValue != nil && o.hasValue() && !disSig.Get()
		})

		triggerRow = ui.Row().BaseStyle(dateFieldTriggerRowBase).Children(func() {
			btnLabel := o.buttonLabel
			if btnLabel == nil {
				btnLabel = o.label
			}
			opts := button.Options{
				Content: func() {
					if o.leadingIcon != nil {
						ui.Icon(o.leadingIcon).BaseStyle(dateFieldIconBase).AccessHidden(true)
					} else {
						ui.Icon(icons.Calendar()).BaseStyle(dateFieldIconBase).AccessHidden(true)
					}
					ui.Text(func() string { return display.Get().text }).
						BaseStyle(dateFieldTextBase).
						Style(o.textAttr, s.Dynamic(func() s.Attr {
							dm := display.Get()
							if dm.placeholder && !disSig.Get() {
								return s.TextColor(tokens.Get().Text.Muted)
							}
							return s.Attr{}
						}))
					if o.clearable {
						ui.Show(showClearMemo, func() {
							ui.Box().BaseStyle(dateFieldClearSpacerBase).AccessHidden(true)
						})
					}
					ui.Icon(icons.ChevronDown()).BaseStyle(dateFieldIconBase).AccessHidden(true)
				},
			}
			anchor = button.Button(btnLabel, opts).
				Role(ui.RolePopUpButton).
				Value(func() string {
					dm := display.Get()
					if dm.placeholder {
						return ""
					}
					return dm.text
				}).
				Style(o.triggerStyle, s.Dynamic(func() s.Attr {
					if prop.ReadBool(o.readOnly) {
						return s.Attr{}
					}
					tok := tokens.Get()
					return s.Background(themerecipe.EditableTriggerSurface(tok, tok.Action.Secondary))
				}))

			anchorDis = paintutil.EffectiveDisabled(anchor)
			disSentinel = paintutil.DisabledProbe(anchor)
			alive := mount.Alive()
			readers.WatchBool(anchorDis.Get, func(d, _ bool) {
				if *alive {
					disSig.Set(d)
				}
			})

			if o.label != nil {
				readers.WatchUint64(func() uint64 { return captionSig.Get().ID() }, func(_, _ uint64) {
					if capEl := captionSig.Peek(); anchor.Valid() && capEl.Valid() {
						anchor.LabelledBy(capEl)
					}
				})
			}

			triggerEnabled := func() bool {
				ui.Flush()
				return !effDis.Peek()
			}
			blocked := mount.GuardTargetRelease(anchor, func() func() bool {
				open, epoch := o.session()
				return func() bool {
					current, closed := o.session()
					return current == open && closed == epoch
				}
			})
			anchor.OnKey(mount.RepeatActivation)
			anchor.OnClick(func() {
				if !blocked() && triggerEnabled() && onToggle != nil {
					onToggle()
				}
			})

			if o.clearable {
				ui.Show(showClearMemo, func() {
					clearDis := func() bool { return disSig.Get() || prop.ReadBool(o.readOnly) }
					attachInlineClearButton(tokens, anchor, alive, effDis, triggerEnabled, o.clearLabel, clearDis, o.readOnly, o.captureClear, func() {
						if !triggerEnabled() || readers.PeekBool(o.readOnly) {
							return
						}
						if onClear != nil {
							onClear()
						}
					})
				})
			}
		})
	})

	ui.OnCleanup(func() {
		captionSig.Set(ui.Element{})
		anchor = ui.Element{}
		triggerRow = ui.Element{}
		disSentinel = ui.Element{}
	})

	return triggerMount{
		anchor:   anchor,
		row:      triggerRow,
		tokens:   tokens,
		disabled: effDis,
	}
}

func attachInlineClearButton(
	tokens ui.Reader[*theme.Tokens],
	anchor ui.Element,
	alive *bool,
	effDis ui.Reader[bool],
	triggerEnabled func() bool,
	label prop.Text,
	disabled func() bool,
	readOnly prop.Bool,
	captureClear func() func() bool,
	onClick func(),
) {
	c := ui.Current()
	ui.Box().
		BaseStyle(dateFieldClearWrapBase).
		PassThrough(true).
		Style(s.InsetEnd(func() float32 {
			return paintutil.NativeSpace(tokens.Get(), 3) + theme.IconDefault + 4
		})).
		Children(func() {
			clearBtn := button.IconButton(label, icons.X(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Disabled(disabled).Style(
				s.Width(22),
				s.Height(22),
				s.Radius(func() float32 { return tokens.Get().Radius.Small }),
			)
			var roEpoch uint64
			if readOnly != nil {
				readers.WatchInt(func() int {
					flags := 0
					if effDis.Get() {
						flags |= 1
					}
					if prop.ReadBool(readOnly) {
						flags |= 2
					}
					return flags
				}, func(next, prev int) {
					if next&2 != 0 && prev&2 == 0 {
						roEpoch++
					}
				})
			}
			blocked := mount.GuardTargetRelease(clearBtn, func() func() bool {
				if ui.Untrack(disabled) || effDis.Peek() || readers.PeekBool(readOnly) {
					return func() bool { return false }
				}
				epoch := roEpoch
				var checkTarget func() bool
				if captureClear != nil {
					checkTarget = captureClear()
				}
				return func() bool {
					if roEpoch != epoch || ui.Untrack(disabled) || effDis.Peek() || readers.PeekBool(readOnly) {
						return false
					}
					return checkTarget == nil || checkTarget()
				}
			})
			clearBtn.OnClick(func() {
				if blocked() || ui.Untrack(disabled) {
					return
				}
				hadFocus := ui.Untrack(clearBtn.Focused)
				hadVis := ui.Untrack(clearBtn.FocusVisible)
				if onClick != nil {
					onClick()
				}
				if !hadFocus || !*alive {
					return
				}
				if !triggerEnabled() || !*alive || !anchor.Valid() {
					return
				}
				if (clearBtn.Valid() && ui.Untrack(clearBtn.Focused)) || !windowHasFocus(c) {
					anchor.Focus(ui.FocusOptions{FocusVisible: hadVis, PreventScroll: true})
				}
			})
		})
}

type popupBinding struct {
	panel        func(func(ui.Element), ui.Placement)
	sessionSig   *ui.Signal[uint64]
	current      func(uint64) bool
	hasFocus     func() bool
	act          func() bool
	anchorLayout *overlay.AnchorLayout
}

type popupLifecycle struct {
	openSig     *ui.Signal[bool]
	closeEpoch  func() uint64
	isPresented func() bool
	triggerRow  ui.Element
	onBegin     func()
	onClose     func()
	onDiscard   func()
}

// bindDatePopup coordinates a picker's state open signal, PopoverBase open
// signal, session generation, anchor availability watch, and anchor layout.
func bindDatePopup(anchor ui.Element, disabled ui.Reader[bool], lc popupLifecycle) popupBinding {
	c := ui.Current()
	popupOpenSig := ui.NewSignal(false).OwnedWrite()
	sessionSig := ui.NewSignal(uint64(0)).OwnedWrite()
	var activeGen uint64
	var sessionSeq uint64
	var openedClosed uint64
	var panelEl ui.Element
	alive := mount.Alive()

	// Close when keyboard focus leaves both the panel and its trigger for
	// another control, while blank clicks and window blurs leave it open.
	dismissOnFocusLeave := func() {
		if !*alive || !popupOpenSig.Peek() || !c.WindowActive().Peek() ||
			(panelEl.Valid() && ui.Untrack(panelEl.FocusWithin)) || (anchor.Valid() && ui.Untrack(anchor.Focused)) {
			return
		}
		if ui.Untrack(c.Root().FocusWithin) || c.FocusInOverlay() {
			popupOpenSig.Set(false)
		}
	}
	if lc.triggerRow.Valid() {
		lc.triggerRow.OnFocusLeave(dismissOnFocusLeave)
	}

	readers.WatchUint64(func() uint64 {
		open := lc.openSig.Get()
		closed := lc.closeEpoch()
		h := stampInit()
		h = stampBool(h, open)
		h = stampUint64(h, closed)
		return h
	}, func(_, _ uint64) {
		if !*alive {
			return
		}
		if !lc.openSig.Peek() {
			if popupOpenSig.Peek() {
				activeGen = 0
				lc.onClose()
				popupOpenSig.Set(false)
			}
			return
		}
		if disabled.Peek() {
			activeGen = 0
			sessionSig.Set(0)
			lc.onDiscard()
			popupOpenSig.Set(false)
			return
		}
		closed := lc.closeEpoch()
		if !lc.isPresented() || activeGen == 0 || closed != openedClosed {
			openedClosed = closed
			sessionSeq++
			activeGen = sessionSeq
			lc.onBegin()
			sessionSig.Set(activeGen)
		}
		popupOpenSig.Set(true)
	})

	// A native dismissal is provisional until the host has seen the change.
	// A synchronous refusal keeps the mounted session and its draft.
	readers.WatchBool(popupOpenSig.Get, func(open, prev bool) {
		if *alive && !open && prev && lc.openSig.Peek() {
			lc.openSig.Set(false)
			openedClosed = lc.closeEpoch()
		}
	})

	panel := func(build func(ui.Element), placement ui.Placement) {
		var escape mount.EscapePress
		escape.Trigger(anchor, popupOpenSig.Peek)
		ui.PopoverBase(anchor, popupOpenSig, func(el ui.Element) {
			panelEl = el
			escape.Panel(el)
			el.OnFocusLeave(dismissOnFocusLeave)
			// Discard the draft after the popover captures focus for return.
			ui.OnCleanup(func() {
				if panelEl == el {
					panelEl = ui.Element{}
				}
				if *alive && activeGen != 0 && !lc.openSig.Peek() {
					activeGen = 0
					lc.onClose()
				}
			})
			build(el)
		}, placement)
	}

	act := overlay.WatchAnchorWith(anchor, overlay.WatchAnchorOptions{
		Open:     popupOpenSig,
		Disabled: disabled,
		Discard: func() {
			activeGen = 0
			sessionSig.Set(0)
			lc.onDiscard()
		},
	})
	anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(anchor), disabled)

	return popupBinding{
		panel:      panel,
		sessionSig: sessionSig,
		current: func(gen uint64) bool {
			return gen != 0 && gen == activeGen && lc.openSig.Peek() && lc.closeEpoch() == openedClosed
		},
		hasFocus: func() bool {
			return panelEl.Valid() && ui.Untrack(panelEl.FocusWithin)
		},
		act:          act,
		anchorLayout: anchorLayout,
	}
}
