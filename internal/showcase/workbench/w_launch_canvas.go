package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

// Every explicit opening owns its transition and transient control state.
type launchForm struct {
	launch          threadpanel.LaunchState
	mode            launchModeControl
	query           *ui.Signal[string]
	contextRevision *ui.Signal[uint64]
}

func newLaunchForm(ns *newSessionState) *launchForm {
	return &launchForm{
		mode:            newLaunchModeControl(ns.launchMode, ns.cliKind),
		query:           ui.NewSignal(""),
		contextRevision: ui.NewSignal(uint64(0)),
	}
}

func (f *launchForm) editable(s *State) bool {
	return !s.closed && s.newSession.form == f && s.newSession.open && !s.newSession.active
}

func (f *launchForm) changed() {
	f.contextRevision.Set(f.contextRevision.Peek() + 1)
}

func (f *launchForm) observe(s *State) {
	s.observeWorkspace()
	f.contextRevision.Get()
}

func (s *State) renderNewSessionView(locale string) {
	ns := &s.newSession
	ui.Column().Key("wb-new-session-root").Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0),
		wbCanvasBackground()).Label(wbText(locale, "新建会话", "New session")).Children(func() {
		ui.DynamicOn(func() *launchForm {
			s.observeWorkspace()
			return ns.form
		}, func(f *launchForm) {
			if f == nil {
				return
			}
			mode := threadpanel.LaunchModeChat
			if !ns.isChatMode() {
				mode = threadpanel.LaunchModeCLI
			}
			threadpanel.LaunchCanvas(&f.launch, threadpanel.LaunchCanvasOptions{
				Label: wbProp(locale, "新建会话画布", "New session launch canvas"),
				Active: func() bool {
					s.observeWorkspace()
					return ns.form == f && ns.active
				},
				Mode:        mode,
				ExitStyle:   backdrop.HexagonExitZoomFade,
				MaxWidth:    threadpanel.LaunchCanvasDefaultMaxWidth,
				Header:      func() { s.renderLaunchHeaderBar(f, locale) },
				Composer:    func() { s.renderLaunchComposer(f, locale) },
				Notice:      func() { s.renderLaunchContextBar(f, locale) },
				Footer:      func() { s.renderLaunchNotice(f, locale) },
				SessionView: func() { s.renderB1WorkspaceTabs(locale) },
				OnTransitionEnd: func() {
					if ns.form == f {
						s.finishNewSessionTransition()
					}
				},
			}).Key("wb-launch-canvas")
		})
	})
}

func (s *State) renderLaunchHeaderBar(f *launchForm, locale string) {
	ui.Row().Key("wb-launch-header-bar").Style(style.Width(style.Fill), style.MinWidth(0), style.Height(shellHeaderHeight),
		style.NoShrink(true), style.Align(style.Center), style.Padding(0, theme.SpaceControl), style.Gap(theme.SpaceTight)).Children(func() {
		ui.Box().Style(style.Grow(1), style.MinWidth(0))
		action := button.IconButton(wbText(locale, "关闭", "Close"), icons.X(), button.Style{
			Variant: button.Quiet, Size: button.Compact,
		}).Key("wb-launch-close").Tooltip(wbText(locale, "关闭新建会话", "Close new session"))
		wbGuardedClick(action, func() {
			if f.editable(s) {
				s.closeNewSession()
			}
		})
		s.renderExpandToolButton(locale)
	})
}
