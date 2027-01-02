package inlineedit

import (
	"math"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Preset is an explicitly activated instruction, replacing the current draft.
type Preset struct {
	// Label is the short button caption shown for the quick action.
	Label string
	// Instruction is the rewrite prompt submitted when the preset is activated.
	Instruction string
}

// Labels overrides localized component chrome. Empty values use the library
// catalog; application catalogs may also override the mila.inlineEdit* keys.
type Labels struct {
	// Ask overrides the prompt header heading.
	Ask string
	// Instruction overrides the accessible label of the instruction input field.
	Instruction string
	// Placeholder overrides the instruction input placeholder text.
	Placeholder string
	// Submit overrides the instruction submit action label.
	Submit string
	// Stop overrides the cancel/stop button label while generating.
	Stop string
	// Accept overrides the review button label that applies the proposed replacement.
	Accept string
	// Discard overrides the review button label that dismisses the proposal.
	Discard string
	// Retry overrides the review button label that resubmits the current instruction.
	Retry string
	// Edit overrides the review button label that returns to editing the instruction.
	Edit string
	// Close overrides the prompt close button label.
	Close string
	// Hint overrides the idle helper text shown below the prose view.
	Hint string
	// Generating overrides the status text shown while awaiting a response.
	Generating string
	// Unchanged overrides the review notice shown when the proposal equals the original text.
	Unchanged string
	// Conflict overrides the alert shown when the source document changed before acceptance.
	Conflict string
	// Failure overrides the fallback error alert when a failed attempt supplies no custom message.
	Failure string
}

// BarPlacement chooses which side of the selected span anchors the floating bar.
// The zero value prefers placing the bar below the selection and flips above
// automatically when space below cannot fit.
type BarPlacement int

const (
	// PlacementBelow prefers anchoring the floating bar below the selected span
	// and flips above when space below cannot fit (zero-value default).
	PlacementBelow BarPlacement = iota
	// PlacementAbove anchors the floating bar above the selected span.
	PlacementAbove
	// PlacementAuto prefers anchoring below the selected span and flips above
	// only when space below cannot fit.
	PlacementAuto
)

// Options configures presentation and host-owned callbacks for View. OnRequest
// must schedule work, never block the UI. OnCancel cancels the supplied attempt;
// OnAccept applies Change to its original document, checking Change.Before.
// Embedded places the same controls in flow instead of a floating popover.
// Placement chooses whether the floating bar prefers below with automatic flip
// when space below cannot fit (zero default / PlacementAuto / PlacementBelow)
// or opens above (PlacementAbove).
// A nil Presets uses three localized actions; an empty slice hides them, and
// State.SetPresets updates presets dynamically. Chain .Disabled(...) on the
// returned element or an ancestor to disable editing, and configure reduced
// motion via theme.WithReducedMotion or motion.Adopt. Partial previews appear
// in the bar, keeping prose stable.
type Options struct {
	// Description sets accessible descriptive text bound to the prose element.
	Description prop.Text
	// FontSize overrides the prose font size in DIP; nonpositive uses tok.Typography.ReadingSize.
	FontSize float32
	// LineHeight overrides the prose line-height multiplier; nonpositive defaults to 1.7.
	LineHeight float32
	// Placement chooses which side of the selected span anchors the floating bar; zero prefers below and flips above when space below cannot fit.
	Placement BarPlacement
	// Embedded renders the rewrite controls inline in layout flow rather than in a floating popover.
	Embedded bool
	// ReadOnly keeps prose selectable and prevents starting or applying edits.
	// It stops even a host-started request and invokes OnCancel if supplied.
	// Unmounting alone cancels only requests started by the view.
	ReadOnly prop.Bool
	// Labels overrides individual localized chrome strings; empty fields fall back to the library catalog.
	Labels Labels
	// Presets supplies custom quick-action prompts; nil uses built-in defaults and a non-nil empty slice hides presets.
	Presets []Preset
	// OnRequest schedules host rewrite work for each submitted Request; nil disables submitting requests.
	OnRequest func(Request)
	// OnCancel notifies the host to cancel an in-flight Request when stopped, discarded, or superseded.
	OnCancel func(Request)
	// OnAccept receives an accepted Change to apply to the host document; nil disables accepting proposals.
	OnAccept func(Change)
}

var full = st.Of(st.Width(st.Fill), st.MinWidth(0))

type documentView struct {
	Options
	promptField                                    *ui.TextInputElement
	preset                                         presetReservation
	state                                          *State
	readText                                       func() string
	locale                                         func() string
	root, rootSentinel, body, scope, panel, anchor ui.Element
	tokens                                         ui.Reader[*theme.Tokens]
	availability                                   *overlay.AvailabilityGate
	reduced                                        ui.Reader[bool]
	drag                                           interaction
	dragSource                                     string
}

func (v *documentView) text() string {
	return v.readText()
}

func (v *documentView) readOnly() bool {
	return prop.ReadBool(v.ReadOnly)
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
	return v.state.view == v && (v.state.phase == Idle || v.state.source == v.text())
}

func (v *documentView) disabled() bool {
	return !v.root.Valid() || paintutil.DisabledNow(v.root, v.rootSentinel)
}

func (v *documentView) interactive(requireInView bool) bool {
	a := v.availability.Peek()
	return (!requireInView || a.InView) && !a.Hidden && !a.Disabled && !v.disabled() && v.current() && !v.readOnly()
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

func resolveReadingTypography(fontSize, lineHeight float32, t *theme.Tokens) (size, height float32) {
	size, height = fontSize, lineHeight
	if !(size > 0 && size <= math.MaxFloat32) {
		size = t.Typography.ReadingSize
	}
	if !(height > 0 && height <= math.MaxFloat32) {
		height = 1.7
	}
	return size, height
}

func readingStyleAttr(fontSize, lineHeight float32, t *theme.Tokens) st.Attr {
	size, height := resolveReadingTypography(fontSize, lineHeight, t)
	return st.Of(st.Font(t.Typography.ReadingFont), st.FontSize(size), st.LineHeight(height))
}

// View mounts selectable prose and rewrite controls. Pass the document text as
// a static string or reactive string reader (for example a *ui.Signal[string]
// or sig.Get). Select with the pointer, or press Ctrl/Super+K after a keyboard
// selection. Use one State per document/window; a nil State is read-only.
// Only OnAccept receives a change to apply. The host schedules and cancels work.
func View[S ui.StringValue](state *State, text S, o Options) ui.Element {
	readText, _, _ := readers.String(text)
	return mountView(state, readText, o)
}

func mountView(state *State, readText func() string, o Options) ui.Element {
	root := ui.Column().Style(full, st.Gap(12))
	tokens := paintutil.ObserveTheme(root)
	reading := theme.Style(func(t *theme.Tokens) st.Attr {
		return readingStyleAttr(o.FontSize, o.LineHeight, t)
	})
	if state == nil {
		root.Children(func() {
			el := ui.Text(readText).Style(full, reading).Selectable()
			mount.BindDescription(el, o.Description)
		})
		return root
	}
	c := ui.Current()
	v := &documentView{
		Options:      o,
		state:        state,
		readText:     readText,
		root:         root,
		tokens:       tokens,
		rootSentinel: paintutil.DisabledProbe(root),
		locale:       c.Locale,
	}
	state.view = v
	ui.OnCleanup(func() {
		if state.view == v {
			state.view = nil
			state.retire()
		}
		v.rootSentinel = ui.Element{}
		v.panel = ui.Element{}
		v.anchor = ui.Element{}
		v.body = ui.Element{}
		v.scope = ui.Element{}
	})
	root.Children(func() {
		v.mount(reading)
	})
	return root
}

func (v *documentView) mount(reading st.Attr) {
	s := v.state
	v.reduced = motion.Reduced()

	type snapshot struct {
		text     string
		serial   uint64
		phase    Phase
		readOnly bool
	}
	var next, prev snapshot
	readers.Watch(func() bool {
		next = snapshot{v.text(), s.serial, s.Phase(), v.readOnly()}
		return next == prev
	}, func() {
		if next.text != prev.text || next.readOnly {
			v.drag, v.dragSource = interaction{}, ""
		}
		// Cancellation can synchronously select a different passage.
		prev = next
		if next.phase != Idle && s.source != next.text {
			notify := s.cancellation(v.OnCancel)
			r, pending := s.clear()
			s.conflict = true
			s.notify()
			notify(r, pending)
		} else if next.readOnly && next.phase == Generating {
			notify := s.cancellation(v.OnCancel)
			r, pending := s.Stop()
			s.focusBar = false
			notify(r, pending)
		}
	})

	disabled := paintutil.EffectiveDisabled(v.root)
	prose := v.prose(reading)
	v.anchor = prose.anchor
	target := prose.selection
	if v.Embedded {
		target = v.scope
	}
	v.availability = overlay.TrackAvailability(target, disabled, nil)
	active := func() bool { return s.Phase() != Idle && s.source == v.text() && !v.readOnly() }
	unavailable := func() bool {
		a := v.availability.Get()
		return a.Hidden || a.Disabled || !a.InView
	}
	// A selection may start before the bar opens.
	ui.Watch(func() bool {
		a := v.availability.Get()
		return a.Hidden || a.Disabled
	}, func(blocked, _ bool) {
		if blocked {
			v.drag, v.dragSource = interaction{}, ""
		}
	})

	var checkStep int
	retireCheck := ui.OnFrame(func(ui.Frame) bool {
		if checkStep == 0 {
			checkStep = 1
			return true
		}
		if !v.availability.Peek().InView {
			v.retire()
		}
		return false
	})
	retireCheck.Stop()
	ui.OnCleanup(func() { retireCheck.Stop() })

	ui.Watch(func() bool { return active() && unavailable() }, func(off, _ bool) {
		if !off {
			retireCheck.Stop()
			return
		}
		if a := v.availability.Peek(); a.Hidden || a.Disabled {
			retireCheck.Stop()
			v.retire()
			return
		}
		// A newly selected run acquires geometry at the next layout. A formerly
		// visible anchor going offscreen can be retired immediately.
		if target.Valid() && v.scope.Valid() && target.LayoutBounds().H > 0 && v.scope.LayoutBounds().H > 0 {
			retireCheck.Stop()
			v.retire()
			return
		}
		checkStep = 0
		retireCheck.Start()
	})

	renderStatus := func() {
		ui.Show(func() bool { s.revision().Get(); return s.conflict }, func() {
			ui.Text(v.label(v.Labels.Conflict, "Conflict")).Role(ui.RoleAlert).Style(paintutil.DangerText(v.tokens))
		}, func() {
			ui.Show(func() bool { return !v.readOnly() }, func() {
				ui.Text(v.label(v.Labels.Hint, "Hint")).Style(paintutil.MutedCaption(v.tokens))
			})
		})
	}
	if v.Embedded {
		ui.Show(func() bool { return s.Phase() == Idle }, renderStatus)
	} else {
		ui.Show(func() bool { s.revision().Get(); return !v.readOnly() || s.conflict }, func() {
			hidden := func() bool { return s.Phase() != Idle }
			ui.Box().Style(
				full,
				st.Dynamic(func() st.Attr {
					if hidden() {
						return st.Opacity(0)
					}
					return st.Opacity(1)
				}),
			).AccessHidden(hidden).IgnoreInput(hidden).Children(renderStatus)
		})
	}
	ui.Show(func() bool { return active() && !unavailable() }, func() { v.bar() })
	// The host goes away before the attachment disposes its panel.
	ui.OnCleanup(func() {
		if v.panel.Valid() {
			v.panel.Style(ui.Animate(nil), st.Exit())
		}
		if v.promptField != nil && v.promptField.Valid() {
			v.promptField.ReadOnly(true)
		}
	})
}
