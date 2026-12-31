package threadpanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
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
		row, ok := tt.AccessByRole(ui.RoleListItem, "Verification report")
		if !ok {
			t.Fatal("missing Verification report row")
		}
		tt.ClickAt(ui.Point{X: row.Bounds.X + 4, Y: row.Bounds.Center().Y})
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

func TestArtifactsPanelRestoreLatestFocusHandoff(t *testing.T) {
	t.Run("narrow-handoff-to-back", func(t *testing.T) {
		for _, via := range []string{"enter", "space", "click"} {
			t.Run(via, func(t *testing.T) {
				data := sampleArtifactsData()
				state := &threadpanel.ArtifactsState{
					SelectedID:       "doc-1",
					DetailOpen:       true,
					SelectedVersions: map[string]string{"doc-1": "1"},
				}
				opts := threadpanel.ArtifactsOptions{Width: 360}
				tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 360, 680, "en")

				if !tt.HasText("Viewing v1 of 2") {
					t.Fatal("missing older version banner")
				}
				switch via {
				case "enter":
					if err := tt.Focus("Latest"); err != nil {
						t.Fatalf("focus Latest: %v", err)
					}
					tt.KeyPress(0, ui.KeyEnter)
					tt.Frame()
					tt.Frame()
					if !tt.Focused("Back") {
						t.Fatal("focus did not hand off to Back button after Enter on Latest")
					}
					// Inherited Enter repeat must not immediately trigger Back.
					tt.KeyRepeat(0, ui.KeyEnter)
					tt.KeyRelease(0, ui.KeyEnter)
					tt.Frame()
					if !state.DetailOpen {
						t.Fatal("inherited Enter repeat triggered Back")
					}
					// Fresh Enter on Back returns to the list normally.
					tt.Key(0, ui.KeyEnter)
					tt.Frame()
					if state.DetailOpen {
						t.Fatal("fresh Enter on Back did not return to list")
					}
				case "space":
					if err := tt.Focus("Latest"); err != nil {
						t.Fatalf("focus Latest: %v", err)
					}
					tt.Key(0, ui.KeySpace)
					tt.Frame()
					tt.Frame()
					if !tt.Focused("Back") {
						t.Fatal("focus did not hand off to Back button after Space on Latest")
					}
				case "click":
					if err := tt.Click("Latest"); err != nil {
						t.Fatalf("click Latest: %v", err)
					}
					tt.Frame()
					tt.Frame()
					if !tt.Focused("Back") {
						t.Fatal("focus did not hand off to Back button after clicking Latest")
					}
				}
			})
		}
	})

	t.Run("wide-handoff-to-list-row", func(t *testing.T) {
		for _, via := range []string{"enter", "click"} {
			t.Run(via, func(t *testing.T) {
				data := sampleArtifactsData()
				// Place doc-1 second in newest-first order to prove focus returns to the current row, not row 0.
				data.Items[0].Revisions[0].UpdatedAt = data.Now.Add(-5 * time.Minute)
				state := &threadpanel.ArtifactsState{
					SelectedID:       "doc-1",
					SelectedVersions: map[string]string{"doc-1": "1"},
				}
				opts := threadpanel.ArtifactsOptions{
					Width:             760,
					OnOpenInWorkspace: func(string, string) {},
				}
				tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 760, 680, "en")

				if via == "enter" {
					if err := tt.Focus("Latest"); err != nil {
						t.Fatalf("focus Latest: %v", err)
					}
					tt.Key(0, ui.KeyEnter)
				} else {
					if err := tt.Click("Latest"); err != nil {
						t.Fatalf("click Latest: %v", err)
					}
				}
				tt.Frame()
				tt.Frame()

				if tt.Focused("Copy path") || tt.Focused("Open in main tab") {
					t.Fatal("wide handoff landed on Copy or Open header button")
				}
				listFocused := false
				for _, a := range tt.AccessAll() {
					if a.Focused && (a.Role == ui.RoleList || a.Role == ui.RoleListItem) {
						listFocused = true
						break
					}
				}
				if !listFocused {
					t.Fatal("wide handoff did not return focus to the artifacts list")
				}
				// Arrow down from the restored current row (doc-1 at index 1) moves to img-1 (index 2).
				tt.Key(0, ui.KeyDown)
				tt.Frame()
				if state.SelectedID != "img-1" {
					t.Fatalf("ArrowDown after wide handoff selected %q, want img-1", state.SelectedID)
				}
			})
		}
	})

	t.Run("unfocused-banner-does-not-steal-focus", func(t *testing.T) {
		data := sampleArtifactsData()
		state := &threadpanel.ArtifactsState{
			SelectedID:       "doc-1",
			SelectedVersions: map[string]string{"doc-1": "1"},
		}
		opts := threadpanel.ArtifactsOptions{Width: 760}
		tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 760, 680, "en")

		if err := tt.Focus("Filter artifacts…"); err != nil {
			t.Fatalf("focus search: %v", err)
		}
		state.SelectedVersions["doc-1"] = "2"
		state.Refresh()
		tt.Frame()
		tt.Frame()
		if !tt.Focused("Filter artifacts…") {
			t.Fatal("programmatic version reset stole focus from search input")
		}
	})

	t.Run("wide-hide-and-remount-does-not-steal-focus", func(t *testing.T) {
		data := sampleArtifactsData()
		state := &threadpanel.ArtifactsState{
			SelectedID:       "doc-1",
			SelectedVersions: map[string]string{"doc-1": "1"},
		}
		shown := ui.NewSignal(true)
		dataSig := ui.NewSignal(&data)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tt := panelTester(t, func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(760), style.Height(720)).Children(func() {
				ui.ButtonBase().Label("Outside").Style(style.Width(100), style.Height(30))
				ui.Show(shown.Get, func() {
					threadpanel.ArtifactsPanel(state, dataSig, threadpanel.ArtifactsOptions{
						Width: 760,
						OnSelectVersion: func(string, string) {
							shown.Set(false)
						},
					})
				})
			})
		}, 760, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Focus("Latest"); err != nil {
			t.Fatalf("focus Latest: %v", err)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()
		if err := tt.Focus("Outside"); err != nil {
			t.Fatalf("focus Outside: %v", err)
		}
		tt.Frame()
		shown.Set(true)
		tt.Frame()
		tt.Frame()
		if !tt.Focused("Outside") {
			t.Fatal("remounting wide ArtifactsPanel stole focus from Outside button")
		}
	})

	t.Run("title-refresh-keeps-focus-on-latest", func(t *testing.T) {
		data := sampleArtifactsData()
		state := &threadpanel.ArtifactsState{
			SelectedID:       "doc-1",
			SelectedVersions: map[string]string{"doc-1": "1"},
		}
		dataSig := ui.NewSignal(&data)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tt := panelTester(t, func() {
			theme.AdoptAppearance(app)
			threadpanel.ArtifactsPanel(state, dataSig, threadpanel.ArtifactsOptions{Width: 760})
		}, 760, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Focus("Latest"); err != nil {
			t.Fatalf("focus Latest: %v", err)
		}
		tt.Frame()
		updated := data
		updated.Items = append([]threadpanel.Artifact(nil), data.Items...)
		updated.Items[1].Title = "Verification report (refreshed)"
		dataSig.Set(&updated)
		state.Refresh()
		tt.Frame()
		tt.Frame()
		if !tt.Focused("Latest") {
			t.Fatal("title-only refresh moved focus away from still-valid Latest button")
		}
	})
}

func TestArtifactsPanelNarrowSingleClickActivation(t *testing.T) {
	t.Run("narrow-row-click-opens-detail", func(t *testing.T) {
		data := sampleArtifactsData()
		state := &threadpanel.ArtifactsState{}
		var selected []string
		opts := threadpanel.ArtifactsOptions{
			Width:    360,
			OnSelect: func(id string) { selected = append(selected, id) },
		}
		tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 360, 680, "en")

		row, ok := tt.AccessByRole(ui.RoleListItem, "Verification report")
		if !ok {
			t.Fatal("missing Verification report row")
		}
		// Click near the row leading edge (outside the title button) -> must open detail on a single click.
		tt.ClickAt(ui.Point{X: row.Bounds.X + 4, Y: row.Bounds.Center().Y})
		tt.Frame()
		if !state.DetailOpen || state.SelectedID != "doc-1" {
			t.Fatalf("narrow single click outside title did not open detail: detail=%v id=%q", state.DetailOpen, state.SelectedID)
		}
		if len(selected) != 1 || selected[0] != "doc-1" {
			t.Fatalf("OnSelect = %v, want [doc-1]", selected)
		}

		// Return to list; clicking embedded Copy button must copy without opening detail.
		if err := tt.Click("Back"); err != nil {
			t.Fatalf("click Back: %v", err)
		}
		tt.Frame()
		row, ok = tt.AccessByRole(ui.RoleListItem, "Metrics snapshot")
		if !ok {
			t.Fatal("missing Metrics snapshot row")
		}
		tt.MoveTo(row.Bounds.Center())
		tt.Frame()
		copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy path: Metrics snapshot")
		if !ok {
			t.Fatal("missing embedded Copy button")
		}
		tt.ClickAt(copyBtn.Bounds.Center())
		tt.Frame()
		if state.DetailOpen {
			t.Fatal("clicking embedded Copy button unexpectedly opened detail")
		}
		if tt.Clipboard() != "reports/metrics.json" {
			t.Fatalf("clipboard = %q, want reports/metrics.json", tt.Clipboard())
		}

		// Positive keyboard navigation: ArrowDown only selects; Enter opens detail.
		state.List.Focus()
		tt.Frame()
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if state.DetailOpen {
			t.Fatal("narrow ArrowDown opened detail")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !state.DetailOpen {
			t.Fatal("narrow Enter did not open detail")
		}

		// Positive double-click: double-clicking a narrow row still opens its preview once cleanly.
		if err := tt.Click("Back"); err != nil {
			t.Fatalf("second Back: %v", err)
		}
		tt.Frame()
		docRow, ok := tt.AccessByRole(ui.RoleListItem, "Verification report")
		if !ok {
			t.Fatal("missing Verification report row before double-click")
		}
		p := ui.Point{X: docRow.Bounds.X + 4, Y: docRow.Bounds.Center().Y}
		tt.ClickAt(p)
		tt.ClickCount(p, 2)
		tt.Frame()
		if !state.DetailOpen || state.SelectedID != "doc-1" || !tt.HasText("Final Report") {
			t.Fatalf("narrow double-click failed: detail=%v id=%q", state.DetailOpen, state.SelectedID)
		}
	})

	t.Run("wide-single-click-and-arrow-follow", func(t *testing.T) {
		data := sampleArtifactsData()
		state := &threadpanel.ArtifactsState{}
		opts := threadpanel.ArtifactsOptions{Width: 760}
		tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 760, 680, "en")

		row, ok := tt.AccessByRole(ui.RoleListItem, "Verification report")
		if !ok {
			t.Fatal("missing Verification report row")
		}
		tt.ClickAt(ui.Point{X: row.Bounds.X + 4, Y: row.Bounds.Center().Y})
		tt.Frame()
		if state.SelectedID != "doc-1" || state.DetailOpen || !tt.HasText("Final Report") {
			t.Fatalf("wide click failed: id=%q detail=%v", state.SelectedID, state.DetailOpen)
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if state.SelectedID != "data-1" || !tt.HasText("metrics.json") {
			t.Fatalf("wide ArrowDown did not follow preview: id=%q", state.SelectedID)
		}
		tt.KeyRepeat(0, ui.KeyDown)
		tt.Frame()
		if state.SelectedID != "img-1" {
			t.Fatalf("wide held ArrowDown did not advance: id=%q", state.SelectedID)
		}
	})
}

func TestArtifactsPanelNoMatchCopyDistinctFromEmpty(t *testing.T) {
	data := sampleArtifactsData()
	state := &threadpanel.ArtifactsState{}
	opts := threadpanel.ArtifactsOptions{Width: 360}
	tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 360, 680, "en")

	// Unmatched search query shows "No matching artifacts" rather than "No artifacts yet".
	if err := tt.Focus("Filter artifacts…"); err != nil {
		t.Fatalf("focus search: %v", err)
	}
	tt.Type("no-match-query")
	tt.Frame()
	if !tt.HasText("No matching artifacts") || tt.HasText("No artifacts yet") {
		t.Fatalf("en unmatched search copy wrong: texts=%v", tt.Texts())
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("未找到匹配的产物") || tt.HasText("暂无产物") {
		t.Fatalf("zh-Hans unmatched search copy wrong: texts=%v", tt.Texts())
	}

	// Clearing search restores the list normally.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !tt.HasText("Verification report") {
		t.Fatalf("clearing search did not restore artifacts: texts=%v", tt.Texts())
	}

	// Truly empty dataset still uses the empty-panel copy.
	emptyData := threadpanel.ArtifactsData{}
	emptyState := &threadpanel.ArtifactsState{}
	ett := newArtifactsTester(t, emptyState, &emptyData, &opts, theme.AppearanceDark, 360, 680, "en")
	if !ett.HasText("No artifacts yet") {
		t.Fatalf("empty dataset missing No artifacts yet: texts=%v", ett.Texts())
	}
	ett.SetLocale("zh-Hans")
	ett.Frame()
	if !ett.HasText("暂无产物") {
		t.Fatalf("zh-Hans empty dataset missing 暂无产物: texts=%v", ett.Texts())
	}
}

func TestArtifactsWideEnterFollowsArrowSelection(t *testing.T) {
	data := sampleArtifactsData()
	state := &threadpanel.ArtifactsState{}
	opts := threadpanel.ArtifactsOptions{Width: 760}
	tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceDark, 760, 680, "en")
	row, ok := tt.AccessByRole(ui.RoleListItem, "Verification report")
	if !ok {
		t.Fatal("missing artifact row")
	}
	// Click the title near the leading icon, not the blank part of the row.
	tt.ClickAt(ui.Point{X: row.Bounds.X + 44, Y: row.Bounds.Center().Y})
	tt.Frame()
	if state.SelectedID != "doc-1" {
		t.Fatalf("title selected %q", state.SelectedID)
	}
	tt.Key(0, ui.KeyDown)
	next := state.SelectedID
	if next == "" || next == "doc-1" {
		t.Fatalf("Down selected %q", next)
	}
	tt.Key(0, ui.KeyEnter)
	if state.SelectedID != next {
		t.Fatalf("Enter changed selection from %q to %q", next, state.SelectedID)
	}
}

func TestNarrowTitleNavigationOpensSelectedDetail(t *testing.T) {
	check := func(t *testing.T, tt *ui.Tester, title string, selected, detail func() bool) {
		t.Helper()
		for range len(tt.AccessAll()) {
			tt.Key(0, ui.KeyTab)
			if b, ok := tt.AccessByRole(ui.RoleButton, title); ok && b.Focused {
				break
			}
		}
		if b, ok := tt.AccessByRole(ui.RoleButton, title); !ok || !b.Focused {
			t.Fatalf("Tab did not focus %q", title)
		}
		tt.Key(0, ui.KeyDown)
		if !selected() || detail() {
			t.Fatal("Down did not select the second row in the list")
		}
		tt.Key(0, ui.KeyEnter)
		if !detail() || !selected() {
			t.Fatal("Enter did not open the second row")
		}
	}
	t.Run("artifacts", func(t *testing.T) {
		state := &threadpanel.ArtifactsState{SelectedID: "doc-1"}
		data := sampleArtifactsData()
		tt := newArtifactsTester(t, state, &data, &threadpanel.ArtifactsOptions{Width: 360}, theme.AppearanceDark, 360, 680, "en")
		check(t, tt, "Verification report", func() bool { return state.SelectedID == "data-1" }, func() bool { return state.DetailOpen })
	})
	t.Run("commits", func(t *testing.T) {
		data := sampleGitData()
		state := &threadpanel.GitState{SelectedSHA: data.Commits[0].SHA}
		tt := newGitPanelTester(t, theme.AppearanceDark, "en", 360, 680, func() {
			threadpanel.GitPanel(state, ui.NewSignal(&data), threadpanel.GitOptions{Width: 360})
		})
		check(t, tt, data.Commits[0].Subject, func() bool { return state.SelectedSHA == data.Commits[1].SHA }, func() bool { return state.DetailOpen })
	})
}
