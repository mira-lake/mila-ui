package inlineedit

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/textdiff"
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

// Options supplies the current document and host-owned effects. OnRequest must
// schedule work, never block the UI. OnCancel cancels the supplied attempt;
// OnAccept applies Change to its original document, checking Change.Before.
// Embedded places the same controls in flow instead of a floating popover.
// A nil Presets uses three localized actions; an empty slice hides them.
// ReduceMotion also disables motion for this instance, independently of the
// system preference. Partial previews appear in the bar, keeping prose stable.
type Options struct {
	Text, Description    string
	FontSize, LineHeight float32
	Embedded, ReadOnly   bool
	ReduceMotion         bool
	Labels               Labels
	Presets              []Preset
	OnRequest            func(Request)
	OnCancel             func(Request)
	OnAccept             func(Change)
}

type barContentKey struct {
	owner  *State
	serial uint64
}

type barLayerKey uint64

func ignoreCancellation(Request) {}

// View builds selectable prose and selection-anchored rewrite controls. Select
// text with the pointer or press Ctrl/Super+K after a keyboard selection. It
// renders supplied comparisons in place and writes only through OnAccept.
// A source change discards the stale interaction and cancels its current request
// once. Use one retained State per document/window and key before calling.
// The returned Element is valid only in this build. A nil State is read-only.
func View(c *ui.Context, s *State, o Options) ui.Element {
	size, height := o.FontSize, o.LineHeight
	if !(size > 0) || math.IsInf(float64(size), 1) {
		size = 16
	}
	if !(height > 0) || math.IsInf(float64(height), 1) {
		height = 1.7
	}
	if s == nil {
		reader := ui.Text(c, o.Text).FontSize(size).LineHeight(height).FillWidth().Selectable().Description(o.Description)
		mount.Bind(c, reader, "inline-edit-state", s, nil)
		return reader
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(12)
	mount.Bind(c, root, "inline-edit-state", s, (*State).retire)
	laidOut := ui.Local(root, "inline-edit-layout", func() bool { return false })
	hasLayout := root.LayoutBounds().H > 0
	unavailable := c.WindowHidden() || root.IsDisabled() || (*laidOut && !hasLayout)
	*laidOut = *laidOut || hasLayout
	if s.phase != Idle && s.source != o.Text {
		notify := s.cancellation(o.OnCancel)
		r, pending := s.Discard()
		s.conflict = true
		notify(r, pending)
		c.After(0)
	} else if unavailable {
		if s.phase != Idle || s.capture || s.conflict {
			s.cancellation(o.OnCancel)(s.Discard())
		}
	} else if o.ReadOnly && s.phase == Generating {
		notify := s.cancellation(o.OnCancel)
		r, pending := s.Stop()
		s.focusBar = false
		notify(r, pending)
	}
	// A host cancellation handler may select a different document before
	// returning. Build this frame against its original Text snapshot.
	matched := s.phase == Idle || s.source == o.Text
	interactive := !unavailable && !o.ReadOnly && matched
	if s.focusReply && interactive {
		// Move focus with a replaced bar control only if the user is still
		// working in the bar. A provider reply can arrive while focus is elsewhere.
		s.focusBar = s.focusBar || s.bar.FocusWithin(c)
		s.focusReply = false
	}
	label := func(override, key string) string {
		if override != "" {
			return override
		}
		return i18n.Text(c, "inlineEdit"+key, nil)
	}
	root.Children(func() {
		var anchor ui.Element
		var body ui.Element
		// MyGo retains a native selection between builds. Its scope belongs
		// to this State even when another document has the same prose.
		scope := ui.Column(c.Key(s)).FillWidth().MinWidth(0).Selectable()
		canCapture := interactive && (s.phase == Idle || s.phase == Prompt)
		// SelectedTexts reads the committed frame. Capture before constructing
		// the body so this same build includes the new selection's anchor.
		capturePending := s.capture
		s.capture = false
		if canCapture && capturePending {
			parts := scope.SelectedTexts()
			if len(parts) == 1 && parts[0].Text == o.Text {
				selection := Selection{Start: parts[0].Start, End: parts[0].End}
				_ = s.Select(o.Text, selection)
			}
		}
		scope.Children(func() {
			body = ui.Text(c.Key("body"), "").FillWidth().MinWidth(0).FontSize(size).LineHeight(height).
				Selectable().Description(o.Description).Bind(&s.body).Children(func() {
				if s.phase == Idle || !matched {
					ui.Text(c, o.Text)
					return
				}
				ui.Text(c.Key("before"), s.before)
				anchor = ui.Text(c.Key("selection"), "").Children(func() {
					var comparison *textdiff.Comparison
					if s.phase == Review || s.phase == Failed || s.phase == Generating {
						comparison = s.proposal
					}
					if comparison != nil {
						textdiff.View(c.Key("diff"), comparison, textdiff.Options{FontSize: size, LineHeight: height})
					} else {
						ui.Text(c.Key("selected"), s.selected).TextBackground(c.Theme().Accent.Alpha(.16))
					}
				})
				ui.Text(c.Key("after"), s.after)
			})
		})
		if canCapture {
			capture := func() { s.capture = true }
			scope.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerUp && !ev.Canceled {
					capture()
				}
			}).OnShortcut(ui.Ctrl, ui.KeyK, capture).OnShortcut(ui.Super, ui.KeyK, capture)
		}
		var layer ui.Element
		if interactive && !o.Embedded {
			layer = overlay.Owner(c, barLayerKey(body.ID()))
		}
		if s.phase == Idle {
			if s.conflict {
				ui.Text(c.Key("conflict"), label(o.Labels.Conflict, "Conflict")).TextColor(c.Theme().Danger).Role(ui.RoleAlert)
			} else if !o.ReadOnly {
				ui.Text(c.Key("hint"), label(o.Labels.Hint, "Hint")).FontSize(12).TextColor(c.Theme().TextMuted)
			}
			return
		}
		if !anchor.Valid() || !interactive {
			return
		}
		serial := s.serial
		current := func() bool { return s.serial == serial }
		run := func() {
			if !current() || o.OnRequest == nil {
				return
			}
			if r, err := s.Begin(); err == nil {
				s.focusBar = true
				s.cancelJob = o.OnCancel
				if s.cancelJob == nil {
					s.cancelJob = ignoreCancellation
				}
				o.OnRequest(r)
			}
		}
		discard := func() {
			if current() {
				notify := s.cancellation(o.OnCancel)
				r, pending := s.Discard()
				s.body.Focus(c)
				notify(r, pending)
			}
		}
		stop := func() {
			if current() {
				s.cancellation(o.OnCancel)(s.Stop())
			}
		}
		accept := func() {
			if current() && o.OnAccept != nil {
				if change, err := s.Accept(o.Text); err == nil {
					s.body.Focus(c)
					o.OnAccept(change)
				}
			}
		}
		bar := func() {
			ui.Column(c.Key(barContentKey{s, serial})).FillWidth().MinWidth(0).Gap(8).Children(func() {
				renderBar(c, s, o, label, run, stop, discard, accept)
			})
		}
		escape := func() {
			if s.phase == Generating {
				stop()
			} else {
				discard()
			}
		}
		if o.Embedded {
			panel := ui.Column(c.Key("bar")).FillWidth().MinWidth(0).Padding(12).Gap(8).
				Background(theme.OverlaySurfaceColor(c.Theme())).Border(1, c.Theme().Border).Radius(12).
				Bind(&s.bar).
				OnShortcut(ui.Ctrl, ui.KeyEnter, accept).OnShortcut(ui.Super, ui.KeyEnter, accept).
				OnShortcut(0, ui.KeyEscape, escape)
			barTransition(c, panel, o.ReduceMotion, false)
			panel.Children(bar)
		} else {
			// The non-animated layer bounds native exit copies to this view.
			layer.Children(func() {
				panel := ui.Box(c.Key("bar")).Role(ui.RolePopup).AttachTo(anchor, ui.AnchorBottomStart, ui.AnchorTopStart).Bind(&s.bar)
				_ = panel.Clicked()
				width := root.Bounds().W
				if !(width > 0) {
					w, _ := c.Size()
					width = w - 24
				}
				surface.StylePopover(c, panel).Background(theme.OverlaySurfaceColor(c.Theme())).Width(max(0, min(420, width))).Padding(12).Gap(8).
					OnShortcut(ui.Ctrl, ui.KeyEnter, accept).OnShortcut(ui.Super, ui.KeyEnter, accept).OnShortcut(0, ui.KeyEscape, escape)
				barTransition(c, panel, o.ReduceMotion, true)
				_, h := c.Size()
				r := anchor.Bounds()
				room := max(r.Y, h-r.Y-r.H) - 62
				panel.Children(func() {
					ui.Scroll(c.Key("bar-scroll")).FillWidth().MaxHeight(max(24, room)).MinHeight(0).Children(bar)
				})
				if panel.PressedOutside() {
					// The outside press may have focused another control.
					s.cancellation(o.OnCancel)(s.Discard())
					c.After(0)
				} else if panel.OverlayShortcut(0, ui.KeyEscape) {
					escape()
					c.After(0)
				}
			})
		}
	})
	return root
}

func barTransition(c *ui.Context, panel ui.Element, reduced, floating bool) {
	if reduced || c.Preferences().ReduceMotion {
		return
	}
	transition := ui.ElementTransition{Duration: 160 * time.Millisecond, Height: true}
	if floating {
		transition.Position = true
		transition.Enter = &ui.Motion{Opacity: .85, Y: 3}
		transition.Exit = &ui.Motion{Opacity: 0, Y: 2}
		transition.ExitDuration = 90 * time.Millisecond
	}
	panel.Transition(transition)
}

func renderBar(c *ui.Context, s *State, o Options, label func(string, string) string, run, stop, discard, accept func()) {
	quiet := button.ButtonStyle{Size: button.Small, Variant: button.Quiet, ReduceMotion: o.ReduceMotion}
	if s.phase == Generating {
		ui.Row(c.Key("working")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			if o.ReduceMotion || c.Preferences().ReduceMotion {
				ui.Icon(c, icons.Sparkles()).Size(16, 16).TextColor(c.Theme().TextMuted)
			} else {
				ui.Spinner(c).Size(16, 16)
			}
			ui.Text(c, label(o.Labels.Generating, "Generating")).Grow(1).MinWidth(0).Role(ui.RoleStatus).Busy(true)
			stopButton := button.Button(c.Key("stop"), label(o.Labels.Stop, "Stop"), button.ButtonOptions{Style: quiet, Icon: icons.Square()}).OnClick(stop)
			// Submitting removes the input or retry button. Keep the new
			// bar in the keyboard scope so Escape can still stop the attempt.
			if s.focusBar {
				stopButton.Focus()
				s.focusBar = false
			}
		})
		// Reserve a bounded stream viewport from the first response onward.
		// Incomplete prefixes are new text, not deletions of the unseen tail.
		ui.Scroll(c.Key("stream")).FillWidth().Height(64).Children(func() {
			if s.preview != nil {
				textdiff.View(c.Key("partial"), s.preview, textdiff.Options{Display: textdiff.ReplacementOnly, FontSize: 13, LineHeight: 1.6})
			} else {
				ui.Text(c, s.pending.Instruction).FontSize(13).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
		})
		return
	}
	if s.phase != Review {
		ui.Row(c.Key("heading")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Icon(c, icons.Sparkles()).Size(16, 16).TextColor(c.Theme().Accent)
			ui.Text(c, label(o.Labels.Ask, "Ask")).FontWeight(600).Grow(1)
			button.Button(c.Key("close"), label(o.Labels.Close, "Close"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet, IconOnly: true, ReduceMotion: o.ReduceMotion}, Icon: icons.X()}).OnClick(discard)
		})
		if s.phase == Failed {
			message := s.problem
			if message == "" {
				message = label(o.Labels.Failure, "Failure")
			}
			ui.Text(c.Key("error"), message).FontSize(13).TextColor(c.Theme().Danger).Role(ui.RoleAlert)
		}
		var submit func(string)
		if o.OnRequest != nil && strings.TrimSpace(s.Instruction) != "" {
			submit = func(string) { run() }
		}
		editor := input.ActionInput(c.Key("instruction"), &s.Instruction, input.ActionInputOptions{
			Input:  input.InputOptions{Label: label(o.Labels.Instruction, "Instruction"), Placeholder: label(o.Labels.Placeholder, "Placeholder")},
			Action: label(o.Labels.Submit, "Submit"), Icon: icons.ArrowUp(), IconOnly: true, Submit: submit,
		})
		// The OS handles its candidate window. Keep these keys inside the
		// instruction field while the SDK still reports a composition.
		if editor.Composing() {
			consume := func() {}
			editor.OnShortcut(0, ui.KeyEscape, consume).
				OnShortcut(ui.Ctrl, ui.KeyEnter, consume).OnShortcut(ui.Super, ui.KeyEnter, consume)
		}
		if s.focusBar {
			editor.Focus()
			s.focusBar = false
		}
		presets := o.Presets
		if presets == nil {
			presets = []Preset{{i18n.Text(c, "inlineEditShorter", nil), i18n.Text(c, "inlineEditShorterPrompt", nil)}, {i18n.Text(c, "inlineEditGrammar", nil), i18n.Text(c, "inlineEditGrammarPrompt", nil)}, {i18n.Text(c, "inlineEditFormal", nil), i18n.Text(c, "inlineEditFormalPrompt", nil)}}
		}
		ui.Row(c.Key("presets")).Wrap().Gap(4).Children(func() {
			for i, preset := range presets {
				key := struct {
					slot int
					Preset
				}{i, preset}
				button.Button(c.Key(key), preset.Label, button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Disabled: o.OnRequest == nil, ReduceMotion: o.ReduceMotion}}).OnClick(func() { s.Instruction = preset.Instruction; run() })
			}
		})
	} else {
		ui.Row(c.Key("instruction-summary")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, s.Instruction).SingleLine().MinWidth(0).Grow(1).FontSize(13).TextColor(c.Theme().TextMuted)
			button.Button(c.Key("edit"), label(o.Labels.Edit, "Edit"), button.ButtonOptions{Style: quiet, Icon: icons.Pencil()}).OnClick(func() { s.EditInstruction() })
		})
	}
	if s.proposal != nil && s.phase != Prompt {
		if s.proposal.Original() == s.proposal.Replacement() {
			ui.Text(c.Key("unchanged"), label(o.Labels.Unchanged, "Unchanged")).FontSize(12).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
		}
		ui.Row(c.Key("review")).Wrap().Gap(4).Children(func() {
			acceptButton := button.Button(c.Key("accept"), label(o.Labels.Accept, "Accept"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Primary, Disabled: o.OnAccept == nil, ReduceMotion: o.ReduceMotion}, Icon: icons.Check()}).OnClick(accept)
			if s.focusBar {
				acceptButton.Focus()
				s.focusBar = false
			}
			button.Button(c.Key("discard"), label(o.Labels.Discard, "Discard"), button.ButtonOptions{Style: quiet}).OnClick(discard)
			button.Button(c.Key("retry"), label(o.Labels.Retry, "Retry"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.OnRequest == nil, ReduceMotion: o.ReduceMotion}, Icon: icons.RotateCcw()}).OnClick(run)
		})
	}
}
