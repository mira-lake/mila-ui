package gallery

import (
	"errors"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

func isUndoButton(id string) bool {
	return id == "button-undo-icon" || id == "button-undo-text" || id == "button-undo-row"
}

func undoButtonKind(id string) string {
	switch id {
	case "button-undo-text":
		return "Text"
	case "button-undo-row":
		return "Row"
	default:
		return "Icon"
	}
}

func undoButtonCatalogEntry(index int, id string) CatalogEntry {
	kind := undoButtonKind(id)
	entry := buttonCatalogEntry(index, id, galleryText("zh-Hans", "undo"+kind+"Title"), galleryText("zh-Hans", "undo"+kind+"Purpose"))
	entry.sourceFile = "button_undo.go"
	return entry
}

func (d *buttonExample) resetUndo() {
	d.Undo.Reset()
	d.UndoTicket = 0
	d.UndoAt.Set(time.Time{})
}

func renderUndoButton(id string, d *buttonExample) {
	c := ui.Current()
	face := buttonStyle(d)
	face.IconOnly = id != "button-undo-text"
	if face.IconOnly {
		face.Variant = button.Quiet
	}
	if id == "button-undo-row" {
		face.Size = button.Small
	}
	draw := func(alignCenter bool) {
		ui.DynamicOn(d.UndoFast.Get, func(fast bool) {
			duration := 2500 * time.Millisecond
			if fast {
				duration = 2 * time.Second
			}
			b := undobutton.Button(&d.Undo, func() string { return galleryText(c.Locale(), "undoArchive") }, undobutton.Options{
				Style: face, Icon: icons.Archive,
				Duration:     duration,
				UndoLabel:    func() string { return galleryText(c.Locale(), "undoCancel") },
				BusyLabel:    func() string { return galleryText(c.Locale(), "undoWorking") },
				SuccessLabel: func() string { return galleryText(c.Locale(), "undoArchived") },
				FailureLabel: func() string { return galleryText(c.Locale(), "undoFailed") },
				OnCommit: func(ticket uint64) {
					d.UndoTicket = ticket
					d.UndoAt.Set(c.Now().Add(400 * time.Millisecond))
				},
			}).Disabled(d.Disabled.Get)
			if alignCenter {
				b.Style(style.AlignSelf(style.Center))
			}
			releaseHiddenBusyHover(b, func() bool { return d.Undo.Phase() == undobutton.Committing })
			bindButtonDeadline(b, d.UndoAt, func() {
				var err error
				if d.UndoFail.Peek() {
					err = errors.New("simulated archive failure")
				}
				ticket := d.UndoTicket
				d.UndoTicket = 0
				d.UndoAt.Set(time.Time{})
				d.Undo.Complete(ticket, err)
			})
			// Native unmount invalidates the ticket. A retained, hidden row keeps it.
			ui.OnCleanup(func() {
				d.UndoTicket = 0
				d.UndoAt.Set(time.Time{})
			})
		})
	}
	if id != "button-undo-row" {
		theme.WithReducedMotion(d.Reduced, func() {
			ui.Row().Children(func() { draw(false) })
		})
		return
	}
	// Leave the focus ring unclipped while the row is at rest.
	tokens := theme.TokensOf()
	reduced, hidden := motion.Reduced(), c.WindowHidden()
	amount := ui.NewAnimated(1, ui.Animation{Duration: 200 * time.Millisecond})
	readers.WatchInt(func() int {
		bits := 0
		if d.Undo.Settled() {
			bits |= 1
		}
		if d.Reduced.Get() || reduced.Get() || hidden.Get() {
			bits |= 2
		}
		return bits
	}, func(bits, _ int) {
		target := float32(1)
		if bits&1 != 0 {
			target = 0
		}
		if bits&2 != 0 {
			amount.Jump(target)
		} else {
			amount.Set(target)
		}
	})
	row := ui.Row().Style(style.Width(style.Fill), style.MaxWidth(480), style.Align(style.Center), style.Padding(0, 8, 0, 14), style.Gap(12),
		style.Dynamic(func() style.Attr {
			tok := tokens.Get()
			bg, border := undoRowFace(*tok)
			return style.Of(style.Background(bg), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(border), style.Radius(tok.Radius.Card))
		}),
		style.Dynamic(func() style.Attr {
			v := amount.Get()
			if v < 1 {
				return style.Of(style.Height(44*v), style.Overflow(style.ClipY), style.Opacity(v))
			}
			return style.Height(44)
		})).Hidden(func() bool { return amount.Get() == 0 })
	row.Children(func() {
		ui.Text(galleryText(c.Locale(), "undoSample")).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
		theme.WithReducedMotion(d.Reduced, func() { draw(true) }).Style(style.AlignSelf(style.Center))
	})
}

func undoRowFace(tok theme.Tokens) (bg, border style.Color) {
	bg, border = tok.Surface.Raised, tok.Border.Subtle
	switch tok.Mode {
	case theme.AppearanceDark:
		bg = tok.Surface.Subtle
	case theme.AppearanceBlack:
		bg, border = tok.Surface.Canvas, tok.Border.Base
	}
	if tok.HighContrast {
		border = tok.Border.Base
	}
	return bg, border
}

func (s *State) undoButtonDetail(id string) documentDetail {
	kind := undoButtonKind(id)
	code := "Button-16"
	switch id {
	case "button-undo-text":
		code = "Button-17"
	case "button-undo-row":
		code = "ReversibleAction-01"
	}
	d := s.buttonExample(id)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "undo",
			Title: galleryText(s.locale, "undo"+kind+"Title"),
			Preview: func(_ float32) {
				if id != "button-undo-icon" {
					renderUndoButton(id, d)
					return
				}
				c := ui.Current()
				tokens := theme.TokensOf()
				ui.Row().Style(
					style.Width(style.Fill), style.MaxWidth(480), style.MinWidth(0),
					style.Height(52), style.Align(style.Center), style.Padding(0, 8, 0, 14), style.Gap(12),
					style.Dynamic(func() style.Attr {
						tok := tokens.Get()
						bg, border := undoRowFace(*tok)
						return style.Of(style.Background(bg), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(border), style.Radius(tok.Radius.Card))
					}),
				).Children(func() {
					ui.Text(galleryText(c.Locale(), "undoSample")).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
					renderUndoButton(id, d)
				})
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "buttonSpecimen01") }})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "buttonSpecimen02") }})
					checkbox.Checkbox(d.UndoFast, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "undoFast") }})
					checkbox.Checkbox(d.UndoFail, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "undoSimulateFailure") }})
					button.Button(galleryText(c.Locale(), "codeBlockReset"), button.Options{Style: button.Style{Size: button.Small}, Icon: icons.RotateCcw}).
						Disabled(func() bool { return d.Undo.Phase() == undobutton.Idle }).
						OnClick(d.resetUndo)
				})
			},
			Feedback: func() {
				c := ui.Current()
				ui.Text(func() string {
					message := "undoReady"
					switch d.Undo.Phase() {
					case undobutton.Pending:
						message = "undoWaiting"
					case undobutton.Committing:
						message = "undoWorking"
					case undobutton.Succeeded:
						message = "undoArchived"
					case undobutton.Failed:
						message = "undoFailed"
						if id == "button-undo-row" {
							message = "undoRowFailed"
						}
					}

					return galleryText(c.Locale(), message)
				}).Style(buttonBodySize(), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
			},
		}},
		Code: compiledExample(code),
	}
}
