package sessioncanvasexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
	"github.com/mira-lake/mila-ui/x/todo"
)

// TranscriptRow represents one turn rendered inside ListCanvas.
type TranscriptRow struct {
	ID       int
	Markdown string
	Meta     string
	// LiveMarkdown reads a streaming row's full text from its own signal.
	LiveMarkdown prop.Text
}

// WorkspaceCanvas demonstrates Canvas with EnvFooter, CachePolicyControl,
// CompanionPane, and the three built-in companion cards.
func WorkspaceCanvas(
	state *sessioncanvas.State,
	prefs *sessioncanvas.CompanionPrefs,
	cacheState *sessioncanvas.CachePolicyState,
	cacheMode *ui.Signal[sessioncanvas.CachePolicyMode],
	envOpen, collabOpen, planOpen *ui.Signal[bool],
	envHidden *ui.Signal[bool],
	workers []sessioncanvas.WorkerItem,
	planItems []todo.Item,
	onPrefsChange func(sessioncanvas.CompanionPrefs),
) ui.Element {
	return sessioncanvas.Canvas(state, sessioncanvas.Options{
		LatestLabel: prop.Str("Jump to latest"),
		Body: func() {
			sessioncanvas.Reply(nil, "## Review summary\n\nAll checks passed.", sessioncanvas.ReplyOptions{
				Metadata: prop.Str("Assistant · just now"),
			})
		},
		BottomDock: func() {
			ui.Show(envHidden.Get, func() {
				sessioncanvas.EnvRestoreButton(sessioncanvas.EnvRestoreOptions{
					OnRestore: func() { envHidden.Set(false) },
				})
			}, func() {
				sessioncanvas.EnvFooter(sessioncanvas.EnvFooterOptions{
					Node:    prop.Str("dev-01"),
					Project: prop.Str("atlas"),
					Branch:  prop.Str("main"),
					OnHide:  func() { envHidden.Set(true) },
				})
			})
		},
		Companion: sessioncanvas.CompanionOptions{
			Prefs: prefs,
			LeadingActions: func() {
				sessioncanvas.CachePolicyControl(cacheState, sessioncanvas.CachePolicyOptions{
					Mode: cacheMode.Get,
					OnChange: func(next sessioncanvas.CachePolicyMode) {
						cacheMode.Set(next)
					},
				})
			},
			Cards: []sessioncanvas.CompanionCard{
				{
					ID:    "env",
					Title: "Environment",
					Render: func() {
						sessioncanvas.EnvironmentCard(envOpen, sessioncanvas.EnvironmentCardOptions{
							Environment: prop.Str("Worktree"),
							Node:        prop.Str("dev-01"),
							Branch:      prop.Str("main"),
							Directory:   prop.Str("/workspace/atlas"),
						})
					},
				},
				{
					ID:    "collab",
					Title: "Collaboration",
					Render: func() {
						sessioncanvas.CompanionCollabCard(collabOpen, workers, sessioncanvas.CompanionCollabCardOptions{
							ShowRuntimeTags: true,
						})
					},
				},
				{
					ID:    "plan",
					Title: "Execution plan",
					Render: func() {
						sessioncanvas.CompanionPlanCard(planOpen, planItems, sessioncanvas.CompanionPlanCardOptions{})
					},
				},
			},
			OnPrefsChange: onPrefsChange,
		},
	})
}

// VirtualTranscript demonstrates ListCanvas with streaming Reply rows.
func VirtualTranscript(
	state *sessioncanvas.State,
	rows []TranscriptRow,
	streaming *ui.Signal[bool],
	flows map[int]*markdown.FlowLayout,
) ui.Element {
	return sessioncanvas.ListCanvas(state, rows, func(r TranscriptRow) int { return r.ID }, func(r TranscriptRow) {
		body := r.LiveMarkdown
		if body == nil {
			body = func() string { return r.Markdown }
		}
		sessioncanvas.Reply(nil, body, sessioncanvas.ReplyOptions{
			Streaming: streaming.Get,
			Metadata:  prop.Str(r.Meta),
			Flow:      flows[r.ID],
		})
	}, sessioncanvas.Options{
		LatestLabel: prop.Str("Latest"),
	})
}

// SessionLaunch demonstrates LaunchCanvas dissolving into an active session view.
func SessionLaunch(
	state *sessioncanvas.LaunchState,
	active *ui.Signal[bool],
	onTransitionEnd func(),
) ui.Element {
	return sessioncanvas.LaunchCanvas(state, sessioncanvas.LaunchCanvasOptions{
		Active:          active.Get,
		Mode:            sessioncanvas.LaunchModeChat,
		Title:           func() { ui.Text("Start a session") },
		Composer:        func() { ui.Text("Prompt composer") },
		SessionView:     func() { ui.Text("Active workspace") },
		OnTransitionEnd: onTransitionEnd,
	})
}

// SampleWorkers builds sample collaboration workers for CompanionCollabCard.
func SampleWorkers() []sessioncanvas.WorkerItem {
	return []sessioncanvas.WorkerItem{
		{
			ID:           "w1",
			Title:        "Verification worker",
			Relation:     session.CollabRelationChildSession,
			Subscription: session.CollabSubscriptionSubscribed,
			DeliveryMode: session.CollabDeliveryQueued,
			Runtime:      session.RuntimeAgent,
			Tone:         session.Running,
			Duration:     "42s",
		},
	}
}
