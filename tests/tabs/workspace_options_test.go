package tabs_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestMountActiveOnlyBuildsSelectedTabOnly(t *testing.T) {
	selected := ui.NewSignal("alpha")
	builds := map[string]int{}
	items := []tabs.Item{
		{ID: "alpha", Label: "Alpha", Content: func() {
			builds["alpha"]++
			ui.Text("Alpha content")
		}},
		{ID: "beta", Label: "Beta", Content: func() {
			builds["beta"]++
			ui.Text("Beta content")
		}},
		{ID: "gamma", Label: "Gamma", Content: func() {
			builds["gamma"]++
			ui.Text("Gamma content")
		}},
	}

	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{
			Label:           prop.Str("Workspace tabs"),
			MountActiveOnly: true,
		})
	}, testkit.WithSize(480, 240))
	h.Frame()

	if builds["alpha"] != 1 {
		t.Fatalf("expected active tab alpha to mount once, got %d", builds["alpha"])
	}
	if builds["beta"] != 0 || builds["gamma"] != 0 {
		t.Fatalf("inactive tabs built under MountActiveOnly: %v", builds)
	}
	if !h.HasText("Alpha content") || h.HasText("Beta content") {
		t.Fatal("unexpected panel visibility on initial frame")
	}
	if _, ok := h.AccessByRole(ui.RoleRegion, "Alpha"); !ok {
		t.Fatal("active tab region missing")
	}
	if _, ok := h.AccessByRole(ui.RoleRegion, "Beta"); ok {
		t.Fatal("inactive tab region should not be mounted under MountActiveOnly")
	}

	// Switch to beta via click: beta mounts once, gamma stays 0, alpha stays idle.
	alphaBefore := builds["alpha"]
	if err := h.Click("Beta"); err != nil {
		t.Fatalf("click Beta: %v", err)
	}
	h.Frame()
	if selected.Peek() != "beta" {
		t.Fatalf("selected = %q, want beta", selected.Peek())
	}
	if builds["beta"] != 1 {
		t.Fatalf("expected newly active tab beta to mount once, got %d", builds["beta"])
	}
	if builds["gamma"] != 0 {
		t.Fatalf("untouched tab gamma was built: %v", builds)
	}
	if builds["alpha"] != alphaBefore {
		t.Fatalf("inactive tab alpha rebuilt: %d -> %d", alphaBefore, builds["alpha"])
	}
	if !h.HasText("Beta content") || h.HasText("Alpha content") {
		t.Fatal("switching tabs did not swap mounted panel content")
	}
}

func TestCompactFillContentAndTrailingControls(t *testing.T) {
	selected := ui.NewSignal("one")
	items := ui.NewSignalFunc([]tabs.Item{
		{ID: "one", Label: "Session 1", Content: func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Role(ui.RoleGroup).Label("Pane 1").Children(func() {
				ui.Text("Body one")
			})
		}},
		{ID: "two", Label: "README.md", Closable: true, Content: func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Role(ui.RoleGroup).Label("Pane 2").Children(func() {
				ui.Text("Body two")
			})
		}},
	}, nil)
	var closedID string
	var addCount, trailingClicks int

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			tabs.Tabs(selected, items, tabs.Options{
				Label:           prop.Str("Main workspace tabs"),
				Variant:         tabs.Deck,
				Compact:         true,
				FillContent:     true,
				MountActiveOnly: true,
				OnAdd:           func() { addCount++ },
				OnClose: func(id string) {
					closedID = id
					cur := slices.Clone(items.Peek())
					for i := range cur {
						if cur[i].ID == id {
							cur = append(cur[:i], cur[i+1:]...)
							break
						}
					}
					items.Set(cur)
				},
				Trailing: func() {
					button.IconButton("Expand right pane", icons.PanelRight(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).OnClick(func() { trailingClicks++ })
				},
			})
		})
	}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))
	h.Frame()

	region, ok := h.AccessByRole(ui.RoleRegion, "Session 1")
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

	trailingBtn, ok := h.AccessByRole(ui.RoleButton, "Expand right pane")
	if !ok {
		t.Fatal("missing trailing button")
	}
	if trailingBtn.Bounds.Y < 0 || trailingBtn.Bounds.Y+trailingBtn.Bounds.H > 36 {
		t.Fatalf("trailing button falls outside 36-DIP strip: %+v", trailingBtn.Bounds)
	}
	if err := h.Click("Expand right pane"); err != nil {
		t.Fatalf("click trailing: %v", err)
	}
	if trailingClicks != 1 {
		t.Fatalf("trailingClicks = %d, want 1", trailingClicks)
	}

	// Add button still works inside compact strip.
	addBtn, ok := h.AccessByRole(ui.RoleButton, "新增标签页")
	if !ok {
		addBtn, ok = h.AccessByRole(ui.RoleButton, "Add tab")
	}
	if !ok {
		t.Fatal("missing add tab button")
	}
	clickAccess(h, addBtn)
	h.Frame()
	if addCount != 1 {
		t.Fatalf("addCount = %d, want 1", addCount)
	}

	// Keyboard arrow traversal switches tabs and Delete requests close cleanly.
	firstTab, ok := h.AccessByRole(ui.RoleTab, "Session 1")
	if !ok {
		t.Fatal("missing first tab")
	}
	clickAccess(h, firstTab)
	h.Frame()
	h.Key(0, ui.KeyRight)
	h.Frame()
	if selected.Peek() != "two" {
		t.Fatalf("after ArrowRight selected = %q, want two", selected.Peek())
	}
	h.Key(0, ui.KeyDelete)
	h.Frame()
	if closedID != "two" || selected.Peek() != "one" {
		t.Fatalf("after Delete closedID=%q selected=%q, want two / one", closedID, selected.Peek())
	}
}
