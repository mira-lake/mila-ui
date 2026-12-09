package input

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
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
	Size         button.Size
	Appearance   InputAppearance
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
	owner        *string
	unavailable  bool
	generation   uint64
	seenInView   bool
	lateDisabled bool
}

type autoValueState struct {
	initialized         bool
	lastBound           string
	draft               string
	editing             bool
	editOrigin          string
	editSeed            string
	wasEditorFocused    bool
	pendingFocusEditor  bool
	pendingFocusDisplay bool
	editorGen           uint64
}

func (s *autoValueState) retire() {
	s.editing = false
	s.editOrigin = ""
	s.editSeed = ""
	s.wasEditorFocused = false
	s.pendingFocusEditor = false
	s.pendingFocusDisplay = false
}

func (s *autoValueState) adoptHost(v string) {
	s.retire()
	s.editorGen++
	s.initialized = true
	s.lastBound = v
	s.draft = v
}

func isAutoValueEmptyOrSeed(draft, seed string) bool {
	trimmed := strings.TrimSpace(draft)
	if trimmed == "" {
		return true
	}
	seedTrimmed := strings.TrimSpace(seed)
	return seedTrimmed != "" && trimmed == seedTrimmed
}

func effectiveAutoValue(draft, seed string) string {
	if isAutoValueEmptyOrSeed(draft, seed) {
		return ""
	}
	return draft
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
	mount.seenInView = mount.seenInView || inView
	disabled := root.IsDisabled()
	unavailable := disabled || mount.lateDisabled || o.ReadOnly || c.WindowHidden() || (mount.seenInView && !inView)
	if mount.owner != value || mount.unavailable != unavailable {
		mount.owner = value
		mount.unavailable = unavailable
		mount.generation++
	}
	root.Children(func() {
		frame := ui.Row(c.Key("autovalue-frame-" + strconv.FormatUint(mount.generation, 10))).
			FillWidth().MinWidth(0).Height(o.Size.Height()).AlignItems(ui.Center).Gap(0)
		frame.Draw(func(_ *ui.Painter, _ ui.Rect) {
			disabledWatch.Sample(c, &mount.lateDisabled)
		})
		buildAutoValueFrame(c, frame, value, o, disabled, unavailable)
	})
	return root
}

func buildAutoValueFrame(c *ui.Context, frame ui.Element, value *string, o AutoValueOptions, disabled, unavailable bool) {
	tok := theme.TokensOf(c)
	st := ui.Local(frame, autoValueKey{}, func() autoValueState { return autoValueState{} })
	if value == nil {
		value = new(string)
	}
	if !st.initialized || *value != st.lastBound {
		st.adoptHost(*value)
	}
	if unavailable && st.editing {
		st.retire()
		st.draft = *value
	}

	compact := o.Size == button.Compact || o.Size == button.Mini
	borderless := o.Appearance == InputBorderless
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

	showEditor := !unavailable && st.editing
	tok.ApplyControl(frame).Radius(radius)

	focusWithin := !disabled && frame.FocusWithin()
	hovered := !unavailable && !showEditor && frame.Hovered()
	edge := tok.Border.Control
	filledQuiet := false
	switch o.Appearance {
	case InputFilled:
		frame.Background(filledInputSurface(tok))
		edge, filledQuiet = resolveFilledBorder(tok, edge, o.Invalid, focusWithin, false, o.ReadOnly)
	case InputUnderlined:
		frame.Background(ui.Transparent).Radius(0).BorderWidth(0, 0, theme.BorderWidthBase, 0)
	case InputBorderless:
		frame.Background(ui.Transparent).Radius(0).Border(0, ui.Transparent)
		edge = ui.Transparent
	}
	if hovered && !o.Invalid && !focusWithin && !borderless && !filledQuiet {
		edge = tok.Border.Strong
	}
	if o.ReadOnly && !borderless {
		filledQuiet = false
		edge = tok.Disabled.Border
		if o.Appearance != InputUnderlined {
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
			if o.Appearance != InputUnderlined {
				frame.Background(tok.Disabled.Surface)
			}
		}
	}
	if !borderless {
		frame.BorderColor(edge)
	}
	if filledQuiet && tok.Mode == theme.AppearanceBlack {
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

	applyEffective := func(next string) {
		changed := next != *value
		*value = next
		st.lastBound = next
		if changed && o.OnChange != nil {
			o.OnChange(next)
		}
	}

	enterEdit := func() {
		if unavailable || st.editing {
			return
		}
		st.editOrigin = *value
		st.editSeed = o.SeedText
		if *value == "" {
			st.draft = st.editSeed
		} else {
			st.draft = *value
		}
		st.editing = true
		st.editorGen++
		st.wasEditorFocused = false
		st.pendingFocusEditor = true
		st.pendingFocusDisplay = false
	}

	finishEdit := func(restoreFocus, fireSubmit bool) {
		final := effectiveAutoValue(st.draft, st.editSeed)
		applyEffective(final)
		st.draft = final
		st.editing = false
		st.editOrigin = ""
		st.editSeed = ""
		st.editorGen++
		st.wasEditorFocused = false
		st.pendingFocusEditor = false
		st.pendingFocusDisplay = restoreFocus
		if fireSubmit && o.OnSubmit != nil {
			o.OnSubmit(final)
		}
	}

	cancelEdit := func() {
		origin := st.editOrigin
		applyEffective(origin)
		st.draft = origin
		st.editing = false
		st.editOrigin = ""
		st.editSeed = ""
		st.editorGen++
		st.wasEditorFocused = false
		st.pendingFocusEditor = false
		st.pendingFocusDisplay = true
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
			c.Key("autovalue-editor-" + strconv.FormatUint(st.editorGen, 10))
			editPlaceholder := o.Placeholder
			if editPlaceholder == "" {
				editPlaceholder = o.AutoValue
			}
			ed := ui.TextInputBase(c, &st.draft).
				Grow(1).MinWidth(0).Height(editorH).Padding(0, innerPadX).
				Font(fontFamily).FontSize(fontSize).TextColor(ink).
				Label(o.Label).Placeholder(editPlaceholder).PlaceholderColor(hint).
				ReadOnly(o.ReadOnly).Invalid(o.Invalid).FocusRing(false).MaxLength(o.MaxLength)
			if o.Icon != nil {
				ed.PaddingStart(0)
			}
			if st.pendingFocusEditor {
				caret := utf8.RuneCountInString(st.draft)
				ed.Focus().SetTextSelection(caret, caret)
				st.pendingFocusEditor = false
			}
			editGen := st.editorGen
			editSeed := st.editSeed
			focused := ed.Focused()
			keys := overlay.TrackPreedit(ed)
			escapePressed := keys.Shortcut(ed, 0, ui.KeyEscape)
			blurPending := !escapePressed && st.wasEditorFocused && !focused && st.editing
			if blurPending {
				ed.SetChanged()
			}
			ed.OnTextKey(func(k ui.TextKey) bool {
				return (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) && keys.Composing(k)
			}).OnChange(func() {
				if escapePressed || !st.editing || st.editorGen != editGen {
					return
				}
				if blurPending {
					finishEdit(false, false)
					return
				}
				applyEffective(effectiveAutoValue(st.draft, editSeed))
			}).OnSubmit(func() {
				if !st.editing || st.editorGen != editGen {
					return
				}
				finishEdit(true, true)
			})
			if escapePressed {
				frame.SetChanged().OnChange(func() {
					if !st.editing || st.editorGen != editGen {
						return
					}
					cancelEdit()
				})
			}
			st.wasEditorFocused = focused
			return
		}

		st.wasEditorFocused = false
		isAuto := *value == ""
		displayText := *value
		textInk := ink
		if isAuto {
			if o.AutoValue != "" {
				displayText = o.AutoValue
				textInk = secondary
			} else {
				displayText = o.Placeholder
				textInk = hint
			}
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
						} else if tok.Mode == theme.AppearanceBlack {
							badgeBg = tok.Surface.Canvas
						}
						badgeEdge := tok.Border.Subtle
						if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
							badgeEdge = tok.Border.Control
						}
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
			trigger.Cursor(ui.CursorText).OnClick(enterEdit)
		}
		if st.pendingFocusDisplay && !disabled {
			trigger.Focus()
			st.pendingFocusDisplay = false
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
					applyEffective("")
					st.draft = ""
					st.editing = false
					st.pendingFocusDisplay = true
				})
		}
	})

	if focusWithin && !borderless {
		if o.Appearance == InputUnderlined {
			paintUnderlinedFocus(frame.ZIndex(1), tok, o.Invalid)
		} else {
			tok.ApplyFocusRingRadius(frame.ZIndex(1), radius, o.Invalid)
		}
	}
}
