package tabs_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsCompactHeaderHeightAndTrailingUnderOverflow(t *testing.T) {
	selected := "t1"
	items := []tabs.TabItem{
		{ID: "t1", Label: "Files", Closable: true},
	}
	nextID := 2
	trailingClicks := 0
	var panelTop ui.Handle
	var panelRect ui.Rect

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Column(c).Width(320).Height(300).Children(func() {
			c.Key("compact-tabs")
			tabs.Tabs(c, &selected, items, tabs.Options{
				Label:        "Pane tabs",
				Variant:      tabs.TabsLine,
				Compact:      true,
				MaxTabWidth:  160,
				ReduceMotion: true,
				OnAdd: func() {
					id := fmt.Sprintf("t%d", nextID)
					nextID++
					items = append(items, tabs.TabItem{
						ID:       id,
						Label:    "Files",
						Closable: true,
						Content: func(c *ui.Context) {
							ui.Box(c).Fill()
						},
					})
					selected = id
				},
				OnClose: func(id string) {
					for i := range items {
						if items[i].ID == id {
							items = append(items[:i], items[i+1:]...)
							break
						}
					}
				},
				Trailing: func() {
					c.Key("collapse-pane")
					button.IconButton(c, "Collapse pane", icons.PanelRight(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: true,
					}).OnClick(func() {
						trailingClicks++
					})
				},
			}).FillHeight()
		})
		panelRect = panelTop.Bounds(c)
	}, 320, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	items[0].Content = func(c *ui.Context) {
		ui.Box(c).Fill().Bind(&panelTop)
	}
	tt.Frame()
	tt.Frame()

	// Compact strip must measure exactly 36 DIP (35-DIP tab + 1-DIP bottom border) with zero gap to panel.
	if panelRect.Y != 36 {
		t.Fatalf("compact panel Y = %v, want 36", panelRect.Y)
	}

	// Add 9 more tabs so the strip overflows inside 320 DIP while accounting for Add + Trailing.
	for range 9 {
		if err := tt.Click("Add tab"); err != nil {
			t.Fatalf("click Add tab: %v", err)
		}
		tt.Advance(50 * time.Millisecond)
	}
	tt.Advance(200 * time.Millisecond)

	if _, ok := tt.AccessByRole(ui.RoleButton, "Scroll to earlier tabs"); !ok {
		t.Fatal("compact strip did not mount overflow scroll-back arrow")
	}
	fwd, ok := tt.AccessByRole(ui.RoleButton, "Scroll to later tabs")
	if !ok {
		t.Fatal("compact strip did not mount overflow scroll-forward arrow")
	}
	trailing, ok := tt.AccessByRole(ui.RoleButton, "Collapse pane")
	if !ok || trailing.Offscreen || trailing.Bounds.X+trailing.Bounds.W > 320 {
		t.Fatalf("trailing button clipped under overflow: ok=%v bounds=%+v", ok, trailing.Bounds)
	}
	if trailing.Bounds.X <= fwd.Bounds.X {
		t.Fatalf("trailing button did not stay after overflow controls: trailing=%+v fwd=%+v", trailing.Bounds, fwd.Bounds)
	}
	tt.ClickAt(trailing.Bounds.X+trailing.Bounds.W/2, trailing.Bounds.Y+trailing.Bounds.H/2)
	tt.Frame()
	if trailingClicks != 1 {
		t.Fatalf("trailingClicks = %d, want 1", trailingClicks)
	}
}
