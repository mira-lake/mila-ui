package threadpanel_test

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestAllPrefsZeroValueMarshalsToEmptyJSONObject(t *testing.T) {
	cases := []struct {
		name string
		val  any
	}{
		{"CompanionPrefs", threadpanel.CompanionPrefs{}},
		{"FilesEditorPrefs", threadpanel.FilesEditorPrefs{}},
		{"FilesPrefs", threadpanel.FilesPrefs{}},
		{"ChangesPrefs", threadpanel.ChangesPrefs{}},
		{"CollaborationPrefs", threadpanel.CollaborationPrefs{}},
	}
	for _, tc := range cases {
		raw, err := json.Marshal(tc.val)
		if err != nil {
			t.Fatalf("marshal zero %s: %v", tc.name, err)
		}
		if string(raw) != "{}" {
			t.Fatalf("zero %s marshaled to %s, want {}", tc.name, raw)
		}
	}

	var comp threadpanel.CompanionPrefs
	if !comp.IsUserOpen() || !comp.IsVisible("any") {
		t.Fatal("zero CompanionPrefs must default open and visible")
	}
	var nilComp *threadpanel.CompanionPrefs
	if !nilComp.IsUserOpen() || !nilComp.IsVisible("any") {
		t.Fatal("nil CompanionPrefs must default open and visible")
	}

	var ed threadpanel.FilesEditorPrefs
	if !ed.SoftWrap() || !ed.LineNumbers() || !ed.IndentGuides() || ed.ShowWhitespace || ed.TabSize != 0 {
		t.Fatalf("unexpected zero FilesEditorPrefs helpers: %+v", ed)
	}
	var fp threadpanel.FilesPrefs
	if !fp.TreeOpen() || !fp.PreviewMode() || fp.EffectiveTreePosition() != threadpanel.FilesTreeRight {
		t.Fatalf("unexpected zero FilesPrefs helpers: %+v", fp)
	}
	var cp threadpanel.ChangesPrefs
	if !cp.SeparateNoiseFiles() || cp.EffectiveSplitMode() != threadpanel.DiffSplitUnified || cp.EffectiveIndexPosition() != threadpanel.FilesTreeRight {
		t.Fatalf("unexpected zero ChangesPrefs helpers: %+v", cp)
	}
	var collab threadpanel.CollaborationPrefs
	if collab.EffectiveFilter() != threadpanel.CollabFilterActive || collab.ShowRuntimeTags {
		t.Fatalf("unexpected zero CollaborationPrefs helpers: %+v", collab)
	}
}

func TestAllPrefsJSONRoundTripAndHumanReadableEnums(t *testing.T) {
	t.Run("CompanionPrefs", func(t *testing.T) {
		cards := []threadpanel.CompanionCard{
			{ID: "env", Title: "Environment"},
			{ID: "collab", Title: "Collaboration"},
			{ID: "plan", Title: "Plan", DefaultHidden: true},
		}
		var saved threadpanel.CompanionPrefs
		saved.Normalize(cards)
		saved.SetUserOpen(false)
		saved.GlobalDisabled = true
		saved.Order = []string{"plan", "collab", "env"}
		saved.SetVisible("plan", true)
		saved.SetVisible("env", false)

		cloned := saved.Clone()
		cloned.Order[0] = "mutated"
		cloned.Hidden["env"] = false
		if saved.Order[0] != "plan" || saved.IsVisible("env") {
			t.Fatal("CompanionPrefs.Clone must deep-clone Order and Hidden")
		}

		raw, err := json.Marshal(saved)
		if err != nil {
			t.Fatalf("marshal CompanionPrefs: %v", err)
		}
		var restored threadpanel.CompanionPrefs
		if err := json.Unmarshal(raw, &restored); err != nil {
			t.Fatalf("unmarshal CompanionPrefs: %v", err)
		}
		// Include a brand-new DefaultHidden card after restore to verify discovery without an unexported seen map.
		cardsWithNew := append(slices.Clone(cards), threadpanel.CompanionCard{
			ID:            "metrics",
			Title:         "Metrics",
			DefaultHidden: true,
		})
		restored.Normalize(cardsWithNew)

		if restored.IsUserOpen() || !restored.UserClosed {
			t.Fatal("restored CompanionPrefs lost UserClosed=true")
		}
		if !restored.GlobalDisabled {
			t.Fatal("restored CompanionPrefs lost GlobalDisabled=true")
		}
		if !slices.Equal(restored.Order, []string{"plan", "collab", "env", "metrics"}) {
			t.Fatalf("restored order = %v, want [plan collab env metrics]", restored.Order)
		}
		if !restored.IsVisible("plan") || restored.IsVisible("env") || !restored.IsVisible("collab") || restored.IsVisible("metrics") {
			t.Fatalf("restored visibility mismatch: plan=%v env=%v collab=%v metrics=%v",
				restored.IsVisible("plan"), restored.IsVisible("env"), restored.IsVisible("collab"), restored.IsVisible("metrics"))
		}
	})

	t.Run("FilesPrefs", func(t *testing.T) {
		saved := threadpanel.FilesPrefs{
			TreeClosed:        true,
			TreeWidth:         288,
			TreePosition:      threadpanel.FilesTreeLeft,
			AutoSave:          true,
			FilterChangedOnly: true,
			DisablePreview:    true,
			Editor: threadpanel.FilesEditorPrefs{
				ShowWhitespace: true,
				TabSize:        4,
			},
		}
		saved.Editor.SetSoftWrap(false)
		saved.Editor.SetLineNumbers(false)
		saved.Editor.SetIndentGuides(false)

		raw, err := json.Marshal(saved)
		if err != nil {
			t.Fatalf("marshal FilesPrefs: %v", err)
		}
		if !strings.Contains(string(raw), `"tree_position":"left"`) {
			t.Fatalf("expected human-readable tree_position enum in JSON: %s", raw)
		}
		var restored threadpanel.FilesPrefs
		if err := json.Unmarshal(raw, &restored); err != nil {
			t.Fatalf("unmarshal FilesPrefs: %v", err)
		}
		if restored != saved || restored.Clone() != saved {
			t.Fatalf("FilesPrefs round-trip mismatch:\n got: %+v\nwant: %+v", restored, saved)
		}
		if restored.TreeOpen() || restored.PreviewMode() || restored.EffectiveTreePosition() != threadpanel.FilesTreeLeft {
			t.Fatalf("unexpected restored FilesPrefs helper values: %+v", restored)
		}
		if restored.Editor.SoftWrap() || restored.Editor.LineNumbers() || restored.Editor.IndentGuides() {
			t.Fatalf("unexpected restored FilesEditorPrefs helper values: %+v", restored.Editor)
		}
	})

	t.Run("ChangesPrefs", func(t *testing.T) {
		saved := threadpanel.ChangesPrefs{
			ListMode:             true,
			HideTests:            true,
			DisableNoiseGrouping: true,
			IgnoreWhitespace:     true,
			WrapLines:            true,
			SplitMode:            threadpanel.DiffSplitSideBySide,
			IndexClosed:          true,
			IndexWidth:           264,
			IndexPosition:        threadpanel.FilesTreeLeft,
		}
		raw, err := json.Marshal(saved)
		if err != nil {
			t.Fatalf("marshal ChangesPrefs: %v", err)
		}
		if !strings.Contains(string(raw), `"split_mode":"split"`) || !strings.Contains(string(raw), `"index_position":"left"`) {
			t.Fatalf("expected human-readable enums in ChangesPrefs JSON: %s", raw)
		}
		var restored threadpanel.ChangesPrefs
		if err := json.Unmarshal(raw, &restored); err != nil {
			t.Fatalf("unmarshal ChangesPrefs: %v", err)
		}
		if restored != saved || restored.Clone() != saved {
			t.Fatalf("ChangesPrefs round-trip mismatch:\n got: %+v\nwant: %+v", restored, saved)
		}
		if restored.SeparateNoiseFiles() || restored.EffectiveSplitMode() != threadpanel.DiffSplitSideBySide || restored.EffectiveIndexPosition() != threadpanel.FilesTreeLeft {
			t.Fatalf("unexpected restored ChangesPrefs helper values: %+v", restored)
		}
	})

	t.Run("CollaborationPrefs", func(t *testing.T) {
		saved := threadpanel.CollaborationPrefs{
			Filter:          threadpanel.CollabFilterAll,
			ShowRuntimeTags: true,
		}
		raw, err := json.Marshal(saved)
		if err != nil {
			t.Fatalf("marshal CollaborationPrefs: %v", err)
		}
		if !strings.Contains(string(raw), `"filter":"all"`) || !strings.Contains(string(raw), `"show_runtime_tags":true`) {
			t.Fatalf("expected human-readable enum in CollaborationPrefs JSON: %s", raw)
		}
		var restored threadpanel.CollaborationPrefs
		if err := json.Unmarshal(raw, &restored); err != nil {
			t.Fatalf("unmarshal CollaborationPrefs: %v", err)
		}
		if restored != saved || restored.Clone() != saved {
			t.Fatalf("CollaborationPrefs round-trip mismatch:\n got: %+v\nwant: %+v", restored, saved)
		}
	})
}

func TestCompanionPrefsOnPrefsChangeDeliversClonedSnapshots(t *testing.T) {
	var state threadpanel.CompanionState
	var prefs threadpanel.CompanionPrefs
	envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(false)
	var history []threadpanel.CompanionPrefs

	tt := panelTester(t, func() {
		cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Box().Key("host").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
				Prefs: &prefs,
				Cards: cards,
				OnPrefsChange: func(next threadpanel.CompanionPrefs) {
					history = append(history, next)
					// Mutate the callback copy to verify isolation from live prefs.
					if len(next.Order) > 0 {
						next.Order[0] = "tampered"
					}
					if next.Hidden != nil {
						next.Hidden["tampered"] = true
					}
				},
			}).Key("comp")
		})
	}, 960, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	if len(history) != 0 {
		t.Fatalf("initial render must not fire OnPrefsChange, got %d", len(history))
	}

	// Collapse via anchor button.
	if err := tt.Click("Collapse companion panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(history) != 1 || !history[0].UserClosed {
		t.Fatalf("expected 1 OnPrefsChange with UserClosed=true, got %+v", history)
	}
	if len(prefs.Order) == 0 || prefs.Order[0] == "tampered" {
		t.Fatalf("mutating callback snapshot corrupted live CompanionPrefs.Order: %v", prefs.Order)
	}

	// Expand via anchor button.
	if err := tt.Click("Expand companion panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(history) != 2 || history[1].UserClosed {
		t.Fatalf("expected 2nd OnPrefsChange with UserClosed=false, got %+v", history)
	}

	// Open config popover, hide Environment, and enable GlobalDisabled.
	if err := tt.RightClick("Collapse companion panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	envSw, ok := tt.AccessByRole(ui.RoleSwitch, "Environment")
	if !ok {
		t.Fatal("missing Environment switch")
	}
	tt.ClickAt(ui.Point{X: envSw.Bounds.X + envSw.Bounds.W/2, Y: envSw.Bounds.Y + envSw.Bounds.H/2})
	tt.Frame()
	if len(history) != 3 || !history[2].Hidden["env"] {
		t.Fatalf("expected 3rd OnPrefsChange hiding env, got %+v", history)
	}
	if prefs.Hidden["tampered"] {
		t.Fatal("mutating callback snapshot corrupted live CompanionPrefs.Hidden")
	}

	globalSw, ok := tt.AccessByRole(ui.RoleSwitch, "Disable docked panel globally")
	if !ok {
		t.Fatal("missing global disable switch")
	}
	tt.ClickAt(ui.Point{X: globalSw.Bounds.X + globalSw.Bounds.W/2, Y: globalSw.Bounds.Y + globalSw.Bounds.H/2})
	tt.Frame()
	if len(history) != 4 || !history[3].GlobalDisabled {
		t.Fatalf("expected 4th OnPrefsChange with GlobalDisabled=true, got %+v", history)
	}
}

func TestFilesPrefsOnPrefsChangeAndDragCommitOnce(t *testing.T) {
	svgImg, err := ui.ParseSVG([]byte(testSampleSVG))
	if err != nil {
		t.Fatalf("parse SVG: %v", err)
	}
	state := &threadpanel.FilesState{}
	defer state.Close()
	var prefs threadpanel.FilesPrefs
	var events []threadpanel.FilesPrefs

	data := threadpanel.FilesData{
		Tree: sampleFilesTree(),
		Document: &threadpanel.FileDocument{
			Path:     "assets/diagram.svg",
			Revision: "r1",
			Content:  testSampleSVG,
			Image:    svgImg,
		},
	}
	opts := threadpanel.FilesOptions{
		Prefs:         &prefs,
		OnPrefsChange: func(next threadpanel.FilesPrefs) { events = append(events, next) },
		OnSave:        func(string, string) {},
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 560, "en")

	if len(events) != 0 {
		t.Fatalf("initial render must not fire OnPrefsChange, got %d", len(events))
	}

	// Multi-step splitter drag: 0 OnPrefsChange during live drag, EXACTLY 1 on release.
	splitter, ok := tt.AccessByRole(ui.RoleSplitter, "File tree divider")
	if !ok {
		t.Fatal("missing File tree divider")
	}
	sx := splitter.Bounds.X + splitter.Bounds.W/2
	sy := splitter.Bounds.Y + 180
	tt.Press(ui.Point{X: sx, Y: sy}, 0)
	tt.Frame()
	for _, dx := range []float32{-20, -40, -60} {
		tt.MoveTo(ui.Point{X: sx + dx, Y: sy})
		tt.Frame()
		if len(events) != 0 {
			t.Fatalf("OnPrefsChange must NOT fire mid-drag (dx=%.0f), got %d calls", dx, len(events))
		}
	}
	if math.Abs(float64(prefs.TreeWidth-280)) > 2 {
		t.Fatalf("live TreeWidth during drag = %.1f, want ~280", prefs.TreeWidth)
	}
	tt.Release(ui.Point{X: sx - 60, Y: sy})
	tt.Frame()
	if len(events) != 1 || math.Abs(float64(events[0].TreeWidth-280)) > 2 {
		t.Fatalf("expected exactly 1 OnPrefsChange on drag release (~280), got %+v", events)
	}

	// Double-click splitter resets to 220 and fires OnPrefsChange ONCE.
	splitter, _ = tt.AccessByRole(ui.RoleSplitter, "File tree divider")
	sx = splitter.Bounds.X + splitter.Bounds.W/2
	tt.ClickCount(ui.Point{X: sx, Y: sy}, 1)
	tt.ClickCount(ui.Point{X: sx, Y: sy}, 2)
	tt.Frame()
	if len(events) != 2 || math.Abs(float64(events[1].TreeWidth-220)) > 0.5 {
		t.Fatalf("expected 1 OnPrefsChange on double-click reset (220), got %+v", events)
	}

	// Keyboard arrow on focused splitter commits once.
	splitter, ok = tt.AccessByRole(ui.RoleSplitter, "File tree divider")
	if !ok {
		t.Fatal("missing File tree divider after reset")
	}
	sx = splitter.Bounds.X + splitter.Bounds.W/2
	tt.ClickAt(ui.Point{X: sx, Y: sy})
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if len(events) != 3 || events[2].TreeWidth <= 220 {
		t.Fatalf("expected 1 OnPrefsChange on splitter keyboard arrow, got %+v", events)
	}

	// FilterChangedOnly toggle fires OnPrefsChange.
	if err := tt.Click("Changed (2)"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(events) != 4 || !events[3].FilterChangedOnly {
		t.Fatalf("expected FilterChangedOnly=true event, got %+v", events)
	}

	// Preview -> Source toggle fires OnPrefsChange.
	if err := tt.Click("Source"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(events) != 5 || !events[4].DisablePreview {
		t.Fatalf("expected DisablePreview=true event, got %+v", events)
	}

	// Options menu toggles: AutoSave, Word wrap, Tree position Left, Tab size 4.
	openMenu := func() {
		if err := tt.Click("File view options"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	openMenu()
	if err := tt.Click("Auto save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(events) != 6 || !events[5].AutoSave {
		t.Fatalf("expected AutoSave=true event, got %+v", events)
	}
	if err := tt.Click("Word wrap"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(events) != 7 || !events[6].Editor.DisableSoftWrap {
		t.Fatalf("expected DisableSoftWrap=true event, got %+v", events)
	}
	if err := tt.Click("File tree position"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Left"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(events) != 8 || events[7].TreePosition != threadpanel.FilesTreeLeft {
		t.Fatalf("expected TreePosition=left event, got %+v", events)
	}

	// Wide tree toggle OFF fires OnPrefsChange; narrow tree swap does NOT fire OnPrefsChange.
	if err := tt.Click("Show or hide file tree"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(events) != 9 || !events[8].TreeClosed {
		t.Fatalf("expected TreeClosed=true event on wide toggle, got %+v", events)
	}
	tt.Resize(360, 560)
	tt.Frame()
	if err := tt.Click("Show or hide file tree"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(events) != 9 || !prefs.TreeClosed {
		t.Fatalf("narrow tree swap must not fire OnPrefsChange or clobber TreeClosed, events=%d closed=%v", len(events), prefs.TreeClosed)
	}

	// Standalone FileView sharing the same *FilesPrefs observes and updates prefs cleanly.
	var fvState threadpanel.FileViewState
	defer fvState.Close()
	var fvEvents []threadpanel.FilesPrefs
	fvDoc := &threadpanel.FileDocument{
		Path:     "assets/diagram.svg",
		Revision: "r1",
		Content:  testSampleSVG,
		Image:    svgImg,
	}
	fvTT := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.FileView(&fvState, ui.NewSignal(fvDoc), threadpanel.FileViewOptions{
			Prefs:         &prefs,
			OnPrefsChange: func(next threadpanel.FilesPrefs) { fvEvents = append(fvEvents, next) },
			OnSave:        func(string, string) {},
		}).Key("fv-shared")
	}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	fvTT.SetLocale("en")
	fvTT.Frame()
	if fvState.Code.SoftWrap {
		t.Fatal("FileView must inherit DisableSoftWrap=true from shared FilesPrefs")
	}
	if err := fvTT.Click("Preview"); err != nil {
		t.Fatalf("toggle FileView back to Preview: %v", err)
	}
	fvTT.Frame()
	if len(fvEvents) != 1 || fvEvents[0].DisablePreview || prefs.DisablePreview {
		t.Fatalf("expected FileView Preview toggle to fire OnPrefsChange with DisablePreview=false, got %+v", fvEvents)
	}
}

func TestChangesPrefsOnPrefsChangeAndDragCommitOnce(t *testing.T) {
	data := sampleChangesData()
	state := &threadpanel.ChangesState{}
	var prefs threadpanel.ChangesPrefs
	var events []threadpanel.ChangesPrefs
	opts := threadpanel.ChangesOptions{
		Prefs:         &prefs,
		OnPrefsChange: func(next threadpanel.ChangesPrefs) { events = append(events, next) },
		Width:         880,
	}
	tt := newChangesTester(t, state, &data, &opts, 880, 640, theme.AppearanceDark, "en")

	if len(events) != 0 {
		t.Fatalf("initial render must not fire OnPrefsChange, got %d", len(events))
	}

	// Multi-step index splitter drag: 0 OnPrefsChange during drag, EXACTLY 1 on release.
	splitter, ok := tt.AccessByRole(ui.RoleSplitter, "File index divider")
	if !ok {
		t.Fatal("missing File index divider")
	}
	sx := splitter.Bounds.X + splitter.Bounds.W/2
	sy := splitter.Bounds.Y + 140
	tt.Press(ui.Point{X: sx, Y: sy}, 0)
	tt.Frame()
	for _, dx := range []float32{-20, -40, -60} {
		tt.MoveTo(ui.Point{X: sx + dx, Y: sy})
		tt.Frame()
		if len(events) != 0 {
			t.Fatalf("OnPrefsChange must NOT fire mid-drag (dx=%.0f), got %d calls", dx, len(events))
		}
	}
	if prefs.IndexWidth < 276 || prefs.IndexWidth > 284 {
		t.Fatalf("live IndexWidth during drag = %.1f, want ~280", prefs.IndexWidth)
	}
	tt.Release(ui.Point{X: sx - 60, Y: sy})
	tt.Frame()
	if len(events) != 1 || events[0].IndexWidth < 276 || events[0].IndexWidth > 284 {
		t.Fatalf("expected exactly 1 OnPrefsChange on drag release (~280), got %+v", events)
	}

	// Double-click resets IndexWidth to 220 and fires OnPrefsChange ONCE.
	splitter, _ = tt.AccessByRole(ui.RoleSplitter, "File index divider")
	sx = splitter.Bounds.X + splitter.Bounds.W/2
	tt.ClickCount(ui.Point{X: sx, Y: sy}, 1)
	tt.ClickCount(ui.Point{X: sx, Y: sy}, 2)
	tt.Frame()
	if len(events) != 2 || events[1].IndexWidth < 219 || events[1].IndexWidth > 221 {
		t.Fatalf("expected 1 OnPrefsChange on double-click reset (220), got %+v", events)
	}

	// Toggle docked index closed and back open.
	clickCenter(t, tt, ui.RoleButton, "Toggle file list")
	if len(events) != 3 || !events[2].IndexClosed {
		t.Fatalf("expected IndexClosed=true event, got %+v", events)
	}
	clickCenter(t, tt, ui.RoleButton, "Toggle file list")
	if len(events) != 4 || events[3].IndexClosed {
		t.Fatalf("expected IndexClosed=false event, got %+v", events)
	}

	// Toggle list mode via index header icon button.
	clickCenter(t, tt, ui.RoleButton, "List view")
	if len(events) != 5 || !events[4].ListMode {
		t.Fatalf("expected ListMode=true event, got %+v", events)
	}

	// Options menu toggles: Split, Ignore whitespace, Wrap lines, Hide tests, Separate noise, Index position Left.
	openOptionsMenu(t, tt)
	if err := tt.Click("Split"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(events) != 6 || events[5].SplitMode != threadpanel.DiffSplitSideBySide {
		t.Fatalf("expected SplitMode=split event, got %+v", events)
	}

	openOptionsMenu(t, tt)
	for _, label := range []string{"Ignore whitespace", "Wrap lines", "Hide tests", "Separate generated & lock files"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
		tt.Frame()
	}
	if len(events) != 10 {
		t.Fatalf("expected 10 events after 4 switch toggles, got %d: %+v", len(events), events)
	}
	last := events[9]
	if !last.IgnoreWhitespace || !last.WrapLines || !last.HideTests || !last.DisableNoiseGrouping {
		t.Fatalf("unexpected ChangesPrefs after switch toggles: %+v", last)
	}

	if err := tt.Click("Index position"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Left"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(events) != 11 || events[10].IndexPosition != threadpanel.FilesTreeLeft {
		t.Fatalf("expected IndexPosition=left event, got %+v", events)
	}
}

func TestCollaborationPrefsOnPrefsChangeAndCleanZeroJSON(t *testing.T) {
	var state threadpanel.CollaborationState
	var prefs threadpanel.CollaborationPrefs
	var events []threadpanel.CollaborationPrefs
	data := threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       sampleCollabNow(),
		Members: []threadpanel.CollabMember{
			{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Runtime: status.RuntimeAgent, Tone: status.SessionRunning},
			{ID: "done", ParentID: "cur", Title: "Settled", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionIdle, Completed: true},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{
			Prefs:         &prefs,
			OnPrefsChange: func(next threadpanel.CollaborationPrefs) { events = append(events, next) },
		})
	}, 400, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Rendering with default prefs must keep zero-value JSON clean as "{}".
	raw, err := json.Marshal(prefs)
	if err != nil {
		t.Fatalf("marshal CollaborationPrefs after render: %v", err)
	}
	if string(raw) != "{}" {
		t.Fatalf("default CollaborationPrefs after render marshaled to %s, want {}", raw)
	}
	if len(events) != 0 {
		t.Fatalf("initial render must not fire OnPrefsChange, got %d", len(events))
	}

	// Switch Active -> All -> Active.
	allRadio, ok := tt.AccessByRole(ui.RoleRadio, "All 2")
	if !ok {
		t.Fatal("missing All 2 segment")
	}
	tt.ClickAt(ui.Point{X: allRadio.Bounds.X + allRadio.Bounds.W/2, Y: allRadio.Bounds.Y + allRadio.Bounds.H/2})
	tt.Frame()
	if len(events) != 1 || events[0].Filter != threadpanel.CollabFilterAll {
		t.Fatalf("expected Filter=all event, got %+v", events)
	}
	activeRadio, ok := tt.AccessByRole(ui.RoleRadio, "Active 1")
	if !ok {
		t.Fatal("missing Active 1 segment")
	}
	tt.ClickAt(ui.Point{X: activeRadio.Bounds.X + activeRadio.Bounds.W/2, Y: activeRadio.Bounds.Y + activeRadio.Bounds.H/2})
	tt.Frame()
	if len(events) != 2 || events[1].Filter != threadpanel.CollabFilterActive {
		t.Fatalf("expected Filter=active event, got %+v", events)
	}

	// Toggle ShowRuntimeTags ON then OFF.
	tagBtn, ok := tt.AccessByRole(ui.RoleButton, "Show runtime tags")
	if !ok {
		t.Fatal("missing Show runtime tags button")
	}
	tt.ClickAt(ui.Point{X: tagBtn.Bounds.X + tagBtn.Bounds.W/2, Y: tagBtn.Bounds.Y + tagBtn.Bounds.H/2})
	tt.Frame()
	if len(events) != 3 || !events[2].ShowRuntimeTags {
		t.Fatalf("expected ShowRuntimeTags=true event, got %+v", events)
	}
	tt.ClickAt(ui.Point{X: tagBtn.Bounds.X + tagBtn.Bounds.W/2, Y: tagBtn.Bounds.Y + tagBtn.Bounds.H/2})
	tt.Frame()
	if len(events) != 4 || events[3].ShowRuntimeTags {
		t.Fatalf("expected ShowRuntimeTags=false event, got %+v", events)
	}
}

func TestCompanionPrefsLargeCardSetZeroAllocFastPath(t *testing.T) {
	const count = 24
	cards := make([]threadpanel.CompanionCard, count)
	for i := range count {
		cards[i] = threadpanel.CompanionCard{
			ID:            fmt.Sprintf("card-%02d", i),
			Title:         fmt.Sprintf("Card %d", i),
			DefaultHidden: i%6 == 0,
		}
	}

	var prefs threadpanel.CompanionPrefs
	prefs.Normalize(cards)
	if len(prefs.Order) != count {
		t.Fatalf("normalized order len = %d, want %d", len(prefs.Order), count)
	}
	for i := range count {
		if prefs.Order[i] != cards[i].ID {
			t.Fatalf("Order[%d] = %q, want %q", i, prefs.Order[i], cards[i].ID)
		}
		wantVisible := i%6 != 0
		if prefs.IsVisible(cards[i].ID) != wantVisible {
			t.Fatalf("initial visibility(%s) = %v, want %v", cards[i].ID, prefs.IsVisible(cards[i].ID), wantVisible)
		}
	}

	// Explicit Hidden[id] == false must stay preserved on subsequent Normalize calls.
	prefs.SetVisible("card-00", true)
	prefs.Normalize(cards)
	if !prefs.IsVisible("card-00") {
		t.Fatal("Normalize overwrote explicit Hidden[card-00]=false")
	}

	// Steady-state declaration-order Normalize and OrderedCards allocate 0 bytes even for >16 cards.
	if allocs := testing.AllocsPerRun(100, func() {
		prefs.Normalize(cards)
	}); allocs != 0 {
		t.Fatalf("steady-state Normalize(%d cards) allocs = %v, want 0", count, allocs)
	}

	var ordered []threadpanel.CompanionCard
	if allocs := testing.AllocsPerRun(100, func() {
		ordered = prefs.OrderedCards(cards)
	}); allocs != 0 {
		t.Fatalf("steady-state OrderedCards(%d cards) allocs = %v, want 0", count, allocs)
	}
	if len(ordered) != count || ordered[0].ID != "card-00" || ordered[count-1].ID != "card-23" {
		t.Fatalf("unexpected ordered cards: len=%d first=%q last=%q", len(ordered), ordered[0].ID, ordered[len(ordered)-1].ID)
	}

	var emptyPrefs threadpanel.CompanionPrefs
	if allocs := testing.AllocsPerRun(100, func() {
		ordered = emptyPrefs.OrderedCards(cards)
	}); allocs != 0 {
		t.Fatalf("empty-order OrderedCards(%d cards) allocs = %v, want 0", count, allocs)
	}

	// Duplicate and empty IDs must still bypass the fast path and clean up properly.
	dirtyCards := append(slices.Clone(cards), threadpanel.CompanionCard{ID: ""}, threadpanel.CompanionCard{ID: "card-03"})
	dirtyPrefs := threadpanel.CompanionPrefs{Order: append(slices.Clone(prefs.Order), "", "card-03")}
	dirtyPrefs.Normalize(dirtyCards)
	if len(dirtyPrefs.Order) != count {
		t.Fatalf("duplicate/empty Normalize did not compact: len=%d", len(dirtyPrefs.Order))
	}
	dedup := dirtyPrefs.OrderedCards(dirtyCards)
	if len(dedup) != count {
		t.Fatalf("duplicate/empty OrderedCards did not deduplicate: len=%d", len(dedup))
	}
}

func TestFilesAndChangesSplitterRollbackOnCancelInterruptAndSwap(t *testing.T) {
	t.Run("FilesPanel", func(t *testing.T) {
		state := &threadpanel.FilesState{}
		defer state.Close()
		prefsA := threadpanel.FilesPrefs{TreeWidth: 240}
		prefsB := threadpanel.FilesPrefs{TreeWidth: 260}
		var events []threadpanel.FilesPrefs
		data := threadpanel.FilesData{
			Tree: sampleFilesTree(),
			Document: &threadpanel.FileDocument{
				Path:     "README.md",
				Revision: "r1",
				Content:  "# Demo\n",
			},
		}
		prefsSig := ui.NewSignal(&prefsA)
		dataSig := ui.NewSignal(&data)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tt := panelTester(t, func() {
			c := ui.Current()
			c.SetTheme(app.Theme)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.DynamicOn(prefsSig.Get, func(p *threadpanel.FilesPrefs) {
					threadpanel.FilesPanel(state, dataSig, threadpanel.FilesOptions{
						Prefs:         p,
						OnPrefsChange: func(next threadpanel.FilesPrefs) { events = append(events, next) },
					}).Key("files-panel")
				})
			})
		}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		dragStart := func() (float32, float32) {
			splitter, ok := tt.AccessByRole(ui.RoleSplitter, "File tree divider")
			if !ok {
				t.Fatal("missing File tree divider")
			}
			return splitter.Bounds.X + splitter.Bounds.W/2, splitter.Bounds.Y + 160
		}

		// CancelPress restores TreeWidth and fires 0 OnPrefsChange.
		sx, sy := dragStart()
		tt.Press(ui.Point{X: sx, Y: sy}, 0)
		tt.MoveTo(ui.Point{X: sx - 40, Y: sy})
		tt.Frame()
		if math.Abs(float64(prefsA.TreeWidth-280)) > 2 {
			t.Fatalf("mid-drag TreeWidth = %.1f, want ~280", prefsA.TreeWidth)
		}
		tt.CancelPress()
		tt.Frame()
		if prefsA.TreeWidth != 240 || len(events) != 0 {
			t.Fatalf("Files CancelPress rollback failed: width=%v events=%+v", prefsA.TreeWidth, events)
		}

		// Escape while dragging restores TreeWidth and ignores subsequent move/release.
		tt.Advance(time.Second)
		sx, sy = dragStart()
		tt.Press(ui.Point{X: sx, Y: sy}, 0)
		tt.MoveTo(ui.Point{X: sx - 40, Y: sy})
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.MoveTo(ui.Point{X: sx - 60, Y: sy})
		tt.Release(ui.Point{X: sx - 60, Y: sy})
		tt.Frame()
		if prefsA.TreeWidth != 240 || len(events) != 0 {
			t.Fatalf("Files Escape rollback failed: width=%v events=%+v", prefsA.TreeWidth, events)
		}

		// Source swap mid-drag restores prefsA and leaves prefsB untouched with 0 callbacks.
		tt.Advance(time.Second)
		sx, sy = dragStart()
		tt.Press(ui.Point{X: sx, Y: sy}, 0)
		tt.MoveTo(ui.Point{X: sx - 40, Y: sy})
		tt.Frame()
		prefsSig.Set(&prefsB)
		tt.Frame()
		tt.MoveTo(ui.Point{X: sx - 70, Y: sy})
		tt.Release(ui.Point{X: sx - 70, Y: sy})
		tt.Frame()
		if prefsA.TreeWidth != 240 || prefsB.TreeWidth != 260 || len(events) != 0 {
			t.Fatalf("Files source-swap rollback failed: prefsA=%v prefsB=%v events=%+v", prefsA.TreeWidth, prefsB.TreeWidth, events)
		}

		// Switching narrow mid-drag unmounts splitter -> Close() restores prefsB with 0 callbacks.
		tt.Advance(time.Second)
		sx, sy = dragStart()
		tt.Press(ui.Point{X: sx, Y: sy}, 0)
		tt.MoveTo(ui.Point{X: sx - 40, Y: sy})
		tt.Frame()
		if math.Abs(float64(prefsB.TreeWidth-300)) > 2 {
			t.Fatalf("mid-drag prefsB.TreeWidth = %.1f, want ~300", prefsB.TreeWidth)
		}
		tt.Resize(360, 560)
		tt.Frame()
		tt.Release(ui.Point{X: sx - 40, Y: sy})
		tt.Frame()
		if prefsB.TreeWidth != 260 || len(events) != 0 {
			t.Fatalf("Files unmount rollback failed: prefsB=%v events=%+v", prefsB.TreeWidth, events)
		}
	})

	t.Run("ChangesPanel", func(t *testing.T) {
		data := sampleChangesData()
		state := &threadpanel.ChangesState{}
		prefsA := threadpanel.ChangesPrefs{IndexWidth: 240}
		prefsB := threadpanel.ChangesPrefs{IndexWidth: 260}
		var events []threadpanel.ChangesPrefs
		prefsSig := ui.NewSignal(&prefsA)
		dataSig := ui.NewSignal(&data)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tt := panelTester(t, func() {
			theme.AdoptAppearance(app)
			ui.DynamicOn(prefsSig.Get, func(p *threadpanel.ChangesPrefs) {
				threadpanel.ChangesPanel(state, dataSig, threadpanel.ChangesOptions{
					Prefs:         p,
					OnPrefsChange: func(next threadpanel.ChangesPrefs) { events = append(events, next) },
				})
			})
		}, 880, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		dragStart := func() (float32, float32) {
			splitter, ok := tt.AccessByRole(ui.RoleSplitter, "File index divider")
			if !ok {
				t.Fatal("missing File index divider")
			}
			return splitter.Bounds.X + splitter.Bounds.W/2, splitter.Bounds.Y + 140
		}

		// CancelPress restores IndexWidth with 0 callbacks.
		sx, sy := dragStart()
		tt.Press(ui.Point{X: sx, Y: sy}, 0)
		tt.MoveTo(ui.Point{X: sx - 40, Y: sy})
		tt.Frame()
		if math.Abs(float64(prefsA.IndexWidth-280)) > 2 {
			t.Fatalf("mid-drag IndexWidth = %.1f, want ~280", prefsA.IndexWidth)
		}
		tt.CancelPress()
		tt.Frame()
		if prefsA.IndexWidth != 240 || len(events) != 0 {
			t.Fatalf("Changes CancelPress rollback failed: width=%v events=%+v", prefsA.IndexWidth, events)
		}

		// Source swap mid-drag restores prefsA and leaves prefsB untouched with 0 callbacks.
		tt.Advance(time.Second)
		sx, sy = dragStart()
		tt.Press(ui.Point{X: sx, Y: sy}, 0)
		tt.MoveTo(ui.Point{X: sx - 40, Y: sy})
		tt.Frame()
		prefsSig.Set(&prefsB)
		tt.Frame()
		tt.MoveTo(ui.Point{X: sx - 70, Y: sy})
		tt.Release(ui.Point{X: sx - 70, Y: sy})
		tt.Frame()
		if prefsA.IndexWidth != 240 || prefsB.IndexWidth != 260 || len(events) != 0 {
			t.Fatalf("Changes source-swap rollback failed: prefsA=%v prefsB=%v events=%+v", prefsA.IndexWidth, prefsB.IndexWidth, events)
		}

		// Narrow width unmounts docked index mid-drag -> Close() restores prefsB with 0 callbacks.
		tt.Advance(time.Second)
		sx, sy = dragStart()
		tt.Press(ui.Point{X: sx, Y: sy}, 0)
		tt.MoveTo(ui.Point{X: sx - 40, Y: sy})
		tt.Frame()
		tt.Resize(480, 640)
		tt.Frame()
		tt.Release(ui.Point{X: sx - 40, Y: sy})
		tt.Frame()
		if prefsB.IndexWidth != 260 || len(events) != 0 {
			t.Fatalf("Changes unmount rollback failed: prefsB=%v events=%+v", prefsB.IndexWidth, events)
		}
	})
}
