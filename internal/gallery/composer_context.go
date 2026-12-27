package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/composer"
)

func composerContextActions(locale string, canPick bool) []composer.ToolbarAction {
	context := composerToolbarCopy(locale, "GroupAttach")
	actions := make([]composer.ToolbarAction, 0, 6)
	if canPick {
		actions = append(actions, composer.ToolbarAction{
			ID: "add-files", Label: composerToolbarCopy(locale, "ActionFiles"), Icon: icons.Paperclip(), Group: context,
		})
	}
	return append(actions,
		composer.ToolbarAction{
			ID: "add-folder", Label: composerToolbarCopy(locale, "ActionFolder"), Icon: icons.FolderPlus(), Group: context,
			Completion: composer.TriggerMention, CompletionCategory: "folder",
		},
		composer.ToolbarAction{
			ID: "mentions", Label: composerToolbarCopy(locale, "ActionMentions"), Icon: icons.AtSign(), Shortcut: "@", Group: context,
			Completion: composer.TriggerMention,
		},
		composer.ToolbarAction{
			ID: "commands", Label: composerToolbarCopy(locale, "ActionCommands"), Icon: icons.Terminal(), Shortcut: "/",
			Group: composerToolbarCopy(locale, "GroupModes"), Completion: composer.TriggerCommand,
		},
		composer.ToolbarAction{
			ID: "skills", Label: composerToolbarCopy(locale, "ActionSkills"), Icon: icons.Sparkles(), Shortcut: "$",
			Group: composerToolbarCopy(locale, "GroupModes"), Completion: composer.TriggerSkill,
		},
		composerPlanAction(locale),
	)
}

func composerPlanAction(locale string) composer.ToolbarAction {
	return composer.ToolbarAction{
		ID: "plan", Label: composerToolbarCopy(locale, "ActionPlan"), ShortLabel: composerToolbarCopy(locale, "ActionPlanShort"),
		Icon: icons.Compass(), Shortcut: "Shift+Tab", Group: composerToolbarCopy(locale, "GroupModes"),
		Toggle: true, Pinnable: true, IsPlanMode: true,
	}
}

func composerWorkspaceItems(locale string) []composer.CompletionItem {
	return []composer.CompletionItem{
		composerCompletionFolder(locale, "tests/"),
		composerCompletionFolder(locale, "tests/searchresults/"),
		composerCompletionFolder(locale, "ui/"),
		composerCompletionFolder(locale, "ui/composer/"),
		composerCompletionFile("README.md"),
		composerCompletionFile("tests/searchresults/searchresults_test.go"),
		composerCompletionFile("ui/composer/composer.go"),
		composerCompletionFile("ui/composer/toolbar.go"),
		{
			ID: "skill-mila-ui", Trigger: composer.TriggerSkill, Category: "skill",
			Label: "mila-ui", ShortToken: "mila-ui",
			Meta: map[string]string{"path": ".agents/skills/mila-ui/SKILL.md"},
		},
	}
}

func composerPlanCommand(locale string) composer.CompletionItem {
	return composer.CompletionItem{
		ID: "cmd-plan", Trigger: composer.TriggerCommand, Label: "/plan", ShortToken: "plan",
		Description: composerCompletionCopy(locale, "CmdPlanDesc"), ExecuteOnSelect: true,
	}
}

// A request belongs to one visit to a draft. Returning to the same slot
// starts a new visit, even if both file selections were empty.
type composerDraftRequest struct {
	owner    *composer.State
	slot     int
	checkout string
}

func newComposerDraftRequest(owner *composer.State) *composerDraftRequest {
	return &composerDraftRequest{owner: owner, slot: owner.DraftSlotIndex(), checkout: owner.CheckedOutBlockID()}
}

func (r *composerDraftRequest) current(owner *composer.State) bool {
	return r != nil && r.owner == owner && r.slot == owner.DraftSlotIndex() && r.checkout == owner.CheckedOutBlockID()
}

func (d *composerToolbarDemo) bindPicker(ed *ui.TextAreaElement) {
	d.pickerEditor = ed
	d.picker = nil
	ui.OnCleanup(func() {
		if d.pickerEditor == ed {
			d.pickerEditor = nil
			d.picker = nil
		}
	})
}

func (s *State) pickComposerFiles(d *composerToolbarDemo, locale string) {
	c := ui.Current()
	if s.update == nil || s.Dropzones.pick == nil || s.closed || d.closed || d.picker != nil || d.pickerEditor == nil || !d.pickerEditor.Valid() {
		return
	}
	files, epoch := d.Files, d.Files.Epoch()

	request := newComposerDraftRequest(&d.Composer)
	d.picker = request
	s.Dropzones.pick(dropzone.PickerRequest{Title: composerToolbarCopy(locale, "ActionFiles"), Multiple: true}, func(selection HostFileSelection) {
		discard := func() {
			if d.picker == request {
				d.picker = nil
			}
			releaseSelection(selection)
		}
		s.publishOrDiscard(func() {
			if s.closed || d.closed || d.picker != request {
				discard()
				return
			}
			d.picker = nil
			if !request.current(&d.Composer) || d.Files != files || files.Epoch() != epoch {
				releaseSelection(selection)
				return
			}
			if len(selection.Candidates) > 0 {
				added := files.AddCandidates(selection.Candidates)
				releaseRejectedThumbnails(selection.Candidates, added)
			}
			if len(selection.Paths) > 0 {
				files.EnqueuePaths(c, selection.Paths, dropzone.BatchOptions{})
				d.Composer.Refresh()
			}
		}, discard)
	})
}
