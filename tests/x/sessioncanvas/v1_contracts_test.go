package sessioncanvas_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
	"github.com/mira-lake/mila-ui/x/todo"
)

func hasAccessLabel(h *testkit.Harness, label string) bool {
	for _, info := range h.AccessAll() {
		if info.Name == label {
			return true
		}
	}
	return false
}

func TestV1DisabledContracts(t *testing.T) {
	t.Run("CachePolicyControl", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st sessioncanvas.CachePolicyState
				mode := ui.NewSignal(sessioncanvas.CachePolicyOff)
				return sessioncanvas.CachePolicyControl(&st, sessioncanvas.CachePolicyOptions{
					Mode: mode.Get,
					OnChange: func(next sessioncanvas.CachePolicyMode) {
						fires++
						mode.Set(next)
					},
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustFindAccess("Enable auto compact")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("EnvFooter", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return sessioncanvas.EnvFooter(sessioncanvas.EnvFooterOptions{
					Node:      prop.Str("node-a"),
					Project:   prop.Str("mila-ui"),
					Branch:    prop.Str("main"),
					HideLabel: prop.Str("Hide env strip"),
					OnHide:    func() { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustFindAccess("Hide env strip")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("EnvRestoreButton", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return sessioncanvas.EnvRestoreButton(sessioncanvas.EnvRestoreOptions{
					Label:     prop.Str("Show env strip"),
					OnRestore: func() { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustFindAccess("Show env strip")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("CompanionPane", func(t *testing.T) {
		prefs := sessioncanvas.CompanionPrefs{}
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st sessioncanvas.CompanionState
				return sessioncanvas.CompanionPane(&st, sessioncanvas.CompanionOptions{
					Prefs: &prefs,
					Cards: []sessioncanvas.CompanionCard{
						{
							ID:    "env",
							Title: "Environment",
							Render: func() {
								ui.Text("Local")
							},
						},
					},
					AvailableWidth: func() float32 { return 1200 },
				})
			},
		})
	})

	t.Run("EnvironmentCard", func(t *testing.T) {
		expanded := ui.NewSignal(false)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return sessioncanvas.EnvironmentCard(expanded, sessioncanvas.EnvironmentCardOptions{
					Summary:     prop.Str("local · main"),
					Environment: prop.Str("Local"),
					Branch:      prop.Str("main"),
				})
			},
		})
	})

	t.Run("CompanionCollabCard", func(t *testing.T) {
		expanded := ui.NewSignal(true)
		fires := 0
		workers := []sessioncanvas.WorkerItem{
			{ID: "w1", Title: "Worker 1", Tone: session.Running},
		}
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return sessioncanvas.CompanionCollabCard(expanded, workers, sessioncanvas.CompanionCollabCardOptions{
					OnClickWorker: func(string) { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustFindAccess("Worker 1")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("CompanionPlanCard", func(t *testing.T) {
		expanded := ui.NewSignal(false)
		items := []todo.Item{
			{ID: "1", Title: "Migrate panel", Status: todo.InProgress},
		}
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return sessioncanvas.CompanionPlanCard(expanded, items, sessioncanvas.CompanionPlanCardOptions{})
			},
		})
	})

	t.Run("LaunchCanvas", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st sessioncanvas.LaunchState
				return sessioncanvas.LaunchCanvas(&st, sessioncanvas.LaunchCanvasOptions{
					Composer: func() {
						button.Button("Start session", button.Options{}).OnClick(func() { fires++ })
					},
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustFindAccess("Start session")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return fires },
		})
	})
}

func TestV1ReactiveEmptyToNonEmpty(t *testing.T) {
	t.Run("EnvFooter", func(t *testing.T) {
		node := ui.NewSignal("")
		branch := ui.NewSignal("")
		hidden := 0
		h := testkit.New(t, func() {
			sessioncanvas.EnvFooter(sessioncanvas.EnvFooterOptions{
				Node:      node.Get,
				Branch:    branch.Get,
				HideLabel: prop.Str("Hide footer"),
				OnHide:    func() { hidden++ },
			})
		}, testkit.WithSize(420, 100), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		if hasAccessLabel(h, "Hide footer") {
			t.Fatalf("expected env footer hidden while all segments are empty")
		}

		node.Set("node-a")
		branch.Set("feat/v1")
		h.SettleFrames(2)
		if !h.HasText("node-a") || !h.HasText("feat/v1") {
			t.Fatalf("expected env footer segments after transitioning non-empty")
		}
		btn := h.MustFindAccess("Hide footer")
		h.ClickAt(testkit.AccessCenter(btn))
		h.SettleFrames(1)
		if hidden != 1 {
			t.Fatalf("hidden = %d, want 1", hidden)
		}
		h.AssertClean()
	})
}
