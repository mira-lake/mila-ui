package list_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectionActivationAndIndependentActions(t *testing.T) {
	var state list.State
	selected, activated, actions := "a", []string{}, 0
	items := []list.Item{{ID: "a", Title: "Alpha", Context: "collection/alpha"}, {ID: "b", Title: "Beta", Context: "collection/beta"}, {ID: "c", Title: "Unavailable", Disabled: true}}
	items[1].Actions = func(c *ui.Context) {
		button.IconButton(c, "Pin Beta", icons.Pin(), button.ButtonStyle{Size: button.Small}).OnClick(func() { actions++ })
	}
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, items, list.Options{Label: "Records", SelectedID: selected, OnSelect: func(id string) { selected = id }, OnActivate: func(id string) { activated = append(activated, id) }}).Width(330)
	}, 350, 180)
	// Click the row's context area, outside the title button.
	r, ok := tt.Find("collection/alpha")
	if !ok {
		t.Fatal("missing context")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Key(0, ui.KeyDown)
	if selected != "b" || len(activated) != 0 {
		t.Fatalf("native navigation: %s %v", selected, activated)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(activated, []string{"b"}) {
		t.Fatalf("Enter: %v", activated)
	}
	if err := tt.Click("Pin Beta"); err != nil {
		t.Fatal(err)
	}
	if actions != 1 || selected != "b" || len(activated) != 1 {
		t.Fatal("action leaked into selection or activation")
	}
	title, ok := tt.AccessByRole(ui.RoleButton, "Alpha")
	if !ok {
		t.Fatal("missing title button")
	}
	tt.ClickAt(title.Bounds.X+title.Bounds.W/2, title.Bounds.Y+title.Bounds.H/2)
	if selected != "b" || !slices.Equal(activated, []string{"b", "a"}) {
		t.Fatalf("title click: %s %v", selected, activated)
	}
	if err := tt.Click("Unavailable"); err != nil {
		t.Fatal(err)
	}
	if len(activated) != 2 {
		t.Fatal("disabled title activated")
	}
	// Inspection may select a disabled item, but submission cannot activate it.
	row, _ := tt.AccessByRole(ui.RoleListItem, "Beta")
	tt.ClickAt(row.Bounds.X+row.Bounds.W-36, row.Bounds.Y+row.Bounds.H/2)
	tt.Key(0, ui.KeyDown)
	if selected != "c" {
		t.Fatal("disabled object cannot be inspected")
	}
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 2 {
		t.Fatal("disabled native submission activated")
	}
}

func TestControlledSelectionAndRetainedActionFocus(t *testing.T) {
	var state list.State
	selected := "a"
	items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	for i := range items {
		label := "Action " + items[i].Title
		items[i].Actions = func(c *ui.Context) { button.IconButton(c, label, icons.Pin(), button.ButtonStyle{Size: button.Small}) }
	}
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, items, list.Options{Label: "Items", SelectedID: selected, OnSelect: func(id string) { selected = id }}).Width(300)
	}, 320, 100)
	if err := tt.Click("Action Alpha"); err != nil {
		t.Fatal(err)
	}
	slices.Reverse(items)
	selected = "b" // New ID occupies the same numeric index after the sort.
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleListItem, "Beta")
	if !ok || !a.Selected {
		t.Fatalf("caller selection did not win over old native index: %+v", a)
	}
	if !tt.Focused("Action Alpha") {
		t.Fatal("original-key action focus lost after reorder")
	}
	tt.SetDirection(ui.RightToLeft)
	a, ok = tt.AccessByRole(ui.RoleButton, "Action Alpha")
	if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > 300 {
		t.Fatalf("RTL action outside viewport: %+v", a)
	}
}

func TestShortTitleWinsSpaceBeforeContext(t *testing.T) {
	var state list.State
	var measured float32
	tt := ui.NewTester(func(c *ui.Context) {
		measured, _ = c.MeasureText(0, ui.Span{Text: "设计文档", Font: c.Theme().Font, Size: theme.FontBody})
		list.List(c, &state, []list.Item{{ID: "notes", Title: "设计文档", Context: "workspace/long-collection/reference", Time: "12m", Icon: icons.FileText()}}, list.Options{OnActivate: func(string) {}}).Width(274)
	}, 300, 60)
	a, ok := tt.AccessByRole(ui.RoleButton, "设计文档")
	if !ok || a.Bounds.W < measured {
		t.Fatalf("context took space from short title: title=%+v measured=%g", a, measured)
	}
	if !strings.Contains(a.Description, "workspace/long-collection/reference") {
		t.Fatal("hidden context was not exposed by the primary control")
	}
}

func TestTitleFocusSurvivesLeadingChanges(t *testing.T) {
	var state list.State
	items := []list.Item{{ID: "a", Title: "Alpha"}}
	timeline := false
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, items, list.Options{Timeline: timeline, OnActivate: func(string) {}}).Width(300)
	}, 320, 60)
	a, _ := tt.AccessByRole(ui.RoleButton, "Alpha")
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
	items[0].Icon = icons.FileText()
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleButton, "Alpha")
	if !a.Focused {
		t.Fatal("adding leading icon lost title focus")
	}
	timeline = true
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleButton, "Alpha")
	if !a.Focused {
		t.Fatal("timeline appearance lost title focus")
	}
	items[0].Icon = nil
	timeline = false
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleButton, "Alpha")
	if !a.Focused {
		t.Fatal("removing leading decoration lost title focus")
	}
}

func TestStableIdentityWindowRemovalAndOwners(t *testing.T) {
	var a, b list.State
	items := []list.Item{}
	for n := range 8 {
		items = append(items, list.Item{ID: fmt.Sprint(n), Title: fmt.Sprintf("Record %d", n)})
	}
	selected, expanded, show := "6", false, true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			c.Key("a")
			ui.Column(c).Hidden(!show).Children(func() {
				list.List(c, &a, items, list.Options{Label: "First", SelectedID: selected, Limit: 5, Expanded: expanded, MoreLabel: "More", LessLabel: "Less", OnExpandedChange: func(v bool) { expanded = v }, OnSelect: func(id string) { selected = id }}).Width(300).Height(160)
			})
			c.Key("b")
			list.List(c, &b, []list.Item{{ID: "0", Title: "Other owner"}}, list.Options{Label: "Second"}).Width(300)
		})
	}, 320, 240)
	if _, ok := tt.Find("Record 6"); ok {
		t.Fatal("window exposed hidden record")
	}
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if !expanded {
		t.Fatal("more failed")
	}
	a.Reveal("6")
	tt.Frame()
	before, ok := tt.AccessByRole(ui.RoleListItem, "Record 6")
	if !ok {
		t.Fatal("reveal failed")
	}
	slices.Reverse(items)
	tt.Frame()
	a.Reveal("6")
	tt.Frame()
	after, ok := tt.AccessByRole(ui.RoleListItem, "Record 6")
	if !ok || !before.Selected || !after.Selected {
		t.Fatalf("identity lost on reorder: %+v %+v", before, after)
	}
	if selected != "6" {
		t.Fatal("sort rewrote caller selection")
	}
	show = false
	tt.Frame()
	tt.Frame()
	show = true
	tt.Frame()
	tt.Frame()
	items = slices.DeleteFunc(items, func(item list.Item) bool { return item.ID == "6" })
	tt.Frame()
	if selected != "6" {
		t.Fatal("removal silently rewrote caller data")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Record 6"); ok {
		t.Fatal("removed object remained actionable")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Other owner"); !ok {
		t.Fatal("second instance disturbed")
	}
}

func TestLayoutThemesLongTextAndDisabled(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{300, 640} {
			for _, timeline := range []bool{false, true} {
				t.Run(fmt.Sprintf("%t/%d/%t", dark, width, timeline), func(t *testing.T) {
					var state list.State
					calls := 0
					items := []list.Item{{ID: "long", Title: "为多语言阅读整理紧凑面板中的名称与上下文呈现方式 / Refine multilingual compact panel names", Context: "documents/very-long-collection/design/reference-notes.md", Time: "12 min", Icon: icons.FileText(), Actions: func(c *ui.Context) {
						button.IconButton(c, "Pin record", icons.Pin(), button.ButtonStyle{Size: button.Small}).OnClick(func() { calls++ })
					}}, {ID: "last", Title: "Summary", Time: "18 min"}}
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
							list.List(c, &state, items, list.Options{Label: "History", Timeline: timeline, OnActivate: func(string) { calls++ }}).Width(float32(width))
						})
					}, width, 100)
					a, ok := tt.AccessByRole(ui.RoleButton, "Pin record")
					if !ok || a.Bounds.X+a.Bounds.W > float32(width)+1 {
						t.Fatalf("action clipped: %+v", a)
					}
					name, ok := tt.AccessByRole(ui.RoleButton, items[0].Title)
					if !ok || name.Bounds.W < 70 || name.Bounds.X < 0 {
						t.Fatalf("title lost priority: %+v", name)
					}
					before := name.Bounds
					tt.Move(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
					name, _ = tt.AccessByRole(ui.RoleButton, items[0].Title)
					if name.Bounds != before {
						t.Fatal("hover shifted title")
					}
					if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
						if err := os.MkdirAll(dir, 0755); err != nil {
							t.Fatal(err)
						}
						f, err := os.Create(filepath.Join(dir, fmt.Sprintf("list-%d-dark-%t-timeline-%t.png", width, dark, timeline)))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						f.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
					items[0].Disabled = true
					tt.Frame()
					if err := tt.Click("Pin record"); err != nil {
						t.Fatal(err)
					}
					if calls != 0 {
						t.Fatal("disabled action ran")
					}
					tt.Advance(time.Second)
					if tt.FramePending() {
						t.Fatal("static list kept scheduling frames")
					}
				})
			}
		}
	}
}

func TestEmptyAndWholeListDisabled(t *testing.T) {
	var state list.State
	items := []list.Item{}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, items, list.Options{Label: "Items", EmptyMessage: "Nothing loaded", Disabled: true, OnActivate: func(string) { calls++ }}).Width(300)
	}, 320, 100)
	if !tt.HasText("Nothing loaded") {
		t.Fatal("missing empty state")
	}
	items = []list.Item{{ID: "a", Title: "Alpha"}}
	tt.Frame()
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 0 {
		t.Fatal("disabled list activated")
	}
}
