package dropzone

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type promptText struct{ heading, description, drop, note string }

func promptLabels(c *ui.Context, s *State, o Options) promptText {
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "dropzoneLabel", nil)
	}
	desc := o.Description
	if desc == "" {
		desc = i18n.Text(c, "dropzoneDescription", nil)
	}
	dropCopy := o.DropLabel
	if dropCopy == "" {
		switch {
		case o.OnUpload != nil:
			dropCopy = i18n.Text(c, "dropzoneDropUpload", nil)
		case o.SingleFile:
			dropCopy = i18n.Text(c, "dropzoneDropSingle", nil)
		default:
			dropCopy = i18n.Text(c, "dropzoneDropMultiple", nil)
		}
	}
	maxFiles := s.effectiveMaxFiles()
	noteCopy := o.Note
	if noteCopy == "" {
		switch {
		case o.Accept != "":
			noteCopy = i18n.Text(c, "dropzoneAccepted", map[string]any{"accept": o.Accept})
		case maxFiles == 1:
			noteCopy = i18n.Text(c, "dropzoneUpToSingle", nil)
		default:
			noteCopy = i18n.Text(c, "dropzoneUpToCount", map[string]any{"count": maxFiles})
		}
	}
	return promptText{heading: label, description: desc, drop: dropCopy, note: noteCopy}
}

func (v *view) renderPrompt(c *ui.Context, zoneRadius float32, dragging, rowsInside bool, tok theme.Tokens) bool {
	c.Key("trigger")
	padTopTarget := float32(26)
	padBotTarget := float32(34)
	if rowsInside {
		padBotTarget = 24
	}
	if v.compact {
		padTopTarget = 16
		padBotTarget = 16
		if rowsInside {
			padBotTarget = 10
		}
	}

	// The entire prompt is the activation and file drop surface.
	btn := ui.ButtonBase(c).Column().FillWidth().MinWidth(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Radius(zoneRadius).Background(ui.Transparent).
		Cursor(ui.CursorPointer).Disabled(v.options.Disabled).DimDisabled(false)
	tok.ConfigureFocusRing(btn, false)
	if dragging {
		btn.Cursor(ui.CursorCopy)
	}
	btn.Bind(&v.local.trigger)

	padTop := dropzoneMotion(btn, "pad-top", padTopTarget, smoothSpring, v.reduced)
	padBot := dropzoneMotion(btn, "pad-bot", padBotTarget, smoothSpring, v.reduced)
	btn.Padding(padTop, 20, padBot, 20)

	promptHover := v.available && btn.Hovered()
	heading := v.prompt.heading
	if dragging {
		heading = v.prompt.drop
	}
	btn.Label(heading)

	if v.available && btn.Clicked() {
		v.queue(viewAction{kind: pickFiles})
	}

	var descElem, noteElem ui.Element
	btn.Children(func() {
		showIllustration := !v.compact || dragging
		renderPromptIllustration(c, showIllustration, promptHover, dragging, v.reduced, v.rtl, &tok, v.accent)

		headingInk, descriptionInk, noteInk := tok.Text.Primary, tok.Text.Secondary, tok.Text.Muted
		if btn.IsDisabled() {
			headingInk, descriptionInk, noteInk = tok.Disabled.Text, tok.Disabled.Text, tok.Disabled.Text
		}
		c.Key("heading")
		ui.Text(c, heading).FontSize(tok.Typography.Body).FontWeight(500).
			TextColor(headingInk).TextAlign(ui.Center).
			MaxWidthPercent(100).SingleLine().Ellipsis("\u2026")

		c.Key("description")
		ui.Column(c).Padding(6, 0, 0, 0).AlignItems(ui.Center).MaxWidthPercent(100).Children(func() {
			descElem = ui.Text(c, v.prompt.description).FontSize(tok.Typography.Body).LineHeight(1.45).
				TextColor(descriptionInk).TextAlign(ui.Center)
		})

		noteOpenTarget := float32(1)
		if v.compact {
			noteOpenTarget = 0
		}
		c.Key("note-slot")
		noteSlot := ui.Column(c).AlignItems(ui.Center).MaxWidthPercent(100).Clip()
		noteOpen := dropzoneMotion(noteSlot, "note-open", noteOpenTarget, smoothSpring, v.reduced)
		if noteOpen > 0.01 {
			noteSlot.Height(22 * noteOpen).Opacity(uimath.Clamp[float32](noteOpen*1.25, 0, 1)).AccessHidden(v.compact)
			noteSlot.Children(func() {
				ui.Box(c).Height(6)
				noteElem = ui.Text(c, v.prompt.note).FontSize(tok.Typography.Caption).LineHeight(1.35).
					TextColor(noteInk).TextAlign(ui.Center).SingleLine().Ellipsis("\u2026")
			})
		}
	})
	if descElem != (ui.Element{}) {
		btn.DescribedBy(descElem)
	}
	if !v.compact && noteElem != (ui.Element{}) {
		btn.DescribedBy(noteElem)
	}

	return promptHover
}
