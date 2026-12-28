package filepanel_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesPrefsZeroValueMarshalsToEmptyJSONObject(t *testing.T) {
	cases := []struct {
		name string
		val  any
	}{
		{"EditorPrefs", filepanel.EditorPrefs{}},
		{"Prefs", filepanel.Prefs{}},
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

	var ed filepanel.EditorPrefs
	if !ed.SoftWrap() || !ed.LineNumbers() || !ed.IndentGuides() || ed.ShowWhitespace || ed.TabSize != 0 {
		t.Fatalf("unexpected zero EditorPrefs helpers: %+v", ed)
	}
	var fp filepanel.Prefs
	if !fp.TreeOpen() || !fp.PreviewMode() || fp.EffectiveTreePosition() != filepanel.TreeRight {
		t.Fatalf("unexpected zero Prefs helpers: %+v", fp)
	}
}

func TestFilesPrefsJSONRoundTripAndHumanReadableEnums(t *testing.T) {
	saved := filepanel.Prefs{
		TreeClosed:        true,
		TreeWidth:         288,
		TreePosition:      filepanel.TreeLeft,
		AutoSave:          true,
		FilterChangedOnly: true,
		DisablePreview:    true,
		Editor: filepanel.EditorPrefs{
			ShowWhitespace: true,
			TabSize:        4,
		},
	}
	saved.Editor.SetSoftWrap(false)
	saved.Editor.SetLineNumbers(false)
	saved.Editor.SetIndentGuides(false)

	raw, err := json.Marshal(saved)
	if err != nil {
		t.Fatalf("marshal Prefs: %v", err)
	}
	if !strings.Contains(string(raw), `"tree_position":"left"`) {
		t.Fatalf("expected human-readable tree_position enum in JSON: %s", raw)
	}
	var restored filepanel.Prefs
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatalf("unmarshal Prefs: %v", err)
	}
	if restored != saved || restored.Clone() != saved {
		t.Fatalf("Prefs round-trip mismatch:\n got: %+v\nwant: %+v", restored, saved)
	}
	if restored.TreeOpen() || restored.PreviewMode() || restored.EffectiveTreePosition() != filepanel.TreeLeft {
		t.Fatalf("unexpected restored Prefs helper values: %+v", restored)
	}
	if restored.Editor.SoftWrap() || restored.Editor.LineNumbers() || restored.Editor.IndentGuides() {
		t.Fatalf("unexpected restored EditorPrefs helper values: %+v", restored.Editor)
	}
}

func TestFilesPrefsOnPrefsChangeAndDragCommitOnce(t *testing.T) {
	svgImg, err := ui.ParseSVG([]byte(testSampleSVG))
	if err != nil {
		t.Fatalf("parse SVG: %v", err)
	}
	state := &filepanel.State{}
	defer state.Reset()
	var prefs filepanel.Prefs
	var events []filepanel.Prefs

	data := filepanel.Data{
		Tree: sampleFilesTree(),
		Document: &filepanel.Document{
			Path:     "assets/diagram.svg",
			Revision: "r1",
			Content:  testSampleSVG,
			Image:    svgImg,
		},
	}
	opts := filepanel.Options{
		Prefs:         &prefs,
		OnPrefsChange: func(next filepanel.Prefs) { events = append(events, next) },
		OnSave:        func(req filepanel.SaveRequest, complete func(string, error)) {},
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
	if len(events) != 8 || events[7].TreePosition != filepanel.TreeLeft {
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

	// Standalone View sharing the same *Prefs observes and updates prefs cleanly.
	var fvState filepanel.ViewState
	defer fvState.Reset()
	var fvEvents []filepanel.Prefs
	fvDoc := &filepanel.Document{
		Path:     "assets/diagram.svg",
		Revision: "r1",
		Content:  testSampleSVG,
		Image:    svgImg,
	}
	fvTT := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		filepanel.View(&fvState, ui.NewSignal(fvDoc), filepanel.ViewOptions{
			Prefs:         &prefs,
			OnPrefsChange: func(next filepanel.Prefs) { fvEvents = append(fvEvents, next) },
			OnSave:        func(req filepanel.SaveRequest, complete func(string, error)) {},
		}).Key("fv-shared")
	}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	fvTT.SetLocale("en")
	fvTT.Frame()
	if fvState.Code.SoftWrap {
		t.Fatal("View must inherit DisableSoftWrap=true from shared Prefs")
	}
	if err := fvTT.Click("Preview"); err != nil {
		t.Fatalf("toggle View back to Preview: %v", err)
	}
	fvTT.Frame()
	if len(fvEvents) != 1 || fvEvents[0].DisablePreview || prefs.DisablePreview {
		t.Fatalf("expected View Preview toggle to fire OnPrefsChange with DisablePreview=false, got %+v", fvEvents)
	}
}

func TestFilesSplitterRollbackOnCancelInterruptAndSwap(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()
	prefsA := filepanel.Prefs{TreeWidth: 240}
	prefsB := filepanel.Prefs{TreeWidth: 260}
	var events []filepanel.Prefs
	data := filepanel.Data{
		Tree: sampleFilesTree(),
		Document: &filepanel.Document{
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
			ui.DynamicOn(prefsSig.Get, func(p *filepanel.Prefs) {
				filepanel.Panel(state, dataSig, filepanel.Options{
					Prefs:         p,
					OnPrefsChange: func(next filepanel.Prefs) { events = append(events, next) },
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
}
