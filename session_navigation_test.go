package mila

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestProjectSnapshotOrderAndReparenting(t *testing.T) {
	open := true
	s := ProjectNavigationState{Expanded: map[string]*bool{"p": &open, "q": &open}}
	rows := []SessionRow{{ID: "p", Title: "Project P"}, {ID: "a", ParentID: "p", Title: "Alpha"}, {ID: "b", ParentID: "p", Title: "Beta"}, {ID: "q", Title: "Project Q"}}
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ProjectNavigation(c, &s, ProjectNavigationOptions{Name: "Navigation", Rows: rows, Children: true, Select: func(id string) { selected = id }})
	}, 600, 900)
	alpha, _ := tt.Find("Alpha")
	beta, _ := tt.Find("Beta")
	if beta.Y <= alpha.Y {
		t.Fatal("initial source order lost")
	}
	rows = []SessionRow{rows[0], rows[2], rows[1], rows[3]}
	tt.Frame()
	alpha, _ = tt.Find("Alpha")
	beta, _ = tt.Find("Beta")
	if alpha.Y <= beta.Y {
		t.Fatal("snapshot reorder reused stale adjacency")
	}
	rows[1].ParentID = "q"
	tt.Frame()
	q, _ := tt.Find("Project Q")
	beta, _ = tt.Find("Beta")
	if beta.Y <= q.Y {
		t.Fatal("snapshot reparent reused the previous parent")
	}
	if err := tt.Click("Beta ·  ·  ·  ·  ·  · "); err != nil {
		t.Fatal(err)
	}
	if selected != "b" {
		t.Fatal("reparented row selected a different original ID")
	}
}

func TestSessionWindowKeepsCurrentOrder(t *testing.T) {
	rows := []SessionRow{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	got := SessionWindow(rows, "d", 2)
	if got[0].ID != "a" || got[1].ID != "d" || rows[1].ID != "b" {
		t.Fatalf("window=%v; source=%v", got, rows)
	}
}

func TestObjectMenuConfirmationAndIdentity(t *testing.T) {
	var states = [2]ObjectMenuState{}
	ids := []string{"a", "b"}
	current := "a"
	calls := []string{}
	outcome := ""
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		ui.Column(c).Fill().Children(func() {
			ui.TextInput(c, &current).Label("outside input")
			for _, id := range ids {
				idx := 0
				if id == "b" {
					idx = 1
				}
				c.Key(id)
				row := ui.Row(c).Focusable().Label("row " + id)
				row.Children(func() {
					ui.Text(c, "Same title")
					ObjectMenu(c, &states[idx], ObjectMenuOptions{ObjectID: id, Title: "Same title", TriggerLabel: "menu " + id, CancelLabel: "Cancel", Outcome: outcome, Actions: []ObjectAction{
						{ID: "pin", Label: "Pin", Invoke: func(target string) { calls = append(calls, "pin:"+target) }},
						{ID: "nested", Label: "Tools", Section: 1, Children: []ObjectAction{{ID: "copy", Label: "Copy", Invoke: func(target string) { calls = append(calls, "copy:"+target) }}}},
						{ID: "disabled", Label: "Unavailable", Disabled: true, Reason: "No executor", Section: 1},
						{ID: "archive", Label: "Archive", ConfirmLabel: "Confirm archive", Section: 2, Invoke: func(target string) { calls = append(calls, "archive:"+target); outcome = "Failed; original retained" }},
					}}, row)
				})
			}
		})
	}, 390, 844)
	click := func(s string) {
		t.Helper()
		if err := tt.Click(s); err != nil {
			t.Fatal(err)
		}
	}
	click("menu b")
	click("Archive")
	if len(calls) != 0 || states[1].Armed != "archive" {
		t.Fatalf("first activation dispatched: %v %+v", calls, states[1])
	}
	click("Cancel")
	if len(calls) != 0 || states[1].Armed != "" {
		t.Fatal("cancel sent intent")
	}
	click("Archive")
	slices.Reverse(ids)
	tt.Frame()
	click("Confirm archive")
	if !slices.Equal(calls, []string{"archive:b"}) || current != "a" || !tt.HasText(outcome) {
		t.Fatalf("wrong target/receipt: %v current=%s", calls, current)
	}
	_ = tt.Click("Archive")
	tt.Frame()
	if len(calls) != 1 {
		t.Fatalf("confirmation repeated: %v", calls)
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("menu b") {
		t.Fatal("keyboard close lost trigger")
	}
	click("menu b")
	click("Tools")
	if !tt.HasText("Copy") {
		t.Fatal("submenu missing")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Copy") || !states[1].Open {
		t.Fatal("Esc closed wrong level")
	}
	tt.Key(0, ui.KeyEscape)
	if err := tt.RightClick("row b"); err != nil {
		t.Fatal(err)
	}
	click("Pin")
	if calls[len(calls)-1] != "pin:b" {
		t.Fatal(calls)
	}
	click("menu b")
	click("outside input")
	if states[1].Open || !tt.Focused("outside input") {
		t.Fatal("outside close stole focus")
	}
	click("menu b")
	click("menu b")
	if states[1].Open {
		t.Fatal("repress did not close")
	}
}

func TestProjectTreeAndSearch(t *testing.T) {
	s := ProjectNavigationState{}
	search := NavigationSearchState{}
	current := "child"
	children := false
	flat := false
	mode := ProgramIcon
	selected := []string{}
	rows := []SessionRow{{ID: "a", Title: "Parent", Summary: "waiting 1", Program: ProgramIdentity{Name: "Program"}}, {ID: "child", ParentID: "a", Title: "Child", Source: "From Parent", Status: "waiting", Unread: "unread", Program: ProgramIdentity{Name: "Program"}}, {ID: "b", Title: "Other"}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ui.Column(c).Width(390).Children(func() {
			ProjectNavigation(c, &s, ProjectNavigationOptions{Name: "Project", Directory: "Long directory", Rows: rows, Current: current, FlatResults: flat, Children: children, Display: mode, Select: func(id string) { current = id; selected = append(selected, id) }})
			NavigationSearch(c, &search, "Search", "Close", "Query", "Clear")
		})
	}, 390, 844)
	if !tt.HasText("Child") || !tt.HasText("From Parent") {
		t.Fatal("disabled subtree hid current source")
	}
	children = true
	tt.Frame()
	// Parent remains native keyboard expandable; selecting it is independent of opening.
	if err := tt.Click("Parent · Program ·  ·  ·  ·  · waiting 1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if s.Expanded["a"] == nil || !*s.Expanded["a"] {
		t.Fatal("native right did not open")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if current != "child" {
		t.Fatalf("keyboard selection=%s events=%v", current, selected)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	children = false
	tt.Frame()
	if current != "child" || !tt.HasText("Child") {
		t.Fatal("tree preference moved current")
	}
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Query") {
		t.Fatal("search did not focus")
	}
	tt.Type("中文")
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if search.Query != "中文" {
		t.Fatal("closed search lost query")
	}
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("again")
	if search.Query != "again" {
		t.Fatal("query not editable after reopening")
	}
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if search.Query != "" || current != "child" {
		t.Fatal("clear changed selection")
	}
	if err := tt.Click("From Parent"); err != nil {
		t.Fatal(err)
	}
	if current != "a" {
		t.Fatal("parent source did not navigate to original parent")
	}
	flat = true
	tt.Frame()
	if !tt.HasText("Child") {
		t.Fatal("explicit search results hid noncurrent child")
	}
}

func TestProgramDisplayReleasesWidth(t *testing.T) {
	mode := ProgramIcon
	var title ui.Handle
	name := "Program"
	icon := func(c *ui.Context) { ui.Box(c).Size(16, 16).Label("program symbol") }
	var x float32
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ui.Row(c).Gap(6).Children(func() {
			ProgramMark(c, ProgramIdentity{Name: name, Icon: icon}, mode)
			ui.Text(c, "Title").Bind(&title)
		})
		x = title.Bounds(c).X
	}, 390, 100)
	tt.Frame()
	iconX := x
	r, ok := tt.Find("program symbol")
	if !ok {
		t.Fatal("program symbol missing")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(time.Second)
	if !tt.HasText(name) {
		t.Fatal("icon-only program has no human-readable hover name")
	}
	tt.Move(380, 90)
	mode = ProgramIconName
	tt.Frame()
	tt.Frame()
	bothX := x
	mode = ProgramName
	tt.Frame()
	tt.Frame()
	nameX := x
	mode = ProgramHidden
	tt.Frame()
	tt.Frame()
	hiddenX := x
	if !(bothX > nameX && nameX > iconX && iconX > hiddenX) {
		t.Fatalf("title positions icon=%v both=%v name=%v hidden=%v", iconX, bothX, nameX, hiddenX)
	}
	mode = ProgramIcon
	icon = nil
	tt.Frame()
	if !tt.HasText(name) {
		t.Fatal("missing artwork did not fall back to name")
	}
}
