package input

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AutoValueOptions configures AutoValue, a click-to-edit text input with an
// automatic resting value and an optional click-time seed prefix.
//
// An empty bound *value represents automatic mode: the resting control shows
// AutoValue alongside an optional quiet BadgeLabel (such as "Auto") without
// mutating *value. Clicking (or pressing Enter/Space while focused) switches
// in-place to a focused native TextInputBase seeded with SeedText and the caret
// placed at the end with no selection. Leaving the draft empty or unchanged
// from SeedText reverts *value to "" and returns to automatic mode on blur or
// submit. When a custom *value is set, a compact trailing button resets *value
// back to automatic mode.
type AutoValueOptions struct {
	Label        string
	AutoValue    string
	BadgeLabel   string
	SeedText     string
	Placeholder  string
	ResetLabel   string
	Icon         *ui.SVG
	Size         theme.ControlSize
	Appearance   Appearance
	Monospace    bool
	MaxLength    int
	Disabled     bool
	ReadOnly     bool
	Invalid      bool
	ReduceMotion bool
	OnChange     func(string)
	OnSubmit     func(string)
}

type autoValueKey struct{}

type autoValueMount struct {
	guard        inputcore.MountGuard
	lateDisabled bool
	fallback     string
}

type autoValueFrameState struct {
	core          inputcore.AutoValueState
	mount         *autoValueMount
	frameGen      uint64
	value         *string
	seed          string
	onChange      func(string)
	onSubmit      func(string)
	editGen       uint64
	escapePressed bool
	blurPending   bool
	editorKeys    *overlay.PreeditTracker

	onTextKey func(ui.TextKey) bool
}

func (s *autoValueFrameState) liveActive() bool {
	return s.mount != nil && s.value != nil && s.mount.guard.Active(s.frameGen, s.mount.lateDisabled)
}

func (s *autoValueFrameState) applyEffective(next string, changed bool) {
	*s.value = next
	if changed && s.onChange != nil {
		s.onChange(next)
	}
}

func (s *autoValueFrameState) enterEdit() {
	if !s.liveActive() {
		return
	}
	s.core.EnterEdit(*s.value, s.seed, false)
}

func (s *autoValueFrameState) handleEditorChange() {
	if !s.liveActive() || s.escapePressed {
		return
	}
	if s.blurPending {
		final, changed, ok := s.core.FinishEdit(*s.value, s.editGen, false)
		if ok {
			s.applyEffective(final, changed)
		}
		return
	}
	next, changed, ok := s.core.ApplyDraftChange(*s.value, s.editGen)
	if ok {
		s.applyEffective(next, changed)
	}
}

func (s *autoValueFrameState) handleEditorSubmit(frame ui.Element) {
	if frame.IsDisabled() || !s.liveActive() {
		return
	}
	bound := s.value
	final, changed, ok := s.core.FinishEdit(*bound, s.editGen, true)
	if !ok {
		return
	}
	s.applyEffective(final, changed)
	if s.onSubmit == nil || frame.IsDisabled() || !s.liveActive() || s.value != bound || *bound != final {
		return
	}
	s.onSubmit(final)
}

func (s *autoValueFrameState) handleEscapeCancel() {
	if !s.liveActive() {
		return
	}
	origin, changed, ok := s.core.CancelEdit(*s.value, s.editGen)
	if ok {
		s.applyEffective(origin, changed)
	}
}

func (s *autoValueFrameState) handleReset() {
	if !s.liveActive() {
		return
	}
	changed := s.core.ResetToAuto(*s.value)
	s.applyEffective("", changed)
}

func (s *autoValueFrameState) initCallbacks() {
	if s.onTextKey != nil {
		return
	}
	s.onTextKey = func(k ui.TextKey) bool {
		return (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) && s.editorKeys != nil && s.editorKeys.Composing(k)
	}
}

// AutoValue builds a fixed-height click-to-edit input that displays a resting
// automatic value when *value is empty and transitions in-place to a native
// TextInputBase seeded with o.SeedText (caret at end, no selection) on click.
// Key each instance with c.Key before calling and retain *value on the host.
func AutoValue(c *ui.Context, value *string, o AutoValueOptions) ui.Element {
	root := ui.Box(c).FillWidth().MinWidth(0).Disabled(o.Disabled).DimDisabled(false)
	disabledWatch := paintutil.BindDisabledWatch(c, root)
	mount := ui.Local(root, autoValueKey{}, func() autoValueMount { return autoValueMount{} })
	inView := root.InView()
	disabled := root.IsDisabled()
	unavailable, gen := mount.guard.Sync(value, disabled, mount.lateDisabled, o.ReadOnly, c.WindowHidden(), inView)
	root.Children(func() {
		frame := ui.Row(c.Key("autovalue-frame-" + strconv.FormatUint(gen, 10))).
			FillWidth().MinWidth(0).Height(o.Size.Height()).AlignItems(ui.Center).Gap(0)
		frame.Draw(func(_ *ui.Painter, _ ui.Rect) {
			disabledWatch.Sample(c, &mount.lateDisabled)
		})
		buildAutoValueFrame(c, frame, mount, gen, value, o, disabled, unavailable)
	})
	return root
}

func buildAutoValueFrame(c *ui.Context, frame ui.Element, mount *autoValueMount, frameGen uint64, value *string, o AutoValueOptions, disabled, unavailable bool) {
	tok := theme.TokensOf(c)
	st := ui.Local(frame, autoValueKey{}, func() autoValueFrameState { return autoValueFrameState{} })
	st.initCallbacks()
	if value == nil {
		mount.fallback = ""
		value = &mount.fallback
	}
	st.core.SyncHost(*value, unavailable)
	st.mount = mount
	st.frameGen = frameGen
	st.value = value
	st.seed = o.SeedText
	st.onChange = o.OnChange
	st.onSubmit = o.OnSubmit

	compact := o.Size == button.Compact || o.Size == button.Mini
	borderless := o.Appearance == Borderless
	fontSize := tok.Typography.Body
	padX := float32(12)
	affixGap := float32(8)
	affixInner := float32(8)
	radius := tok.Radius.Control
	if compact {
		fontSize = tok.Typography.Caption
		padX = 8
		affixGap = 6
		affixInner = 6
		radius = tok.Radius.Small
	}
	fontFamily := c.Theme().Font
	if o.Monospace {
		fontFamily = tok.Typography.MonoFont
	}

	showEditor := !unavailable && st.core.Editing()
	tok.ApplyControl(frame).Radius(radius)

	focusWithin := !disabled && frame.FocusWithin()
	hovered := !unavailable && !showEditor && frame.Hovered()
	edge := tok.Border.Control
	filledQuiet := false
	switch o.Appearance {
	case Filled:
		frame.Background(filledInputSurface(tok))
		edge, filledQuiet = resolveFilledBorder(tok, edge, o.Invalid, focusWithin, false, o.ReadOnly)
	case Underlined:
		frame.Background(ui.Transparent).Radius(0).BorderWidth(0, 0, theme.BorderWidthBase, 0)
	case Borderless:
		frame.Background(ui.Transparent).Radius(0).Border(0, ui.Transparent)
		edge = ui.Transparent
	}
	if hovered && !o.Invalid && !focusWithin && !borderless && !filledQuiet {
		edge = tok.Border.Strong
	}
	if o.ReadOnly && !borderless {
		filledQuiet = false
		edge = tok.Disabled.Border
		if o.Appearance != Underlined {
			frame.Background(tok.Disabled.Surface)
		} else {
			frame.Background(ui.Transparent)
		}
	}
	if o.Invalid && !borderless {
		edge = tok.Status.Danger.Mark
	}
	ink, secondary, hint := tok.Text.Primary, tok.Text.Secondary, tok.Text.Muted
	if disabled {
		ink, secondary, hint = tok.Disabled.Text, tok.Disabled.Text, tok.Disabled.Text
		filledQuiet = false
		if !borderless {
			edge = tok.Disabled.Border
			if o.Appearance != Underlined {
				frame.Background(tok.Disabled.Surface)
			}
		}
	}
	if !borderless {
		frame.BorderColor(edge)
	}
	if filledQuiet && tok.Traits.StrokeElevation {
		paintFilledBottomRule(frame, tok.Border.Control, radius)
	}

	editorH := o.Size.Height() - 2
	if borderless {
		editorH = o.Size.Height()
	}
	innerPadX := padX
	if borderless {
		innerPadX = 0
	}

	frame.Children(func() {
		if o.Icon != nil {
			leadStart := padX
			if borderless {
				leadStart = 0
			}
			c.Key("leading")
			ui.Row(c).Shrink(0).AlignItems(ui.Center).PaddingStart(leadStart).PaddingEnd(affixInner).Children(func() {
				ui.Icon(c, o.Icon).Size(o.Size.IconSize(), o.Size.IconSize()).TextColor(hint).AccessHidden(true)
			})
		}

		if showEditor {
			c.Key("autovalue-editor-" + strconv.FormatUint(st.core.EditorGen(), 10))
			editPlaceholder := o.Placeholder
			if editPlaceholder == "" {
				editPlaceholder = o.AutoValue
			}
			ed := ui.TextInputBase(c, &st.core.Draft).
				Grow(1).MinWidth(0).Height(editorH).Padding(0, innerPadX).
				Font(fontFamily).FontSize(fontSize).TextColor(ink).
				Label(o.Label).Placeholder(editPlaceholder).PlaceholderColor(hint).
				ReadOnly(o.ReadOnly).Invalid(o.Invalid).FocusRing(false).MaxLength(o.MaxLength)
			if o.Icon != nil {
				ed.PaddingStart(0)
			}
			if caret, ok := st.core.TakePendingFocusEditor(); ok {
				ed.Focus().SetTextSelection(caret, caret)
			}
			focused := ed.Focused()
			keys := overlay.TrackPreedit(ed)
			escapePressed := keys.Shortcut(ed, 0, ui.KeyEscape)
			blurPending := st.core.BlurPending(escapePressed, focused)
			if blurPending {
				ed.SetChanged()
			}
			st.editGen = st.core.EditorGen()
			st.escapePressed = escapePressed
			st.blurPending = blurPending
			st.editorKeys = keys
			ed.OnTextKey(st.onTextKey).OnChange(func() {
				if !frame.IsDisabled() {
					st.handleEditorChange()
				}
			}).OnSubmit(func() {
				st.handleEditorSubmit(frame)
			})
			if escapePressed {
				frame.SetChanged().OnChange(func() {
					if !frame.IsDisabled() {
						st.handleEscapeCancel()
					}
				})
			}
			st.core.SetWasEditorFocused(focused)
			return
		}

		st.core.SetWasEditorFocused(false)
		displayText, displayKind := inputcore.ResolveAutoDisplay(*value, o.AutoValue, o.Placeholder)
		isAuto := displayKind != inputcore.AutoDisplayCustom
		textInk := ink
		switch displayKind {
		case inputcore.AutoDisplayAuto:
			textInk = secondary
		case inputcore.AutoDisplayPlaceholder:
			textInk = hint
		}

		displayPadStart := innerPadX
		if o.Icon != nil {
			displayPadStart = 0
		}
		displayPadEnd := innerPadX
		if isAuto && o.BadgeLabel != "" {
			displayPadEnd = max(float32(3), innerPadX-4)
		} else if !isAuto && !unavailable {
			displayPadEnd = 2
		}

		c.Key("display")
		trigger := button.Button(c, o.Label, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         o.Size,
				Disabled:     disabled || o.ReadOnly,
				ReduceMotion: true,
			},
			Content: func() {
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(affixGap).AccessHidden(true).Children(func() {
					ui.Text(c, displayText).
						Grow(1).MinWidth(0).SingleLine().Ellipsis("…").
						Font(fontFamily).FontSize(fontSize).FontWeight(400).TextColor(textInk)
					if isAuto && o.BadgeLabel != "" {
						badgeH := float32(18)
						if o.Size == button.Compact {
							badgeH = 16
						} else if o.Size == button.Mini {
							badgeH = 14
						}
						badgeFont := max(float32(10), fontSize-1.5)
						badgeBg := tok.Surface.Raised
						if tok.Mode == theme.AppearanceLight {
							badgeBg = tok.Surface.Base
						}
						badgeBg = tok.RestingSurface(badgeBg)
						badgeEdge := tok.ControlInsetBorder()
						ui.Box(c).Height(badgeH).Padding(0, 5).Shrink(0).Center().
							Radius(theme.NestedRadius(radius, 2)).
							Background(badgeBg).Border(theme.BorderWidthBase, badgeEdge).
							Children(func() {
								ui.Text(c, o.BadgeLabel).
									Font(c.Theme().Font).FontSize(badgeFont).FontWeight(500).
									TextColor(hint).SingleLine()
							})
					}
				})
			},
		}).Grow(1).MinWidth(0).Height(editorH).
			Padding(0, 0).PaddingStart(displayPadStart).PaddingEnd(displayPadEnd).
			Background(ui.Transparent).Gradient(ui.Transparent, ui.Transparent, 0).
			Border(0, ui.Transparent).Radius(theme.NestedRadius(radius, 1)).
			FocusRing(false).Justify(ui.Start).AlignItems(ui.Center).
			Role(ui.RoleTextField).ReadOnly(o.ReadOnly).Invalid(o.Invalid).Value(displayText).
			DimDisabled(false)

		if !unavailable {
			trigger.Cursor(ui.CursorText).OnClick(func() {
				if !frame.IsDisabled() {
					st.enterEdit()
				}
			})
		}
		if !disabled && st.core.TakePendingFocusDisplay() {
			trigger.Focus()
		}

		if !isAuto && !unavailable {
			resetLabel := o.ResetLabel
			if resetLabel == "" {
				resetLabel = i18n.Text(c, "autoValueReset", nil)
			}
			resetSize := max(float32(16), o.Size.Height()-8)
			resetMargin := float32(3)
			if o.Size.Height() < theme.ControlHeightSmall {
				resetSize = max(float32(16), o.Size.Height()-4)
				resetMargin = 1
			}
			c.Key("reset")
			button.IconButton(c, resetLabel, icons.RotateCcw(), button.Style{
				Variant:      button.Quiet,
				Size:         o.Size,
				Disabled:     disabled,
				ReduceMotion: o.ReduceMotion,
			}).Size(resetSize, resetSize).Margin(resetMargin).
				Radius(theme.NestedRadius(radius, 2)).
				DimDisabled(false).Border(0, ui.Transparent).
				OnClick(func() {
					if !frame.IsDisabled() {
						st.handleReset()
					}
				})
		}
	})

	if focusWithin && !borderless {
		if o.Appearance == Underlined {
			paintUnderlinedFocus(frame.ZIndex(1), tok, o.Invalid)
		} else {
			tok.ApplyFocusRingRadius(frame.ZIndex(1), radius, o.Invalid)
		}
	}
}
