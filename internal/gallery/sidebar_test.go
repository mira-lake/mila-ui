package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSidebarGalleryConnectedInteractionSettles(t *testing.T) {
	for _, index := range []int{6, 7} {
		code := fmt.Sprintf("Sidebar-%02d", index+1)
		t.Run(code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			builds := 0
			tt := newGalleryTester(t, func() { builds++; s.View() }, 1280, 1000)
			tt.SetLocale("en")
			d := &s.sidebarExamples().Forms[index]
			group, destination := d.Nodes[1].Label, d.Nodes[1].Children[1].Label
			clickRow := func(label string) {
				t.Helper()
				row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
				if !ok || row.Bounds.W == 0 || row.Bounds.H == 0 {
					t.Fatalf("missing visible tree row %q: %+v", label, row)
				}
				tt.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
			}
			clickRow(destination)
			clickRow(group)
			tt.Advance(time.Second)
			if _, visible := tt.AccessByRole(ui.RoleTreeItem, destination); visible || d.Nodes[1].Expanded || d.Selected != "fields" || d.Changes != 1 {
				t.Fatalf("folding the live example: %q open=%v selected=%q changes=%d", group, d.Nodes[1].Expanded, d.Selected, d.Changes)
			}
			tt.Key(0, ui.KeyRight)
			tt.Advance(time.Second)
			row, ok := tt.AccessByRole(ui.RoleTreeItem, destination)
			if !d.Nodes[1].Expanded || !ok || !row.Selected || d.Changes != 1 {
				t.Fatalf("keyboard reopening lost the live example selection: %+v", row)
			}
			tt.MoveTo(ui.Point{X: 0, Y: 0})
			assertIdle := func() {
				t.Helper()
				tt.Advance(1500 * time.Millisecond)
				before, frames := builds, tt.Stats().Frames
				tt.Advance(time.Second)
				if builds != before || tt.FrameRequested() || tt.Timers() != 0 || tt.Stats().Frames != frames {
					t.Fatalf("idle gallery kept building: %d to %d, pending=%v", before, builds, tt.FrameRequested())
				}
			}
			assertIdle()
			s.browserNavigate(-1, "~")
			tt.Frame()
			assertIdle()
			s.BrowserBack()
			tt.Frame()
			row, ok = tt.AccessByRole(ui.RoleTreeItem, destination)
			if !ok || !row.Selected || !d.Nodes[1].Expanded || d.Changes != 1 {
				t.Fatalf("returning to the form discarded its state: %+v", row)
			}
			assertIdle()
		})
	}
}

func TestSidebarGalleryIdentityAndLocale(t *testing.T) {
	for index, id := range sidebarFormIDs {
		entry, ok := LookupCatalogID(id)
		code := fmt.Sprintf("Sidebar-%02d", index+1)
		wantModule, wantGroup := "侧边栏", "操作与导航"
		if index == projectNavigationFormIndex {
			code, wantModule, wantGroup = "ProjectNavigation-01", "项目与会话导航", "AI 协同与编排"
		}
		if !ok || entry.Index != sidebarFormIndices[index] || entry.Code != code || entry.Legacy || entry.NavigationModule != wantModule || entry.NavigationGroup != wantGroup {
			t.Fatalf("identity %s: %+v", id, entry)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			var d *sidebarForm
			if index == projectNavigationFormIndex {
				d = &s.projectNavigation.detail.sidebarForm
			} else {
				d = &s.sidebarExamples().Forms[index]
			}
			if d.Nodes[0].Label == "" {
				t.Fatal("empty default labels")
			}
			selected := d.Selected
			expanded := d.Nodes[1].Expanded
			tt.SetLocale("en")
			if !tt.HasText("Usage and interaction") || d.Selected != selected || d.Nodes[1].Expanded != expanded {
				t.Fatal("locale reset model or left headings untranslated")
			}
			for _, n := range d.Nodes {
				if n.Label == "" || strings.HasPrefix(n.Label, "navDemo") || strings.HasPrefix(n.Label, "sidebar") {
					t.Fatalf("sample copy absent: %q", n.Label)
				}
			}
			tt.Close()
			s.Close()
		}
	}
	// The nested sidebar forms resolve directly by their current codes.
	for i := 1; i <= 4; i++ {
		code := fmt.Sprintf("Sidebar-%02d", i+2)
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.ID != sidebarFormIDs[i+1] {
			t.Fatalf("%s did not resolve to %s: %+v", code, sidebarFormIDs[i+1], entry)
		}
	}
}

func TestSidebarIconTreeCatalogSearch(t *testing.T) {
	for _, query := range []string{"Sidebar-09", "sidebar-icon-tree", "Connected Icon Sidebar", "图标树线侧栏"} {
		entries := browserMatches(query, "")
		if len(entries) != 1 || entries[0].Code != "Sidebar-09" || entries[0].ID != "sidebar-icon-tree" || sidebarBadge(entries[0]) != "09" {
			t.Errorf("search %q did not identify Sidebar-09: %+v", query, entries)
		}
	}
	s := New()
	defer s.Close()
	for _, locator := range []string{"Sidebar-09", "sidebar-icon-tree", "429"} {
		s.RestoreBrowserLocation("#components/" + locator)
		if s.BrowserLocation() != "#components/Sidebar-09" {
			t.Errorf("locator %q opened %q", locator, s.BrowserLocation())
		}
	}
}

func TestSidebarIconTreeCatalogCardShowsCollapsedGroup(t *testing.T) {
	entry, ok := LookupCatalogCode("Sidebar-09")
	if !ok {
		t.Fatal("Sidebar-09 not registered")
	}
	s := New()
	defer s.Close()
	previewHeight := catalogPreviewHeight(entry)
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(s.Dark))
		s.renderCatalogCard(entry, 300, previewHeight)
	}, 340, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Resources")
	if !ok || row.Offscreen || row.Expanded || row.Bounds.Y+row.Bounds.H > previewHeight {
		t.Fatalf("catalog preview clips the collapsed group: row=%+v preview height=%g", row, previewHeight)
	}
	tt.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
	if !s.sidebarExamples().Previews[sidebarIconTreeFormIndex].Nodes[1].Expanded {
		t.Fatal("the collapsed group must be clickable in the catalog preview")
	}
}

func TestSidebarIconTreeGeometry(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprintf("%v/%v", mode, direction), func(t *testing.T) {
				d := newSidebarForm(sidebarIconTreeFormIndex)
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(a.Theme)
					renderSidebarForm(sidebarIconTreeFormIndex, &d, false)
				}, 350, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale("en")
				tt.SetDirection(direction)
				row := func(label string) ui.AccessInfo {
					t.Helper()
					item, ok := tt.AccessByRole(ui.RoleTreeItem, label)
					if !ok || item.Offscreen || item.Bounds.H != 34 {
						t.Fatalf("%s should be a visible 34-DIP row: %+v", label, item)
					}
					return item
				}
				group, first, second, next := row("Components"), row("Buttons"), row("Text fields"), row("Resources")
				if first.Bounds.Y-(group.Bounds.Y+group.Bounds.H) != 6 || second.Bounds.Y-first.Bounds.Y != 34 || next.Bounds.Y-(second.Bounds.Y+second.Bounds.H) != 12 {
					t.Fatalf("incorrect child or group spacing: %+v %+v %+v %+v", group.Bounds, first.Bounds, second.Bounds, next.Bounds)
				}
				xAt := func(inset int) int {
					if direction == ui.RightToLeft {
						return int(group.Bounds.X+group.Bounds.W) - inset
					}
					return int(group.Bounds.X) + inset
				}
				img, y := tt.Image(), int(first.Bounds.Y+4)
				bg := img.RGBAAt(xAt(2), y)
				if img.RGBAAt(xAt(8), y) == bg || img.RGBAAt(xAt(14), y) != bg {
					t.Fatal("tree trunk must follow the parent icon center")
				}
				if d.Nodes[0].Icon != icons.FolderOpen() || d.Nodes[1].Icon != icons.Folder() || d.Nodes[0].Children[0].Icon == nil || d.Nodes[0].Children[1].Icon == nil {
					t.Fatal("parent and child icons do not reflect the fixture")
				}
				tt.ClickAt(ui.Point{X: second.Bounds.X + second.Bounds.W/2, Y: second.Bounds.Y + second.Bounds.H/2})
				tt.ClickAt(ui.Point{X: group.Bounds.X + group.Bounds.W/2, Y: group.Bounds.Y + group.Bounds.H/2})
				if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Buttons"); ok || d.Nodes[0].Icon != icons.Folder() || d.Selected != "fields" || row("Resources").Bounds.Y-(group.Bounds.Y+group.Bounds.H) != 6 {
					t.Fatal("folding must remove children, keep selection, and close the folder")
				}
				key := ui.KeyRight
				if direction == ui.RightToLeft {
					key = ui.KeyLeft
				}
				tt.Key(0, key)
				if !row("Text fields").Selected || d.Nodes[0].Icon != icons.FolderOpen() {
					t.Fatal("keyboard reopening lost the selected child or folder icon")
				}
			})
		}
	}
}

func TestSidebarCompiledExamplesStaticAndSyntax(t *testing.T) {
	s := New()
	defer s.Close()
	for index := range sidebarFormIDs {
		wantCodeName := fmt.Sprintf("Sidebar-%02d", index+1)
		if index == projectNavigationFormIndex {
			wantCodeName = "ProjectNavigation-01"
		}
		want := compiledExample(wantCodeName)
		for _, language := range []string{"zh-Hans", "en"} {
			s.locale = language
			detail := s.sidebarDetail(index)
			code := detail.resolveCode()
			if detail.BuildCode != nil || code != want {
				t.Fatalf("%s (%s) expected static compiled example, dynamic=%v", wantCodeName, language, detail.BuildCode != nil)
			}
			if index == projectNavigationFormIndex && (!strings.Contains(code, "HideDisclosure:") || !strings.Contains(code, "sidebar.RowAction") || !strings.Contains(code, "session.StatusDot") || !strings.Contains(code, "ContextOnly:")) {
				t.Fatal("project/session composition omitted a public primitive")
			}
			if index >= 6 && !strings.Contains(code, "TreeGuides:") {
				t.Fatal("connected sidebar usage omitted its public guide option")
			}
			if index == sidebarIconTreeFormIndex {
				for _, wantFrag := range []string{"GuideRowHeight: 34", "HideDisclosure:", "GuideGroupGap:", "icons.FolderOpen()", "icons.TextCursorInput()"} {
					if !strings.Contains(code, wantFrag) {
						t.Errorf("Sidebar-09 usage missing %q", wantFrag)
					}
				}
				if strings.Contains(code, "session.StatusDot") {
					t.Error("Sidebar-09 usage unexpectedly includes session.StatusDot")
				}
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package main\nfunc example(){\n"+code+"\n}", parser.AllErrors); err != nil {
				t.Fatal(err)
			}
			wantCall := "sidebar.Sidebar(nil, model.Nodes, sidebar.Options{"
			wantSelection := "selectedID.Get"
			if index == 4 {
				wantCall = "sidebar.Sidebar(nil, nodes, sidebar.Options{"
				if !strings.Contains(code, "IconColor = tokens.Get().Status.Danger.Mark") || strings.Contains(code, "Danger: true") {
					t.Fatal("decorated navigation must reserve the warning color for the icon")
				}
			}
			if index == projectNavigationFormIndex {
				wantCall = "sidebar.Sidebar(nil, func() []sidebar.SidebarNode { return window.Get().nodes }, options)"
			}
			for _, wantFrag := range []string{wantCall, wantSelection, "OnSelect:", "navigateOriginalDestination,"} {
				if !strings.Contains(code, wantFrag) {
					t.Fatalf("sidebar %d (%s) missing %q", index, language, wantFrag)
				}
			}
			if index == projectNavigationFormIndex && !strings.Contains(code, "OnSelect: navigateOriginalDestination,") {
				t.Fatal("ProjectNavigation-01 missing exact OnSelect: navigateOriginalDestination,")
			}
		}
	}
}

func TestSidebarUnifiedEvidence(t *testing.T) {
	for _, code := range []string{"Button-01", "Sidebar-01", "Sidebar-02", "Sidebar-03", "Sidebar-05", "Sidebar-07", "Sidebar-08", "Sidebar-09", "ProjectNavigation-01"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + code)
		tt := newGalleryTester(t, s.View, 1440, 900)
		if strings.HasPrefix(code, "Sidebar-") {
			if row, ok := tt.AccessByRole(ui.RoleTreeItem, navigationText("zh-Hans", "侧边栏")); ok && row.Bounds.Y > 560 {
				s.NavScroll.ScrollTo(0, row.Bounds.Y-160)
				tt.Frame()
			}
		}
		shot(t, tt, "unified-"+code)
		tt.Close()
		s.Close()
	}
}

func TestSidebarCatalogRetiresSessionForms(t *testing.T) {
	for _, code := range []string{"SessionSidebar-01", "SessionSidebar-02"} {
		if _, ok := LookupCatalogCode(code); ok {
			t.Fatalf("retired form %s is still discoverable", code)
		}
	}
	for _, id := range []string{"session-sidebar", "session-sidebar-agents"} {
		if _, ok := LookupCatalogID(id); ok {
			t.Fatalf("retired form %s is still registered", id)
		}
	}
	for _, page := range []int{186} {
		if _, ok := LookupCatalogPage(page); ok {
			t.Fatalf("retired page %d was reused", page)
		}
	}
	entry, ok := LookupCatalogCode("Sidebar-07")
	if !ok || entry.ID != "sidebar-collapsible" || entry.Index != 421 {
		t.Fatal("connected sidebar lost its retained identity")
	}
	for page, code := range map[int]string{
		392: "SpeechBubble-01", 393: "SpeechBubble-02", 394: "SpeechBubble-03",
		395: "Timer-01", 421: "Sidebar-07", 422: "Sidebar-08", 423: "ProjectNavigation-01",
	} {
		entry, ok := LookupCatalogPage(page)
		if !ok || entry.Code != code {
			t.Fatalf("page %d resolved to %q, want %s", page, entry.Code, code)
		}
	}
}

func TestSidebarDecoratedTrashNavigatesAsOrdinaryDestinationWithDangerIcon(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.selectAppearance(mode)
			s.RestoreBrowserLocation("#components/Sidebar-05")
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")

			d := &s.sidebarExamples().Forms[4]
			trashNode := d.Nodes[2].Children[2]
			tok := s.Appearance.Tokens()
			if trashNode.ID != "trash" || trashNode.Danger || trashNode.Icon != icons.Trash() {
				t.Fatalf("unexpected trash node metadata: %+v", trashNode)
			}
			if trashNode.IconColor != tok.Status.Danger.Mark {
				t.Fatalf("trash IconColor = %v, want %v", trashNode.IconColor, tok.Status.Danger.Mark)
			}

			clickRow := func(label string) ui.AccessInfo {
				t.Helper()
				row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
				if !ok || row.Offscreen {
					t.Fatalf("missing visible sidebar row %q: %+v", label, row)
				}
				tt.ClickAt(row.Bounds.Center())
				return row
			}

			clickRow("Trash")
			if d.Selected != "trash" || d.Last != "view · trash" {
				t.Fatalf("clicking Trash did not navigate as destination: selected=%q last=%q", d.Selected, d.Last)
			}
			trashRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Trash")
			if !ok || !trashRow.Selected {
				t.Fatalf("Trash row was not marked selected: %+v", trashRow)
			}

			// Keyboard traversal from Files skips disabled Archive and activates Trash.
			clickRow("Files")
			if d.Selected != "files" {
				t.Fatalf("clicking Files selected %q", d.Selected)
			}
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if d.Selected != "trash" || d.Last != "view · trash" {
				t.Fatalf("keyboard selection did not reach Trash: selected=%q last=%q", d.Selected, d.Last)
			}

			// Verify Trash paints danger ink in its leading icon region without danger label ink.
			img := tt.Image()
			b := trashRow.Bounds
			dangerMark := tok.Status.Danger.Mark
			dangerText := tok.Action.DangerText
			colorNear := func(x0, x1, y0, y1 int, target style.Color) bool {
				for y := y0; y < y1; y++ {
					for x := x0; x < x1; x++ {
						c := img.RGBAAt(x, y)
						if absDiff(c.R, target.R) <= 18 && absDiff(c.G, target.G) <= 18 && absDiff(c.B, target.B) <= 18 {
							return true
						}
					}
				}
				return false
			}
			// Leading icon sits left of the label inside the indented child row.
			iconEndX := int(b.X) + 70
			labelStartX := int(b.X) + 72
			labelEndX := int(b.X + b.W)
			y0, y1 := int(b.Y)+2, int(b.Y+b.H)-2
			if !colorNear(int(b.X), iconEndX, y0, y1, dangerMark) {
				t.Fatalf("selected Trash row lost its danger icon ink in mode %v", mode)
			}
			if colorNear(labelStartX, labelEndX, y0, y1, dangerText) {
				t.Fatalf("selected Trash row painted danger text ink on its label in mode %v", mode)
			}

			// Disabling navigation blocks selection and dims the danger icon ink.
			mustClick(t, tt, navCopy("en", "Disabled"))
			tt.Frame()
			disabledRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Trash")
			if !ok || !disabledRow.Disabled {
				t.Fatalf("disabling sidebar did not disable Trash: %+v", disabledRow)
			}
			selected, changes := d.Selected, d.Changes
			clickRow("Files")
			if d.Selected != selected || d.Changes != changes {
				t.Fatalf("disabled navigation changed selection to %q after %d actions", d.Selected, d.Changes)
			}
			img = tt.Image()
			if colorNear(int(b.X), iconEndX, y0, y1, dangerMark) || !colorNear(int(b.X), iconEndX, y0, y1, tok.Disabled.Icon) {
				t.Fatalf("disabled Trash row did not draw its muted icon in mode %v", mode)
			}
		})
	}
}

func absDiff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

func TestSidebarZeroOverflowAndReadableSteadyFeedback(t *testing.T) {
	// Sidebar-01 and Sidebar-02 default expanded trees must fit their cards without hidden vertical scroll overflow.
	for i, code := range []string{"Sidebar-01", "Sidebar-02"} {
		t.Run(code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			treeName := sidebarFormLabel(i, "en")
			treeBefore, okT := tt.AccessByRole(ui.RoleTree, treeName)
			rowBefore, ok := tt.AccessByRole(ui.RoleTreeItem, "Text button")
			if !okT || !ok || rowBefore.Offscreen {
				t.Fatalf("%s missing visible sidebar tree %q or Text button row: tree=%v row=%+v", code, treeName, okT, rowBefore)
			}
			relBefore := rowBefore.Bounds.Y - treeBefore.Bounds.Y
			tt.Scroll(rowBefore.Bounds.Center(), 0, 160)
			tt.Frame()
			treeAfter, okT2 := tt.AccessByRole(ui.RoleTree, treeName)
			rowAfter, ok2 := tt.AccessByRole(ui.RoleTreeItem, "Text button")
			if !okT2 || !ok2 {
				t.Fatalf("%s lost tree or Text button after wheel", code)
			}
			relAfter := rowAfter.Bounds.Y - treeAfter.Bounds.Y
			if dy := relAfter - relBefore; dy < -0.5 || dy > 0.5 {
				t.Fatalf("%s internal tree scrolled vertically by %.1f DIP despite fitting inside its preview card", code, dy)
			}
		})
	}

	// Sidebar-03 feedback must show a human-readable path and avoid shifting Agent Guide on first click.
	t.Run("Sidebar-03", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Sidebar-03")
		tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		guideBefore, ok := tt.AccessByRole(ui.RoleButton, "Copy: Sidebar-03 · Agent Guide")
		if !ok {
			t.Fatal("missing Sidebar-03 Agent Guide copy button")
		}
		inputsRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Inputs")
		if !ok {
			t.Fatal("missing Inputs branch")
		}
		tt.ClickAt(inputsRow.Bounds.Center())
		tt.Frame()
		fieldsRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Text fields")
		if !ok {
			t.Fatal("missing Text fields child")
		}
		tt.ClickAt(fieldsRow.Bounds.Center())
		tt.Frame()

		guideAfter, ok := tt.AccessByRole(ui.RoleButton, "Copy: Sidebar-03 · Agent Guide")
		if !ok {
			t.Fatal("lost Sidebar-03 Agent Guide copy button")
		}
		if dy := guideAfter.Bounds.Y - guideBefore.Bounds.Y; dy < -0.5 || dy > 0.5 {
			t.Fatalf("Sidebar-03 Agent Guide shifted vertically on first destination click: before=%.1f after=%.1f", guideBefore.Bounds.Y, guideAfter.Bounds.Y)
		}
		if tt.HasText("view · fields") {
			t.Fatal("Sidebar-03 feedback exposed raw internal ID 'view · fields'")
		}
		if !tt.HasText("Components › Inputs › Text fields") {
			t.Fatalf("Sidebar-03 feedback missing readable path 'Components › Inputs › Text fields'; texts=%v", tt.Texts())
		}
	})
}
