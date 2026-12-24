package gallery

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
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
					tt := newGalleryTester(t, s.View, float32(width), 1000)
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
	tt := newGalleryTester(t, s.View, 1440, 1700)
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
	if !s.TurnChanges.Form.HideFileIcons.Peek() {
		t.Fatal("clicking Hide icons did not update gallery state")
	}
	if err := tt.Click("Hide markers"); err != nil {
		t.Fatal(err)
	}
	if !s.TurnChanges.Form.HideKindBadges.Peek() {
		t.Fatal("clicking Hide markers did not update gallery state")
	}
	if err := tt.Click("Show markers"); err != nil {
		t.Fatal(err)
	}
	if s.TurnChanges.Form.HideKindBadges.Peek() {
		t.Fatal("clicking Show markers did not restore markers")
	}
	if detail := s.turnChangesSections(); detail.BuildCode != nil || detail.resolveCode() != compiledExample("TurnChanges-01") {
		t.Fatalf("TurnChanges-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}

	openDiff, ok := tt.AccessByRole(ui.RoleButton, "Open full diff · viewer.go")
	if !ok {
		t.Fatal("missing trailing Open full diff button")
	}
	tt.ClickAt(openDiff.Bounds.Center())
	if !s.TurnChanges.Form.Drawer.open.Peek() || s.TurnChanges.Form.Drawer.selected.Peek().path != "ui/diffviewer/viewer.go" {
		t.Fatalf("drawer did not open for viewer.go: %+v", s.TurnChanges.Form.Drawer)
	}
	tt.Key(0, ui.KeyEscape)
	if s.TurnChanges.Form.Drawer.open.Peek() {
		t.Fatal("Escape did not dismiss the file drawer")
	}
	tt.Advance(400 * time.Millisecond)

	// View all diffs opens drawer in allMode with a working file switcher.
	if err := tt.Click("View all diffs"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !s.TurnChanges.Form.Drawer.open.Peek() || !s.TurnChanges.Form.Drawer.allMode.Peek() || s.TurnChanges.Form.Drawer.selected.Peek().path != "ui/diffviewer/turn_changes.go" {
		t.Fatalf("View all diffs did not open drawer in allMode: %+v", s.TurnChanges.Form.Drawer)
	}
	switchBtn, ok := tt.AccessByRole(ui.RoleButton, "docs/components/diff-viewer.md")
	if !ok {
		t.Fatal("missing file switcher button for docs/components/diff-viewer.md in allMode drawer")
	}
	tt.ClickAt(switchBtn.Bounds.Center())
	if s.TurnChanges.Form.Drawer.selected.Peek().path != "docs/components/diff-viewer.md" || !s.TurnChanges.Form.Drawer.allMode.Peek() {
		t.Fatalf("allMode drawer file switcher did not switch to diff-viewer.md: %+v", s.TurnChanges.Form.Drawer)
	}
}

func TestTurnChangesDrawerTracksSelectedOriginalAndRetires(t *testing.T) {
	var d turnChangesDemo
	mounted := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(mounted, func() {
			ui.Column().Style(style.Width(style.Fill)).Children(func() { renderTurnChanges(&d, false); d.settings() })
		})
	}, 1100, 1300)
	tt.SetLocale("en")
	mustClick(t, tt, "4 changed files")
	tt.Advance(time.Second)
	mustClick(t, tt, "View all diffs")
	tt.Advance(time.Second)
	mustClick(t, tt, "docs/components/diff-viewer.md")
	tt.Advance(time.Second)
	tt.FailClipboard(errors.New("clipboard unavailable"))
	mustClick(t, tt, "Copy new text")
	if tt.Clipboard() != "" {
		t.Fatal("failed write changed clipboard contents")
	}
	tt.FailClipboard(nil)
	mustClick(t, tt, "Copy failed")
	if got, want := tt.Clipboard(), turnChangesCompactSamples()[3].newSrc; got != want {
		t.Fatalf("copied another file: got %q, want %q", got, want)
	}
	mustClick(t, tt, turnChangesCopy("en", "DrawerSource"))
	if d.Drawer.mode.Peek() != "source" {
		t.Fatal("source mode did not activate")
	}
	mustClick(t, tt, "ui/diffviewer/viewer.go")
	if d.Drawer.selected.Peek().source != turnChangesCompactSamples()[1].newSrc || d.Drawer.mode.Peek() != "source" {
		t.Fatal("switching files lost source mode or retained the old file")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if d.Drawer.open.Peek() {
		t.Fatal("Escape did not close the source drawer")
	}
	mustClick(t, tt, turnChangesCopy("en", "ScenarioSpecial"))
	if d.Scenario.Peek() != turnChangesScenarioSpecial || tt.HasText("viewer.go") || !tt.HasText("turn-changes-preview.png") {
		t.Fatal("old files survived the scenario switch")
	}
	mustClick(t, tt, "View all diffs")
	tt.Advance(time.Second)
	mustClick(t, tt, "assets/icons/turn-changes-preview.png")
	if !tt.HasText(turnChangesCopy("en", "PreviewFallback")) {
		t.Fatal("binary file reused a text viewer")
	}
	d.Scenario.Set(turnChangesScenarioLarge)
	tt.Advance(time.Second)
	if d.Drawer.open.Peek() || d.Feedback.Peek() != "" || tt.HasText(turnChangesCopy("en", "PreviewFallback")) {
		t.Fatal("a new set of files left the prior drawer or receipt visible")
	}
	mustClick(t, tt, "View all diffs")
	tt.Advance(time.Second)
	if d.Drawer.selected.Peek().path != turnChangesLargeSamples()[0].path {
		t.Fatal("showing all selected a file from the previous scenario")
	}
	mounted.Set(false)
	tt.Frame()
	if d.Drawer != nil || tt.Timers() != 0 {
		t.Fatal("retained a detached drawer")
	}
	mounted.Set(true)
	tt.Frame()
	if d.Drawer.open.Peek() || d.Scenario.Peek() != turnChangesScenarioLarge {
		t.Fatal("remount lost scenario or restored an obsolete modal")
	}
}

func TestTurnChangesSpecialStatesChevronVsDotRowBehavior(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			var d turnChangesDemo
			tt := newGalleryTester(t, func() {
				ui.Column().Style(style.Width(style.Fill)).Children(func() {
					renderTurnChanges(&d, false)
					d.settings()
				})
			}, 1100, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			hint := turnChangesCopy(locale, "ReplyPartial")
			if tt.HasText(hint) {
				t.Fatal("complete counts showed a lower-bound explanation")
			}
			mustClick(t, tt, turnChangesCopy(locale, "ScenarioSpecial"))
			header, ok := tt.AccessByRole(ui.RoleButton, "")
			if !ok || header.Value != "≥ +9 −6" || !tt.HasText(hint) {
				t.Fatalf("missing lower-bound total or explanation, got %q", header.Value)
			}
			tt.ClickAt(header.Bounds.Center())
			if file, ok := tt.AccessByRole(ui.RoleButton, "catalog_snapshot.json"); !ok || file.Value != "≥ +2 −1" {
				t.Fatalf("partial file count = %q", file.Value)
			}

			// Text diff row expands inline without opening the host drawer.
			mustClick(t, tt, "turn_changes_row.go")
			if !d.Card.FileExpanded("special-added") || d.Drawer.open.Peek() {
				t.Fatalf("chevron row did not expand inline: expanded=%v drawer=%v", d.Card.FileExpanded("special-added"), d.Drawer.open.Peek())
			}

			// Binary dot-marked row has no inline diff and opens the fallback viewer in the drawer instead.
			mustClick(t, tt, "turn-changes-preview.png")
			if d.Card.FileExpanded("special-binary") {
				t.Fatal("binary row unexpectedly expanded inline")
			}
			if !d.Drawer.open.Peek() || !tt.HasText(turnChangesCopy(locale, "PreviewFallback")) {
				t.Fatalf("clicking binary row did not open fallback drawer: open=%v", d.Drawer.open.Peek())
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if d.Drawer.open.Peek() {
				t.Fatal("Escape did not dismiss fallback drawer")
			}
		})
	}
}
