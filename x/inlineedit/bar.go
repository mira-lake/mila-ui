package inlineedit

import (
	"math"
	"strconv"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Keep host actions in place through the default 500 ms
// double-click window. Slow reviews can use their natural height.
const presetDoubleClick = time.Second / 2

type presetReservation struct {
	request uint64
	height  float32
	clicked time.Time
}

const (
	controlGap = 8
	// Outside the scroll area, leave room for popover chrome and window edges.
	panelClearance = 54
	// The bar can scroll once there is space for two rows of controls.
	minBarRoom = panelClearance + 2*theme.ControlHeightSmall
	// Header, input, two rows of presets, gaps and scroll padding.
	promptRoom = panelClearance + 3*theme.ControlHeightSmall + theme.ControlHeightMedium +
		2*theme.SpaceTight + 3*theme.SpaceMicro
)

func (v *documentView) bar() {
	c := ui.Current()
	if v.Embedded {
		panel := ui.Column().Style(full, paintutil.Panel(v.tokens), st.Padding(12), st.Gap(8))
		v.bindPanel(panel, false)
		return
	}
	size := c.Size()
	rootSize := v.root.Size()
	above := v.Placement == PlacementAbove
	placement := ui.Placement{Side: ui.SideBottom, Align: st.Start, Offset: 6}
	if above {
		placement.Side = ui.SideTop
	}
	ui.AttachTo(v.anchor, placement, func(panel ui.Element) {
		surface.StylePopover(panel).Role(ui.RolePopup).Style(st.Width(func() float32 {
			w := rootSize.Get().Width
			if w <= 0 {
				w = v.root.LayoutBounds().W
			}
			return max(0, min(460, w, size.Get().Width-8))
		}), st.Padding(8), st.Gap(8))
		v.bindPanel(panel, above)
	})
}

func (v *documentView) bindPanel(panel ui.Element, above bool) {
	v.panel = panel
	v.preset = presetReservation{}
	c := ui.Current()
	panel.Style(st.Dynamic(func() st.Attr {
		if v.reduced.Get() {
			return st.Attr{}
		}
		tr := &ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}, Height: true}
		if v.Embedded {
			return ui.Animate(tr)
		}
		tr.Position, tr.Pose, tr.Opacity, tr.Flip = true, true, true, true
		tr.ExitDuration = 90 * time.Millisecond
		sign := float32(1)
		if above {
			sign = -1
		}
		return st.Of(ui.Animate(tr), st.Enter(st.Opacity(.85), st.Translate(0, 3*sign)), st.Exit(st.Opacity(0), st.Translate(0, 2*sign)))
	}))
	ui.OnCleanup(func() {
		if v.panel == panel {
			v.panel = ui.Element{}
		}
	})
	var active, first *controls
	var primary bool
	mount.ObserveInput(panel, func(ev ui.InputEvent) {
		if active == nil {
			return
		}
		if v.disabled() {
			v.retire()
			return
		}
		switch ev.Kind {
		case ui.InputKeyDown:
			active.pointer = false
			active.repeated = ev.Repeat
			active.orphan = false
		case ui.InputKeyUp:
			active.repeated = false
		case ui.InputPointerDown:
			if ev.Clicks <= 1 {
				first = active
			}
			primary = ev.Button == 0
			active.pointer, active.repeated, active.orphan = false, false, false
		case ui.InputPointerUp:
			a := active
			a.orphan = ev.Button != 0 || ev.Canceled || !primary || first != a
			a.pointer = !a.orphan
			primary = false
			// Native clicks follow release synchronously. A later accessibility
			// action must not inherit the pointer's source or rejection.
			c.Post(func() { a.pointer, a.orphan = false, false })
		}
	})
	if !v.Embedded {
		// While reviewing, the prose and its attached panel form one target.
		dismissOutside := func(review bool) {
			if active == nil {
				return
			}
			phase := active.target.phase
			if (phase == Review || phase == Failed) == review {
				active.orphan, active.repeated = false, false
				active.dismiss(true)
			}
		}
		v.scope.OnPressOutside(func() { dismissOutside(true) })
		ui.OnCleanup(func() { v.scope.OnPressOutside(nil) })
		panel.OnPressOutside(func() { dismissOutside(false) }).OverlayShortcut(0, ui.KeyEscape, func() {
			if active != nil && !c.ShortcutRepeated() && !active.composing() {
				active.orphan, active.repeated = false, false
				active.escape()
			}
		})
	}
	content := func() {
		key := func() uint64 {
			v.state.revision().Get()
			return v.state.interactionKey()
		}
		// Sample focus just before replacing the controls. The host can move
		// it later in the same event that changed the phase.
		ui.Watch(key, func(_, _ uint64) {
			if active == nil || active.target == v.state.interaction() {
				return
			}
			if v.state.phase != Idle && (panel.FocusWithin() || !v.Embedded && !c.FocusInOverlay() && !c.Root().FocusWithin()) {
				v.state.focusBar = true
			}
			if active.field != nil && active.field.Valid() {
				active.field.ReadOnly(true)
			}
		})
		mount.KeyedUint64(key, func(_ uint64) {
			target := v.state.interaction()
			if target.phase == Idle {
				return
			}
			a := &controls{documentView: v, target: target}
			active = a
			ui.OnCleanup(func() {
				if first == a {
					first = nil
				}
				if active == a {
					active = nil
				}
			})
			fastReview := target.phase == Review && c.Now().Sub(v.preset.clicked) < presetDoubleClick
			if v.preset.request != target.serial || !(target.phase == Generating || fastReview) {
				v.preset = presetReservation{}
			}
			ui.Column().Style(full, st.Gap(controlGap), st.MinHeight(v.preset.height)).
				OnKey(func(k ui.KeyEvent) bool { return a.key(k) }).
				Children(func() { a.render() })
		})
	}
	if v.Embedded {
		panel.Children(content)
		return
	}
	size := c.Size()
	bounds := overlay.WatchAnchorLayout(v.anchor).Bounds()
	panel.Children(func() {
		ui.ScrollView().Style(st.Width(st.Fill), st.MinHeight(0), st.Padding(4), st.MaxHeight(func() float32 {
			r := bounds.Get()
			return max(24, max(r.Y, size.Get().Height-r.Y-r.H)-panelClearance)
		})).Children(content)
	})
}

func (a *controls) focus(el ui.Element) {
	if a.state.focusBar && a.target == a.state.interaction() {
		a.state.focusBar = false
		el.Focus()
	}
}

func (a *controls) quiet() button.Style {
	return button.Style{Variant: button.Quiet, Size: button.Small}
}

func (a *controls) render() {
	s := a.state
	if s.phase == Generating {
		a.working()
		return
	}
	unchanged := s.proposal != nil && s.proposal.Original() == s.proposal.Replacement()
	deleting := s.proposal != nil && !unchanged && s.proposal.Replacement() == ""
	if s.phase != Review {
		a.prompt()
	} else {
		ui.Row().Style(full, st.Align(st.Center), st.Gap(8)).Children(func() {
			ui.Text(s.instruction()).Style(st.MaxLines(1), st.MinWidth(0), st.Grow(1), paintutil.LabelSize(a.tokens), paintutil.MutedText(a.tokens))
			edit := button.Button(a.label(a.Labels.Edit, "Edit"), button.Options{Style: a.quiet(), Icon: icons.Pencil})
			fitAction(edit, 50)
			a.click(edit, func() { s.EditInstruction() })
			if a.OnAccept == nil && !deleting && (!unchanged || a.OnRequest == nil) {
				a.focus(edit)
			}
		})
	}
	if s.proposal != nil && s.phase != Prompt {
		a.review(unchanged, deleting)
	}
}

func (a *controls) working() {
	s := a.state
	ui.Row().Style(full, st.Align(st.Center), st.Gap(8)).Children(func() {
		ui.Show(a.reduced.Get, func() {
			ui.Icon(icons.Sparkles()).Style(st.Width(16), st.Height(16), paintutil.MutedText(a.tokens))
		}, func() { spinner.Spinner(spinner.Options{Size: spinner.Small}).AccessHidden(true) })
		ui.Text(a.label(a.Labels.Generating, "Generating")).Style(st.SingleLine(true), st.MinWidth(0)).Role(ui.RoleStatus).Busy(true).TooltipTruncated()
		stop := button.Button(a.label(a.Labels.Stop, "Stop"), button.Options{Style: a.quiet(), Icon: icons.Square})
		fitAction(stop, 50)
		a.click(stop, func() { a.stop() })
		a.focus(stop)
	})
	instruction := s.pending.Instruction
	preview := ui.NewMemo(func() *textdiff.Comparison { s.revision().Get(); return s.preview })
	ui.ScrollView().Style(st.Width(st.Fill), st.Height(64)).Children(func() {
		ui.Show(func() bool { return preview.Get() != nil }, func() {
			textdiff.View(preview.Get, textdiff.Options{Display: textdiff.ReplacementOnly, Compact: true, LineHeight: 1.6})
		}, func() {
			ui.Text(instruction).Style(paintutil.LabelSize(a.tokens), paintutil.MutedText(a.tokens), st.LineHeight(1.6))
		})
	})
}

type option struct {
	Preset
	index int
}

// String returns the compact key shown in the automation tree.
func (p option) String() string {
	return keyutil.HashKey("inlineedit-preset-", p.Label, p.Instruction, strconv.Itoa(p.index))
}

func (a *controls) prompt() {
	s := a.state
	header := ui.Row().Style(full, st.Align(st.Center), st.Gap(8)).Children(func() {
		ui.Icon(icons.Sparkles()).Style(st.Width(16), st.Height(16), st.TextColor(func() st.Color { return a.tokens.Get().Action.InlineText }))
		ui.Text(a.label(a.Labels.Ask, "Ask")).Style(st.FontWeight(st.Semibold), st.Grow(1))
		closeBtn := button.IconButton(a.label(a.Labels.Close, "Close"), icons.X(), a.quiet())
		a.click(closeBtn, func() { a.dismiss(false) })
	})
	var alert ui.Element
	if s.phase == Failed {
		msg := a.label(a.Labels.Failure, "Failure")
		if s.problem != "" {
			problem := s.problem
			msg = func() string { return problem }
		}
		alert = ui.Text(msg).Style(paintutil.LabelSize(a.tokens), paintutil.DangerText(a.tokens)).Role(ui.RoleAlert)
	}
	draft := s.instruction()
	var submit func(string)
	if a.OnRequest != nil {
		submit = func(text string) { a.submit(text, 0) }
	}
	a.field = input.ActionInput(draft, input.ActionInputOptions{
		Input:  input.Options{Label: a.label(a.Labels.Instruction, "Instruction"), Placeholder: a.label(a.Labels.Placeholder, "Placeholder")},
		Action: a.label(a.Labels.Submit, "Submit"), Icon: icons.ArrowUp, IconOnly: true,
		OnSubmit: submit,
	})
	a.documentView.promptField = a.field
	ui.OnCleanup(func() {
		if a.documentView.promptField == a.field {
			a.documentView.promptField = nil
		}
	})
	a.field.Element.OnKey(func(k ui.KeyEvent) bool { return a.instructionKey(k) })
	a.field.SetTextSelection(math.MaxInt, math.MaxInt)
	a.focus(a.field.Element)
	type presetList struct {
		keys  []string
		byKey map[string]option
	}
	presets := ui.NewMemoFunc(func() *presetList {
		list := a.presets()
		out := &presetList{make([]string, len(list)), make(map[string]option, len(list))}
		for i, item := range list {
			p := option{item, i}
			out.keys[i] = p.String()
			out.byKey[out.keys[i]] = p
		}
		return out
	}, nil)
	var row ui.Element
	row = a.presetRow(func() bool { return len(presets.Get().keys) != 0 }, func() {
		mount.ForStrings(func() []string { return presets.Get().keys }, func(k string) {
			p := presets.Peek().byKey[k]
			b := button.Button(p.Label, button.Options{Style: button.Style{Size: button.Small}})
			fitAction(b, 100)
			if a.OnRequest == nil {
				b.Disabled(true)
			}
			a.click(b, func() {
				items := a.presets()
				if p.index < len(items) && items[p.index] == p.Preset {
					var height float32
					if a.Embedded && a.pointer {
						// Keep host actions below the clicked preset even when
						// a failure message above it disappears.
						r := row.LayoutBounds()
						top := header.LayoutBounds().Y
						height = r.Y + r.H - top
						if alert.Valid() {
							clicked := b.LayoutBounds()
							height = max(height-alert.LayoutBounds().H-controlGap, clicked.Y+clicked.H-top)
						}
					}
					a.submit(p.Instruction, height)
				}
			})
		})
	})
}

func fitAction(b ui.Element, percent float32) {
	b.Style(st.MinWidth(0), st.MaxWidth(st.Percent(percent))).TooltipTruncated()
}

func (a *controls) presetRow(hasPresets func() bool, content func()) ui.Element {
	if a.OnAccept == nil {
		return ui.Row().Style(full, st.Wrap(true), st.Gap(4)).Children(content)
	}
	// Reserve the wider of the two possible review actions so neither can
	// replace a preset under the pointer. Both sides keep room at narrow widths.
	c := ui.Current()
	accept := a.label(a.Labels.Accept, "Accept")
	remove := a.label(a.Labels.Accept, "DeleteSelection")
	return ui.Row().Style(full).Children(func() {
		ui.Row().Style(st.Width(0), st.Grow(1), st.Wrap(true), st.Gap(4)).Children(content)
		ui.Spacer().Style(st.Grow(0), st.NoShrink(true), st.MaxWidth(st.Percent(50)), st.Width(func() float32 {
			if !hasPresets() {
				return 0
			}
			tok := a.tokens.Get()
			pad, gap := buttonface.SizeSpacing(button.Small, tok)
			font := buttonface.FontSize(tok, buttonface.Style{Size: button.Small})
			label := accept()
			width := buttonface.MeasureLabelWidth(c, tok, label, font)
			if other := remove(); other != label {
				width = max(width, buttonface.MeasureLabelWidth(c, tok, other, font))
			}
			return width + 2*(pad+theme.BorderWidthBase) + button.Small.IconSize() + gap + theme.SpaceMicro
		}))
	})
}

func (a *controls) presets() []Preset {
	_ = a.state.presetsRevision().Get()
	if a.state.hasPresets {
		return a.state.presets
	}
	if a.Presets != nil {
		return a.Presets
	}
	var out []Preset
	for _, key := range []string{"Shorter", "Grammar", "Formal"} {
		out = append(out, Preset{a.label("", key)(), a.label("", key+"Prompt")()})
	}
	return out
}

func (a *controls) review(unchanged, deleting bool) {
	if unchanged {
		ui.Text(a.label(a.Labels.Unchanged, "Unchanged")).Style(paintutil.MutedCaption(a.tokens)).Role(ui.RoleStatus)
	}
	ui.Row().Style(full, st.Wrap(true), st.Justify(st.End), st.Gap(4)).Children(func() {
		if !unchanged {
			s := a.state
			read, changes := a.label("", "ReadRevision"), a.label("", "ShowChanges")
			mode := button.Button(func() string {
				s.revision().Get()
				if s.readRevision {
					return changes()
				}
				return read()
			}, button.Options{Style: a.quiet()})
			fitAction(mode, 100)
			a.click(mode, func() {
				s.readRevision = !s.readRevision
				s.notify()
			})
		}
		retryStyle, acceptStyle := a.quiet(), a.quiet()
		if unchanged {
			retryStyle.Variant = button.Primary
		} else {
			acceptStyle.Variant = button.Primary
		}
		retry := button.Button(a.label(a.Labels.Retry, "Retry"), button.Options{Style: retryStyle, Icon: icons.RotateCcw})
		fitAction(retry, 100)
		if a.OnRequest == nil {
			retry.Disabled(true)
		}
		a.click(retry, func() { a.submit(a.state.instruction().Peek(), 0) })
		if unchanged && a.OnRequest != nil {
			a.focus(retry)
		}

		// Keep acceptance at the trailing edge, away from presets and retry.
		ui.Spacer()
		discard := button.Button(a.label(a.Labels.Discard, "Discard"), button.Options{Style: a.quiet()})
		fitAction(discard, 100)
		a.click(discard, func() { a.dismiss(false) })
		action := "Accept"
		if deleting {
			action = "DeleteSelection"
		}
		accept := button.Button(a.label(a.Labels.Accept, action), button.Options{Style: acceptStyle, Icon: icons.Check})
		fitAction(accept, 50)
		if a.OnAccept == nil {
			accept.Disabled(true)
		}
		a.click(accept, func() { a.adopt() })
		if deleting {
			a.focus(discard)
		} else if a.OnAccept != nil && (!unchanged || a.OnRequest == nil) {
			a.focus(accept)
		}
	})
}
