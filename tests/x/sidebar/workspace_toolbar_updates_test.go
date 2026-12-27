package sidebar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestWorkspaceViewMenuUpdates(t *testing.T) {
	var st sidebar.WorkspaceFilterState
	var host *ui.Context
	var observed bool
	var data hostChanges
	mounted := true
	tt := testkit.New(t, func() {
		host = ui.Current()
		ui.Watch(func() bool { st.Track(); return st.ViewMenuOpen }, func(v, _ bool) { observed = v })
		ui.Show(func() bool { data.track(); return mounted }, func() {
			sidebar.WorkspaceSectionBar(&st, sampleFilterProjects(), sidebar.WorkspaceSectionBarOptions{}).Style(style.Width(300))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(960, 620), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	check := func(want bool) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		if shown := tt.HasText("Hide hibernated"); shown != want || observed != want || st.ViewMenuOpen != want {
			t.Errorf("menu field=%v observed=%v shown=%v, want %v", st.ViewMenuOpen, observed, shown, want)
		}
	}
	if err := tt.Click("View and filter"); err != nil {
		t.Fatal(err)
	}
	check(true)
	host.Post(st.Reset)
	check(false)
	for range 2 {
		host.Post(func() { st.ViewMenuOpen = true; st.Invalidate() })
		check(true)
		tt.Key(0, ui.KeyEscape)
		check(false)
	}
	host.Post(func() { st.ViewMenuOpen = true; st.Invalidate() })
	check(true)
	mounted = false
	data.publish()
	check(false)
}

func TestWorkspaceManageKeyboardUpdates(t *testing.T) {
	clicks := 0
	tt := testkit.New(t, func() {
		sidebar.WorkspaceSectionBar(&sidebar.WorkspaceFilterState{}, sampleFilterProjects(), sidebar.WorkspaceSectionBarOptions{ManageLabel: prop.Str("Manage"), OnManage: func() { clicks++ }}).Style(style.Width(300))
	}, testkit.WithSize(340, 400), testkit.WithReduceMotion(true)).Tester
	tt.MoveTo(ui.Point{X: 330, Y: 380})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Manage") {
		t.Fatal("Tab skipped Manage")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Manage") {
		t.Fatal("Shift+Tab skipped Manage")
	}
	tt.Key(0, ui.KeySpace)
	if clicks != 2 {
		t.Fatalf("got %d actions", clicks)
	}
}

func TestWorkspaceHeadingUpdates(t *testing.T) {
	st := sidebar.WorkspaceFilterState{SearchQuery: "1"}
	prefs := sidebar.WorkspacePrefs{SectionCollapsed: true, AttentionOnly: true}
	var c *ui.Context
	reads := 0
	tt := testkit.New(t, func() {
		c = ui.Current()
		sidebar.WorkspaceSectionBar(&st, sampleFilterProjects(), sidebar.WorkspaceSectionBarOptions{
			Prefs: &prefs, Collapsible: true, AttentionCount: func() int { reads++; return 9 }, CollapsedCount: func() int {
				if st.SearchQuery == "-" {
					return -1
				}
				return len(st.SearchQuery)
			},
		}).Style(style.Width(310))
	}, testkit.WithSize(320, 400), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	for _, q := range []string{"1234", "-", ""} {
		reads = 0
		c.Post(func() { st.SearchQuery = q; st.Invalidate() })
		tt.Frame()
		tt.Frame()
		if reads != 1 {
			t.Errorf("read attention count %d times", reads)
		}
		if tt.HasText("4") != (q == "1234") || tt.HasText("0") != (q == "") {
			t.Errorf("wrong count for %q", q)
		}
	}
}

func TestWorkspaceLegacyMenuUpdates(t *testing.T) {
	for _, tc := range []struct{ mode, choice string }{{"bogus", "Recent activity"}, {"", "Recent activity"}, {sidebar.WorkspaceSortManual, "Recent activity"}, {sidebar.WorkspaceSortName, "Name"}, {sidebar.WorkspaceSortStatus, "Status priority"}} {
		t.Run(tc.mode, func(t *testing.T) {
			var st sidebar.WorkspaceFilterState
			prefs := sidebar.WorkspacePrefs{Sort: tc.mode, HiddenProjects: map[string]bool{"": true}}
			projects := []sidebar.WorkspaceProject{{Label: "Legacy"}, {ID: "valid", Label: "Valid"}}
			tt := testkit.New(t, func() {
				sidebar.WorkspaceSectionBar(&st, projects, sidebar.WorkspaceSectionBarOptions{Prefs: &prefs}).Style(style.Width(300))
			}, testkit.WithoutTheme(), testkit.WithSize(960, 620), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")
			tt.Frame()
			if err := tt.Click("View and filter"); err != nil {
				t.Fatal(err)
			}
			hover := func(label string) {
				t.Helper()
				entry, ok := tt.AccessByRole(ui.RoleMenuItem, label)
				if !ok {
					t.Fatalf("missing %s", label)
				}
				tt.MoveTo(workspaceCenter(entry.Bounds))
				tt.Advance(250 * time.Millisecond)
			}
			hover("Sort")
			if a, ok := tt.AccessByRole(ui.RoleMenuItemRadio, tc.choice); !ok || !a.Checked || prefs.Sort != tc.mode {
				t.Errorf("choice %s present=%v checked=%v raw=%q", tc.choice, ok, a.Checked, prefs.Sort)
			}
			hover("Visible projects")
			if a, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Legacy"); !ok || !a.Disabled {
				t.Errorf("legacy present=%v disabled=%v", ok, a.Disabled)
			}
			if a, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Valid"); !ok || a.Disabled {
				t.Error("valid project unavailable")
			}
		})
	}
}

func TestWorktreeClosedMenuUpdates(t *testing.T) {
	var state menu.ActionMenuState
	var data hostChanges
	reads := 0
	tt := testkit.New(t, func() {
		sidebar.WorktreeActionMenu(&state, sidebar.WorktreeMenuOptions{ObjectID: "w", TriggerLabel: prop.Str("Actions"), Locked: func() bool { data.track(); reads++; return false }}, ui.Element{})
	}, testkit.WithSize(500, 600), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	if reads != 0 {
		t.Errorf("read lock %d times while closed", reads)
	}
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if reads == 0 || !state.IsOpen() {
		t.Fatal("opening did not resolve actions")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	reads = 0
	data.publish()
	tt.Frame()
	if reads != 0 {
		t.Fatalf("read lock %d times after dismissal", reads)
	}
}
