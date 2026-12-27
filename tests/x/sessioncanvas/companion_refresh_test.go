package sessioncanvas_test

import (
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func companionTestCards(render func()) []sessioncanvas.CompanionCard {
	return []sessioncanvas.CompanionCard{{ID: "a", Title: "First", Render: render}, {ID: "b", Title: "Second", Render: func() { ui.Text("Second content") }}}
}

func TestCompanionRefreshSingleMount(t *testing.T) {
	var st sessioncanvas.State
	var prefs sessioncanvas.CompanionPrefs
	var body, dock ui.Element
	live := 0
	tt := panelTester(t, func() {
		sessioncanvas.Canvas(&st, sessioncanvas.Options{
			FullBleed:  true,
			Body:       func() { body = ui.Text("Body").Style(s.Width(s.Fill)) },
			BottomDock: func() { dock = ui.Text("Dock").Style(s.Width(s.Fill)) },
			Companion: sessioncanvas.CompanionOptions{Prefs: &prefs, Cards: companionTestCards(func() {
				live++
				if live > 1 {
					t.Error("simultaneous card mounts")
				}
				ui.OnCleanup(func() { live-- })
				ui.Text("First content")
			})},
		})
	}, 1060, 620)
	check := func(n int) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		if live != n {
			t.Errorf("live=%d, want %d", live, n)
		}
		for _, el := range []ui.Element{body, dock} {
			if (el.Bounds().W < 1000) != (n == 1) {
				t.Errorf("unexpected reserve %v", el.Bounds())
			}
		}
	}
	check(1)
	st.Companion.OverlayOpen = true
	st.Companion.Refresh()
	check(1)
	if st.Companion.OverlayOpen {
		t.Error("peek retained in dock mode")
	}
	st.Companion.DismissTransient()
	for _, flag := range []*bool{&prefs.UserClosed, &prefs.GlobalDisabled} {
		*flag = true
		st.Refresh()
		check(0)
		*flag = false
		st.Refresh()
		check(1)
	}
	tt.Resize(620, 620)
	tt.Frame()
	tt.Frame()
	st.Companion.OverlayOpen = true
	st.Companion.ConfigOpen = true
	st.Companion.Refresh()
	tt.Frame()
	tt.Frame()
	if st.Companion.OverlayOpen || !st.Companion.ConfigOpen {
		t.Error("settings should exclude peek")
	}
	st.Companion.DismissTransient()
	tt.Advance(time.Second)
	clickNamed(t, tt, "Open companion panel overlay")
	if live != 1 {
		t.Fatalf("peek live=%d", live)
	}
	tt.Resize(1060, 620)
	check(1)
}

func TestCompanionLocalSizeFallback(t *testing.T) {
	var st sessioncanvas.CompanionState
	w, h := ui.NewSignal(float32(950)), ui.NewSignal(float32(136))
	tt := panelTester(t, func() {
		ui.Box().Style(s.Width(600), s.Height(136)).Children(func() {
			sessioncanvas.CompanionPane(&st, sessioncanvas.CompanionOptions{AvailableWidth: w.Get, AvailableHeight: h.Get, Cards: companionTestCards(func() { ui.Text("Tall").Style(s.Height(900)) })})
		})
	}, 1100, 720)
	for _, height := range []float32{136, 137, 0, float32(math.Inf(1)), 55} {
		h.Set(height)
		tt.Frame()
		tt.Frame()
		if height == 0 || math.IsInf(float64(height), 1) {
			height = 136
		}
		p, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel")
		if height > 56 && (!ok || !almostEqual(p.Bounds.H, height-56, 0.5)) || height <= 56 && p.Bounds.H > 0 {
			t.Errorf("height %v: %v", height, p.Bounds)
		}
	}
	h.Set(136)
	for _, width := range []float32{0, float32(math.Inf(1)), float32(math.NaN()), 950} {
		w.Set(width)
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Collapse companion panel"); ok != (width == 950) {
			t.Errorf("width %v docked=%v", width, ok)
		}
	}
}

func TestCompanionOverlayGrowsWithViewport(t *testing.T) {
	var st sessioncanvas.CompanionState
	tt := panelTester(t, func() {
		sessioncanvas.CompanionPane(&st, sessioncanvas.CompanionOptions{Cards: companionTestCards(func() { ui.Text("Tall").Style(s.Height(900)) })})
	}, 620, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	clickNamed(t, tt, "Open companion panel overlay")
	tt.Resize(620, 800)
	tt.Frame()
	tt.Frame()
	for _, a := range tt.AccessAll() {
		if a.Name == "Companion panel" && a.Bounds.H > 500 {
			return
		}
	}
	t.Fatal(formatAccess(tt))
}

func TestCompanionKeyboardReorderRetainsHandle(t *testing.T) {
	var st sessioncanvas.CompanionState
	var prefs sessioncanvas.CompanionPrefs
	tt := panelTester(t, func() {
		sessioncanvas.CompanionPane(&st, sessioncanvas.CompanionOptions{Prefs: &prefs, Cards: companionTestCards(func() { ui.Text("First content") })})
	}, 1060, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.SetLocale("en")
	clickNamed(t, tt, "Companion panel settings")
	if err := tt.Focus("First, item 1 of 2"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Advance(350 * time.Millisecond)
	if !tt.Focused("First, item 2 of 2") || len(tt.Announcements()) == 0 || !slices.Equal(prefs.Order, []string{"b", "a"}) {
		t.Errorf("lost handle or announcement, order=%v", prefs.Order)
	}
	tt.Key(0, ui.KeyUp)
	tt.Advance(350 * time.Millisecond)
	if !tt.Focused("First, item 1 of 2") || !slices.Equal(prefs.Order, []string{"a", "b"}) {
		t.Errorf("return move failed %v", prefs.Order)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	a, _ := tt.AccessByRole(ui.RoleButton, "Collapse companion panel")
	tt.MoveTo(a.Bounds.Center())
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "Collapse companion panel"); !ok {
		t.Error("first hover missing tooltip")
	}
	settings, _ := tt.AccessByRole(ui.RoleButton, "Companion panel settings")
	tt.MoveTo(settings.Bounds.Center())
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "Companion panel settings"); !ok {
		t.Error("return hover missing tooltip")
	}
}

func TestCompanionEmptyRender(t *testing.T) {
	var st sessioncanvas.CompanionState
	tt := panelTester(t, func() {
		sessioncanvas.CompanionPane(&st, sessioncanvas.CompanionOptions{Cards: companionTestCards(nil)[:1]})
	}, 1060, 620)
	tt.Frame()
	if !tt.HasText("All cards hidden. Click the top-right settings button to enable.") {
		t.Error("empty panel")
	}
}

func TestCanvasMountedScroll(t *testing.T) {
	var st sessioncanvas.State
	tt := panelTester(t, func() {
		sessioncanvas.Canvas(&st, sessioncanvas.Options{Body: func() { ui.Text("Tall").Style(s.Height(1200)) }})
	}, 640, 360)
	tt.Frame()
	old := st.Scroll
	st.Scroll = ui.NewScrollState()
	st.Refresh()
	if st.AtEnd() {
		t.Error("unmounted replacement used")
	}
	st.FollowLatest()
	tt.Frame()
	if !st.AtEnd() || old.Y() < old.MaxY() {
		t.Error("lost mounted scroll")
	}
}

func TestCompanionSwitchFollowsCardTitle(t *testing.T) {
	var st sessioncanvas.CompanionState
	cards := companionTestCards(nil)
	tt := panelTester(t, func() {
		sessioncanvas.CompanionPane(&st, sessioncanvas.CompanionOptions{Cards: cards})
	}, 1060, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	clickNamed(t, tt, "Companion panel settings")
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "First"); !ok {
		t.Fatal("missing initial card switch")
	}
	for _, title := range []string{"Renamed", ""} {
		cards[0].Title = title
		st.Refresh()
		tt.Frame()
		want := title
		if want == "" {
			want = cards[0].ID
		}
		if _, ok := tt.AccessByRole(ui.RoleSwitch, want); !ok || !tt.HasText(want) {
			t.Fatalf("expected row and switch named %q, got %v", want, formatAccess(tt))
		}
	}
}
