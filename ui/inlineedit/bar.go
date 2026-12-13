package inlineedit

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *documentView) bar() {
	c := ui.Current()
	if v.Embedded {
		panel := ui.Column().Style(full, theme.Style(func(t *theme.Tokens) st.Attr { return t.PanelStyle() }), st.Padding(12), st.Gap(8))
		v.bindPanel(panel, false)
		return
	}
	size := c.Size()
	rootSize := v.root.Size()
	r := v.anchor.Bounds()
	above := v.Placement == PlacementAbove || v.Placement == PlacementAuto && r.Y > size.Peek().Height-r.Y-r.H
	placement := ui.Placement{Side: ui.SideBottom, Align: st.Start}
	if above {
		placement.Side = ui.SideTop
		placement.Offset = 6
	}
	ui.AttachTo(v.anchor, placement, func(panel ui.Element) {
		surface.StylePopover(panel).Role(ui.RolePopup).Style(st.Width(func() float32 {
			w := rootSize.Get().Width
			if w <= 0 {
				w = v.root.LayoutBounds().W
			}
			return max(0, min(420, w, size.Get().Width-8))
		}), st.Padding(8), st.Gap(8))
		v.bindPanel(panel, above)
	})
}

func (v *documentView) bindPanel(panel ui.Element, above bool) {
	v.panel = panel
	c := ui.Current()
	panel.Style(st.Dynamic(func() st.Attr {
		if v.reduced.Get() {
			return st.Attr{}
		}
		tr := &ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}, Height: true}
		if v.Embedded {
			return ui.Animate(tr)
		}
		tr.Position, tr.Pose, tr.Opacity = true, true, true
		tr.ExitDuration = 90 * time.Millisecond
		sign := float32(1)
		if above {
			sign = -1
		}
		return st.Of(ui.Animate(tr), st.Enter(st.Opacity(.85), st.Translate(0, 3*sign)), st.Exit(st.Opacity(0), st.Translate(0, 2*sign)))
	}))
	// A detached document must not leave an animated layer over its replacement.
	ui.OnCleanup(func() {
		if v.state.phase != Idle || v.state.conflict {
			panel.Style(ui.Animate(nil))
		}
	})
	var active *controls
	var primary bool
	panel.ObserveInput(func(ev ui.InputEvent) {
		if active == nil {
			return
		}
		if v.disabled() {
			v.suspended.Set(true)
			return
		}
		switch ev.Kind {
		case ui.InputKeyDown:
			active.repeated = ev.Repeat
			active.orphan = false
		case ui.InputPointerDown:
			primary = ev.Button == 0
			active.repeated = false
			active.orphan = !primary
		case ui.InputPointerUp:
			active.orphan = ev.Button != 0 || ev.Canceled || !primary
			primary = false
		}
	})
	if !v.Embedded {
		panel.OnPressOutside(func() {
			if active != nil {
				active.orphan, active.repeated = false, false
				active.dismiss(true)
			}
		}).OverlayShortcut(0, ui.KeyEscape, func() {
			if active != nil && !c.ShortcutRepeated() && !active.composing() {
				active.orphan, active.repeated = false, false
				active.escape()
			}
		})
	}
	content := func() {
		mount.Keyed(func() interaction { v.state.revision().Get(); return v.state.interaction() }, func(target interaction) {
			if target.phase == Idle {
				return
			}
			a := &controls{documentView: v, target: target}
			active = a
			ui.OnCleanup(func() {
				if active == a {
					active = nil
				}
			})
			ui.Column().Style(full, st.Gap(8)).OnKey(a.key).Children(a.render)
		})
	}
	if v.Embedded {
		panel.Children(content)
		return
	}
	size := c.Size()
	panel.Children(func() {
		ui.ScrollView().Style(st.Width(st.Fill), st.MinHeight(0), st.Padding(4), st.MaxHeight(func() float32 {
			r := v.anchor.Bounds()
			return max(24, max(r.Y, size.Get().Height-r.Y-r.H)-54)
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
	return button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: a.ReduceMotion}
}

func (a *controls) render() {
	s := a.state
	if s.phase == Generating {
		a.working()
		return
	}
	unchanged := s.proposal != nil && s.proposal.Original() == s.proposal.Replacement()
	if s.phase != Review {
		a.prompt()
	} else {
		ui.Row().Style(full, st.Align(st.Center), st.Gap(8)).Children(func() {
			ui.Text(s.instruction()).Style(st.MaxLines(1), st.MinWidth(0), st.Grow(1), mutedLabel())
			edit := button.Button(a.label(a.Labels.Edit, "Edit"), button.Options{Style: a.quiet(), Icon: icons.Pencil()})
			a.click(edit, func() { s.EditInstruction() })
			if ui.Untrack(func() bool { return a.accept() == nil && (!unchanged || a.request() == nil) }) {
				a.focus(edit)
			}
		})
	}
	if s.proposal != nil && s.phase != Prompt {
		a.review(unchanged)
	}
}

func mutedLabel() st.Attr {
	return theme.Style(func(t *theme.Tokens) st.Attr {
		return st.Of(st.FontSize(t.Typography.Label), st.TextColor(t.Text.Muted))
	})
}

func (a *controls) working() {
	s := a.state
	ui.Row().Style(full, st.Align(st.Center), st.Gap(8)).Children(func() {
		ui.Show(a.reduced.Get, func() {
			ui.Icon(icons.Sparkles()).Style(st.Width(16), st.Height(16), st.TextColor(theme.Color(func(t *theme.Tokens) st.Color { return t.Text.Muted })))
		}, func() { spinner.Spinner(spinner.Options{Size: spinner.Small}).AccessHidden(true) })
		ui.Text(a.label(a.Labels.Generating, "Generating")).Style(st.Grow(1), st.MinWidth(0)).Role(ui.RoleStatus).Busy(true)
		stop := button.Button(a.label(a.Labels.Stop, "Stop"), button.Options{Style: a.quiet(), Icon: icons.Square()})
		a.click(stop, a.stop)
		a.focus(stop)
	})
	instruction := s.pending.Instruction
	preview := ui.NewMemo(func() *textdiff.Comparison { s.revision().Get(); return s.preview })
	ui.ScrollView().Style(st.Width(st.Fill), st.Height(64)).Children(func() {
		ui.Show(func() bool { return preview.Get() != nil }, func() {
			tok := theme.TokensOf()
			textdiff.View(nil, textdiff.Options{ComparisonReader: preview, Display: textdiff.ReplacementOnly, FontSizeReader: ui.NewMemo(func() float32 { return tok.Get().Typography.Label }), LineHeight: 1.6})
		}, func() { ui.Text(instruction).Style(mutedLabel(), st.LineHeight(1.6)) })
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
	ui.Row().Style(full, st.Align(st.Center), st.Gap(8)).Children(func() {
		ui.Icon(icons.Sparkles()).Style(st.Width(16), st.Height(16), st.TextColor(theme.Color(func(t *theme.Tokens) st.Color { return t.Action.InlineText })))
		ui.Text(a.label(a.Labels.Ask, "Ask")).Style(st.FontWeight(st.Semibold), st.Grow(1))
		close := button.IconButton(a.label(a.Labels.Close, "Close"), icons.X(), a.quiet())
		a.click(close, func() { a.dismiss(false) })
	})
	if s.phase == Failed {
		msg := a.label(a.Labels.Failure, "Failure")
		if s.problem != "" {
			problem := s.problem
			msg = func() string { return problem }
		}
		ui.Text(msg).Style(theme.Style(func(t *theme.Tokens) st.Attr {
			return st.Of(st.FontSize(t.Typography.Label), st.TextColor(t.Status.Danger.Text))
		})).Role(ui.RoleAlert)
	}
	draft := s.instruction()
	a.field = input.ActionInput(draft, input.ActionInputOptions{
		Input:      input.Options{ValueFunc: func() *ui.Signal[string] { return draft }, LabelFunc: a.label(a.Labels.Instruction, "Instruction"), PlaceholderFunc: a.label(a.Labels.Placeholder, "Placeholder")},
		ActionFunc: a.label(a.Labels.Submit, "Submit"), Icon: icons.ArrowUp(), IconOnly: true,
		OnSubmitFunc: func() func(string) {
			if strings.TrimSpace(draft.Get()) == "" || a.request() == nil {
				return nil
			}
			return a.submit
		},
	})
	// Retiring a focused native editor otherwise leaves one pending blink.
	ui.OnCleanup(func() { a.field.ReadOnly(true) })
	a.field.Element.OnKey(a.instructionKey)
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
	ui.Row().Style(st.Wrap(true), st.Gap(4)).Children(func() {
		ui.For[string, string](func() []string { return presets.Get().keys }, func(k string) string { return k }, func(k string) {
			p := presets.Peek().byKey[k]
			b := button.Button(p.Label, button.Options{Style: button.Style{Size: button.Small, DisabledFunc: func() bool { return a.request() == nil }, ReduceMotion: a.ReduceMotion}})
			a.click(b, func() {
				items := a.presets()
				if p.index < len(items) && items[p.index] == p.Preset {
					a.submit(p.Instruction)
				}
			})
		})
	})
}

func (a *controls) presets() []Preset {
	list := a.Presets
	if a.PresetsFunc != nil {
		list = a.PresetsFunc()
	}
	if list != nil {
		return slices.Clone(list)
	}
	var out []Preset
	for _, key := range []string{"Shorter", "Grammar", "Formal"} {
		out = append(out, Preset{a.label("", key)(), a.label("", key+"Prompt")()})
	}
	return out
}

func (a *controls) review(unchanged bool) {
	if unchanged {
		ui.Text(a.label(a.Labels.Unchanged, "Unchanged")).Style(theme.Style(func(t *theme.Tokens) st.Attr {
			return st.Of(st.FontSize(t.Typography.Caption), st.TextColor(t.Text.Muted))
		})).Role(ui.RoleStatus)
	}
	ui.Row().Style(st.Wrap(true), st.Gap(4)).Children(func() {
		accept := func() {
			style := a.quiet()
			if !unchanged {
				style.Variant = button.Primary
			}
			style.DisabledFunc = func() bool { return a.accept() == nil }
			b := button.Button(a.label(a.Labels.Accept, "Accept"), button.Options{Style: style, Icon: icons.Check()})
			a.click(b, a.adopt)
			if ui.Untrack(func() bool { return a.accept() != nil && (!unchanged || a.request() == nil) }) {
				a.focus(b)
			}
		}
		retry := func() {
			style := a.quiet()
			if unchanged {
				style.Variant = button.Primary
			}
			style.DisabledFunc = func() bool { return a.request() == nil }
			b := button.Button(a.label(a.Labels.Retry, "Retry"), button.Options{Style: style, Icon: icons.RotateCcw()})
			a.click(b, func() { a.submit(a.state.instruction().Peek()) })
			if unchanged && ui.Untrack(func() bool { return a.request() != nil }) {
				a.focus(b)
			}
		}
		discard := func() {
			a.click(button.Button(a.label(a.Labels.Discard, "Discard"), button.Options{Style: a.quiet()}), func() { a.dismiss(false) })
		}
		if unchanged {
			retry()
			accept()
			discard()
		} else {
			accept()
			discard()
			retry()
		}
	})
}
