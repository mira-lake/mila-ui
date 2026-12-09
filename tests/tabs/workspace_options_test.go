package tabs_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestMountActiveOnlyBuildsSelectedTabOnly(t *testing.T) {
	selected := "alpha"
	builds := map[string]int{}
	makeItems := func(c *ui.Context) []tabs.Item {
		return []tabs.Item{
			{ID: "alpha", Label: "Alpha", Content: func() {
				builds["alpha"]++
				ui.Text(c, "Alpha content")
			}},
			{ID: "beta", Label: "Beta", Content: func() {
				builds["beta"]++
				ui.Text(c, "Beta content")
			}},
			{ID: "gamma", Label: "Gamma", Content: func() {
				builds["gamma"]++
				ui.Text(c, "Gamma content")
			}},
		}
	}

	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c.Key("lazy-tabs"), &selected, makeItems(c), tabs.Options{
			Label:           "Workspace tabs",
			MountActiveOnly: true,
		})
	}, 480, 240)
	tt.Frame()

	if builds["alpha"] == 0 {
		t.Fatal("expected active tab alpha to be built")
	}
	if builds["beta"] != 0 || builds["gamma"] != 0 {
		t.Fatalf("inactive tabs built under MountActiveOnly: %v", builds)
	}
	if !tt.HasText("Alpha content") || tt.HasText("Beta content") {
		t.Fatal("unexpected panel visibility on initial frame")
	}
	if _, ok := tt.AccessByRole(ui.RoleRegion, "Alpha"); !ok {
		t.Fatal("active tab region missing")
	}
	if _, ok := tt.AccessByRole(ui.RoleRegion, "Beta"); ok {
		t.Fatal("inactive tab region should not be mounted under MountActiveOnly")
	}

	// Switch to beta via click: beta builds, gamma still stays 0.
	alphaBefore := builds["alpha"]
	if err := tt.Click("Beta"); err != nil {
		t.Fatalf("click Beta: %v", err)
	}
	tt.Frame()
	if selected != "beta" {
		t.Fatalf("selected = %q, want beta", selected)
	}
	if builds["beta"] == 0 {
		t.Fatal("expected newly active tab beta to be built")
	}
	if builds["gamma"] != 0 {
		t.Fatalf("untouched tab gamma was built: %v", builds)
	}
	if builds["alpha"] != alphaBefore {
		// One extra frame could run before click commits; switching once more checks alpha stays idle.
		alphaAfterSwitch := builds["alpha"]
		tt.Frame()
		if builds["alpha"] != alphaAfterSwitch {
			t.Fatalf("inactive tab alpha rebuilt on idle frame: %d -> %d", alphaAfterSwitch, builds["alpha"])
		}
	}
	if !tt.HasText("Beta content") || tt.HasText("Alpha content") {
		t.Fatal("switching tabs did not swap mounted panel content")
	}
}

func TestCompactFillContentAndTrailingControls(t *testing.T) {
	selected := "one"
	items := []tabs.Item{
		{ID: "one", Label: "Session 1"},
		{ID: "two", Label: "README.md", Closable: true},
	}
	var closedID string
	var addCount, trailingClicks int

	tt := ui.NewTester(func(c *ui.Context) {
		for i := range items {
			switch items[i].ID {
			case "one":
				items[i].Content = func() {
					ui.Column(c).Fill().Role(ui.RoleGroup).Label("Pane 1").Children(func() {
						ui.Text(c, "Body one")
					})
				}
			case "two":
				items[i].Content = func() {
					ui.Column(c).Fill().Role(ui.RoleGroup).Label("Pane 2").Children(func() {
						ui.Text(c, "Body two")
					})
				}
			}
		}
		ui.Column(c).Fill().Children(func() {
			tabs.Tabs(c.Key("compact-tabs"), &selected, items, tabs.Options{
				Label:           "Main workspace tabs",
				Variant:         tabs.Deck,
				Compact:         true,
				FillContent:     true,
				MountActiveOnly: true,
				OnAdd:           func() { addCount++ },
				OnClose: func(id string) {
					closedID = id
					for i := range items {
						if items[i].ID == id {
							items = append(items[:i], items[i+1:]...)
							break
						}
					}
				},
				Trailing: func() {
					button.IconButton(c.Key("expand"), "Expand right pane", icons.PanelRight(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: true,
					}).OnClick(func() { trailingClicks++ })
				},
			})
		})
	}, 640, 420)
	tt.Frame()

	region, ok := tt.AccessByRole(ui.RoleRegion, "Session 1")
	if !ok {
		t.Fatal("missing active region")
	}
	// Strip is 36 DIP high with zero vertical gap before the panel body.
	if region.Bounds.Y != 36 {
		t.Fatalf("compact panel Y = %.1f, want 36", region.Bounds.Y)
	}
	if region.Bounds.H < 383 || region.Bounds.H > 384 {
		t.Fatalf("FillContent panel height = %.1f, want 384 (420 - 36)", region.Bounds.H)
	}

	trailingBtn, ok := tt.AccessByRole(ui.RoleButton, "Expand right pane")
	if !ok {
		t.Fatal("missing trailing button")
	}
	if trailingBtn.Bounds.Y < 0 || trailingBtn.Bounds.Y+trailingBtn.Bounds.H > 36 {
		t.Fatalf("trailing button falls outside 36-DIP strip: %+v", trailingBtn.Bounds)
	}
	if err := tt.Click("Expand right pane"); err != nil {
		t.Fatalf("click trailing: %v", err)
	}
	if trailingClicks != 1 {
		t.Fatalf("trailingClicks = %d, want 1", trailingClicks)
	}

	// Add button still works inside compact strip.
	addBtn, ok := tt.AccessByRole(ui.RoleButton, "新增标签页")
	if !ok {
		addBtn, ok = tt.AccessByRole(ui.RoleButton, "Add tab")
	}
	if !ok {
		t.Fatal("missing add tab button")
	}
	tt.ClickAt(addBtn.Bounds.X+addBtn.Bounds.W/2, addBtn.Bounds.Y+addBtn.Bounds.H/2)
	tt.Frame()
	if addCount != 1 {
		t.Fatalf("addCount = %d, want 1", addCount)
	}

	// Keyboard arrow traversal switches tabs and Delete requests close cleanly.
	firstTab, ok := tt.AccessByRole(ui.RoleTab, "Session 1")
	if !ok {
		t.Fatal("missing first tab")
	}
	tt.ClickAt(firstTab.Bounds.X+firstTab.Bounds.W/2, firstTab.Bounds.Y+firstTab.Bounds.H/2)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if selected != "two" {
		t.Fatalf("after ArrowRight selected = %q, want two", selected)
	}
	tt.Key(0, ui.KeyDelete)
	tt.Frame()
	if closedID != "two" || selected != "one" {
		t.Fatalf("after Delete closedID=%q selected=%q, want two / one", closedID, selected)
	}
}
