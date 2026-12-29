package sessioncanvas_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/goal"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestLaunchComposerPopups(t *testing.T) {
	for _, mode := range []string{"menu", "enter", "tab"} {
		t.Run(mode, func(t *testing.T) {
			active := ui.NewSignal(false)
			st := composer.NewState()
			t.Cleanup(st.Close)
			calls := 0
			var state sessioncanvas.LaunchState
			opts := composer.Options{
				Toolbar: composer.ToolbarOptions{
					Actions: func() []composer.ToolbarAction {
						return []composer.ToolbarAction{
							{ID: "run", Label: "Run action"},
							{ID: "refs", Label: "References", Completion: composer.TriggerMention},
						}
					},
					OnAction: func(string) { calls++ },
				},
				Completion: composer.CompletionOptions{Items: func() []composer.CompletionItem {
					return []composer.CompletionItem{{ID: "z", Label: "zed", Trigger: composer.TriggerMention}}
				}},
			}
			tt := panelTester(t, func() {
				sessioncanvas.LaunchCanvas(&state, sessioncanvas.LaunchCanvasOptions{
					Active:      active.Get,
					Title:       func() { ui.Text("Start") },
					SessionView: func() { ui.Text("Session") },
					Composer:    func() { composer.Composer(st, opts) },
				})
			}, 860, 680)
			tt.SetLocale("en")
			tt.Frame()
			clickNamed(t, tt, "More actions")
			r, ok := tt.Find("Run action")
			if !ok {
				t.Fatal("menu missing")
			}
			if mode != "menu" {
				clickNamed(t, tt, "References")
				if !tt.Focused("Filter…") {
					t.Fatal("filter missing")
				}
			}
			active.Set(true)
			tt.Frame()
			if !tt.HasText("Start") {
				t.Fatal("launch already removed")
			}
			if mode == "menu" {
				tt.ClickAt(r.Center())
			} else {
				tt.Type("z")
				if mode == "tab" {
					tt.Key(0, ui.KeyTab)
				} else {
					tt.Key(0, ui.KeyEnter)
				}
			}
			if calls != 0 || st.Text != "" {
				t.Fatalf("retired actions %d draft %q", calls, st.Text)
			}
			active.Set(false)
			tt.Frame()
			clickNamed(t, tt, "More actions")
			clickNamed(t, tt, "Run action")
			if calls != 1 {
				t.Fatal("menu unavailable after canceling transition")
			}
			if err := tt.Focus("Message composer"); err != nil {
				t.Fatal(err)
			}
			tt.Type("draft")
			if st.Text != "draft" {
				t.Fatalf("editor unavailable after canceling transition: %q", st.Text)
			}
		})
	}
}

func TestLaunchComposerSendPaint(t *testing.T) {
	active := ui.NewSignal(false)
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.ReplaceDraft("hello")
	var state sessioncanvas.LaunchState
	tt := panelTester(t, func() {
		sessioncanvas.LaunchCanvas(&state, sessioncanvas.LaunchCanvasOptions{
			Active:      active.Get,
			Composer:    func() { composer.Composer(st, composer.Options{OnSubmit: func(composer.SubmitEvent) {}}) },
			SessionView: func() { ui.Text("Session") },
		})
	}, 860, 680)
	tt.SetLocale("en")
	tt.Frame()
	strength := func() int {
		r, ok := tt.Find("Send")
		if !ok {
			t.Fatalf("no send %v", formatAccess(tt))
		}
		img := tt.Image()
		var peak int
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				c := img.RGBAAt(x, y)
				peak = max(peak, int(max(c.R, c.G, c.B)-min(c.R, c.G, c.B)))
			}
		}
		return peak
	}
	before := strength()
	active.Set(true)
	tt.Frame()
	// The first frame already includes one step of the surface fade.
	if after := strength(); before == 0 || 3*after < 2*before {
		t.Fatalf("send color range %d -> %d", before, after)
	}
}

func TestLaunchSlotPopups(t *testing.T) {
	for _, slot := range []string{"header", "context", "footer"} {
		t.Run(slot, func(t *testing.T) {
			active := ui.NewSignal(false)
			var state sessioncanvas.LaunchState
			var popup goal.State
			tt := panelTester(t, func() {
				build := func() {
					goal.Popover(&popup, goal.Options{Status: func() goal.Status { return goal.Active }, Title: func() string { return "Current goal" }})
				}
				o := sessioncanvas.LaunchCanvasOptions{Active: active.Get, Composer: func() { ui.Text("Prompt") }}
				switch slot {
				case "header":
					o.Header = build
				case "context":
					o.ContextBar = build
				case "footer":
					o.Footer = build
				}
				sessioncanvas.LaunchCanvas(&state, o)
			}, 860, 680)
			tt.SetLocale("en")
			tt.Frame()
			clickNamed(t, tt, "Goal")
			if !popup.Open {
				t.Fatal("goal not open")
			}
			active.Set(true)
			tt.Frame()
			if popup.Open || tt.HasText("Current goal") {
				t.Fatal("retired goal remained available")
			}
			active.Set(false)
			tt.Frame()
			clickNamed(t, tt, "Goal")
			if !popup.Open {
				t.Fatal("goal not restored")
			}
		})
	}
}
