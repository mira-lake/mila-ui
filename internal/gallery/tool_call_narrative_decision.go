package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

// Each playback and locale owns its card references. A group may unmount
// its rows while folded, so resolve the element only after reopening it.
type storyDecisions struct {
	story                   *toolCallStoryDemo
	question, approval      ui.Element
	group                   *toolcall.GroupState
	revealApproval, jumping *ui.Signal[bool]
}

func (links *storyDecisions) renderJump() bool {
	if links == nil {
		return false
	}
	d := links.story
	var card *ui.Element
	var open *ui.Signal[bool]
	var group *toolcall.GroupState
	var hint, label string
	switch {
	case !d.answered && d.question.phase == questionPending:
		label = "callStoryQuestionTopic"
		card, open, hint = &links.question, d.question.open, "callStoryVisitQuestion"
	case d.approval.outcome == "pending" && d.decision == "" && links.group != nil:
		card, open, hint = &links.approval, d.approval.request.open, "callStoryVisitApproval"
		group = links.group
		label = "callHeadPermissionName"
		// A fresh filter choice ends the temporary admission, just like RevealIDs.
		ui.Watch(group.Filter, func(_, _ string) { links.revealApproval.Set(false) })
	default:
		return false
	}
	if open == nil {
		return false
	}

	// The waiting branch owns this one-shot layout callback. Leaving the
	// gate, replaying or switching pages cancels it before it can take focus.
	cardLabel := liveGallery(label)
	requested := links.jumping
	ui.OnCleanup(func() { requested.Set(false) })
	ui.Show(requested, func() {
		mount.AfterFirstLayout(func() {
			requested.Set(false)
			if !open.Peek() || !card.Valid() || (group != nil && !ui.Untrack(group.IsOpen)) {
				return
			}
			card.TabStop(false).Label(cardLabel()).Focus(ui.FocusOptions{PreventScroll: true})
			card.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Center})
		})
	})
	button.Button(liveGallery("callStoryAwaitingInput"), button.Options{
		Icon: icons.ArrowDown, Style: button.Style{Variant: button.Neutral, Size: button.Small},
	}).Tooltip(liveGallery(hint)).OnFocus(func(focused bool) {
		if !focused {
			requested.Set(false)
		}
	}).OnClick(func() {
		if group != nil {
			group.Dismiss()
			group.SetOpen(true)
			links.revealApproval.Set(true)
		}
		open.Set(true)
		requested.Set(true)
	})
	return true
}
