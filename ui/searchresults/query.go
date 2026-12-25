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
	return v.root.Valid() && !v.hidden.Peek() && !v.isDisabledSync()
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
		ui.OnCleanup(func() {
			if st.input == field.Element {
				st.input = ui.Element{}
			}
		})
		if st.focusQuery {
			field.AutoFocus()
			st.focusQuery = false
		}
		keys := overlay.TrackPreedit(field, hub)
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
		ui.DynamicOn(func() button.Variant {
			if st.Query() != st.RanQuery() && !v.searchDisabled() {
				return button.Primary
			}
			return button.Quiet
		}, func(variant button.Variant) {
			search := button.Button(v.label("Search"), button.Options{
				Style: v.buttonStyle(variant),
			}).Disabled(func() bool { return v.searchDisabled() }).KeepFocus()
			// Keep the IME target through the entire gesture, including a commit
			// between press and release.
			v.action(search, func() activation {
				return activation{serial: st.inputEpoch, blocked: keys.Marked() || v.searchDisabled()}
			}, func(clicks int) {
				if clicks > 0 {
					search.Focus()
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
		return v.isDisabledSync() || (target != nil && target().blocked)
	}
	currentSerial := func() uint64 {
		if target == nil {
			return 0
		}
		return target().serial
	}

	var (
		blocked    bool
		blockedGen uint64
		clicks     int
		clickGen   uint64

		ptrActive, ptrReleased, ptrFocused bool
		ptrSerial, ptrFlips                uint64

		spaceDown, spaceActive, spaceFocused bool
		spaceSerial, spaceFlips              uint64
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
				spaceFocused = true
				spaceFlips = v.disFlips
				spaceSerial = currentSerial()
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace {
				clearBlocked()
				if spaceDown {
					ok := spaceActive &&
						!unavailable() &&
						spaceSerial == currentSerial() &&
						spaceFlips == v.disFlips &&
						(!spaceFocused || ui.Untrack(el.Focused))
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
				ptrFlips = v.disFlips
				ptrSerial = currentSerial()
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				clickGen++
				cg := clickGen
				clicks = ev.Clicks
				ok := ptrActive && ptrReleased &&
					!unavailable() &&
					ptrSerial == currentSerial() &&
					ptrFlips == v.disFlips &&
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
		if !unavailable() && v.available() {
			run(count)
		}
	})
}
