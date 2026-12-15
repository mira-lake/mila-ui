package composer

import (
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const orchHoverPreviewWidth float32 = 340

type orchActionHint struct {
	icon         *ui.SVG
	label        string
	tone         theme.Tone
	underPointer bool
}

type orchPreviewFrame struct {
	block composercore.TurnBlock
	turn  int
}

// forExit freezes the displayed text and attachment labels for the fade.
// References and attachment payloads belong to the live queue.
func (f orchPreviewFrame) forExit() *orchPreviewFrame {
	messages := make([]composercore.QueuedMessage, len(f.block.Messages))
	for i, msg := range f.block.Messages {
		messages[i].Text = msg.Text
		messages[i].Attachments = make([]composercore.QueuedAttachment, len(msg.Attachments))
		for j, att := range msg.Attachments {
			messages[i].Attachments[j] = composercore.QueuedAttachment{Kind: att.Kind, Name: att.Name}
		}
	}
	f.block.Messages = messages
	if f.block.Batch != nil {
		cp := f.block.Batch.Clone()
		f.block.Batch = &cp
	}
	return &f
}

// orchPreviewTarget is selected afresh from the pills in the current build.
type orchPreviewTarget struct {
	frame   orchPreviewFrame
	bounds  ui.Rect
	hint    orchActionHint
	pointer bool
}

func (t *orchPreviewTarget) consider(pill ui.Element, block composercore.TurnBlock, turn int, hint orchActionHint, pointer bool) {
	if !pointer && (t.pointer || !pill.FocusWithin()) {
		return
	}
	if bounds := pill.Bounds(); bounds.W > 0 {
		*t = orchPreviewTarget{
			frame:   orchPreviewFrame{block: block, turn: turn},
			bounds:  bounds,
			hint:    hint,
			pointer: pointer,
		}
	}
}

type orchPreviewState struct {
	id                 string
	targetX, previousX float32
	hint               orchActionHint
	hintGrace          overlay.LeaveGrace
	leaveGrace         overlay.LeaveGrace
	exit               *orchPreviewFrame
}

func (p *orchPreviewState) updateHint(hint orchActionHint, switched bool) {
	// Bridge the gap between action buttons on the same pill.
	c := ui.Current()
	if switched || hint.label != "" {
		p.hint = hint
		p.hintGrace.Reset()
	} else if p.hint.label != "" && !p.hintGrace.Hold(c.Now(), overlay.HoverPreviewCloseDelay) {
		p.hint = orchActionHint{}
	}
}

func renderOrchPreview(

	state *State,
	rail ui.Element,
	visibleBlocks []composercore.TurnBlock,
	target orchPreviewTarget,
	o resolvedOptions,
	tok theme.Tokens,
	reduced bool,
) {
	c := ui.Current()
	pv := &state.orch.orchPreview
	if o.disabled || c.WindowHidden().Get() || !rail.InView(ui.InViewOptions{}).Get() && rail.Size().Get().Height > 0 || state.orch.orchDrag.lifted || state.orch.orchMoreOpen {
		*pv = orchPreviewState{}
		return
	}

	winW := c.Size().Peek().Width
	panelW := min(orchHoverPreviewWidth, max(200, winW-32))
	previousID := pv.id
	frame := target.frame
	switch {
	case frame.block.ID != "":
		pv.id = frame.block.ID
		pv.exit = nil
		pv.leaveGrace.Reset()
		pv.updateHint(target.hint, pv.id != previousID)
		center := target.bounds.X + target.bounds.W/2
		pv.previousX = pv.targetX
		pv.targetX = max(12, min(center-panelW/2, winW-panelW-12))
	case pv.id == "":
		return
	case pv.exit != nil:
		if reduced || o.Orchestration.HideBatchCards && pv.exit.block.Kind == composercore.TurnBlockBatch {
			*pv = orchPreviewState{}
			return
		}
		frame = *pv.exit
	default:
		if !orchBlocksContainID(visibleBlocks, pv.id) {
			*pv = orchPreviewState{}
			return
		}
		i := state.orch.orchestration.IndexOf(pv.id)
		if i < 0 {
			*pv = orchPreviewState{}
			return
		}
		blocks := state.orch.orchestration.Blocks
		frame = orchPreviewFrame{block: blocks[i], turn: turnNumberAt(blocks, i)}
		pv.hint = orchActionHint{}
		pv.hintGrace.Reset()
		if !pv.leaveGrace.Hold(c.Now(), overlay.HoverPreviewCloseDelay) {
			if reduced {
				*pv = orchPreviewState{}
				return
			}
			pv.exit = frame.forExit()
		}
	}
	renderOrchHoverPreviewOverlay(rail, pv, state.key("queue-preview"), panelW, frame, previousID, o, tok, reduced)
}

func orchBlocksContainID(blocks []composercore.TurnBlock, id string) bool {
	for i := range blocks {
		if blocks[i].ID == id {
			return true
		}
	}
	return false
}
