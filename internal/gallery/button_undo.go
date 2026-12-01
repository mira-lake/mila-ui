package gallery

import (
	"errors"
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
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

// The simulated receipt belongs to each demo, not the public button. No work
// starts during catalogue construction; only OnCommit schedules this receipt.
func renderUndoButton(c *ui.Context, id string, d *buttonExample, active bool) {
	visible := active && !c.WindowHidden()
	if d.UndoTicket != 0 && visible {
		if c.Now().Before(d.UndoAt) {
			c.After(d.UndoAt.Sub(c.Now()))
		} else {
			var err error
			if d.UndoFail {
				err = errors.New("simulated archive failure")
			}
			if d.Undo.Complete(d.UndoTicket, err) {
				// Re-enter once after layout so UndoButton sees b.InView()==true
				// when reconciling a deferred receipt on route return or unhide.
				c.After(0)
			}
			d.UndoTicket = 0
			d.UndoAt = time.Time{}
		}
	}
	style := buttonStyle(d)
	style.IconOnly = id != "button-undo-text"
	if style.IconOnly {
		style.Variant = button.Quiet
	}
	if id == "button-undo-row" {
		style.Size = button.Small
	}
	duration := 2500 * time.Millisecond
	if d.UndoFast {
		duration = 2 * time.Second
	}
	draw := func() ui.Element {
		c.Key("archive-original-item")
		return button.UndoButton(c, &d.Undo, galleryText(c.Locale(), "undoArchive"), button.UndoButtonOptions{
			Style: style, Icon: icons.Archive(), Duration: duration,
			UndoLabel: galleryText(c.Locale(), "undoCancel"), BusyLabel: galleryText(c.Locale(), "undoWorking"),
			SuccessLabel: galleryText(c.Locale(), "undoArchived"), FailureLabel: galleryText(c.Locale(), "undoFailed"),
			OnCommit: func(ticket uint64) {
				d.UndoTicket, d.UndoAt = ticket, c.Now().Add(400*time.Millisecond)
				if visible {
					c.After(400 * time.Millisecond)
				}
			},
		})
	}
	if id != "button-undo-row" {
		ui.Row(c).Children(func() { draw() })
		return
	}
	// The host, rather than a button primitive, owns this row's surface and
	// exit. Use a resting row face (never SurfaceHover) so Quiet hover stays
	// distinct in Light, Dark, and OLED Black, with balanced 8 DIP margins
	// around the 28 DIP archive button inside a 44 DIP row.
	tok := theme.TokensFor(c.Theme())
	rowBg, rowBorder := undoRowFace(tok)
	row := ui.Row(c).FillWidth().MaxWidth(480).AlignItems(ui.Center).Padding(0, 8, 0, 14).Gap(12).
		Background(rowBg).Border(theme.BorderWidthBase, rowBorder).Radius(theme.TokensOf(c).Radius.Card)
	row.Children(func() {
		ui.Text(c, galleryText(c.Locale(), "undoSample")).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
		draw().AlignSelf(ui.Center)
	})
	amount := float32(1)
	if d.Undo.Settled() {
		amount = 0
	}
	if !d.Reduced && !c.Preferences().ReduceMotion {
		amount = row.AnimateTo("archive-row-exit", amount, ui.Animation{Duration: 200 * time.Millisecond})
	}
	if amount < 1 {
		row.ClipY()
	}
	row.Height(44 * amount).Opacity(amount)
	if amount == 0 {
		row.Hidden(true)
	}
}

func undoRowFace(tok theme.Tokens) (bg, border ui.Color) {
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

func (s *State) undoButtonSections(id string) []documentSection {
	kind := undoButtonKind(id)
	return []documentSection{
		{ID: "undo", Title: galleryText(s.locale, "undo"+kind+"Title"), Body: func(c *ui.Context, width float32) {
			d := buttonExampleState(&s.ButtonFamily.Examples, id)
			code := ""
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, galleryText(c.Locale(), "undoDescription")).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				code = d.undoCode(id, c.Locale())
			}
			s.documentExample(c, documentExampleOptions{ID: id, Label: galleryText(c.Locale(), "undo"+kind+"Title"), Code: code,
				Preview: func() { renderUndoButton(c, id, d, s.stageActive(c)) },
				Settings: func() {
					ui.Row(c).Wrap().AlignItems(ui.Center).Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: galleryText(c.Locale(), "buttonSpecimen01")})
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: galleryText(c.Locale(), "buttonSpecimen02")})
						checkbox.Checkbox(c, &d.UndoFast, checkbox.Options{Label: galleryText(c.Locale(), "undoFast")})
						checkbox.Checkbox(c, &d.UndoFail, checkbox.Options{Label: galleryText(c.Locale(), "undoSimulateFailure")})
						button.Button(c, galleryText(c.Locale(), "undoReset"), button.Options{Style: button.Style{Size: button.Small}, Icon: icons.RotateCcw()}).OnClick(func() {
							d.Undo.Reset()
							d.UndoTicket = 0
							d.UndoAt = time.Time{}
						})
					})
				},
				Feedback: func() {
					message := "undoReady"
					switch d.Undo.Phase() {
					case button.UndoPending:
						message = "undoWaiting"
					case button.UndoCommitting:
						message = "undoWorking"
					case button.UndoSucceeded:
						message = "undoArchived"
					case button.UndoFailed:
						message = "undoFailed"
					}
					ui.Text(c, galleryText(c.Locale(), message)).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				},
			})
		}},
		{ID: "contract", Title: galleryText(s.locale, "buttonSections60"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, galleryText(c.Locale(), "undoContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
		{ID: "api", Title: "API", Body: func(c *ui.Context, width float32) {
			ui.Text(c, "UndoButton(c, state, label, UndoButtonOptions) → ui.Element").Font(theme.TokensOf(c).Typography.MonoFont).FontSize(13).Selectable()
			ui.Text(c, galleryText(c.Locale(), "undoAPI")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

type undoCodeKey struct {
	id, language                  string
	disabled, reduced, fast, fail bool
}

func (d *buttonExample) undoCode(id, language string) string {
	return d.undoSource.get(undoCodeKey{id, language, d.Disabled, d.Reduced, d.UndoFast, d.UndoFail}, func() string {
		duration, variant, sizeSpec, alignSuffix := "2500 * time.Millisecond", "Neutral", "", ""
		if d.UndoFast {
			duration = "2 * time.Second"
		}
		if id != "button-undo-text" {
			variant = "Quiet"
		}
		if id == "button-undo-row" {
			sizeSpec = "Size: button.Small, "
			alignSuffix = ".AlignSelf(ui.Center)"
		}
		code := fmt.Sprintf(`// Retain undo button.UndoButtonState with the original item/window.
// Submit work only from this callback. On its UI-thread receipt:
// undo.Complete(ticket, err); update the authoritative item separately.
// This gallery simulates a 400ms receipt; SimulateFailure = %t.
c.Key("archive-original-item")
button.UndoButton(c, &undo, %q, button.UndoButtonOptions{
    Style: button.Style{%sVariant: button.%s, IconOnly: %t,
        Disabled: %t, ReduceMotion: %t},
    Icon: icons.Archive(), Duration: %s,
    UndoLabel: %q, BusyLabel: %q,
    SuccessLabel: %q, FailureLabel: %q,
    OnCommit: requestArchive,
})%s`, d.UndoFail, galleryText(language, "undoArchive"), sizeSpec, variant, id != "button-undo-text", d.Disabled, d.Reduced, duration, galleryText(language, "undoCancel"), galleryText(language, "undoWorking"), galleryText(language, "undoArchived"), galleryText(language, "undoFailed"), alignSuffix)
		if id == "button-undo-row" {
			code = `// The host owns its original row and success exit.
tok := theme.TokensFor(c.Theme())
rowBg, rowBorder := tok.Surface.Raised, tok.Border.Subtle
switch tok.Mode {
case theme.AppearanceDark:
    rowBg = tok.Surface.Subtle
case theme.AppearanceBlack:
    rowBg, rowBorder = tok.Surface.Canvas, tok.Border.Base
}
if tok.HighContrast {
    rowBorder = tok.Border.Base
}
row := ui.Row(c).FillWidth().MaxWidth(480).AlignItems(ui.Center).Padding(0, 8, 0, 14).Gap(12).
    Background(rowBg).Border(theme.BorderWidthBase, rowBorder).Radius(theme.TokensOf(c).Radius.Card)
row.Children(func() {
` + fmt.Sprintf("ui.Text(c, %q).Grow(1).MinWidth(0).SingleLine().Ellipsis(\"…\")\n", galleryText(language, "undoSample")) + code + fmt.Sprintf(`
})
amount := float32(1)
if undo.Settled() { amount = 0 }
if !%t && !c.Preferences().ReduceMotion {
    amount = row.AnimateTo("archive-row-exit", amount,
        ui.Animation{Duration: 200 * time.Millisecond})
}
if amount < 1 { row.ClipY() }
row.Height(44 * amount).Opacity(amount)
if amount == 0 { row.Hidden(true) }`, d.Reduced)
		}
		return code
	})
}
