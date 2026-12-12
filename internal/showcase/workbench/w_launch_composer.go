package workbench

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
)

// Keep a single native editor through mode and execution changes.
func (s *State) renderLaunchComposer(f *launchForm, locale string, reduced bool) {
	ns := &s.newSession
	files := ui.NewMemoFunc(func() []string {
		s.observeWorkspace()
		return s.c1.filePaths()
	}, slices.Equal)
	items := ui.NewMemoFunc(func() []composer.CompletionItem {
		return sessionCompletionItems(locale, files.Get())
	}, nil)
	execution := ui.NewSignal(uint64(0))
	usage := ui.NewMemo(func() composer.UsageBorderOptions {
		s.observeWorkspace()
		execution.Get()
		provider := ns.exec.activeModel().ProviderID
		if provider == "" {
			provider = ns.exec.provider
		}
		remaining, known := s.providerRemaining(provider)
		return composer.UsageBorderOptions{Enabled: known, Remaining: remaining, Unknown: !known}
	})
	chatActions := sessionToolbarActions(locale)
	categories := sessionCompletionCategories(locale)
	composer.Composer(&ns.composer, composer.Options{OptionsFunc: func() composer.Options {
		opts := f.mode.prompt(locale, reduced)
		opts.OnSubmit = func(ev composer.SubmitEvent) {
			if f.editable(s) {
				s.commitNewSessionLaunch(locale, ev)
			}
		}
		chat := f.mode.selected.Get() == launchModeChat
		if chat || f.mode.kind.Get() != launchCLIKindShell {
			execution.Get()
			opts.Toolbar.Execution = launchExecutionOptions(ns.exec.options(locale), func() bool {
				return f.editable(s) && !ns.isPlainShellCLI()
			}, execution)
			opts.UsageBorder = usage.Get()
		}
		if chat {
			opts.Completion = composer.CompletionOptions{
				Items:      items.Get(),
				Categories: categories,
				OnCommand: func(item composer.CompletionItem, _ string) {
					if item.ID == "cmd-plan" && f.editable(s) && ns.isChatMode() {
						ns.composer.PlanMode = !ns.composer.PlanMode
						ns.composer.Refresh()
					}
				},
			}
			opts.Toolbar.Actions = chatActions
		}
		return opts
	}}).Key("wb-launch-composer")
}

// Execution preferences are copied into the session on launch. Until then,
// changing them only updates this form's controls and provider usage.
func launchExecutionOptions(o composer.ExecutionOptions, current func() bool, revision *ui.Signal[uint64]) composer.ExecutionOptions {
	o.OnProviderChange = launchSetting(o.OnProviderChange, current, revision)
	o.OnModelChange = launchSetting(o.OnModelChange, current, revision)
	o.OnToggleFavorite = launchSetting(o.OnToggleFavorite, current, revision)
	o.OnEffortChange = launchSetting(o.OnEffortChange, current, revision)
	o.OnSpeedChange = launchSetting(o.OnSpeedChange, current, revision)
	o.OnFastChange = launchSetting(o.OnFastChange, current, revision)
	o.OnPermissionChange = launchSetting(o.OnPermissionChange, current, revision)
	return o
}

func launchSetting[T any](apply func(T), current func() bool, revision *ui.Signal[uint64]) func(T) {
	if apply == nil {
		return nil
	}
	return func(next T) {
		if current() {
			apply(next)
			revision.Set(revision.Peek() + 1)
		}
	}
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
