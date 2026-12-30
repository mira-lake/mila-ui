package searchresults

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func (v *panelView) isDisabledSync() bool {
	if !v.root.Valid() {
		return true
	}
	if v.disProbe.Valid() {
		ui.Flush()
		if paintutil.DisabledNow(v.root, v.disProbe) {
			return true
		}
		if _, _, ok := v.root.WindowToLocal(0, 0); !ok {
			return v.effDis.Peek()
		}
		return false
	}
	return v.effDis.Peek()
}

func (v *panelView) available() bool {
	return !v.isDisabledSync() && v.gate.Peek().CanAct()
}

func (v *panelView) searchDisabled() bool {
	return v.options.OnSearch == nil || prop.ReadBool(v.options.SearchDisabled)
}

func (v *panelView) submit() {
	if v.available() && !v.searchDisabled() {
		v.options.OnSearch(v.state.Begin(v.state.query.Peek()))
	}
}

func (v *panelView) searchBar() {
	st := v.state
	hub := overlay.NewInputHub()
	bar := ui.Row().Style(v.barStyle(searchBarHeight, 6, 8))
	mount.ObserveInput(bar, func(ev ui.InputEvent) {
		hub.Dispatch(ev)
	})
	bar.Children(func() {
		ui.Icon(icons.Search()).Style(s.Size(16), paintutil.MutedText(v.tokens), s.NoShrink(true)).AccessHidden(true)
		var field *ui.TextInputElement
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			field = input.Input(st.query, input.Options{
				Appearance:  input.Borderless,
				Size:        button.Medium,
				Label:       v.label("Query"),
				Placeholder: v.label("Placeholder"),
			})
		})
		st.input = field.Element
		field.Element.OnKey(mount.RepeatEnter)
		disabled := ui.NewMemo(func() bool { return v.searchDisabled() })
		ui.OnCleanup(func() {
			if st.input == field.Element {
				st.input = ui.Element{}
			}
		})
		keys := overlay.TrackPreedit(field, hub)
		field.Element.OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyEscape || keys.Marked() || ui.Untrack(field.Composing) {
				return false
			}
			return v.escape.Handle(k)
		})
		// Undo and redo can publish text without a native change notice.
		ui.Watch(st.query.Get, func(_, _ string) { st.edited() })
		field.OnChange(func() { st.edited() }).OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyDown && k.Key != ui.KeyEnter {
				return false
			}
			if keys.Composing(k) || !v.available() {
				return true
			}
			if k.Key == ui.KeyDown && k.Mods == 0 && v.current() {
				v.back()
				return true
			}
			return false
		}).OnSubmit(func() { v.submit() })
		variant := ui.NewMemo(func() button.Variant {
			if st.Query() != st.RanQuery() && !disabled.Get() {
				return button.Primary
			}
			return button.Quiet
		})
		// Read the old button before replacement or lockout. Pointer searches
		// must leave the text input inactive so the keyboard can close.
		var search ui.Element
		restoreFocus := func() {
			if search.FocusVisible() {
				field.Focus()
			}
		}
		ui.Watch(variant.Get, func(_, _ button.Variant) { restoreFocus() })
		ui.Watch(disabled.Get, func(locked, _ bool) {
			if locked {
				restoreFocus()
			}
		})
		ui.DynamicOn(variant.Get, func(variant button.Variant) {
			search = button.Button(v.label("Search"), button.Options{
				Style: v.buttonStyle(variant),
			}).Disabled(disabled).KeepFocus()
			// Keep the IME target through the entire gesture, including a commit
			// between press and release.
			v.action(search, func() activation {
				return activation{serial: st.inputEpoch, blocked: keys.Marked() || v.searchDisabled()}
			}, func(clicks int) {
				if clicks > 0 {
					search.Focus(ui.FocusOptions{NoRing: true})
				}
				v.submit()
			})
		})
	})
}

func (v *panelView) buttonStyle(variant button.Variant) button.Style {
	return button.Style{Variant: variant, Size: button.Small}
}

type activation struct {
	serial  uint64
	blocked bool
}

// A captured primary release can arrive on a different button after a
// secondary press. Require both a matching press and a live hit on release.
// Space likewise belongs to the target visible when the key went down.
func (v *panelView) action(el ui.Element, target func() activation, run func(int)) {
	if !el.Valid() {
		return
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	unavailable := func() bool {
		return !v.available() || target().blocked
	}
	var (
		blocked    bool
		blockedGen uint64
		clicks     int
		clickGen   uint64

		ptrActive, ptrReleased, ptrFocused bool
		ptrSerial, ptrFlips                uint64

		spaceDown, spaceActive  bool
		spaceSerial, spaceFlips uint64
	)

	clearBlocked := func() {
		blockedGen++
		blocked = false
	}
	rejectRelease := func() {
		blockedGen++
		gen := blockedGen
		blocked = true
		c.Post(func() {
			if alive && blockedGen == gen {
				blocked = false
			}
		})
	}

	mount.ObserveInput(el, func(ev ui.InputEvent) {
		if !alive {
			return
		}
		switch ev.Kind {
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				ptrReleased = true
			}
		case ui.InputKeyDown:
			clearBlocked()
			if ev.Key == ui.KeySpace && !ev.Repeat && ui.Untrack(el.Focused) {
				spaceDown = true
				spaceActive = !unavailable()
				spaceFlips = v.availabilityRev
				spaceSerial = target().serial
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace {
				clearBlocked()
				if spaceDown {
					ok := spaceActive &&
						!unavailable() &&
						spaceSerial == target().serial &&
						spaceFlips == v.availabilityRev &&
						ui.Untrack(el.Focused)
					if !ok {
						rejectRelease()
					}
				}
				spaceDown = false
				spaceActive = false
			}
		}
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		if !alive {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			clearBlocked()
			ptrActive = false
			ptrReleased = false
			if ev.Button == 0 {
				ptrActive = !unavailable()
				ptrFocused = ui.Untrack(el.Focused)
				ptrFlips = v.availabilityRev
				ptrSerial = target().serial
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				clickGen++
				cg := clickGen
				clicks = ev.Clicks
				ok := ptrActive && ptrReleased &&
					!unavailable() &&
					ptrSerial == target().serial &&
					ptrFlips == v.availabilityRev &&
					(!ptrFocused || ui.Untrack(el.Focused))
				if !ok {
					rejectRelease()
				}
				c.Post(func() {
					if alive && clickGen == cg {
						clicks = 0
					}
				})
			}
			ptrActive = false
			ptrReleased = false
		case ui.PointerCancel:
			ptrActive = false
			ptrReleased = false
			clearBlocked()
		}
	}).OnClick(func() {
		count := clicks
		clicks = 0
		wasBlocked := blocked
		clearBlocked()
		if !alive || wasBlocked {
			return
		}
		if !unavailable() {
			run(count)
		}
	})
}
