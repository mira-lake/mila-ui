package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/modelpicker"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
	"github.com/mira-lake/mila-ui/x/sidebar"
	"github.com/mira-lake/mila-ui/x/speechbubble"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func (w *workbench) navigation() {
	nodes := func() []sidebar.SidebarNode {
		var rows []sidebar.SidebarNode
		for _, s := range w.sessions.Get() {
			row := sidebar.SidebarNode{ID: s.id, Label: s.title, Icon: icons.MessageSquare()}
			if s.active.Get() != nil {
				row.Badge = "Running"
			}
			rows = append(rows, row)
		}
		return rows
	}
	sidebar.Sidebar(nil, nodes, sidebar.Options{
		Label:          prop.Str("Sessions"),
		SelectedID:     func() string { return w.current.Get().id },
		RevealSelected: true,
		OnSelect: func(id string) {
			for _, s := range w.sessions.Peek() {
				if s.id == id {
					w.current.Set(s)
					return
				}
			}
		},
		Header: func() {
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceGroup)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
					ui.Text("Workbench").Style(theme.TextRoleStyle(theme.TextSubheading), style.Grow(1))
					badge.Text("Local demo", badge.Options{Subtle: true, Tone: func() badge.Tone { return badge.Accent }})
				})
				button.Button("New session", button.Options{Icon: icons.Plus}).Style(style.Width(style.Fill)).OnClick(w.create)
			})
		},
		Footer: func() {
			sidebar.Footer(sidebar.FooterOptions{Height: 56, Padding: theme.SpaceControl, Content: func() {
				button.ModeButton(w.dark, [2]button.ButtonMode{
					{Label: prop.Str("Light"), Icon: icons.Sun, Variant: button.Quiet},
					{Label: prop.Str("Dark"), Icon: icons.Moon, Variant: button.Quiet},
				}, button.Style{})
			}})
		},
	}).Style(style.Height(style.Fill), style.Background(theme.Color(func(tok *theme.Tokens) style.Color {
		return tok.Surface.Subtle
	})))
}

func (s *session) view() {
	ui.OnCleanup(s.canvas.DismissTransient)
	sessioncanvas.Canvas(&s.canvas, sessioncanvas.Options{
		Label:       prop.Str(s.title),
		LatestLabel: prop.Str("Jump to latest"),
		Body: func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceSection)).Children(func() {
				ui.Text(s.title).Style(theme.TextRoleStyle(theme.TextHeading))
				ui.Show(func() bool { return len(s.turns.Get()) == 0 }, func() {
					ui.Text("Send a message to run a simulated test and stream a sample reply.")
				})
				ui.For(s.turns, func(t *turn) int { return t.id }, s.showTurn)
			})
		},
		BottomDock: s.input,
	})
}

func (s *session) showTurn(t *turn) {
	speechbubble.Bubble(speechbubble.Options{Text: prop.Str(t.prompt)})
	streaming := func() bool { return s.active.Get() == t }
	if t.tool != "" {
		toolcall.ToolCall(nil, toolcall.Options{
			Name:      prop.Str("Run tests"),
			Icon:      icons.Terminal(),
			Summary:   prop.Str(t.tool),
			Busy:      func() bool { return streaming() && t.answer.Get() == "" },
			Succeeded: func() bool { return t.answer.Get() != "" },
			Status: func() string {
				if t.answer.Get() != "" {
					return "Passed"
				}
				if t.stopped.Get() {
					return "Stopped"
				}
				return "Running"
			},
		})
	}
	sessioncanvas.Reply(nil, t.answer, sessioncanvas.ReplyOptions{
		Streaming: streaming,
		Metadata: func() string {
			if t.stopped.Get() {
				return "Reply stopped"
			}
			return ""
		},
	})
}

func (s *session) input() {
	levels := []modelpicker.Level{
		{ID: "low", Label: "Low"},
		{ID: "medium", Label: "Medium"},
		{ID: "high", Label: "High"},
	}
	models := []modelpicker.Model{
		{ID: "lumen", Label: "Lumen Finch", SupportedEfforts: levels},
		{ID: "kite", Label: "Amber Kite", SupportedEfforts: levels},
	}
	composer.Composer(s.draft, composer.Options{
		Label:              prop.Str("Message"),
		Placeholder:        prop.Str("Send a message for a scripted reply"),
		SubmitShortcut:     composer.SubmitEnter,
		SendModeVisibility: composer.SendModeHidden,
		DisablePlanMode:    true,
		Status: func() composer.Status {
			if s.active.Get() != nil {
				return composer.StatusStreaming
			}
			return composer.StatusIdle
		},
		ReadOnly: func() bool { return s.active.Get() != nil },
		OnSubmit: s.send,
		OnStop:   s.stop,
		Toolbar: composer.ToolbarOptions{Execution: modelpicker.Options{
			Models:         func() []modelpicker.Model { return models },
			ModelID:        s.model.Get,
			OnModelChange:  s.model.Set,
			Effort:         s.effort.Get,
			OnEffortChange: s.effort.Set,
		}},
	})
}
