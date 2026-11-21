package tabs_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestTabsOverflowPagingPreservesSelectionAndSettles(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			selected := "0"
			hostWidth := float32(300)
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Column(c).Width(hostWidth).Children(func() {
					items := make([]tabs.TabItem, 8)
					for i := range items {
						items[i] = tabs.TabItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Document %d", i)}
					}
					tabs.Tabs(c, &selected, items, tabs.TabsOptions{})
				})
			}, 1200, 300)
			tt.SetLocale("en")
			tt.SetDirection(direction)
			tt.Advance(time.Second)
			back, ok := tt.AccessByRole(ui.RoleButton, "Scroll to earlier tabs")
			if !ok || !back.Disabled {
				t.Fatal("start arrow must be present but disabled at start")
			}
			first, _ := tt.AccessByRole(ui.RoleTab, "Document 0")
			if err := tt.Click("Scroll to later tabs"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			after, _ := tt.AccessByRole(ui.RoleTab, "Document 0")
			if selected != "0" || first.Bounds.X == after.Bounds.X {
				t.Fatal("paging must scroll without selecting")
			}
			if err := tt.Click("Scroll to earlier tabs"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			restored, _ := tt.AccessByRole(ui.RoleTab, "Document 0")
			if restored.Bounds.X != first.Bounds.X {
				t.Fatal("backward page did not return to start")
			}
			selected = "7"
			tt.Frame()
			tt.Advance(time.Second)
			hostWidth = 420
			tt.Frame()
			tt.Advance(time.Second)
			last, _ := tt.AccessByRole(ui.RoleTab, "Document 7")
			origin := float32(0)
			if direction == ui.RightToLeft {
				origin = 1200 - hostWidth
			}
			if last.Bounds.X < origin+28 || last.Bounds.X+last.Bounds.W > origin+hostWidth-28 {
				t.Fatalf("resize clipped selected tab behind overflow controls: %+v", last.Bounds)
			}
			hostWidth = 1200
			tt.Frame()
			tt.Advance(time.Second)
			if _, ok := tt.AccessByRole(ui.RoleButton, "Scroll to later tabs"); ok {
				t.Fatal("arrows remain when all tabs fit")
			}
			hostWidth = 300
			tt.Frame()
			tt.Advance(time.Second)
			if _, ok := tt.AccessByRole(ui.RoleButton, "Scroll to later tabs"); !ok {
				t.Fatal("arrows missing after host narrows")
			}
			tt.Advance(time.Second)
			before := builds
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() {
				t.Fatal("stationary overflow keeps rebuilding")
			}
		})
	}
}

func TestTabsOverflowLongLabelsDoNotOscillate(t *testing.T) {
	for _, labels := range [][]string{{"A very long document label that cannot fit the host"}, {"A", "A very long document label that cannot fit the host"}} {
		selected := "0"
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			items := make([]tabs.TabItem, len(labels))
			for i, label := range labels {
				items[i] = tabs.TabItem{ID: fmt.Sprint(i), Label: label}
			}
			tabs.Tabs(c, &selected, items, tabs.TabsOptions{})
		}, 180, 200)
		tt.Advance(time.Second)
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatal("long labels cause fit/overflow relayout loop")
		}
		first, _ := tt.AccessByRole(ui.RoleTab, labels[0])
		if first.Bounds.X < 0 || first.Bounds.X+first.Bounds.W > 180 {
			t.Fatalf("long selected label is clipped: %+v", first.Bounds)
		}
	}
}

func TestTabsNarrowRTLHostSelectionAndClose(t *testing.T) {
	const width = 180
	selected := "overview"
	items := []tabs.TabItem{
		{ID: "overview", Label: "Overview"},
		{ID: "before", Label: "Before"},
		{ID: "plan", Label: "An intentionally long plan label", Closable: true},
		{ID: "disabled", Label: "Disabled", Disabled: true},
		{ID: "after", Label: "After"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, items, tabs.TabsOptions{
			Variant: tabs.TabsCard,
			OnClose: func(id string) {
				if id != "plan" {
					t.Errorf("close request targeted %q", id)
				}
				items = append(items[:2], items[3:]...)
			},
			OnAdd: func() {},
		})
	}, width, 240)
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)
	selected = "plan"
	tt.Frame()
	tt.Advance(time.Second)
	closeLabel := "Close An intentionally long plan label"
	close, found := tt.Find(closeLabel)
	earlier, e := tt.AccessByRole(ui.RoleButton, "Scroll to earlier tabs")
	later, l := tt.AccessByRole(ui.RoleButton, "Scroll to later tabs")
	if !found || !e || !l || close.X < later.Bounds.X+later.Bounds.W || close.X+close.W > earlier.Bounds.X {
		t.Fatalf("close target outside RTL viewport: close=%+v, later=%+v, earlier=%+v", close, later.Bounds, earlier.Bounds)
	}
	if err := tt.Click(closeLabel); err != nil {
		t.Fatal(err)
	}
	if selected != "after" || !tt.Focused("After") {
		t.Fatalf("close did not skip disabled neighbor to restore focus: selected=%q, focused=%t", selected, tt.Focused("After"))
	}
}

func TestDeckTabsRevealSelectionAfterNarrowing(t *testing.T) {
	items := make([]tabs.TabItem, 6)
	for i := range items {
		items[i] = tabs.TabItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Workspace page %d", i)}
	}
	selected := items[len(items)-1].ID
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, items, tabs.TabsOptions{Variant: tabs.TabsDeck, ReduceMotion: true})
	}, 950, 220)
	tt.Advance(time.Second)
	tt.SetSize(320, 220)
	tt.Advance(time.Second)
	tab, ok := tt.AccessByRole(ui.RoleTab, items[len(items)-1].Label)
	if !ok || !tab.Selected || tab.Bounds.X < 0 || tab.Bounds.X+tab.Bounds.W > 320.5 || tt.FramePending() {
		t.Fatalf("selected tab not revealed after resize: selected=%q bounds=%+v pending=%v", selected, tab.Bounds, tt.FramePending())
	}
}
