package breadcrumb_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestBreadcrumbOpenKeyInvalidation(t *testing.T) {
	for _, change := range []string{"removed", "empty", "new-id", "text", "link", "current", "folded", "item-disabled", "path-disabled", "parent-disabled"} {
		t.Run(change, func(t *testing.T) {
			items := []breadcrumb.Item{
				{ID: "home", Label: "Home", URL: "/"},
				{ID: "branch", Label: "Branch", URL: "/never", Children: []breadcrumb.Item{{ID: "destination", Label: "Destination", URL: "/destination"}}},
				{ID: "section", Label: "Section", URL: "/section"},
				{ID: "tail", Label: "Tail", URL: "/tail"},
				{ID: "current", Label: "Current"},
			}
			original := slices.Clone(items)
			options := breadcrumb.Options{}
			parentDisabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Disabled(parentDisabled).Children(func() {
					c.Key("path")
					breadcrumb.Breadcrumb(c, items, options)
				})
			}, 640, 360)
			if err := tt.Click("Branch"); err != nil {
				t.Fatal(err)
			}
			if !tt.HasText("Destination") || len(tt.OpenedURLs()) != 0 {
				t.Fatal("menu did not open without navigating its own URL")
			}
			switch change {
			case "removed":
				items = append(slices.Clone(items[:1]), items[2:]...)
			case "empty":
				items = nil
			case "new-id":
				items[1].ID = "replacement"
			case "text":
				items[1].Children, items[1].URL = nil, ""
			case "link":
				items[1].Children = nil
			case "current":
				items = items[:2]
			case "folded":
				options.MaxItems = 3
			case "item-disabled":
				items[1].Disabled = true
			case "path-disabled":
				options.Disabled = true
			case "parent-disabled":
				parentDisabled = true
			}
			tt.Frame()
			if tt.HasText("Destination") {
				t.Fatal("invalidated path menu remained open")
			}
			if tt.Focused("Branch") {
				t.Fatal("invalidated opener passed focus to a replacement or disabled control")
			}
			tt.Key(0, ui.KeyEnter)
			if len(tt.OpenedURLs()) != 0 {
				t.Fatal("Enter after menu invalidation navigated")
			}
			items, options, parentDisabled = original, breadcrumb.Options{}, false
			tt.Frame()
			if tt.HasText("Destination") || tt.Focused("Branch") || len(tt.OpenedURLs()) != 0 {
				t.Fatal("restoring path resurrected its invalidated menu or focus, or navigated")
			}
			if err := tt.Click("Branch"); err != nil {
				t.Fatal(err)
			}
			if !tt.HasText("Destination") {
				t.Fatal("restored trigger cannot reopen")
			}
			tt.Key(0, ui.KeyEscape)
			if tt.HasText("Destination") || !tt.Focused("Branch") {
				t.Fatal("restored trigger lost native Escape/focus return")
			}
		})
	}
}

func TestBreadcrumbUnfoldDropsNestedMenuAndFocus(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(direction.String(), func(t *testing.T) {
			items := []breadcrumb.Item{
				{ID: "home", Label: "Home"},
				{ID: "branch", Label: "Branch", Children: []breadcrumb.Item{
					{ID: "destination", Label: "Destination", URL: "/destination"},
				}},
				{ID: "plain", Label: "Plain"},
				{ID: "current", Label: "Current"},
			}
			options := breadcrumb.Options{MaxItems: 3}
			tt := ui.NewTester(func(c *ui.Context) {
				breadcrumb.Breadcrumb(c, items, options)
			}, 640, 360)
			tt.SetDirection(direction)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			into := ui.KeyRight
			if direction == ui.RightToLeft {
				into = ui.KeyLeft
			}
			tt.Key(0, into)
			if a, ok := tt.AccessByRole(ui.RoleMenuItem, "Destination"); !ok || !a.Focused {
				t.Fatal("destination did not take keyboard focus in the folded submenu")
			}
			options.MaxItems = 0
			tt.Frame()
			if tt.HasText("Destination") || tt.Focused("Branch") {
				t.Fatal("unfolding retained the folded submenu or gave focus to the revealed trigger")
			}
			options.MaxItems = 3
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if tt.HasText("Destination") || tt.Focused("更多层级") || len(tt.OpenedURLs()) != 0 {
				t.Fatal("refolding restored the old menu or its focus")
			}
		})
	}
}

func TestBreadcrumbReorderedPathUsesCurrentTreeAndCallback(t *testing.T) {
	items := []breadcrumb.Item{
		{ID: "branch", Label: "Branch", URL: "https://example.com/never", Children: []breadcrumb.Item{
			{ID: "old", Label: "Removed destination", URL: "https://example.com/old"},
			{ID: "nested", Label: "Nested", URL: "https://example.com/never-nested", Children: []breadcrumb.Item{{ID: "target", Label: "Destination", URL: "https://example.com/original"}}},
		}},
		{ID: "plain", Label: "Plain ancestor"},
		{ID: "current", Label: "Current"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("path")
		breadcrumb.Breadcrumb(c, items, breadcrumb.Options{})
	}, 640, 360)
	if _, ok := tt.AccessByRole(ui.RoleLink, "Plain ancestor"); ok {
		t.Fatal("ancestor without destination became a link")
	}
	if err := tt.Click("Branch"); err != nil {
		t.Fatal(err)
	}
	// Replace the host-owned slices at the same keys and reorder path/menu rows.
	items = []breadcrumb.Item{items[1], {
		ID: "branch", Label: "Renamed branch", URL: "https://example.com/never", Children: []breadcrumb.Item{
			{ID: "nested", Label: "Nested", URL: "https://example.com/never-nested", Children: []breadcrumb.Item{{ID: "target", Label: "Replacement", URL: "https://example.com/new?q=a%2Fb#part", Icon: icons.BookOpen()}}},
			{ID: "empty", Label: "No destination"},
			{ID: "disabled-parent", Label: "Disabled parent", Disabled: true, Children: []breadcrumb.Item{{ID: "blocked", Label: "Blocked", URL: "https://example.com/blocked"}}},
		},
	}, items[2]}
	tt.Frame()
	if tt.HasText("Removed destination") || !tt.HasText("Nested") {
		t.Fatal("reordered stable opener lost current menu ownership")
	}
	if info, ok := tt.AccessByRole(ui.RoleMenuItem, "No destination"); !ok || !info.Disabled {
		t.Fatalf("empty destination is not disabled: %+v", info)
	}
	if err := tt.Click("Disabled parent"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Blocked") {
		t.Fatal("disabled parent opened its subtree")
	}
	if err := tt.Click("Nested"); err != nil {
		t.Fatal(err)
	}
	if len(tt.OpenedURLs()) != 0 || !tt.HasText("Replacement") {
		t.Fatal("nested menu navigated its parent URL or used the old tree")
	}
	if err := tt.Click("Replacement"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{items[1].Children[0].Children[0].URL}) {
		t.Fatalf("destination activation did not dispatch current original URL exactly once: %v", got)
	}
}

func TestBreadcrumbOriginalDestinationDispatch(t *testing.T) {
	for _, presentation := range []string{"link", "menu"} {
		for _, target := range []string{"../next?q=a%2Fb#part", "?q=a%2Fb", "https://example.com/a%2Fb?q=c%20d#part", "//example.com/a", "mailto:hello@example.com", "https://example.com/%zz"} {
			for _, dispatch := range []string{"service", "router"} {
				for _, activation := range []string{"click", "enter"} {
					t.Run(presentation+"/"+target+"/"+dispatch+"/"+activation, func(t *testing.T) {
						routed := dispatch == "router"
						router := ui.NewRouter("/base/start")
						router.Transition = ui.TransitionNone
						build := func(c *ui.Context) {
							ancestor := breadcrumb.Item{ID: "target", Label: "Destination", URL: target}
							if presentation == "menu" {
								ancestor = breadcrumb.Item{ID: "menu", Label: "Locations", URL: "/never", Children: []breadcrumb.Item{ancestor}}
							}
							breadcrumb.Breadcrumb(c, []breadcrumb.Item{
								ancestor,
								{ID: "current", Label: "Current"},
							}, breadcrumb.Options{})
						}
						tt := ui.NewTester(func(c *ui.Context) {
							if routed {
								router.View(c, func(*ui.Route) { build(c) })
							} else {
								build(c)
							}
						}, 390, 360)
						if activation == "enter" {
							tt.Key(0, ui.KeyTab)
							tt.Key(0, ui.KeyEnter)
							if presentation == "menu" {
								tt.Key(0, ui.KeyDown)
								tt.Key(0, ui.KeyEnter)
							}
						} else {
							if presentation == "menu" {
								if err := tt.Click("Locations"); err != nil {
									t.Fatal(err)
								}
							}
							if err := tt.Click("Destination"); err != nil {
								t.Fatal(err)
							}
						}
						tt.Frame()
						relative := target == "../next?q=a%2Fb#part" || target == "?q=a%2Fb"
						if routed && relative {
							want := "/next?q=a%2Fb"
							if target[0] == '?' {
								want = "/base/start?q=a%2Fb"
							}
							if router.Location() != want || len(tt.OpenedURLs()) != 0 {
								t.Fatalf("Router dispatch: location %q, opened %v", router.Location(), tt.OpenedURLs())
							}
							router.Back()
							if router.Location() != "/base/start" || router.CanGoBack() {
								t.Fatal("activation pushed more than one Router entry")
							}
						} else if got := tt.OpenedURLs(); !slices.Equal(got, []string{target}) || router.Location() != "/base/start" {
							t.Fatalf("service must receive original target once: location %q, opened %v", router.Location(), got)
						}
					})
				}
			}
		}
	}
}

func TestBreadcrumbNestedDisabledParentClosesSubmenuInRTL(t *testing.T) {
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		breadcrumb.Breadcrumb(c, []breadcrumb.Item{
			{ID: "locations", Label: "Locations", Children: []breadcrumb.Item{
				{ID: "nested", Label: "Nested", Disabled: disabled, Children: []breadcrumb.Item{{ID: "target", Label: "Destination", URL: "https://example.com/destination"}}},
			}},
			{ID: "current", Label: "Current"},
		}, breadcrumb.Options{})
	}, 640, 360)
	tt.SetDirection(ui.RightToLeft)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyLeft)
	if !tt.HasText("Destination") || len(tt.OpenedURLs()) != 0 {
		t.Fatal("RTL submenu did not open without activation")
	}
	disabled = true
	tt.Frame()
	if tt.HasText("Destination") {
		t.Fatal("newly disabled parent retained its destination submenu")
	}
	disabled = false
	tt.Frame()
	if tt.HasText("Destination") {
		t.Fatal("reenabling parent resurrected its submenu")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyLeft)
	if !tt.HasText("Destination") {
		t.Fatal("reenabled RTL submenu cannot reopen")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Destination") || !tt.HasText("Nested") {
		t.Fatal("first Escape did not dismiss only the nested level")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Nested") || !tt.Focused("Locations") || len(tt.OpenedURLs()) != 0 {
		t.Fatal("final Escape did not restore opener focus without navigation")
	}
}

func TestBreadcrumbKeyedInstancesAndFoldReplacement(t *testing.T) {
	folded := []breadcrumb.Item{
		{ID: "home", Label: "Home"},
		{ID: "folded", Label: "Ancestor", URL: "https://example.com/original", Icon: icons.House()},
		{ID: "current", Label: "Current"},
		{ID: "last", Label: "Last"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			c.Key("first")
			breadcrumb.Breadcrumb(c, folded, breadcrumb.Options{MaxItems: 3})
			c.Key("second")
			breadcrumb.Breadcrumb(c, []breadcrumb.Item{
				{ID: "folded", Label: "Other locations", Children: []breadcrumb.Item{{ID: "folded", Label: "Other destination", URL: "https://example.com/other"}}},
				{ID: "last", Label: "Other current"},
			}, breadcrumb.Options{})
		})
	}, 640, 360)
	if err := tt.Click("更多层级"); err != nil {
		t.Fatal(err)
	}
	folded[1], folded[2] = folded[2], breadcrumb.Item{ID: "folded", Label: "Replacement ancestor", URL: "https://example.com/replaced", Icon: icons.BookOpen()}
	tt.Frame()
	if tt.HasText("Ancestor") || tt.HasText("Other destination") || !tt.HasText("Replacement ancestor") {
		t.Fatal("folded replacement retained old rows or crossed component keys")
	}
	if err := tt.Click("Replacement ancestor"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Other locations"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Other destination"); err != nil {
		t.Fatal(err)
	}
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{"https://example.com/replaced", "https://example.com/other"}) {
		t.Fatalf("keyed instances dispatched wrong targets: %v", got)
	}
}

func TestHiddenWindowRetiresBreadcrumbMenu(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		breadcrumb.Breadcrumb(c, []breadcrumb.Item{{ID: "branch", Label: "Branch", Children: []breadcrumb.Item{{ID: "child", Label: "Child"}}}, {ID: "end", Label: "End"}}, breadcrumb.Options{})
	}, 320, 220)
	if err := tt.Click("Branch"); err != nil || !tt.HasText("Child") {
		t.Fatal("menu did not open")
	}
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	if tt.HasText("Child") {
		t.Error("menu reopened with window")
	}
}
