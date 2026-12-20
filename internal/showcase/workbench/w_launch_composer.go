package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
)

// Keep a single native editor through mode and execution changes.
func (s *State) renderLaunchComposer(f *launchForm, locale string, reduced bool) {
	ns := &s.newSession
	execution := ui.NewSignal(uint64(0))
	isChat := func() bool { return f.mode.selected.Get() == launchModeChat }
	hasExecution := func() bool { return isChat() || f.mode.kind.Get() != launchCLIKindShell }
	paths := sampleFilePaths()
	shared := newWBComposerBindings(locale, func() []string {
		f.observe(s)
		if _, ok := findProjectRecord(s.projectRecords, ns.projectID); !ok {
			return nil
		}
		return paths
	}, func() wbUsageSnap {
		s.observeWorkspace()
		execution.Get()
		if !hasExecution() {
			return wbUsageSnap{}
		}
		return wbProviderUsage(&ns.exec, s.providerRemaining)
	})
	execOpts := ns.exec.options(locale, func() bool {
		return f.editable(s) && !ns.isPlainShellCLI()
	}, execution)
	baseProviders := execOpts.Providers
	baseModels := execOpts.Models
	basePermissions := execOpts.Permissions
	execOpts.Providers = func() []composer.ExecutionProvider {
		if !hasExecution() {
			return nil
		}
		return baseProviders()
	}
	execOpts.Models = func() []composer.ExecutionModel {
		if !hasExecution() {
			return nil
		}
		return baseModels()
	}
	execOpts.Permissions = func() []composer.ExecutionPermission {
		if !hasExecution() {
			return nil
		}
		return basePermissions()
	}
	opts := f.mode.prompt(locale)
	opts.OnSubmit = func(ev composer.SubmitEvent) {
		if f.editable(s) {
			s.commitNewSessionLaunch(locale, ev)
		}
	}
	opts.Toolbar.Execution = execOpts
	opts.Toolbar.Actions = func() []composer.ToolbarAction {
		if !isChat() {
			return nil
		}
		return shared.actions
	}
	opts.UsageBorder = shared.usageBorder(true)
	opts.Completion = composer.CompletionOptions{
		Items: func() []composer.CompletionItem {
			if !isChat() {
				return nil
			}
			return *shared.items.Get()
		},
		Categories: func() []composer.CompletionCategory {
			if !isChat() {
				return nil
			}
			return shared.categories
		},
		OnCommand: func(item composer.CompletionItem, _ string) {
			if item.ID == "cmd-plan" && f.editable(s) && ns.isChatMode() {
				ns.composer.PlanMode = !ns.composer.PlanMode
				ns.composer.Refresh()
			}
		},
	}
	wbWithReduced(reduced, func() {
		composer.Composer(&ns.composer, opts).Key("wb-launch-composer")
	}, style.Width(style.Fill), style.MinWidth(0))
}

func (s *State) providerRemaining(providerID string) (float64, bool) {
	if providerID == "" {
		return 0, false
	}
	for _, pool := range s.quotaPools {
		if pool.ID == providerID {
			return pool.Primary, true
		}
	}
	return 0, false
}
