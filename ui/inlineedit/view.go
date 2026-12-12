package inlineedit

import (
	"math"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Preset is an explicitly activated instruction, replacing the current draft.
type Preset struct{ Label, Instruction string }

// Labels overrides localized component chrome. Empty values use the library
// catalog; application catalogs may also override the mila.inlineEdit* keys.
type Labels struct {
	Ask, Instruction, Placeholder, Submit, Stop    string
	Accept, Discard, Retry, Edit, Close            string
	Hint, Generating, Unchanged, Conflict, Failure string
}

// BarPlacement chooses which side of the selected span anchors the floating bar.
// The zero value places the bar below the selection.
type BarPlacement int

const (
	// PlacementBelow anchors the floating bar below the selected span.
	PlacementBelow BarPlacement = iota
	// PlacementAbove anchors the floating bar above the selected span.
	PlacementAbove
	// PlacementAuto anchors on whichever vertical side of the selection has more room.
	PlacementAuto
)

// Options supplies the current document and host-owned effects. OnRequest must
// schedule work, never block the UI. OnCancel cancels the supplied attempt;
// OnAccept applies Change to its original document, checking Change.Before.
// Embedded places the same controls in flow instead of a floating popover.
// Placement chooses whether the floating bar opens below, above or automatically
// on the side with more room; zero defaults to PlacementBelow.
// A nil Presets uses three localized actions; an empty slice hides them.
// ReduceMotion also disables motion for this instance, independently of the
// system preference. Partial previews appear in the bar, keeping prose stable.
type Options struct {
	Text, Description    string
	FontSize, LineHeight float32
	Placement            BarPlacement
	Embedded, ReadOnly   bool
	ReduceMotion         bool
	Labels               Labels
	Presets              []Preset
	OnRequest            func(Request)
	OnCancel             func(Request)
	OnAccept             func(Change)
	// Non-nil Func fields override the corresponding values reactively.
	StateFunc       func() *State
	TextFunc        func() string
	DescriptionFunc func() string
	ReadOnlyFunc    func() bool
	PresetsFunc     func() []Preset
	OnRequestFunc   func() func(Request)
	OnAcceptFunc    func() func(Change)
	OnCancelFunc    func() func(Request)
}

var full = st.Of(st.Width(st.Fill), st.MinWidth(0))

type documentView struct {
	Options
	state                                   *State
	owner                                   func() *State
	locale                                  func() string
	root, body, scope, panel, probe, anchor ui.Element
	hidden, visible, reduced                ui.Reader[bool]
	suspended                               *ui.Signal[bool]
	drag                                    interaction
	dragSource                              string
}

func (o Options) text() string {
	if o.TextFunc != nil {
		return o.TextFunc()
	}
	return o.Text
}

func (o Options) description() string {
	if o.DescriptionFunc != nil {
		return o.DescriptionFunc()
	}
	return o.Description
}

func (o Options) readOnly() bool {
	if o.ReadOnlyFunc != nil {
		return o.ReadOnlyFunc()
	}
	return o.ReadOnly
}

func (o Options) request() func(Request) {
	if o.OnRequestFunc != nil {
		return o.OnRequestFunc()
	}
	return o.OnRequest
}

func (o Options) accept() func(Change) {
	if o.OnAcceptFunc != nil {
		return o.OnAcceptFunc()
	}
	return o.OnAccept
}

func (o Options) cancel() func(Request) {
	if o.OnCancelFunc != nil {
		return o.OnCancelFunc()
	}
	return o.OnCancel
}

func (v *documentView) label(override, key string) func() string {
	return func() string {
		if override != "" {
			return override
		}
		return i18n.TextFor(v.locale(), "inlineEdit"+key, nil)
	}
}

func (v *documentView) current() bool {
	return v.state.view == v && v.owner() == v.state && (v.state.phase == Idle || v.state.source == v.text())
}

func (v *documentView) disabled() bool {
	if !v.probe.Valid() {
		return true
	}
	_, _, ok := v.probe.WindowToLocal(0, 0)
	return !ok
}

func (v *documentView) interactive() bool {
	return v.current() && !v.readOnly() && !v.hidden.Peek() && !v.disabled()
}

func (v *documentView) retire() {
	s := v.state
	v.drag, v.dragSource = interaction{}, ""
	if !v.Embedded && s.phase == Prompt {
		s.Discard()
	} else {
		s.retire()
	}
}

func (o Options) readingStyle(t *theme.Tokens) st.Attr {
	size, height := o.FontSize, o.LineHeight
	if !(size > 0 && size <= math.MaxFloat32) {
		size = t.Typography.ReadingSize
	}
	if !(height > 0 && height <= math.MaxFloat32) {
		height = 1.7
	}
	return st.Of(st.Font(t.Typography.ReadingFont), st.FontSize(size), st.LineHeight(height))
}

// View mounts selectable prose and rewrite controls. Select with the pointer,
// or press Ctrl/Super+K after a keyboard selection. Use TextFunc to publish
// document changes and one State per document/window. A nil State is read-only.
// Only OnAccept receives a change to apply. The host schedules and cancels work.
func View(state *State, o Options) ui.Element {
	owner := o.StateFunc
	if owner == nil {
		owner = func() *State { return state }
	}
	root := ui.Column().Style(full, st.Gap(12))
	c := ui.Current()
	root.Children(func() {
		ui.DynamicOn(owner, func(s *State) {
			reading := theme.Style(o.readingStyle)
			if s == nil {
				ui.Text(o.text).Style(full, reading).Selectable().Description(o.description)
				return
			}
			v := &documentView{Options: o, state: s, owner: owner, root: root, locale: c.Locale, hidden: c.WindowHidden(), suspended: ui.NewSignal(false), reduced: motion.Reduced(o.ReduceMotion)}
			s.view = v
			ui.OnCleanup(func() {
				if s.view == v {
					s.view = nil
					s.retire()
				}
			})
			v.mount(reading)
		})
	})
	return root
}

func (v *documentView) mount(reading st.Attr) {
	s := v.state
	c := ui.Current()
	// The floating panel lives outside the owner's disabled subtree. A
	// singular disabled transform lets it recheck the owner during delivery.
	v.probe = ui.Box().Style(st.Position(st.Absolute), st.Width(1), st.Height(1), st.Disabled(st.Skew(45, 45))).IgnoreInput(true).AccessHidden(true)
	var queued, disabled bool
	ui.Box().Style(st.Position(st.Absolute), st.Insets(0)).IgnoreInput(true).AccessHidden(true).DimDisabled(false).Draw(func(p *ui.Painter, _ ui.Rect) {
		disabled = p.Disabled()
		if queued || disabled == v.suspended.Peek() {
			return
		}
		queued = true
		c.Post(func() {
			queued = false
			if s.view == v {
				v.suspended.Set(disabled)
			}
		})
	})
	type snapshot struct {
		text     string
		serial   uint64
		phase    Phase
		readOnly bool
	}
	readers.WatchSnapshot(func() snapshot {
		s.revision().Get()
		return snapshot{v.text(), s.serial, s.phase, v.readOnly()}
	}, func(n, prev snapshot) {
		if n.text != prev.text || n.readOnly {
			v.drag, v.dragSource = interaction{}, ""
		}
		if s.phase != Idle && s.source != n.text {
			notify := s.cancellation(v.cancel())
			r, pending := s.clear()
			s.conflict = true
			s.notify()
			notify(r, pending)
		} else if n.readOnly && s.phase == Generating {
			notify := s.cancellation(v.cancel())
			r, pending := s.Stop()
			s.focusBar = false
			notify(r, pending)
		}
	})
	v.anchor = v.prose(reading).anchor
	if v.Embedded {
		v.visible = v.scope.InView(ui.InViewOptions{})
	} else {
		v.visible = v.anchor.InView(ui.InViewOptions{})
	}
	active := func() bool { return s.Phase() != Idle && s.source == v.text() && !v.readOnly() }
	unavailable := func() bool { return v.hidden.Get() || v.suspended.Get() || !v.visible.Get() }
	ui.Watch(func() bool { return active() && unavailable() }, func(off, _ bool) {
		if !off {
			return
		}
		if v.hidden.Peek() || v.suspended.Peek() {
			v.retire()
			return
		}
		// A newly selected run acquires geometry at the next layout. A formerly
		// visible anchor going offscreen can be retired immediately.
		if v.anchor.LayoutBounds().H > 0 && v.scope.LayoutBounds().H > 0 {
			v.retire()
			return
		}
		first := true
		ui.OnFrame(func(ui.Frame) bool {
			if first {
				first = false
				return true
			}
			if !v.visible.Peek() {
				v.retire()
			}
			return false
		})
	})
	ui.Show(func() bool { return s.Phase() == Idle }, func() {
		ui.Show(func() bool { s.revision().Get(); return s.conflict }, func() {
			ui.Text(v.label(v.Labels.Conflict, "Conflict")).Role(ui.RoleAlert).Style(st.TextColor(theme.Color(func(t *theme.Tokens) st.Color { return t.Status.Danger.Text })))
		}, func() {
			ui.Show(func() bool { return !v.readOnly() }, func() {
				ui.Text(v.label(v.Labels.Hint, "Hint")).Style(theme.Style(func(t *theme.Tokens) st.Attr {
					return st.Of(st.FontSize(t.Typography.Caption), st.TextColor(t.Text.Muted))
				}))
			})
		})
	})
	ui.Show(func() bool { return active() && !unavailable() }, v.bar)
}
