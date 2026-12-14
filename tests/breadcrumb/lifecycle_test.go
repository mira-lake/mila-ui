package breadcrumb_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestBreadcrumbOpenKeyInvalidation(t *testing.T) {
	for _, change := range []string{"removed", "empty", "new-id", "text", "link", "current", "folded", "item-disabled", "path-disabled", "parent-disabled"} {
		t.Run(change, func(t *testing.T) {
			original := []breadcrumb.Item{
				{ID: "home", Label: "Home", URL: "/"},
				{ID: "branch", Label: "Branch", URL: "/never", Children: []breadcrumb.Item{{ID: "destination", Label: "Destination", URL: "/destination"}}},
				{ID: "section", Label: "Section", URL: "/section"},
				{ID: "tail", Label: "Tail", URL: "/tail"},
				{ID: "current", Label: "Current"},
			}
			items := ui.NewSignalFunc(slices.Clone(original), nil)
			maxItems := ui.NewSignal(0)
			pathDisabled := ui.NewSignal(false)
			parentDisabled := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Disabled(parentDisabled).Children(func() {
					ui.DynamicOn(maxItems.Get, func(limit int) {
						breadcrumb.Breadcrumb(items, breadcrumb.Options{
							MaxItems: limit,
						}).Disabled(pathDisabled)
					})
				})
			}, testkit.WithSize(640, 360))
			if err := h.Click("Branch"); err != nil {
				t.Fatal(err)
			}
			if !h.HasText("Destination") || len(h.OpenedURLs()) != 0 {
				t.Fatal("menu did not open without navigating its own URL")
			}
			cur := slices.Clone(items.Peek())
			switch change {
			case "removed":
				items.Set(append(slices.Clone(cur[:1]), cur[2:]...))
			case "empty":
				items.Set(nil)
			case "new-id":
				cur[1].ID = "replacement"
				items.Set(cur)
			case "text":
				cur[1].Children, cur[1].URL = nil, ""
				items.Set(cur)
			case "link":
				cur[1].Children = nil
				items.Set(cur)
			case "current":
				items.Set(cur[:2])
			case "folded":
				maxItems.Set(3)
			case "item-disabled":
				cur[1].Disabled = true
				items.Set(cur)
			case "path-disabled":
				pathDisabled.Set(true)
			case "parent-disabled":
				parentDisabled.Set(true)
			}
			h.Frame()
			h.Frame()
			if h.HasText("Destination") {
				t.Fatal("invalidated path menu remained open")
			}
			if h.Focused("Branch") {
				t.Fatal("invalidated opener passed focus to a replacement or disabled control")
			}
			h.Key(0, ui.KeyEnter)
			if len(h.OpenedURLs()) != 0 {
				t.Fatal("Enter after menu invalidation navigated")
			}
			items.Set(slices.Clone(original))
			maxItems.Set(0)
			pathDisabled.Set(false)
			parentDisabled.Set(false)
			h.Frame()
			if h.HasText("Destination") || h.Focused("Branch") || len(h.OpenedURLs()) != 0 {
				t.Fatal("restoring path resurrected its invalidated menu or focus, or navigated")
			}
			if err := h.Click("Branch"); err != nil {
				t.Fatal(err)
			}
			if !h.HasText("Destination") {
				t.Fatal("restored trigger cannot reopen")
			}
			h.Key(0, ui.KeyEscape)
			if h.HasText("Destination") || !h.Focused("Branch") {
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
			maxItems := ui.NewSignal(3)
			h := testkit.New(t, func() {
				ui.DynamicOn(maxItems.Get, func(limit int) {
					breadcrumb.Breadcrumb(items, breadcrumb.Options{MaxItems: limit})
				})
			}, testkit.WithSize(640, 360))
			h.SetDirection(direction)
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			into := ui.KeyRight
			if direction == ui.RightToLeft {
				into = ui.KeyLeft
			}
			h.Key(0, into)
			if a, ok := h.AccessByRole(ui.RoleMenuItem, "Destination"); !ok || !a.Focused {
				t.Fatal("destination did not take keyboard focus in the folded submenu")
			}
			maxItems.Set(0)
			h.Frame()
			if h.HasText("Destination") || h.Focused("Branch") {
				t.Fatal("unfolding retained the folded submenu or gave focus to the revealed trigger")
			}
			maxItems.Set(3)
			h.Frame()
			h.Key(0, ui.KeyEnter)
			if h.HasText("Destination") || h.Focused("更多层级") || len(h.OpenedURLs()) != 0 {
				t.Fatal("refolding restored the old menu or its focus")
			}
		})
	}
}

func TestBreadcrumbReorderedPathUsesCurrentTreeAndCallback(t *testing.T) {
	items := ui.NewSignalFunc([]breadcrumb.Item{
		{ID: "branch", Label: "Branch", URL: "https://example.com/never", Children: []breadcrumb.Item{
			{ID: "old", Label: "Removed destination", URL: "https://example.com/old"},
			{ID: "nested", Label: "Nested", URL: "https://example.com/never-nested", Children: []breadcrumb.Item{{ID: "target", Label: "Destination", URL: "https://example.com/original"}}},
		}},
		{ID: "plain", Label: "Plain ancestor"},
		{ID: "current", Label: "Current"},
	}, nil)
	h := testkit.New(t, func() {
		breadcrumb.Breadcrumb(items, breadcrumb.Options{})
	}, testkit.WithSize(640, 360))
	if _, ok := h.AccessByRole(ui.RoleLink, "Plain ancestor"); ok {
		t.Fatal("ancestor without destination became a link")
	}
	if err := h.Click("Branch"); err != nil {
		t.Fatal(err)
	}
	prev := items.Peek()
	wantURL := "https://example.com/new?q=a%2Fb#part"
	items.Set([]breadcrumb.Item{prev[1], {
		ID: "branch", Label: "Renamed branch", URL: "https://example.com/never", Children: []breadcrumb.Item{
			{ID: "nested", Label: "Nested", URL: "https://example.com/never-nested", Children: []breadcrumb.Item{{ID: "target", Label: "Replacement", URL: wantURL, Icon: icons.BookOpen()}}},
			{ID: "empty", Label: "No destination"},
			{ID: "disabled-parent", Label: "Disabled parent", Disabled: true, Children: []breadcrumb.Item{{ID: "blocked", Label: "Blocked", URL: "https://example.com/blocked"}}},
		},
	}, prev[2]})
	h.Frame()
	if h.HasText("Removed destination") || !h.HasText("Nested") {
		t.Fatal("reordered stable opener lost current menu ownership")
	}
	if info := h.MustAccessByRole(ui.RoleMenuItem, "No destination"); !info.Disabled {
		t.Fatalf("empty destination is not disabled: %+v", info)
	}
	disParent := h.MustAccessByRole(ui.RoleMenuItem, "Disabled parent")
	h.ClickAt(ui.Point{X: disParent.Bounds.X + disParent.Bounds.W/2, Y: disParent.Bounds.Y + disParent.Bounds.H/2})
	if h.HasText("Blocked") {
		t.Fatal("disabled parent opened its subtree")
	}
	if err := h.Click("Nested"); err != nil {
		t.Fatal(err)
	}
	if len(h.OpenedURLs()) != 0 || !h.HasText("Replacement") {
		t.Fatal("nested menu navigated its parent URL or used the old tree")
	}
	if err := h.Click("Replacement"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if got := h.OpenedURLs(); !slices.Equal(got, []string{wantURL}) {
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
						router.Transition = ui.PageNone
						build := func() {
							ancestor := breadcrumb.Item{ID: "target", Label: "Destination", URL: target}
							if presentation == "menu" {
								ancestor = breadcrumb.Item{ID: "menu", Label: "Locations", URL: "/never", Children: []breadcrumb.Item{ancestor}}
							}
							var opts breadcrumb.Options
							if routed {
								opts.Router = router
							}
							breadcrumb.Breadcrumb([]breadcrumb.Item{
								ancestor,
								{ID: "current", Label: "Current"},
							}, opts)
						}
						h := testkit.New(t, func() {
							if routed {
								router.View(func(*ui.Route) { build() })
							} else {
								build()
							}
						}, testkit.WithSize(390, 360))
						if activation == "enter" {
							h.Key(0, ui.KeyTab)
							h.Key(0, ui.KeyEnter)
							if presentation == "menu" {
								h.Key(0, ui.KeyDown)
								h.Key(0, ui.KeyEnter)
							}
						} else {
							if presentation == "menu" {
								if err := h.Click("Locations"); err != nil {
									t.Fatal(err)
								}
							}
							if err := h.Click("Destination"); err != nil {
								t.Fatal(err)
							}
						}
						h.Frame()
						relative := target == "../next?q=a%2Fb#part" || target == "?q=a%2Fb"
						if routed && relative {
							want := "/next?q=a%2Fb"
							if target[0] == '?' {
								want = "/base/start?q=a%2Fb"
							}
							if router.Location() != want || len(h.OpenedURLs()) != 0 {
								t.Fatalf("Router dispatch: location %q, opened %v", router.Location(), h.OpenedURLs())
							}
							router.Back()
							if router.Location() != "/base/start" || router.CanGoBack() {
								t.Fatal("activation pushed more than one Router entry")
							}
						} else if got := h.OpenedURLs(); !slices.Equal(got, []string{target}) || router.Location() != "/base/start" {
							t.Fatalf("service must receive original target once: location %q, opened %v", router.Location(), got)
						}
					})
				}
			}
		}
	}
}

func TestBreadcrumbNestedDisabledParentClosesSubmenuInRTL(t *testing.T) {
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		breadcrumb.Breadcrumb(func() []breadcrumb.Item {
			return []breadcrumb.Item{
				{ID: "locations", Label: "Locations", Children: []breadcrumb.Item{
					{ID: "nested", Label: "Nested", Disabled: disabled.Get(), Children: []breadcrumb.Item{{ID: "target", Label: "Destination", URL: "https://example.com/destination"}}},
				}},
				{ID: "current", Label: "Current"},
			}
		}, breadcrumb.Options{})
	}, testkit.WithSize(640, 360))
	h.SetDirection(ui.RightToLeft)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyLeft)
	if !h.HasText("Destination") || len(h.OpenedURLs()) != 0 {
		t.Fatal("RTL submenu did not open without activation")
	}
	disabled.Set(true)
	h.Frame()
	if h.HasText("Destination") {
		t.Fatal("newly disabled parent retained its destination submenu")
	}
	disabled.Set(false)
	h.Frame()
	if h.HasText("Destination") {
		t.Fatal("reenabling parent resurrected its submenu")
	}
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyLeft)
	if !h.HasText("Destination") {
		t.Fatal("reenabled RTL submenu cannot reopen")
	}
	h.Key(0, ui.KeyEscape)
	if h.HasText("Destination") || !h.HasText("Nested") {
		t.Fatal("first Escape did not dismiss only the nested level")
	}
	h.Key(0, ui.KeyEscape)
	if h.HasText("Nested") || !h.Focused("Locations") || len(h.OpenedURLs()) != 0 {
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
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			breadcrumb.Breadcrumb(func() []breadcrumb.Item { rev.Get(); return folded }, breadcrumb.Options{MaxItems: 3})
			breadcrumb.Breadcrumb([]breadcrumb.Item{
				{ID: "folded", Label: "Other locations", Children: []breadcrumb.Item{{ID: "folded", Label: "Other destination", URL: "https://example.com/other"}}},
				{ID: "last", Label: "Other current"},
			}, breadcrumb.Options{})
		})
	}, testkit.WithSize(640, 360))
	if err := h.Click("更多层级"); err != nil {
		t.Fatal(err)
	}
	folded[1], folded[2] = folded[2], breadcrumb.Item{ID: "folded", Label: "Replacement ancestor", URL: "https://example.com/replaced", Icon: icons.BookOpen()}
	bump()
	h.Frame()
	if h.HasText("Ancestor") || h.HasText("Other destination") || !h.HasText("Replacement ancestor") {
		t.Fatal("folded replacement retained old rows or crossed component instances")
	}
	if err := h.Click("Replacement ancestor"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Other locations"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Other destination"); err != nil {
		t.Fatal(err)
	}
	if got := h.OpenedURLs(); !slices.Equal(got, []string{"https://example.com/replaced", "https://example.com/other"}) {
		t.Fatalf("instances dispatched wrong targets: %v", got)
	}
}

func TestHiddenWindowRetiresBreadcrumbMenu(t *testing.T) {
	h := testkit.New(t, func() {
		breadcrumb.Breadcrumb([]breadcrumb.Item{
			{ID: "branch", Label: "Branch", Children: []breadcrumb.Item{{ID: "child", Label: "Child"}}},
			{ID: "end", Label: "End"},
		}, breadcrumb.Options{})
	}, testkit.WithSize(320, 220))
	if err := h.Click("Branch"); err != nil || !h.HasText("Child") {
		t.Fatal("menu did not open")
	}
	h.SetWindowHidden(true)
	h.SetWindowHidden(false)
	if h.HasText("Child") {
		t.Error("menu reopened with window")
	}
}
