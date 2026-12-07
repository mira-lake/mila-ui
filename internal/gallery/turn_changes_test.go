package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTurnChangesGalleryFormAndInteractions(t *testing.T) {
	entry, ok := LookupCatalogCode("TurnChanges-01")
	if !ok || entry.ID != turnChangesID || entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "Turn 变更" {
		t.Fatalf("unexpected TurnChanges-01 catalog registration: %+v", entry)
	}

	for _, locale := range []string{"zh-Hans", "en"} {
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				t.Run(locale, func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/TurnChanges-01")
					tt := ui.NewTester(s.View, width, 1000)
					tt.SetLocale(locale)
					if !tt.HasText("TurnChanges-01") {
						t.Fatal("missing TurnChanges-01 identity")
					}
					if s.TurnChanges.Form.Card.Expanded {
						t.Fatal("default turn changes card should start collapsed")
					}
				})
			}
		}
	}

	// Verify expanding card, opening inline diff, toggling settings, and
	// switching files inside the View all diffs drawer.
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TurnChanges-01")
	tt := ui.NewTester(s.View, 1440, 1700)
	tt.SetLocale("en")

	if err := tt.Click("4 changed files"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !s.TurnChanges.Form.Card.Expanded {
		t.Fatal("header click did not expand gallery turn changes card")
	}
	if err := tt.Click("viewer.go"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !s.TurnChanges.Form.Card.FileExpanded("viewer.go") {
		t.Fatal("row click did not open inline preview")
	}
	if !tt.HasText("ui/diffviewer/viewer.go") {
		t.Fatal("inline preview footer did not settle with full file path")
	}

	if err := tt.Click("Hide icons"); err != nil {
		t.Fatal(err)
	}
	if !s.TurnChanges.Form.HideFileIcons {
		t.Fatal("clicking Hide icons did not update gallery state")
	}
	if err := tt.Click("Hide markers"); err != nil {
		t.Fatal(err)
	}
	if !s.TurnChanges.Form.HideKindBadges {
		t.Fatal("clicking Hide markers did not update gallery state")
	}
	if err := tt.Click("Show markers"); err != nil {
		t.Fatal(err)
	}
	if s.TurnChanges.Form.HideKindBadges {
		t.Fatal("clicking Show markers did not restore markers")
	}

	openDiff, ok := tt.AccessByRole(ui.RoleButton, "Open full diff · viewer.go")
	if !ok {
		t.Fatal("missing trailing Open full diff button")
	}
	tt.ClickAt(openDiff.Bounds.X+openDiff.Bounds.W/2, openDiff.Bounds.Y+openDiff.Bounds.H/2)
	if !s.TurnChanges.Form.Drawer.open || s.TurnChanges.Form.Drawer.path != "ui/diffviewer/viewer.go" {
		t.Fatalf("drawer did not open for viewer.go: %+v", s.TurnChanges.Form.Drawer)
	}
	s.TurnChanges.Form.Drawer.open = false
	tt.Advance(400 * time.Millisecond)

	// View all diffs opens drawer in allMode with a working file switcher.
	if err := tt.Click("View all diffs"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !s.TurnChanges.Form.Drawer.open || !s.TurnChanges.Form.Drawer.allMode || s.TurnChanges.Form.Drawer.path != "ui/diffviewer/turn_changes.go" {
		t.Fatalf("View all diffs did not open drawer in allMode: %+v", s.TurnChanges.Form.Drawer)
	}
	switchBtn, ok := tt.AccessByRole(ui.RoleButton, "docs/components/diff-viewer.md")
	if !ok {
		t.Fatal("missing file switcher button for docs/components/diff-viewer.md in allMode drawer")
	}
	tt.ClickAt(switchBtn.Bounds.X+switchBtn.Bounds.W/2, switchBtn.Bounds.Y+switchBtn.Bounds.H/2)
	if s.TurnChanges.Form.Drawer.path != "docs/components/diff-viewer.md" || !s.TurnChanges.Form.Drawer.allMode {
		t.Fatalf("allMode drawer file switcher did not switch to diff-viewer.md: %+v", s.TurnChanges.Form.Drawer)
	}
}
