package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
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

func (s *State) pickComposerFiles(c *ui.Context, d *composerToolbarDemo) {
	if s.Dropzones.pick == nil || d.picking {
		return
	}
	files, epoch := d.Files, d.Files.Epoch()
	svc := c.Services()
	d.picking = true
	s.Dropzones.pick(dropzone.PickerRequest{Title: composerToolbarCopy(c.Locale(), "ActionFiles"), Multiple: true}, func(selection HostFileSelection) {
		s.publish(func() {
			d.picking = false
			if d.Files != files || files.Epoch() != epoch {
				return
			}
			if len(selection.Candidates) > 0 {
				files.AddCandidates(selection.Candidates)
			}
			if len(selection.Paths) > 0 {
				files.EnqueuePaths(svc, selection.Paths)
			}
		})
	})
}
