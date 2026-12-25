package actioncluster_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestClusterOverlayItemMidPressDisableResurrectionBlocked(t *testing.T) {
	open := ui.NewSignal(true)
	itemDis := ui.NewSignal(false)
	activated := 0
	items := func() []actioncluster.Item {
		return []actioncluster.Item{
			{
				ID:       "run",
				Label:    "Run Task",
				Disabled: itemDis.Get(),
				OnAction: func() { activated++ },
			},
		}
	}

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(120)).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label: prop.Str("Quick Actions"),
			})
		})
	}, testkit.WithSize(520, 360), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.Frame()

	btn := tt.MustFind("Run Task").Center()
	tt.Press(btn, 0)
	itemDis.Set(true)
	tt.Frame()
	itemDis.Set(false)
	tt.Frame()
	tt.Release(btn)
	tt.Frame()

	if activated != 0 {
		t.Fatalf("cluster item activated on release after being disabled and re-enabled mid-press: activated=%d", activated)
	}
}

func TestClusterTriggerHitSlopReleaseOpens(t *testing.T) {
	open := ui.NewSignal(false)
	items := []actioncluster.Item{
		{ID: "run", Label: "Run Task"},
	}

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(120)).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label: prop.Str("Quick Actions"),
			}).Style(s.HitSlop(12))
		})
	}, testkit.WithSize(520, 360), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.Frame()

	r := tt.MustFind("Quick Actions")
	center := r.Center()
	inSlop := ui.Point{X: r.X + r.W + 6, Y: center.Y}

	// Releasing inside s.HitSlop outside the trigger's layout box must still open.
	tt.Press(center, 0)
	tt.MoveTo(inSlop)
	tt.Release(inSlop)
	tt.Frame()

	if !open.Peek() {
		t.Fatal("Cluster trigger rejected a primary release inside HitSlop beyond its layout box")
	}
}

func TestClusterNaNOrbitMatchesDefaultLayout(t *testing.T) {
	measure := func(orbit float32) ui.Rect {
		open := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(120)).Children(func() {
				actioncluster.Cluster(open, []actioncluster.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta"},
				}, actioncluster.Options{
					Label: prop.Str("Quick Actions"),
					Orbit: orbit,
				})
			})
		}, testkit.WithSize(420, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.Frame()
		return tt.MustFind("Alpha")
	}

	def := measure(0)
	nan := measure(float32(math.NaN()))
	if nan != def {
		t.Fatalf("NaN orbit layout=%v, want default %v", nan, def)
	}
}

func TestClusterExpandedExposesSingleCloseMenuButton(t *testing.T) {
	open := ui.NewSignal(false)
	items := []actioncluster.Item{
		{ID: "run", Label: "Run Task"},
		{ID: "inspect", Label: "Inspect Task"},
	}

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(120)).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label:      prop.Str("Open actions"),
				CloseLabel: prop.Str("Close actions"),
			})
		})
	}, testkit.WithSize(520, 360), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.Frame()

	countMenuButtons := func() []ui.AccessInfo {
		var found []ui.AccessInfo
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleMenuButton {
				found = append(found, node)
			}
		}
		return found
	}

	if got := countMenuButtons(); len(got) != 1 || got[0].Name != "Open actions" {
		t.Fatalf("collapsed menuButton nodes = %+v, want single Open actions button", got)
	}

	if err := tt.Click("Open actions"); err != nil {
		t.Fatalf("click trigger: %v", err)
	}
	tt.Frame()

	if got := countMenuButtons(); len(got) != 1 || got[0].Name != "Close actions" || !got[0].Expanded {
		t.Fatalf("expanded menuButton nodes = %d (%+v), want single expanded Close actions button", len(got), got)
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if got := countMenuButtons(); len(got) != 1 || got[0].Name != "Open actions" || got[0].Expanded {
		t.Fatalf("re-collapsed menuButton nodes = %+v, want single collapsed Open actions button", got)
	}
}

func TestClusterOpenSkipsHiddenTriggerAndHandsOffFocus(t *testing.T) {
	items := []actioncluster.Item{
		{ID: "run", Label: "Run Task"},
		{ID: "inspect", Label: "Inspect Task"},
	}

	t.Run("tab-skips-hidden-trigger", func(t *testing.T) {
		open := ui.NewSignal(true)
		var trigger ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(80), s.Gap(16)).Children(func() {
				ui.Button("Before")
				trigger = actioncluster.Cluster(open, items, actioncluster.Options{
					Label:      prop.Str("Open actions"),
					CloseLabel: prop.Str("Close actions"),
				})
				ui.Button("After")
			})
		}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
		tt.Frame()

		for step := range 10 {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if ui.Untrack(trigger.Focused) {
				t.Fatalf("Tab step %d landed focus on AccessHidden underlying trigger while open", step+1)
			}
		}
	})

	t.Run("hover-open-hands-off-trigger-focus", func(t *testing.T) {
		open := ui.NewSignal(false)
		var trigger ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(120), s.Gap(16)).Children(func() {
				trigger = actioncluster.Cluster(open, items, actioncluster.Options{
					Label:      prop.Str("Open actions"),
					CloseLabel: prop.Str("Close actions"),
					HoverOpen:  true,
				})
				ui.Button("After")
			})
		}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
		tt.Frame()

		trigger.Focus()
		tt.Frame()
		if !ui.Untrack(trigger.Focused) {
			t.Fatal("trigger did not take initial focus")
		}
		b := trigger.Bounds()
		tt.MoveTo(b.Center())
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		if !open.Peek() {
			t.Fatal("hover dwell did not open cluster")
		}
		if ui.Untrack(trigger.Focused) {
			t.Fatal("hover-open left keyboard focus on AccessHidden underlying trigger")
		}
		if !tt.Focused("Close actions") && !tt.Focused("Run Task") {
			t.Fatalf("hover-open did not hand focus to close button or first item: focused close=%v run=%v",
				tt.Focused("Close actions"), tt.Focused("Run Task"))
		}
	})

	t.Run("external-open-hands-off-trigger-focus", func(t *testing.T) {
		open := ui.NewSignal(false)
		var trigger ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(120), s.Gap(16)).Children(func() {
				ui.Button("Other")
				trigger = actioncluster.Cluster(open, items, actioncluster.Options{
					Label:      prop.Str("Open actions"),
					CloseLabel: prop.Str("Close actions"),
				})
			})
		}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
		tt.Frame()

		trigger.Focus()
		tt.Frame()
		open.Set(true)
		tt.Frame()
		tt.Frame()
		if ui.Untrack(trigger.Focused) {
			t.Fatal("external open.Set(true) left focus on AccessHidden underlying trigger")
		}
		if !tt.Focused("Close actions") && !tt.Focused("Run Task") {
			t.Fatalf("external open did not hand focus to close button or first item: focused close=%v run=%v",
				tt.Focused("Close actions"), tt.Focused("Run Task"))
		}

		// When focus is outside the cluster, external open must not steal focus.
		open.Set(false)
		tt.Frame()
		if err := tt.Click("Other"); err != nil {
			t.Fatalf("click Other: %v", err)
		}
		tt.Frame()
		open.Set(true)
		tt.Frame()
		tt.Frame()
		if !tt.Focused("Other") {
			t.Fatal("external open stole focus from unrelated button")
		}
	})
}
