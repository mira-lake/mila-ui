package threadpanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestArtifactsPanelListReentryResetsToLatestAndCopyMatchesView(t *testing.T) {
	t.Run("narrow", func(t *testing.T) {
		data := sampleArtifactsData()
		state := &threadpanel.ArtifactsState{}
		opts := threadpanel.ArtifactsOptions{Width: 360}
		tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 360, 680, "en")

		// Enter doc-1 from list -> opens latest v2, header copy uses v2 path.
		titleBtn, ok := tt.AccessByRole(ui.RoleButton, "Verification report")
		if !ok {
			t.Fatal("missing Verification report title button")
		}
		tt.ClickAt(titleBtn.Bounds.Center())
		tt.Frame()
		if !state.DetailOpen || !tt.HasText("Final Report") {
			t.Fatalf("expected v2 preview on entry: detail=%v texts=%v", state.DetailOpen, tt.Texts())
		}
		if err := tt.Click("Copy path"); err != nil {
			t.Fatalf("copy v2 header path: %v", err)
		}
		if tt.Clipboard() != "docs/verification-v2.md" {
			t.Fatalf("v2 header copy = %q, want docs/verification-v2.md", tt.Clipboard())
		}

		// Switch to v1 -> preview shows v1 and copy uses v1 path.
		trigger, ok := tt.AccessNamed("Version")
		if !ok {
			t.Fatal("missing Version trigger")
		}
		tt.ClickAt(trigger.Bounds.Center())
		tt.Frame()
		if err := tt.Click("v1"); err != nil {
			t.Fatalf("select v1: %v", err)
		}
		tt.Frame()
		if !tt.HasText("Draft Report") {
			t.Fatal("expected v1 content after version switch")
		}
		if err := tt.Click("Copy path"); err != nil {
			t.Fatalf("copy v1 header path: %v", err)
		}
		if tt.Clipboard() != "docs/verification-v1.md" {
			t.Fatalf("v1 header copy = %q, want docs/verification-v1.md", tt.Clipboard())
		}

		// Return to list: list displays v2 and list copy copies v2 path.
		if err := tt.Click("Back"); err != nil {
			t.Fatalf("click Back: %v", err)
		}
		tt.Frame()
		if !tt.HasText("v2") {
			t.Fatalf("list did not show latest v2 badge: %v", tt.Texts())
		}
		row, ok := tt.AccessByRole(ui.RoleListItem, "Verification report")
		if !ok {
			t.Fatal("missing Verification report row after Back")
		}
		tt.MoveTo(row.Bounds.Center())
		tt.Frame()
		copyRowBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy path: Verification report")
		if !ok {
			t.Fatal("missing list row copy button")
		}
		tt.ClickAt(copyRowBtn.Bounds.Center())
		tt.Frame()
		if tt.Clipboard() != "docs/verification-v2.md" {
			t.Fatalf("list row copy = %q, want docs/verification-v2.md", tt.Clipboard())
		}

		// Re-entering from the list must open latest v2, not stale v1, and preview copy must match v2.
		titleBtn, ok = tt.AccessByRole(ui.RoleButton, "Verification report")
		if !ok {
			t.Fatal("missing Verification report title button after Back")
		}
		tt.ClickAt(titleBtn.Bounds.Center())
		tt.Frame()
		if !state.DetailOpen || !tt.HasText("Final Report") || tt.HasText("Viewing v1 of 2") {
			t.Fatalf("re-entering from list did not open latest v2: detail=%v texts=%v", state.DetailOpen, tt.Texts())
		}
		if err := tt.Click("Copy path"); err != nil {
			t.Fatalf("copy re-entered header path: %v", err)
		}
		if tt.Clipboard() != "docs/verification-v2.md" {
			t.Fatalf("re-entered header copy = %q, want docs/verification-v2.md", tt.Clipboard())
		}

		// Staying in preview and toggling v2 -> v1 -> v2 via picker keeps copy synced each time.
		for _, want := range []struct{ ver, path string }{
			{"v1", "docs/verification-v1.md"},
			{"v2", "docs/verification-v2.md"},
		} {
			trig, ok := tt.AccessNamed("Version")
			if !ok {
				t.Fatal("missing Version trigger in toggle check")
			}
			tt.ClickAt(trig.Bounds.Center())
			tt.Frame()
			if err := tt.Click(want.ver); err != nil {
				t.Fatalf("select %s: %v", want.ver, err)
			}
			tt.Frame()
			if err := tt.Click("Copy path"); err != nil {
				t.Fatalf("copy %s path: %v", want.ver, err)
			}
			if tt.Clipboard() != want.path {
				t.Fatalf("toggle %s copy = %q, want %q", want.ver, tt.Clipboard(), want.path)
			}
		}
	})

	t.Run("narrow-arrow-and-host-onselect-preserve-version", func(t *testing.T) {
		data := sampleArtifactsData()
		state := &threadpanel.ArtifactsState{
			SelectedID:       "doc-1",
			SelectedVersions: map[string]string{"doc-1": "1"},
		}
		versionEvents := 0
		var opts threadpanel.ArtifactsOptions
		opts = threadpanel.ArtifactsOptions{
			Width: 360,
			OnSelectVersion: func(string, string) {
				versionEvents++
			},
			OnSelect: func(id string) {
				if id == "doc-1" {
					if state.SelectedVersions == nil {
						state.SelectedVersions = map[string]string{}
					}
					state.SelectedVersions[id] = "1"
				}
			},
		}
		tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 360, 680, "en")

		// Moving selection in narrow list (before entering preview) must not clear doc-1's version.
		state.List.Focus()
		tt.Frame()
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if state.DetailOpen || state.SelectedID == "doc-1" {
			t.Fatalf("narrow ArrowDown unexpected state: detail=%v id=%q", state.DetailOpen, state.SelectedID)
		}
		if got := state.SelectedVersions["doc-1"]; got != "1" {
			t.Fatalf("narrow list arrow move cleared doc-1 version: got %q, want 1", got)
		}

		// Host writes v1 in OnSelect during narrow single-click entry: preview must keep v1.
		delete(state.SelectedVersions, "doc-1")
		titleBtn, ok := tt.AccessByRole(ui.RoleButton, "Verification report")
		if !ok {
			t.Fatal("missing Verification report title button")
		}
		tt.ClickAt(titleBtn.Bounds.Center())
		tt.Frame()
		if !state.DetailOpen || !tt.HasText("Draft Report") || !tt.HasText("Viewing v1 of 2") {
			t.Fatalf("host OnSelect v1 was overwritten on narrow entry: detail=%v texts=%v", state.DetailOpen, tt.Texts())
		}
		if versionEvents != 0 {
			t.Fatalf("automatic version clear triggered OnSelectVersion %d times", versionEvents)
		}
	})

	t.Run("wide", func(t *testing.T) {
		data := sampleArtifactsData()
		state := &threadpanel.ArtifactsState{SelectedID: "doc-1"}
		versionEvents := 0
		opts := threadpanel.ArtifactsOptions{
			Width: 760,
			OnSelectVersion: func(string, string) {
				versionEvents++
			},
		}
		tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 760, 680, "en")

		// Switch doc-1 to v1 in preview, verify copy follows v1.
		trigger, ok := tt.AccessNamed("Version")
		if !ok {
			t.Fatal("missing Version trigger")
		}
		tt.ClickAt(trigger.Bounds.Center())
		tt.Frame()
		if err := tt.Click("v1"); err != nil {
			t.Fatalf("select v1: %v", err)
		}
		tt.Frame()
		if !tt.HasText("Draft Report") {
			t.Fatal("expected v1 content")
		}
		if err := tt.Click("Copy path"); err != nil {
			t.Fatalf("copy v1 path: %v", err)
		}
		if tt.Clipboard() != "docs/verification-v1.md" {
			t.Fatalf("wide v1 copy = %q, want docs/verification-v1.md", tt.Clipboard())
		}

		// Re-clicking or re-activating the same item in wide mode must keep v1.
		if err := tt.Click("Verification report"); err != nil {
			t.Fatalf("reclick Verification report: %v", err)
		}
		tt.Frame()
		if !tt.HasText("Draft Report") || !tt.HasText("Viewing v1 of 2") {
			t.Fatalf("wide same-item reclick dropped v1: texts=%v", tt.Texts())
		}
		state.List.Focus()
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !tt.HasText("Draft Report") || !tt.HasText("Viewing v1 of 2") {
			t.Fatalf("wide same-item Enter dropped v1: texts=%v", tt.Texts())
		}

		// Select another item and return to doc-1 -> leaving doc-1 cleared its version without firing OnSelectVersion.
		beforeEvents := versionEvents
		if err := tt.Click("Metrics snapshot"); err != nil {
			t.Fatalf("select Metrics snapshot: %v", err)
		}
		tt.Frame()
		if _, exists := state.SelectedVersions["doc-1"]; exists {
			t.Fatal("leaving doc-1 in wide mode did not clear doc-1 version")
		}
		if versionEvents != beforeEvents {
			t.Fatalf("leaving preview fired OnSelectVersion: before=%d after=%d", beforeEvents, versionEvents)
		}
		if err := tt.Click("Verification report"); err != nil {
			t.Fatalf("reselect Verification report: %v", err)
		}
		tt.Frame()
		if !tt.HasText("Final Report") || tt.HasText("Viewing v1 of 2") {
			t.Fatalf("wide reselect did not open latest v2: texts=%v", tt.Texts())
		}
		if err := tt.Click("Copy path"); err != nil {
			t.Fatalf("copy reselected v2 path: %v", err)
		}
		if tt.Clipboard() != "docs/verification-v2.md" {
			t.Fatalf("wide reselected copy = %q, want docs/verification-v2.md", tt.Clipboard())
		}

		// Sibling jump clears the left artifact's version while preserving any pre-set target version.
		state.SelectedVersions["doc-1"] = "1"
		data.Items[0].Revisions = append(data.Items[0].Revisions, threadpanel.ArtifactRevision{
			ID: "2", Path: "reports/metrics-v2.json", SizeLabel: "5 KB",
			UpdatedAt: data.Now.Add(-5 * time.Minute), Language: "json", Content: "{\"v\":2}\n",
		})
		state.SelectedVersions["data-1"] = "1"
		state.Refresh()
		tt.Frame()
		if err := tt.Click("Metrics snapshot"); err != nil {
			t.Fatalf("click sibling or list Metrics snapshot: %v", err)
		}
		tt.Frame()
		if _, exists := state.SelectedVersions["doc-1"]; exists {
			t.Fatal("switching away did not clear doc-1")
		}
		if got := state.SelectedVersions["data-1"]; got != "1" {
			t.Fatalf("target data-1 version was cleared on entry: got %q, want 1", got)
		}
	})
}

