package searchresults

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
)

func (v *panelView) available() bool {
	return v.root.Valid() && !v.hidden.Peek() && !v.probe.IsDisabledSync()
}

func (v *panelView) searchDisabled() bool {
	return v.options.OnSearch == nil || readers.Resolve(false, v.options.SearchDisabledFunc)
}

func (v *panelView) submit() {
	if v.available() && !v.searchDisabled() {
		v.options.OnSearch(v.state.Begin(v.state.query.Peek()))
	}
}

func (v *panelView) searchBar() {
	st := v.state
	hub := overlay.NewInputHub()
	ui.Row().Style(v.barStyle(searchBarHeight, 6, 8)).ObserveInput(hub.Dispatch).Children(func() {
		ui.Icon(icons.Search()).Style(s.Size(16), s.TextColor(v.muted), s.NoShrink(true)).AccessHidden(true)
		var field *ui.TextInputElement
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			field = input.Input(st.query, input.Options{Appearance: input.Borderless, Size: button.Medium, LabelFunc: v.label("Query"), PlaceholderFunc: v.label("Placeholder")})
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
		field.OnChange(st.edited).OnTextKey(func(k ui.TextKey) bool {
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
		}).OnSubmit(v.submit)
		style := v.buttonStyle(button.Quiet)
		style.VariantFunc = func() button.Variant {
			if st.Query() != st.RanQuery() && !v.searchDisabled() {
				return button.Primary
			}
			return button.Quiet
		}
		search := button.Button(v.label("Search"), button.Options{Style: style}).Disabled(v.searchDisabled).KeepFocus()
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
}

func (v *panelView) buttonStyle(variant button.Variant) button.Style {
	return button.Style{Variant: variant, Size: button.Small, ReduceMotionFunc: v.reduce}
}

type activation struct {
	serial  uint64
	blocked bool
}

// A captured primary release can arrive on a different button after a
// secondary press. Require both a matching press and a live hit on release.
// Space likewise belongs to the target visible when the key went down.
func (v *panelView) action(el ui.Element, target func() activation, run func(int)) {
	c := ui.Current()
	guard := mount.GuardPress(el, v.probe, func() uint64 { return target().serial }, func() bool { return target().blocked })
	var clicks int
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerRelease && ev.Button == 0 {
			clicks = ev.Clicks
			c.Post(func() { clicks = 0 })
		}
	}).OnClick(func() {
		count := clicks
		clicks = 0
		if guard.AllowClick() && v.available() {
			run(count)
		}
	})
}
