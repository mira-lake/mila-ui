package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// Pointer and keyboard commits must see ancestor changes even before a frame.
func (env toolCallActivityEnv) unavailable() bool {
	return env.syncDisabled() || env.winHidden.Peek()
}

func (p *toolCallHeaderParams) bindDisclosure(head ui.Element, alive *bool, env toolCallActivityEnv, disclose ui.Reader[bool], split bool) {
	expanded, ownDisabled := p.expandedReader, p.ownDisabled
	head.Expanded(func() bool {
		exp := expanded.Get()
		return exp != nil && exp.Get()
	})
	if split {
		head.IgnoreInput(func() bool { return !disclose.Get() })
		head.AccessHidden(func() bool { return !disclose.Get() })
	} else {
		// Standalone header merges self-disabled and dynamic non-disclosable
		// into one IgnoreInput binding and clears disclosure role/tab stop
		// while keeping child text readable when ExpandedFunc returns nil.
		head.IgnoreInput(func() bool {
			dis := ownDisabled()
			disc := disclose.Get()
			return dis || !disc
		})
		ui.Effect(func() {
			disc := disclose.Get()
			if disc {
				head.Role(ui.RoleDisclosure)
				head.TabStop(true)
			} else {
				head.Role(ui.RoleNone)
				head.TabStop(false)
			}
			// Refresh accessibility after changing the role while keeping child text visible.
			head.AccessHidden(false)
		})
	}
	ui.Effect(func() {
		tok := env.tokens.Get()
		if !disclose.Get() || tok.Traits.StrokeElevation {
			head.FocusRing(false)
			return
		}
		tok.ConfigureFocusRing(head, false).FocusRingOffset(-max(tok.Focus.Width, 2) - 2)
	})
	mount.BindOwnerClick(head, alive, p.expandedReader.owner,
		func(sig *ui.Signal[bool]) bool { return sig != nil && disclose.Peek() },
		func(sig *ui.Signal[bool]) { sig.Set(!sig.Peek()) },
		mount.ClickOptions{Unavailable: env.unavailable},
	)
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
		if !state.Get().Disclose || disabled.Get() {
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
	owner           ui.Reader[mount.Owner[*ui.Signal[bool]]]
	openSummary     func() func()
	summaryLabel    func() string
	canHaveTrailing bool
	trailing        func() *ToolCallAction
}

func newToolHeaderActions(o *ToolCallOptions, owner ui.Reader[mount.Owner[*ui.Signal[bool]]]) *toolHeaderActions {
	open, _ := readers.Replace(o.OnOpenSummary, o.OnOpenSummaryFunc)
	label, _ := readers.Option(o.OpenSummaryLabel, o.OpenSummaryLabelFunc)
	read, _ := readers.Pointer(o.TrailingAction, o.TrailingActionFunc)
	return &toolHeaderActions{
		owner: owner, openSummary: open, summaryLabel: label,
		canHaveTrailing: o.TrailingAction != nil || o.TrailingActionFunc != nil,
		trailing: func() *ToolCallAction {
			a := read()
			if a == nil || a.Icon == nil || a.OnClick == nil {
				return nil
			}
			return a
		},
	}
}

// Each Show branch owns its press. Only the owner revision spans the press
// and release. The callback is read from the current invocation at commit.
func (a *toolHeaderActions) bindButton(
	el ui.Element, env toolCallActivityEnv, focused *ui.Signal[bool], readAction func() func(),
) (hovered, pressed *ui.Signal[bool]) {
	alive := true
	ui.OnCleanup(func() { alive = false })
	hovered = ui.NewSignal(false).OwnedWrite()
	pressed = ui.NewSignal(false).OwnedWrite()
	el.OnHover(func(in bool) {
		if !alive {
			return
		}
		hovered.Set(in)
		if !in {
			pressed.Set(false)
		}
	})
	el.OnFocus(func(in bool) {
		if !alive {
			return
		}
		if focused != nil {
			focused.Set(in)
		}
		if !in {
			pressed.Set(false)
		}
	})
	ui.Watch(func() bool {
		disabled, hidden := env.ownDisabled.Get(), env.winHidden.Get()
		return disabled || hidden
	}, func(unavailable, _ bool) {
		if alive && unavailable {
			pressed.Set(false)
		}
	})
	actionNow := func() (action func()) {
		readers.Untrack(func() { action = readAction() })
		return action
	}
	mount.BindOwnerClick(el, &alive, a.owner,
		func(*ui.Signal[bool]) bool { return actionNow() != nil },
		func(*ui.Signal[bool]) {
			if fn := actionNow(); fn != nil {
				fn()
			}
		},
		mount.ClickOptions{Unavailable: env.unavailable,
			Pressed: func(on bool) {
				if alive {
					pressed.Set(on)
				}
			}},
	)
	return hovered, pressed
}

func (a *toolHeaderActions) mountSummaryLink(state ui.Reader[*cardcore.HeaderState], summarySwap *motion.TextSwapController, env toolCallActivityEnv) {
	tokens := env.tokens
	labelMemo := ui.NewMemo(func() string {
		if lbl := a.summaryLabel(); lbl != "" {
			return lbl
		}
		return state.Get().Summary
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
	ui.Effect(func() {
		tokens.Get().ConfigureFocusRing(btn, false).FocusRingOffset(1)
	})
	btnHovered, btnPressed := a.bindButton(btn, env, nil, func() func() {
		if !state.Get().InteractiveSummary {
			return nil
		}
		return a.openSummary()
	})
	linkActive := ui.NewMemo(func() bool {
		return btnHovered.Get() || (btn.Valid() && btn.FocusVisible())
	})
	linkColor := func() s.Color {
		tok := tokens.Get()
		if btnPressed.Get() || linkActive.Get() {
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
			Variant:          button.Quiet,
			Size:             button.Small,
			IconOnly:         true,
			ReduceMotionFunc: env.reduced.Get,
		},
		IconFunc: iconFn,
		Progress: true,
	})
	actFocused := ui.NewSignal(false).OwnedWrite()
	actHovered, actPressed := a.bindButton(act, env, actFocused, func() func() {
		if !state.Get().HasTrailing {
			return nil
		}
		return a.trailing().OnClick
	})
	ui.Watch(func() bool {
		return !env.ownDisabled.Get() && (actHovered.Get() || actFocused.Get() || actPressed.Get())
	}, func(v, _ bool) {
		if *alive {
			trailingActive.Set(v)
		}
	})
	ui.OnCleanup(func() {
		if *alive {
			trailingActive.Set(false)
		}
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
			if env.ownDisabled.Get() {
				return s.Attr{}
			}
			tok := tokens.Get()
			focused := actFocused.Get()
			if (act.Valid() && act.FocusVisible()) || focused {
				return s.TextColor(tok.Text.Primary)
			}
			if !actHovered.Get() && !actPressed.Get() {
				return s.TextColor(tok.Text.Secondary)
			}
			return s.Attr{}
		}),
	).Label(labelFn).Description(descFn).Tooltip(tipFn).FocusRingOffset(-1)
}
