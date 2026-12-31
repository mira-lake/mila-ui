package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMenuCatalogFormsAndUsage(t *testing.T) {
	for index, id := range menuIDs {
		e, ok := lookupCatalogKeyForTest(id)
		if !ok || e.Legacy || e.Code == "" || navigationGroup(e) == pendingGroup {
			t.Fatal(id)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
			tt := newGalleryTester(t, s.View, float32(width), 844)
			trigger := "Trigger"
			if index == 2 {
				trigger = "HoverTrigger"
			}
			key := "Disabled"
			if index == 8 || index == 10 {
				key = "ShowHints"
			}
			if err := tt.Click(menuCopy("zh-Hans", key)); err != nil {
				t.Fatal(err)
			}
			d := &s.Menus.Forms[index]
			if index == 8 || index == 10 {
				if d.ShowHints.Peek() || !s.Menus.Previews[index].ShowHints.Peek() {
					t.Fatal("hint settings leaked")
				}
			} else if !d.Disabled.Peek() || s.Menus.Previews[index].Disabled.Peek() || s.Menus.Forms[(index+1)%len(menuIDs)].Disabled.Peek() {
				t.Fatal("disabled settings leaked")
			}
			detail := s.menuSections(index)
			code := detail.resolveCode()
			want := compiledExample(menuFormCodes[index])
			if detail.BuildCode != nil || code != want {
				t.Fatalf("%s expected exact compiled example, dynamic=%v\ngot:\n%s\nwant:\n%s", menuFormCodes[index], detail.BuildCode != nil, code, want)
			}
			if index < 8 {
				if btn, ok := tt.AccessByRole(ui.RoleMenuButton, menuCopy("zh-Hans", trigger)); !ok || !btn.Disabled {
					t.Fatalf("%s live preview did not respond to Disabled setting: ok=%v acc=%+v", menuFormCodes[index], ok, btn)
				}
			}
			s.locale = "en"
			tt.SetLocale("en")
			tt.Frame()
			if index < 8 {
				if btn, ok := tt.AccessByRole(ui.RoleMenuButton, menuCopy("en", trigger)); !ok || !btn.Disabled {
					t.Fatalf("%s English preview did not reflect Disabled setting: ok=%v acc=%+v", menuFormCodes[index], ok, btn)
				}
			}
			if got := s.menuSections(index).resolveCode(); got != want {
				t.Fatalf("%s snippet changed under English locale:\ngot:\n%s\nwant:\n%s", menuFormCodes[index], got, want)
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestHoverMenuGalleryTypeahead(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Menu-03")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	name := menuCopy("en", "HoverTrigger")
	trigger, ok := tt.AccessByRole(ui.RoleMenuButton, name)
	if !ok {
		t.Fatal("missing Menu-03 trigger")
	}
	r := trigger.Bounds
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(161 * time.Millisecond)
	form := &s.Menus.Forms[menuIndex("menu-hover")]
	if !form.Open.Peek() {
		t.Fatal("hover did not open the menu")
	}
	tt.Key(0, ui.KeyE)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(250 * time.Millisecond)
	if !form.Open.Peek() || form.Last.Peek() != "" {
		t.Fatal("pointer leave dismissed the menu or dispatch occurred without activation")
	}
	tt.Key(0, ui.KeyEnter)
	trigger, ok = tt.AccessByRole(ui.RoleMenuButton, name)
	if form.Open.Peek() || form.Last.Peek() != menuCopy("en", "Export") || !ok || !trigger.Focused {
		t.Fatalf("typeahead activation or focus return failed: open=%t feedback=%q focused=%t", form.Open.Peek(), form.Last.Peek(), trigger.Focused)
	}
}

func TestNestedMenuGalleryKeyboardFocus(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Menu-08")
	tt := newGalleryTester(t, s.View, 390, 844)
	name := menuCopy("zh-Hans", "Trigger")
	mustClick(t, tt, name)
	form := &s.Menus.Forms[menuIndex("menu-submenu")]
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeySpace)
	// The submenu transfers keyboard focus to its first actionable child.
	leaf, ok := tt.AccessByRole(ui.RoleMenuItem, "Sandbox")
	if !ok || !leaf.Focused || form.Last.Peek() != "" {
		t.Fatal("opening the deepest level did not transfer focus")
	}
	tt.Key(0, ui.KeyEscape)
	_, hasDeepest := tt.AccessByRole(ui.RoleMenu, menuCopy("zh-Hans", "MoreProjects"))
	opener, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy("zh-Hans", "MoreProjects"))
	if !ok || !opener.Focused || !form.Open.Peek() || hasDeepest {
		t.Fatalf("Escape did not restore focus to the parent level: focused=%t open=%t deepest=%t", opener.Focused, form.Open.Peek(), hasDeepest)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	trigger, ok := tt.AccessByRole(ui.RoleMenuButton, name)
	if form.Open.Peek() || form.Last.Peek() != "archive" || !ok || !trigger.Focused {
		t.Fatalf("nested leaf activation or focus return failed: open=%t feedback=%q focused=%t", form.Open.Peek(), form.Last.Peek(), trigger.Focused)
	}
	if !tt.HasText("已请求移到项目“Archive”") {
		t.Fatal("missing move request for project Archive")
	}
	tt.SetLocale("en")
	if !tt.HasText("Requested a move to project “Archive”") {
		t.Fatal("missing English move request")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Requested a move to project “Sandbox”") {
		t.Fatal("did not update the project name")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText(galleryText("en", "menuIntent", map[string]any{"action": menuCopy("en", "Export")})) {
		t.Fatal("export retained the move request")
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText(galleryText("zh-Hans", "menuIntent", map[string]any{"action": menuCopy("zh-Hans", "Export")})) {
		t.Fatal("export receipt did not follow the locale")
	}
}

func TestMenuDemoRealShortcutsAndStableSelection(t *testing.T) {
	d := new(menuFamily).ensure().Forms[6]
	tt := newGalleryTester(t, func() { ui.Column().Style(style.Padding(20)).Children(func() { renderMenu(6, &d) }) }, 500, 400)
	if err := tt.Click(menuCopy("zh-Hans", "Trigger")); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyF2)
	if d.Last.Peek() != menuCopy("zh-Hans", "Rename") {
		t.Fatalf("real shortcut %q", d.Last.Peek())
	}
	d.Disabled.Set(true)
	d.Last.Set("")
	tt.Frame()
	tt.Key(0, ui.KeyF2)
	if d.Last.Peek() != "" {
		t.Fatal("disabled shortcut fired")
	}
}

func TestSessionContextMenuPreservesCurrentAndOriginalAction(t *testing.T) {
	d := new(menuFamily).ensure().Forms[10]
	tt := newGalleryTester(t, func() { ui.Column().Style(style.Padding(20)).Children(func() { renderMenu(10, &d) }) }, 600, 420)
	release := menuCopy("zh-Hans", "ContextSessionRelease")
	if err := tt.RightClick(release); err != nil {
		t.Fatal(err)
	}
	if d.Current.Peek() != "design" || !d.Rows[1].IsContextOpen() {
		t.Fatal("right click changed current session")
	}
	if err := tt.Click(menuCopy("zh-Hans", "Export")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.Last.Peek(), release) || d.Current.Peek() != "design" {
		t.Fatalf("wrong original %q current=%q", d.Last.Peek(), d.Current.Peek())
	}
	if err := tt.Click(release); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyF2)
	if !strings.Contains(d.Last.Peek(), menuCopy("zh-Hans", "Rename")) || !strings.Contains(d.Last.Peek(), release) {
		t.Fatalf("missing real per-row binding %q", d.Last.Peek())
	}
	d.ShowHints.Set(false)
	d.Last.Set("")
	tt.Frame()
	tt.Key(0, ui.KeyF2)
	if d.Last.Peek() != "" {
		t.Fatal("removed hint binding stayed registered")
	}
}

func TestMenuLongListFlipsAndRevealsLastAction(t *testing.T) {
	d := newMenuDemo()
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Justify(style.End)).Children(func() {
			renderMenu(5, &d)
		})
	}, 560, 460)
	trigger := menuCopy("zh-Hans", "Trigger")
	mustClick(t, tt, trigger)
	button, ok := tt.AccessByRole(ui.RoleMenuButton, trigger)
	panel, present := tt.AccessByRole(ui.RoleMenu, trigger)
	if !ok || !present || panel.Bounds.Y < 0 || panel.Bounds.Y+panel.Bounds.H > button.Bounds.Y {
		t.Fatalf("long menu did not flip above the bottom anchor: menu=%+v trigger=%+v", panel.Bounds, button.Bounds)
	}
	d.Tall.Set(true)
	tt.Frame()
	mustClick(t, tt, trigger)
	taller, present := tt.AccessByRole(ui.RoleMenu, trigger)
	if !present || taller.Bounds.H <= panel.Bounds.H || taller.Bounds.Y+taller.Bounds.H > button.Bounds.Y {
		t.Fatalf("open menu ignored the new height or lost its anchor: %+v", taller.Bounds)
	}
	last := galleryText("zh-Hans", "menuCandidate", map[string]any{"number": 24})
	tt.Key(0, ui.KeyEnd)
	row, ok := tt.AccessByRole(ui.RoleMenuItem, last)
	if !ok || row.Offscreen || !row.Focused || row.Bounds.H < 36 {
		t.Fatalf("last entry unavailable after End: %+v", row)
	}
	tt.Key(0, ui.KeyEnter)
	if d.Last.Peek() != last || d.Open.Peek() || !tt.Focused(trigger) {
		t.Fatalf("last selection did not dispatch and restore focus: %q", d.Last.Peek())
	}
}

func TestMenu01SteadyFeedbackAndMenu04PlacementHeadroom(t *testing.T) {
	t.Run("Menu-01 steady feedback", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Menu-01")
		tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		guideBefore, ok := tt.AccessByRole(ui.RoleButton, "Copy: Menu-01 · Agent Guide")
		if !ok {
			t.Fatal("missing Menu-01 Agent Guide copy button")
		}
		mustClick(t, tt, menuCopy("en", "Trigger"))
		tt.Frame()
		mustClick(t, tt, menuCopy("en", "Export"))
		tt.Frame()

		guideAfter, ok := tt.AccessByRole(ui.RoleButton, "Copy: Menu-01 · Agent Guide")
		if !ok {
			t.Fatal("lost Menu-01 Agent Guide copy button")
		}
		if dy := guideAfter.Bounds.Y - guideBefore.Bounds.Y; dy < -0.5 || dy > 0.5 {
			t.Fatalf("Menu-01 Agent Guide shifted vertically when first feedback appeared: before=%.1f after=%.1f", guideBefore.Bounds.Y, guideAfter.Bounds.Y)
		}
	})

	t.Run("Menu-04 placement headroom and label", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Menu-04")
		tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasExactText(menuCopy("en", "Direction")) {
			t.Fatalf("Menu-04 settings missing visible %q caption", menuCopy("en", "Direction"))
		}
		heading, ok := tt.AccessByRole(ui.RoleHeading, galleryText("en", "catalog_menu_placement_name"))
		if !ok {
			t.Fatal("missing Menu-04 page heading")
		}
		s.Menus.Forms[3].Placement.Set("above-end")
		tt.Frame()
		mustClick(t, tt, menuCopy("en", "Trigger"))
		tt.Frame()
		panel, ok := tt.AccessByRole(ui.RoleMenu, menuCopy("en", "Trigger"))
		if !ok {
			t.Fatal("Menu-04 popup did not open")
		}
		if panel.Bounds.Y < heading.Bounds.Y+heading.Bounds.H {
			t.Fatalf("Above, end-aligned menu overlapped page heading: panel=%+v heading=%+v", panel.Bounds, heading.Bounds)
		}
	})
}

func TestNestedMenuResizeKeepsKeyboardTarget(t *testing.T) {
	for _, opener := range []string{"Move", "MoreProjects"} {
		t.Run(opener, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Menu-08")
			tt := newGalleryTester(t, s.View, 1024, 540)
			mustClick(t, tt, menuCopy("zh-Hans", "Trigger"))
			parent, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy("zh-Hans", "Move"))
			if !ok {
				t.Fatal("missing submenu opener")
			}
			// As the window widens, the opener slides under the pointer again.
			tt.MoveTo(ui.Point{X: parent.Bounds.X + 60, Y: parent.Bounds.Center().Y})
			tt.Advance(time.Second)
			if opener == "MoreProjects" {
				sub, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy("zh-Hans", opener))
				if !ok {
					t.Fatal("missing nested opener")
				}
				tt.MoveTo(ui.Point{X: sub.Bounds.X + 60, Y: sub.Bounds.Center().Y})
				tt.Advance(time.Second)
			} else {
				tt.Key(0, ui.KeyRight)
				tt.Key(0, ui.KeyEnd)
			}
			for _, key := range []ui.Key{ui.KeyRight, ui.KeyDown} {
				tt.Key(0, key)
			}
			if !tt.Focused("Archive") {
				t.Fatal("could not reach nested action")
			}
			tt.Resize(1140, 585)
			tt.Advance(time.Second)
			tt.Resize(1024, 540)
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyEnter)
			if got := s.Menus.Forms[menuIndex("menu-submenu")].Last.Peek(); got != "archive" {
				t.Fatalf("after resize invoked %q, want archive", got)
			}
		})
	}
}
