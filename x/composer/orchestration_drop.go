package composer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Leave the original content in its slot. Only the empty shell travels
// under the pointer, so neighboring labels never overlap during a drag.
func renderOrchDragOrigin(state *State, blocks []composercore.TurnBlock, tokens ui.Reader[*theme.Tokens], rtl bool, height float32) {
	d := &state.orch.orchDrag
	ui.Show(func() bool { d.changes.Get(); return d.lifted }, func() {
		i := d.source
		slot, block := d.slots[i], blocks[i]
		tok := *tokens.Peek()
		// Slots are measured from the physical left edge of the track.
		edge := s.InsetStart(slot.x)
		if rtl {
			edge = s.InsetEnd(slot.x)
		}
		ui.Row().Style(s.Position(s.Absolute), edge, s.Top((height-orchPillHeight)/2),
			s.Width(slot.w), s.Height(orchPillHeight), s.Padding(0, orchPillInset), s.Align(s.Center),
			s.Radius(tok.Radius.Control), s.BorderWidth(orchPillBorder), s.BorderColor(tok.Border.Subtle),
			s.Background(tok.RestingSurface(tok.Surface.Raised)), s.Opacity(.48)).IgnoreInput(true).AccessHidden(true).Children(func() {
			var progress composercore.BatchProgress
			if block.Batch != nil {
				progress = *block.Batch
			}
			renderOrchPillContent(block, turnNumberAt(blocks, i), orchAccess(state, block), progress, tok, tok.Text.Primary, func() bool { return true }, false)
		})
	})
}

type orchDropLine struct {
	text                  string
	messages, attachments int
}

// Bound the preview and its accessible name even for long pasted messages.
func orchDropSummary(block composercore.TurnBlock) orchDropLine {
	title := firstLinePreview(orchPillTitle(block, 32), 32)
	if title == "" {
		title = "…"
		if block.Kind == composercore.TurnBlockBatch {
			title = i18n.Text("composerOrchBatchDefaultLabel", nil)
		}
	}
	return orchDropLine{text: title, messages: len(block.Messages), attachments: blockAttachmentCount(block)}
}

// Show the two affected groups in dispatch order. A merge always appends to
// its destination. For a move, show the neighbor crossed at the insertion line.
func renderOrchDrop(state *State, viewport ui.Element, pills []ui.Element, blocks []composercore.TurnBlock, tok theme.Tokens) {
	const inset = 12
	width := min(float32(284), ui.Current().Size().Get().Width-2*inset)
	if width <= 2*inset {
		return // No room for content inside the panel padding.
	}
	d := &state.orch.orchDrag
	drop := d.drop
	anchor := pills[d.source]
	title, icon, ink := "composerOrchDropStay", icons.Minus(), tok.Text.Secondary
	var first, then orchDropLine
	var total int
	switch drop.kind {
	case orchMerge:
		anchor = pills[drop.slot]
		if drop.reject != "" {
			title, icon, ink = "composerOrchDropRejected", icons.Ban(), tok.Status.Danger.Text
			if drop.reject == "crosses_barrier" {
				title = "composerOrchDropBarrier"
			}
		} else {
			title, icon, ink = "composerOrchDropMerge", icons.Link2(), tok.Action.InlineText
			first, then = orchDropSummary(blocks[drop.slot]), orchDropSummary(blocks[d.source])
			total = first.messages + then.messages
		}
	case orchMove:
		title, icon, ink = "composerOrchDropMove", icons.MoveHorizontal(), tok.Action.InlineText
		if drop.slot <= d.source {
			anchor = pills[drop.slot]
			first, then = orchDropSummary(blocks[d.source]), orchDropSummary(blocks[drop.slot])
		} else if drop.slot > d.source+1 {
			anchor = pills[drop.slot-1]
			first, then = orchDropSummary(blocks[drop.slot-1]), orchDropSummary(blocks[d.source])
		} else {
			// Only a hidden batch was crossed. Keep its contents private.
			first.text = i18n.Text("composerOrchDropHidden", nil)
			then = orchDropSummary(blocks[d.source])
		}
		if first.messages > 0 && then.messages > 0 {
			title = "composerOrchDropSeparate"
		}
	}
	if anchor.Shown().Empty() || anchor.Bounds().Intersect(viewport.Bounds()).Empty() {
		anchor = viewport
	}
	heading := i18n.Text(title, nil)
	label := heading
	if then.text != "" {
		label += " · " + first.text + " · " + then.text
	}
	ui.AttachTo(anchor, ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: 8, EdgeMargin: inset}, func(panel ui.Element) {
		panel.Key(state.key("queue-drop")).Label(label).Role(ui.RoleTooltip).IgnoreInput(true).
			Style(tok.FloatingStyle(), s.MaxWidth(width), s.Padding(8, inset), s.Gap(4), s.Overflow(s.Clip))
		if then.text != "" {
			panel.Style(s.Width(width))
		}
		panel.Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Icon(icon).Style(s.Size(14, 14), s.TextColor(ink), s.NoShrink(true)).AccessHidden(true)
				ui.Text(heading).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(ink), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
				if total > 0 {
					ui.Spacer()
					renderOrchDropCount(tok, total)
				}
			})
			if then.text != "" {
				ui.Column().Style(s.Columns(s.Tracks(s.FitContent(), s.Fr(1))), s.Width(s.Fill),
					s.Align(s.Center), s.GapX(6), s.GapY(4)).Children(func() {
					renderOrchDropRow(tok, "composerOrchDropFirst", first)
					renderOrchDropRow(tok, "composerOrchDropThen", then)
				})
			}
		})
	})
}

func renderOrchDropCount(tok theme.Tokens, n int) {
	ui.Text(composerText("composerOrchMsgCount", map[string]any{"count": n})).
		Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary), s.NoShrink(true), s.SingleLine(true), s.FontFeatures("tnum"))
}

func renderOrchDropRow(tok theme.Tokens, key string, line orchDropLine) {
	ui.Text(composerText(key, nil)).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Ellipsis("…"))
	ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(6), s.Overflow(s.Clip)).Children(func() {
		ui.Text(line.text).Style(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Primary), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		if n := line.attachments; n > 0 {
			renderOrchAttachmentCount(tok.Text.Muted, tok.Typography.Micro, n)
		}
		if n := line.messages; n > 1 {
			renderOrchDropCount(tok, n)
		}
	})
}
