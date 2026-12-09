package inlineedit

import (
	"fmt"
	"hash/fnv"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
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
}

func inlineEditPresetKey(slot int, p Preset) string {
	h := fnv.New64a()
	writeField := func(s string) {
		var buf [8]byte
		n := uint64(len(s))
		for i := range buf {
			buf[i] = byte(n >> (i * 8))
		}
		_, _ = h.Write(buf[:])
		_, _ = h.Write([]byte(s))
	}
	writeField(p.Label)
	writeField(p.Instruction)
	return fmt.Sprintf("ie-preset-%d-%016x", slot, h.Sum64())
}

func ignoreCancellation(Request) {}

func (s *State) retireFloatingBar() {
	if s.phase == Prompt {
		s.Discard()
	} else {
		s.retire()
	}
}

func (s *State) watchFloatingBar(c *ui.Context, anchor ui.Element) func() bool {
	// Completed drafts and host-started requests remain available when the
	// selection returns. Their controls can remount once the anchor is ready.
	if s.phase == Review || s.phase == Failed || (s.phase == Generating && s.cancelJob == nil) {
		ready := overlay.WatchAnchorLayout(c, anchor, anchor, nil)
		if !ready || !anchor.InView() {
			// A fresh visible anchor still awaits its first layout. Release
			// pending focus once the committed layout shows it is unavailable.
			if !ready || anchor.LayoutBounds().H > 0 {
				s.retire()
			}
			return nil
		}
	}
	return overlay.WatchAnchor(c, anchor, nil, s.retireFloatingBar)
}

// View builds selectable prose and selection-anchored rewrite controls. Select
// text with the pointer or press Ctrl/Super+K after a keyboard selection. It
// renders supplied comparisons in place and writes only through OnAccept.
// A source change discards the stale interaction and cancels its current request
// once. Use one retained State per document/window and key before calling.
// The returned Element is valid only in this build. A nil State is read-only.
func View(c *ui.Context, s *State, o Options) ui.Element {
	tok := theme.TokensOf(c)
	size, height := o.FontSize, o.LineHeight
	if !(size > 0) || math.IsInf(float64(size), 1) {
		size = tok.Typography.ReadingSize
	}
	if !(height > 0) || math.IsInf(float64(height), 1) {
		height = 1.7
	}
	if s == nil {
		reader := ui.Text(c, o.Text).Font(tok.Typography.ReadingFont).FontSize(size).LineHeight(height).FillWidth().Selectable().Description(o.Description)
		mount.Bind(c, reader, "inline-edit-state", s, nil)
		return reader
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(12)
	mount.Bind(c, root, "inline-edit-state", s, (*State).retire)
	unavailable := c.WindowHidden() || root.IsDisabled()
	if o.Embedded && !unavailable && s.phase != Idle {
		unavailable = !overlay.WatchAnchorLayout(c, root, root, nil)
	}
	if s.phase != Idle && s.source != o.Text {
		notify := s.cancellation(o.OnCancel)
		r, pending := s.Discard()
		s.conflict = true
		notify(r, pending)
		c.After(0)
	} else if unavailable {
		if o.Embedded {
			s.retire()
		} else {
			s.retireFloatingBar()
		}
	} else if o.ReadOnly && s.phase == Generating {
		notify := s.cancellation(o.OnCancel)
		r, pending := s.Stop()
		s.focusBar = false
		notify(r, pending)
	}
	pending := ui.Local(root, "inline-edit-action", func() barAction { return barAction{} })
	action := *pending
	*pending = barAction{}
	// A host cancellation handler may select a different document before
	// returning. Build this frame against its original Text snapshot.
	matched := s.phase == Idle || s.source == o.Text
	interactive := !unavailable && !o.ReadOnly && matched
	if !interactive || s.pressSource != o.Text {
		s.pressSource = ""
	}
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
		scope := ui.Column(c.Key("ie-scope-" + s.stateID())).FillWidth().MinWidth(0).Selectable()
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
			body = ui.Text(c.Key("body"), "").FillWidth().MinWidth(0).Font(tok.Typography.ReadingFont).FontSize(size).LineHeight(height).
				Selectable().Description(o.Description).Bind(&s.body).Children(func() {
				if s.phase == Idle || !matched {
					ui.Text(c, o.Text)
					return
				}
				ui.Text(c.Key("before"), s.before)
				anchor = ui.Text(c.Key(fmt.Sprintf("ie-sel-%d-%d", s.selection.Start, s.selection.End)), "").Children(func() {
					var comparison *textdiff.Comparison
					if s.phase == Review || s.phase == Failed || s.phase == Generating {
						comparison = s.proposal
					}
					if comparison != nil && comparison.Original() != comparison.Replacement() {
						diffView := textdiff.View(c.Key("diff"), comparison, textdiff.Options{FontSize: size, LineHeight: height})
						if s.phase == Generating {
							diffView.Opacity(0.55)
						}
					} else {
						selected := ui.Text(c.Key("selected"), s.selected).TextBackground(tok.Selection.TextSurface)
						if s.phase == Generating && comparison != nil {
							selected.Opacity(0.55)
						}
					}
				})
				ui.Text(c.Key("after"), s.after)
			})
		})
		if canCapture {
			target := s.interaction()
			capture := func() {
				if target == s.interaction() {
					s.capture = true
				}
			}
			scope.ObserveInput(func(ev ui.InputEvent) {
				if ev.Button != 0 || target != s.interaction() {
					return
				}
				switch ev.Kind {
				case ui.InputPointerDown:
					s.pressSource = o.Text
				case ui.InputPointerUp:
					if !ev.Canceled && s.pressSource != "" && s.pressSource == o.Text {
						capture()
					}
					s.pressSource = ""
				}
			}).OnShortcut(ui.Ctrl, ui.KeyK, capture).OnShortcut(ui.Super, ui.KeyK, capture)
		}
		var layer ui.Element
		var available func() bool
		if interactive && !o.Embedded {
			if anchor.Valid() {
				available = s.watchFloatingBar(c, anchor)
				if available == nil {
					return
				}
			}
			layer = overlay.Owner(c, "ie-layer-"+strconv.FormatUint(body.ID(), 16))
		}
		if s.phase == Idle {
			if s.conflict {
				ui.Text(c.Key("conflict"), label(o.Labels.Conflict, "Conflict")).TextColor(tok.Status.Danger.Text).Role(ui.RoleAlert)
			} else if !o.ReadOnly {
				ui.Text(c.Key("hint"), label(o.Labels.Hint, "Hint")).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			}
			return
		}
		if !anchor.Valid() || !interactive {
			return
		}
		if action.command != 0 {
			// Deliver from the document after the host finishes its tree.
			// A late disable or replacement can still retire a queued press.
			mount.ScheduleAction(c, "dispatch", func() {
				if action.target == s.interaction() && (available == nil || available()) {
					action.apply(c, s, o)
					c.After(0)
				}
			})
		}
		actions := barActions{target: s.interaction(), pending: pending}
		bar := func() {
			content := ui.Column(c.Key(fmt.Sprintf("ie-act-%s-%x-%d", actions.target.owner.stateID(), actions.target.serial, actions.target.phase))).FillWidth().MinWidth(0).Gap(8)
			input := observeBar(content)
			controls := actions
			controls.repeated = input.repeated && !input.fresh
			var editor ui.Element
			content.Children(func() {
				editor = renderBar(c, s, o, label, controls, tok)
			})
			if editor.Valid() {
				instructionKeys(c, editor, controls, o.Embedded)
			}
			if !editor.Valid() || !editor.Focused() {
				barShortcuts(content, controls, input.command)
			}
		}
		if o.Embedded {
			panel := tok.ApplyPanel(ui.Column(c.Key("bar")).FillWidth().MinWidth(0).Padding(12).Gap(8)).
				Bind(&s.bar)
			barTransition(c, panel, o.ReduceMotion, false, false)
			panel.Children(bar)
		} else {
			// The non-animated layer bounds native exit copies to this view.
			layer.Children(func() {
				_, h := c.Size()
				r := anchor.Bounds()
				spaceAbove := max(float32(0), r.Y)
				spaceBelow := max(float32(0), h-r.Y-r.H)
				above := o.Placement == PlacementAbove || (o.Placement == PlacementAuto && spaceAbove > spaceBelow)
				anchorAt, selfAt := ui.AnchorBottomStart, ui.AnchorTopStart
				if above {
					anchorAt, selfAt = ui.AnchorTopStart, ui.AnchorBottomStart
				}
				panel := ui.Box(c.Key("bar")).Role(ui.RolePopup).AttachTo(anchor, anchorAt, selfAt).Bind(&s.bar)
				_ = panel.Clicked()
				width := root.Bounds().W
				if !(width > 0) {
					w, _ := c.Size()
					width = w - 24
				}
				surface.StylePopover(c, panel).Width(max(0, min(420, width))).Padding(8).Gap(8)
				if above {
					panel.Margin(0, 0, 6, 0)
				}
				barTransition(c, panel, o.ReduceMotion, true, above)
				room := max(spaceAbove, spaceBelow) - 54
				panel.Children(func() {
					// Keep 4 DIP inset inside the clipping scroll viewport so outer
					// focus rings (2 DIP offset + 2 DIP width) on leading/bottom
					// controls stay symmetrical and unclipped.
					ui.Scroll(c.Key("bar-scroll")).FillWidth().MaxHeight(max(24, room)).MinHeight(0).Padding(4).Children(bar)
				})
				// The animated shell keeps its identity across bar replacements.
				// Its last frame owns outside presses and unscoped Escape.
				previous := ui.Local(panel, "interaction", func() interaction { return interaction{} })
				outside := panel.PressedOutside()
				escape := panel.OverlayShortcut(0, ui.KeyEscape)
				if *previous == actions.target {
					if outside {
						actions.queue(dismissOutside, "")
					} else if escape && !c.ShortcutRepeated() {
						actions.escape()
					}
				}
				*previous = actions.target
			})
		}
	})
	return root
}

func barTransition(c *ui.Context, panel ui.Element, reduced, floating, above bool) {
	if motion.Reduced(c, reduced) {
		return
	}
	transition := ui.ElementTransition{Duration: 160 * time.Millisecond, Height: true}
	if floating {
		enterY, exitY := float32(3), float32(2)
		if above {
			enterY, exitY = -3, -2
		}
		transition.Position = true
		transition.Enter = &ui.Motion{Opacity: .85, Y: enterY}
		transition.Exit = &ui.Motion{Opacity: 0, Y: exitY}
		transition.ExitDuration = 90 * time.Millisecond
	}
	panel.Transition(transition)
}

func renderBar(c *ui.Context, s *State, o Options, label func(string, string) string, actions barActions, tok theme.Tokens) ui.Element {
	var editor ui.Element
	quiet := button.Style{Size: button.Small, Variant: button.Quiet, ReduceMotion: o.ReduceMotion}
	if s.phase == Generating {
		ui.Row(c.Key("working")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			if motion.Reduced(c, o.ReduceMotion) {
				ui.Icon(c, icons.Sparkles()).Size(16, 16).TextColor(tok.Text.Muted)
			} else {
				ui.Spinner(c).Size(16, 16)
			}
			ui.Text(c, label(o.Labels.Generating, "Generating")).Grow(1).MinWidth(0).Role(ui.RoleStatus).Busy(true)
			stopButton := button.Button(c.Key("stop"), label(o.Labels.Stop, "Stop"), button.Options{Style: quiet, Icon: icons.Square()}).OnClick(actions.click(stopRewrite))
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
				textdiff.View(c.Key("partial"), s.preview, textdiff.Options{Display: textdiff.ReplacementOnly, FontSize: tok.Typography.Label, LineHeight: 1.6})
			} else {
				ui.Text(c, s.pending.Instruction).FontSize(tok.Typography.Label).TextColor(tok.Text.Muted).LineHeight(1.6)
			}
		})
		return editor
	}
	unchanged := s.proposal != nil && s.proposal.Original() == s.proposal.Replacement()
	if s.phase != Review {
		ui.Row(c.Key("heading")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Icon(c, icons.Sparkles()).Size(16, 16).TextColor(tok.Action.InlineText)
			ui.Text(c, label(o.Labels.Ask, "Ask")).FontWeight(600).Grow(1)
			button.Button(c.Key("close"), label(o.Labels.Close, "Close"), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet, IconOnly: true, ReduceMotion: o.ReduceMotion}, Icon: icons.X()}).OnClick(actions.click(dismiss))
		})
		if s.phase == Failed {
			message := s.problem
			if message == "" {
				message = label(o.Labels.Failure, "Failure")
			}
			ui.Text(c.Key("error"), message).FontSize(tok.Typography.Label).TextColor(tok.Status.Danger.Text).Role(ui.RoleAlert)
		}
		var submit func(string)
		if o.OnRequest != nil && strings.TrimSpace(s.Instruction) != "" {
			submit = actions.submit
		}
		editor = input.ActionInput(c.Key("instruction"), &s.Instruction, input.ActionInputOptions{
			Input:  input.Options{Label: label(o.Labels.Instruction, "Instruction"), Placeholder: label(o.Labels.Placeholder, "Placeholder")},
			Action: label(o.Labels.Submit, "Submit"), Icon: icons.ArrowUp(), IconOnly: true, OnSubmit: submit,
		})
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
				button.Button(c.Key(inlineEditPresetKey(i, preset)), preset.Label, button.Options{Style: button.Style{Size: button.Small, Disabled: o.OnRequest == nil, ReduceMotion: o.ReduceMotion}}).OnClick(func() { actions.submit(preset.Instruction) })
			}
		})
	} else {
		ui.Row(c.Key("instruction-summary")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, s.Instruction).SingleLine().MinWidth(0).Grow(1).FontSize(tok.Typography.Label).TextColor(tok.Text.Muted)
			edit := button.Button(c.Key("edit"), label(o.Labels.Edit, "Edit"), button.Options{Style: quiet, Icon: icons.Pencil()}).OnClick(actions.click(editInstruction))
			if s.focusBar && o.OnAccept == nil && (!unchanged || o.OnRequest == nil) {
				edit.Focus()
				s.focusBar = false
			}
		})
	}
	if s.proposal != nil && s.phase != Prompt {
		if unchanged {
			ui.Text(c.Key("unchanged"), label(o.Labels.Unchanged, "Unchanged")).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Role(ui.RoleStatus)
		}
		ui.Row(c.Key("review")).Wrap().Gap(4).Children(func() {
			acceptVariant, retryVariant := button.Primary, button.Quiet
			if unchanged {
				acceptVariant, retryVariant = button.Quiet, button.Primary
			}
			renderAccept := func() {
				acceptButton := button.Button(c.Key("accept"), label(o.Labels.Accept, "Accept"), button.Options{Style: button.Style{Size: button.Small, Variant: acceptVariant, Disabled: o.OnAccept == nil, ReduceMotion: o.ReduceMotion}, Icon: icons.Check()}).OnClick(actions.click(acceptProposal))
				if s.focusBar && o.OnAccept != nil && (!unchanged || o.OnRequest == nil) {
					acceptButton.Focus()
					s.focusBar = false
				}
			}
			renderRetry := func() {
				retryButton := button.Button(c.Key("retry"), label(o.Labels.Retry, "Retry"), button.Options{Style: button.Style{Size: button.Small, Variant: retryVariant, Disabled: o.OnRequest == nil, ReduceMotion: o.ReduceMotion}, Icon: icons.RotateCcw()}).OnClick(func() { actions.submit(s.Instruction) })
				if s.focusBar && unchanged && o.OnRequest != nil {
					retryButton.Focus()
					s.focusBar = false
				}
			}
			renderDiscard := func() {
				button.Button(c.Key("discard"), label(o.Labels.Discard, "Discard"), button.Options{Style: quiet}).OnClick(actions.click(dismiss))
			}
			if unchanged {
				renderRetry()
				renderAccept()
				renderDiscard()
			} else {
				renderAccept()
				renderDiscard()
				renderRetry()
			}
		})
	}
	return editor
}
