package toolcall

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const disclosureFocusRingInset float32 = 2

func (p *toolCallHeaderParams) bindDisclosure(box, head ui.Element, env toolCallActivityEnv) {
	expanded := p.expanded
	head.Expanded(expanded.Get)
	ringTarget := head
	if p.hasFilters {
		head.FocusRing(false)
		ringTarget = box
	}
	ui.Effect(func() {
		tok := env.tokens.Get()
		if !ringTarget.Valid() {
			return
		}
		el := tok.ConfigureFocusRing(ringTarget, false).FocusRingOffset(-max(tok.Focus.Width, 2) - disclosureFocusRingInset)
		if p.hasFilters {
			el.FocusRing(false)
		}
	})
	if p.hasFilters {
		type focusRingSnap struct {
			visible  bool
			disabled bool
			stamp    uint64
		}
		paintutil.Bind(func() focusRingSnap {
			return focusRingSnap{
				visible:  head.Valid() && head.FocusVisible(),
				disabled: env.disabled.Get(),
				stamp:    paintutil.TokenStamp(env.tokens.Get()),
			}
		}, box)
		box.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			if !head.Valid() || !ui.Untrack(head.FocusVisible) || pt.Disabled() || ui.Untrack(env.disabled.Get) {
				return
			}
			tok := paintutil.PainterTokens(pt.Theme(), env.tokens.Peek())
			pt.FocusRing(r, theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase))
		})
	}
	bindCardToggle(head, expanded.Peek, func() {
		if !env.syncDisabled() && !env.gate.Peek().Hidden {
			expanded.Set(!expanded.Peek())
		}
	})
	ui.OnCleanup(func() {
		box = ui.Element{}
		head = ui.Element{}
		ringTarget = ui.Element{}
	})
}

// A reveal or dismissal during the press may already have applied the toggle.
func bindCardToggle(b ui.Element, current func() bool, toggle func()) {
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		before := current()
		return func() bool { return current() == before }
	})
	b.OnKey(mount.RepeatActivation).OnClick(func() {
		if !blocked() {
			toggle()
		}
	})
}

func bindToolHeaderHover(
	box, head ui.Element, alive *bool, split, hasFilters bool,
	state ui.Reader[*cardcore.HeaderState], disabled ui.Reader[bool],
) (hovered, rowHovered ui.Reader[bool]) {
	track := func(el ui.Element) *ui.Signal[bool] {
		over := ui.NewSignal(false).OwnedWrite()
		el.OnHover(func(in bool) {
			if *alive {
				over.Set(in)
			}
		})
		return over
	}
	overBox := track(box)
	overHead := overBox
	if split {
		overHead = track(head)
	}
	// Filters share the box but do not highlight the disclosure.
	hovered = ui.NewMemo(func() bool {
		if !headerStateOf(state).Disclose || disabled.Get() {
			return false
		}
		return overHead.Get() || (!hasFilters && overBox.Get())
	})
	rowHovered = ui.NewMemo(func() bool {
		return !disabled.Get() && (overHead.Get() || overBox.Get())
	})
	return hovered, rowHovered
}

type toolHeaderActions struct {
	disclosure      *mount.HandoffOnRemoval
	openSummary     func()
	summaryLabel    prop.Text
	canHaveTrailing bool
	trailing        func() *Action
}

func newToolHeaderActions(o *Options) *toolHeaderActions {
	rawTrailing := o.TrailingAction
	return &toolHeaderActions{
		openSummary:     o.OnOpenSummary,
		summaryLabel:    o.OpenSummaryLabel,
		canHaveTrailing: rawTrailing != nil,
		trailing: func() *Action {
			if rawTrailing == nil {
				return nil
			}
			a := rawTrailing()
			if a == nil || a.Icon == nil || a.OnClick == nil {
				return nil
			}
			return a
		},
	}
}

func (a *toolHeaderActions) bindButton(
	el ui.Element, env toolCallActivityEnv, focused *ui.Signal[bool],
	readAction func() Action,
) *ui.Signal[bool] {
	alive := true
	ui.OnCleanup(func() { alive = false })
	if a.disclosure != nil {
		a.disclosure.Watch(el)
	}
	hovered := ui.NewSignal(false).OwnedWrite()
	el.OnHover(func(in bool) {
		if alive {
			hovered.Set(in)
		}
	})
	if focused != nil {
		el.OnFocus(func(in bool) {
			if alive {
				focused.Set(in)
			}
		})
	}
	// A stable action may publish a new callback with fresh payload.
	type identity struct {
		label  string
		icon   *ui.SVG
		hidden bool
	}
	generation := mount.OwnerGeneration(func() identity {
		action := readAction()
		return identity{action.Label, action.Icon, env.gate.Get().Hidden}
	})
	blocked := mount.GuardTargetRelease(el, func() func() bool {
		rev := generation()
		return func() bool { return generation() == rev }
	})
	el.OnKey(mount.RepeatActivation).OnClick(func() {
		if blocked() || !alive || env.gate.Peek().Hidden || env.syncDisabled() {
			return
		}
		if fn := ui.Untrack(readAction).OnClick; fn != nil {
			fn()
		}
	})
	return hovered
}

func (a *toolHeaderActions) mountSummaryLink(state ui.Reader[*cardcore.HeaderState], summarySwap *motion.TextSwapController, env toolCallActivityEnv) {
	tokens := env.tokens
	labelMemo := ui.NewMemo(func() string {
		if lbl := prop.ReadText(a.summaryLabel); lbl != "" {
			return lbl
		}
		return headerStateOf(state).Summary
	})
	btn := ui.ButtonBase().Style(
		s.MinWidth(0),
		s.Shrink(1),
		s.MinHeight(20),
		s.Padding(0),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Radius(func() float32 { return tokens.Get().Radius.Small }),
	).Label(labelMemo).Tooltip(labelMemo)
	ui.OnCleanup(func() { btn = ui.Element{} })
	ui.Effect(func() {
		if btn.Valid() {
			tokens.Get().ConfigureFocusRing(btn, false).FocusRingOffset(1)
		}
	})
	btnHovered := a.bindButton(btn, env, nil, func() Action {
		if !headerStateOf(state).InteractiveSummary {
			return Action{}
		}
		return Action{Label: prop.ReadText(a.summaryLabel), OnClick: a.openSummary}
	})
	linkActive := ui.NewMemo(func() bool {
		return btnHovered.Get() || (btn.Valid() && btn.FocusVisible())
	})
	linkColor := func() s.Color {
		tok := tokens.Get()
		if linkActive.Get() {
			return tok.Action.InlineHover
		}
		return tok.Action.InlineText
	}
	btn.Children(func() {
		renderToolCallRollText(summarySwap, linkColor, false, nil, func(text string, col s.Color, ghost bool) ui.Element {
			txt := ui.Text(text).Style(
				paintutil.CaptionSize(tokens),
				s.TextColor(col),
				s.MinWidth(0),
				s.SingleLine(true),
				s.Ellipsis("…"),
			)
			if !ghost {
				txt.Style(s.Underline(linkActive.Get))
			}
			return txt
		})
	})
}

func (a *toolHeaderActions) mountTrailing(
	alive *bool, env toolCallActivityEnv, state ui.Reader[*cardcore.HeaderState],
	trailingActive *ui.Signal[bool], revealAnim *ui.Animated,
) {
	tokens := env.tokens
	tipFn := func() string {
		if action := a.trailing(); action != nil {
			if action.Tooltip != "" {
				return action.Tooltip
			}
			return action.Label
		}
		return ""
	}
	labelFn := func() string {
		if action := a.trailing(); action != nil {
			return action.Label
		}
		return ""
	}
	descFn := func() string {
		if action := a.trailing(); action != nil {
			return action.Description
		}
		return ""
	}
	iconFn := func() *ui.SVG {
		if action := a.trailing(); action != nil {
			return action.Icon
		}
		return nil
	}
	act := button.Button(tipFn, button.Options{
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Small,
			IconOnly: true,
		},
		Icon:     iconFn,
		Progress: true,
	})
	actFocused := ui.NewSignal(false).OwnedWrite()
	actHovered := a.bindButton(act, env, actFocused, func() Action {
		if action := a.trailing(); action != nil && headerStateOf(state).HasTrailing {
			return *action
		}
		return Action{}
	})
	ui.Watch(func() bool {
		return !env.disabled.Get() && (actHovered.Get() || actFocused.Get())
	}, func(v, _ bool) {
		if *alive {
			trailingActive.Set(v)
		}
	})
	ui.OnCleanup(func() {
		if *alive {
			trailingActive.Set(false)
		}
		act = ui.Element{}
	})
	act.Style(
		s.Position(s.Absolute),
		s.Top(s.Offset(-3)),
		s.InsetStart(s.Offset(-3)),
		s.Width(22),
		s.Height(22),
		s.ZIndex(1),
		s.Cursor(s.CursorPointer),
		ui.LiveOpacity(revealAnim),
		s.Dynamic(func() s.Attr {
			if env.disabled.Get() {
				return s.Attr{}
			}
			tok := tokens.Get()
			focused := actFocused.Get()
			if (act.Valid() && act.FocusVisible()) || focused {
				return s.TextColor(tok.Text.Primary)
			}
			if !actHovered.Get() {
				return s.TextColor(tok.Text.Secondary)
			}
			return s.Attr{}
		}),
	).Label(labelFn).Description(descFn).Tooltip(tipFn).FocusRingOffset(-1)
}
