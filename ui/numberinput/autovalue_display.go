package numberinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type autoDisplaySnap struct {
	text string
	kind inputcore.AutoDisplayKind
}

func (a *autoCtrl) mountDisplay() {
	o := a.o
	a.core.SetWasEditorFocused(false)
	dispMemo := ui.NewMemoFunc(func() *autoDisplaySnap {
		txt, kind := inputcore.ResolveAutoDisplay(
			a.value.Get(),
			prop.ReadText(o.AutoValue),
			prop.ReadText(o.Placeholder),
		)
		return &autoDisplaySnap{text: txt, kind: kind}
	}, func(x, y *autoDisplaySnap) bool { return *x == *y })
	isAutoMemo := ui.NewMemo(func() bool {
		return dispMemo.Get().kind != inputcore.AutoDisplayCustom
	})
	displayText := func() string { return dispMemo.Get().text }

	app := inputframe.Appearance(o.Appearance)
	_, gap := inputframe.FieldPadding(o.Size, inputframe.Outlined)
	innerPadX, _ := inputframe.FieldPadding(o.Size, app)
	badgeH := float32(18)
	if o.Size == button.Compact {
		badgeH = 16
	} else if o.Size == button.Mini {
		badgeH = 14
	}

	var labelArg func() string
	if o.Label != nil {
		labelArg = o.Label
	} else {
		labelArg = readers.Empty
	}

	trigger := button.Button(labelArg, button.Options{
		Style: button.Style{
			Variant: button.Quiet,
			Size:    o.Size,
		},
		Content: func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Align(s.Center),
				s.Gap(gap),
			).AccessHidden(true).Children(func() {
				ui.Text(displayText).Style(
					s.Grow(1),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.FontWeight(400),
					s.Font(func() string { return inputframe.ResolveFontFamily(a.tokens.Get(), o.Monospace) }),
					s.FontSize(func() float32 { return inputframe.FieldFontSize(a.tokens.Get(), o.Size) }),
					s.TextColor(func() s.Color {
						tok := a.tokens.Get()
						if a.disabled.Get() {
							return tok.Disabled.Text
						}
						switch dispMemo.Get().kind {
						case inputcore.AutoDisplayAuto:
							return tok.Text.Secondary
						case inputcore.AutoDisplayPlaceholder:
							return tok.Text.Muted
						default:
							return tok.Text.Primary
						}
					}),
				)

				if o.BadgeLabel != nil {
					ui.Show(func() bool { return isAutoMemo.Get() && o.BadgeLabel() != "" }, func() {
						ui.Box().Style(
							s.Padding(0, 5),
							s.NoShrink(true),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Height(badgeH),
							s.BorderWidth(theme.BorderWidthBase),
							s.Radius(func() float32 { return theme.NestedRadius(inputframe.FieldRadius(a.tokens.Get(), o.Size), 2) }),
							s.Background(func() s.Color {
								tok := a.tokens.Get()
								bg := tok.Surface.Raised
								if tok.Mode == theme.AppearanceLight {
									bg = tok.Surface.Base
								}
								return tok.RestingSurface(bg)
							}),
							s.BorderColor(func() s.Color { return a.tokens.Get().ControlInsetBorder() }),
						).Children(func() {
							ui.Text(o.BadgeLabel).Style(
								s.FontWeight(500),
								s.SingleLine(true),
								s.Font(func() string { return inputframe.ResolveFontFamily(a.tokens.Get(), false) }),
								s.FontSize(func() float32 {
									return max(float32(10), inputframe.FieldFontSize(a.tokens.Get(), o.Size)-1.5)
								}),
								s.TextColor(func() s.Color {
									tok := a.tokens.Get()
									if a.disabled.Get() {
										return tok.Disabled.Text
									}
									return tok.Text.Muted
								}),
							)
						})
					})
				}
			})
		},
	}).Disabled(func() bool { return a.disabled.Get() || a.readOnly.Get() }).FocusRing(false).DimDisabled(false).
		Role(ui.RoleTextField).
		Value(displayText).
		Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Height(inputframe.FieldEditorHeight(o.Size, app)),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
			s.Justify(s.Start),
			s.Align(s.Center),
			s.Radius(func() float32 { return theme.NestedRadius(inputframe.FieldRadius(a.tokens.Get(), o.Size), 1) }),
			s.Dynamic(func() s.Attr {
				displayPadStart := innerPadX
				if o.Icon != nil && o.Icon() != nil {
					displayPadStart = 0
				}
				displayPadEnd := innerPadX
				isAuto := isAutoMemo.Get()
				unavail := a.unavailable.Get()
				if isAuto && prop.ReadText(o.BadgeLabel) != "" {
					displayPadEnd = max(float32(3), innerPadX-4)
				} else if !isAuto && !unavail {
					displayPadEnd = 2
				}
				var curAttr s.Attr
				if !unavail {
					curAttr = s.Cursor(s.CursorText)
				}
				return s.Of(
					s.Padding(s.Pad(0, displayPadEnd, 0, displayPadStart).Logical()),
					curAttr,
				)
			}),
		)
	if o.ReadOnly != nil {
		trigger.ReadOnly(a.readOnly.Get)
	}
	if o.Invalid != nil {
		trigger.Invalid(a.invalid.Get)
	}

	trigger.OnClick(func() {
		ui.Flush()
		if !a.liveActive() {
			return
		}
		if a.core.EnterEdit(a.value.Peek(), readers.PeekText(o.SeedText), false) {
			a.bumpState()
		}
	})

	a.triggerEl = trigger
	if !a.disabled.Peek() && a.core.TakePendingFocusDisplay() {
		trigger.Focus()
	}
	ui.OnCleanup(func() {
		if a.triggerEl == trigger {
			a.triggerEl = ui.Element{}
		}
	})

	// Keep the reset button mounted across ancestor Disabled toggles so
	// re-enabling an ancestor restores its layout bounds on the very first
	// frame while hiding it visually and from assistive tech while disabled.
	ui.Show(func() bool {
		return !isAutoMemo.Get() && !a.readOnly.Get() && !a.winHidden.Get()
	}, func() {
		resetLabelFn := func() string {
			if lbl := prop.ReadText(o.ResetLabel); lbl != "" {
				return lbl
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(a.c), "autoValueReset", nil)
		}
		side, margin := inputframe.FieldActionGeometry(o.Size)
		btn := button.Button(resetLabelFn, button.Options{
			Icon: icons.RotateCcw,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     o.Size,
				IconOnly: true,
			},
		}).Disabled(a.disabled.Get).DimDisabled(false).AccessHidden(a.disabled.Get).Style(
			s.Size(side),
			s.Margin(margin),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
			s.Radius(func() float32 { return theme.NestedRadius(inputframe.FieldRadius(a.tokens.Get(), o.Size), 2) }),
			s.Disabled(s.Opacity(0)),
		)
		btn.OnClick(func() {
			ui.Flush()
			if !a.liveActive() {
				return
			}
			changed := a.core.ResetToAuto(a.value.Peek())
			a.applyEffective("", changed)
			if a.core.TakePendingFocusDisplay() && a.triggerEl.Valid() && !a.disabled.Peek() {
				a.triggerEl.Focus()
			}
		})
	})
}
