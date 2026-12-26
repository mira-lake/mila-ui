package changespanel_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestChangesPrefsZeroValueMarshalsToEmptyJSONObject(t *testing.T) {
	raw, err := json.Marshal(changespanel.Prefs{})
	if err != nil {
		t.Fatalf("marshal zero Prefs: %v", err)
	}
	if string(raw) != "{}" {
		t.Fatalf("zero Prefs marshaled to %s, want {}", raw)
	}
	var cp changespanel.Prefs
	if !cp.SeparateNoiseFiles() || cp.EffectiveSplitMode() != changespanel.DiffSplitUnified || cp.EffectiveIndexPosition() != changespanel.IndexRight {
		t.Fatalf("unexpected zero Prefs helpers: %+v", cp)
	}
}

func TestChangesPrefsJSONRoundTripAndHumanReadableEnums(t *testing.T) {
	saved := changespanel.Prefs{
		ListMode:             true,
		HideTests:            true,
		DisableNoiseGrouping: true,
		IgnoreWhitespace:     true,
		WrapLines:            true,
		SplitMode:            changespanel.DiffSplitSideBySide,
		IndexClosed:          true,
		IndexWidth:           264,
		IndexPosition:        changespanel.IndexLeft,
	}
	raw, err := json.Marshal(saved)
	if err != nil {
		t.Fatalf("marshal Prefs: %v", err)
	}
	if !strings.Contains(string(raw), `"split_mode":"split"`) || !strings.Contains(string(raw), `"index_position":"left"`) {
		t.Fatalf("expected human-readable enums in Prefs JSON: %s", raw)
	}
	var restored changespanel.Prefs
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatalf("unmarshal Prefs: %v", err)
	}
	if restored != saved || restored.Clone() != saved {
		t.Fatalf("Prefs round-trip mismatch:\n got: %+v\nwant: %+v", restored, saved)
	}
	if restored.SeparateNoiseFiles() || restored.EffectiveSplitMode() != changespanel.DiffSplitSideBySide || restored.EffectiveIndexPosition() != changespanel.IndexLeft {
		t.Fatalf("unexpected restored Prefs helper values: %+v", restored)
	}
}

func TestChangesPrefsOnPrefsChangeAndDragCommitOnce(t *testing.T) {
	data := sampleChangesData()
	state := &changespanel.State{}
	var prefs changespanel.Prefs
	var events []changespanel.Prefs
	opts := changespanel.Options{
		Prefs:         &prefs,
		OnPrefsChange: func(next changespanel.Prefs) { events = append(events, next) },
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
	if len(events) != 6 || events[5].SplitMode != changespanel.DiffSplitSideBySide {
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
		t.Fatalf("unexpected Prefs after switch toggles: %+v", last)
	}

	if err := tt.Click("Index position"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Left"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(events) != 11 || events[10].IndexPosition != changespanel.IndexLeft {
		t.Fatalf("expected IndexPosition=left event, got %+v", events)
	}
}

func TestChangesSplitterRollbackOnCancelInterruptAndSwap(t *testing.T) {
	data := sampleChangesData()
	state := &changespanel.State{}
	prefsA := changespanel.Prefs{IndexWidth: 240}
	prefsB := changespanel.Prefs{IndexWidth: 260}
	var events []changespanel.Prefs
	prefsSig := ui.NewSignal(&prefsA)
	dataSig := ui.NewSignal(&data)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := panelTester(t, func() {
		theme.AdoptAppearance(app)
		ui.DynamicOn(prefsSig.Get, func(p *changespanel.Prefs) {
			changespanel.Panel(state, dataSig, changespanel.Options{
				Prefs:         p,
				OnPrefsChange: func(next changespanel.Prefs) { events = append(events, next) },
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
}
