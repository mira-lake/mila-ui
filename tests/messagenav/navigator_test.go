package messagenav_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNavigatorKeepsScrolledTextClearOfFooter(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, height := range []int{340, 700} {
			t.Run(fmt.Sprintf("mode=%v/height=%d", mode, height), func(t *testing.T) {
				var state messagenav.NavigatorState
				state.SetOpen(true)
				state.Directory.SetQuery("journal")
				prefsSig := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
				entries := make([]messagenav.Entry, 20)
				for i := range entries {
					entries[i] = messagenav.Entry{ID: fmt.Sprint(i), Round: i + 1, Label: fmt.Sprintf("Entry %d", i+1), Detail: fmt.Sprintf("Journal source %d: arrange the photographs and handwritten notes around one quiet moment from each day of the journey.", i+1)}
				}
				chosen := ""
				h := testkit.New(t, func() {
					messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
						Options: messagenav.Options{OnNavigate: func(id string) { chosen = id }},
						Prefs:   prefsSig,
					})
				}, testkit.WithSize(640, float32(height)), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				first, ok := h.Find(entries[0].Detail)
				if !ok {
					t.Fatal("matching source snippet missing")
				}
				if err := h.Click(entries[0].Detail); err != nil {
					t.Fatal(err)
				}
				checkBoundary := func() {
					t.Helper()
					footer, ok := h.AccessByRole(ui.RoleCheckBox, "Include reverted history")
					if !ok {
						t.Fatal("footer missing")
					}
					img := h.Image()
					for y := int(footer.Bounds.Y) - 14; y < int(footer.Bounds.Y)-10; y++ {
						background := img.RGBAAt(int(footer.Bounds.X)+2, y)
						for x := int(footer.Bounds.X) + 36; x < int(footer.Bounds.X+footer.Bounds.W)-12; x++ {
							if img.RGBAAt(x, y) != background {
								t.Fatalf("source ink enters footer separation at %d,%d", x, y)
							}
						}
					}
					chosen = ""
					h.ClickAt(ui.Point{X: footer.Bounds.X + 100, Y: footer.Bounds.Y - 11})
					if chosen != "" {
						t.Fatalf("source takes presses in footer separation: %q", chosen)
					}
				}
				for range 4 {
					checkBoundary()
					h.Scroll(ui.Point{X: first.X + first.W/2, Y: first.Y + 10}, 0, 17)
				}
				h.ClickAt(ui.Point{X: first.X + 100, Y: first.Y + 10})
				h.Key(0, ui.KeyEnd)
				if chosen != entries[len(entries)-1].ID || !state.Open() {
					t.Fatalf("end navigation lost source or pinned panel: %q open=%v", chosen, state.Open())
				}
				last, ok := h.Find(entries[len(entries)-1].Detail)
				footer, _ := h.AccessByRole(ui.RoleCheckBox, "Include reverted history")
				if !ok || last.H < 30 || last.Y+last.H > footer.Bounds.Y-16 {
					t.Fatalf("last source is clipped by footer: source=%+v footer=%+v", last, footer.Bounds)
				}
				checkBoundary()
			})
		}
	}
}

func TestNavigatorSearchNumberPinAndOriginalHistory(t *testing.T) {
	var state messagenav.NavigatorState
	prefsSig := ui.NewSignal(messagenav.NavigatorPrefs{})
	chosen := ""
	refreshes, outside := 0, 0
	entries := []messagenav.Entry{
		{ID: "turn-a", Round: 1, Label: "Opening", Meta: "Turn 1"},
		{ID: "turn-b", Round: 4, Label: "Typography", Meta: "Turn 4"},
		{ID: "chapter-a", Round: 4, Kind: messagenav.Chapter, Label: "Paper", Meta: "Chapter · Turn 4"},
		{ID: "reverted", Round: 4, Label: "Old proposal", Meta: "Reverted · Turn 4", Reverted: true},
	}
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(30)).Children(func() {
			messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
				Options:    messagenav.Options{Label: prop.Str("Turns"), ActiveID: prop.Str("turn-a"), OnNavigate: func(id string) { chosen = id }},
				Prefs:      prefsSig,
				TotalTurns: func() int { return 2 },
				SavedTurns: func() int { return 3 },
				OnRefresh:  func() { refreshes++ },
				OnLatest:   func() { chosen = "latest" },
			})
			ui.Button("Reader action").Style(s.MarginStart(440)).OnClick(func() { outside++ })
		})
	}, testkit.WithSize(800, 650), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if err := h.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if !state.Open() {
		t.Fatal("trigger did not open")
	}
	h.MoveTo(ui.Point{X: 16, Y: 16})
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, "Open turn directory"); ok {
		t.Fatal("trigger tooltip covers the open directory")
	}
	if _, ok := h.Find("Old proposal"); ok {
		t.Fatal("reverted source shown without opt-in")
	}
	if !h.HasText("2 / 2 turns · 3 saved") {
		t.Fatal("missing original index facts")
	}
	if err := h.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	h.Type("#4")
	if chosen != "" {
		t.Fatal("typing navigated")
	}
	h.Key(0, ui.KeyEnter)
	if chosen != "turn-b" || state.Open() {
		t.Fatalf("number jump %q open=%v", chosen, state.Open())
	}
	if a, ok := h.AccessByRole(ui.RoleButton, "Open turn directory"); !ok || !a.Focused {
		t.Fatal("close did not restore trigger focus")
	}
	if err := h.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if state.Directory.Query() != "#4" {
		t.Fatal("closing erased query")
	}
	if err := h.Click("Pin directory"); err != nil {
		t.Fatal(err)
	}
	if !prefsSig.Peek().Pinned {
		t.Fatal("pin did not bind")
	}
	if err := h.Click("Include reverted history"); err != nil {
		t.Fatal(err)
	}
	if !prefsSig.Peek().IncludeReverted {
		t.Fatal("history toggle did not bind")
	}
	if err := h.Click("Old proposal"); err != nil {
		t.Fatal(err)
	}
	if chosen != "reverted" || !state.Open() {
		t.Fatal("pinned source selection lost original identity or closed")
	}
	if err := h.Click("Reader action"); err != nil {
		t.Fatal(err)
	}
	if outside != 1 || !state.Open() {
		t.Fatal("pinned overlay blocked reader input or dismissed")
	}
	if err := h.Click("Refresh directory"); err != nil {
		t.Fatal(err)
	}
	if refreshes != 1 {
		t.Fatal("refresh did not report one host intent")
	}
	if err := h.Click("Return to latest"); err != nil {
		t.Fatal(err)
	}
	if chosen != "latest" || !state.Open() {
		t.Fatal("pinned latest action closed")
	}
	h.Key(0, ui.KeyEscape)
	if state.Open() {
		t.Fatal("Escape did not dismiss pinned panel")
	}
	if err := h.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Pin directory"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Reader action"); err != nil {
		t.Fatal(err)
	}
	if state.Open() || outside != 2 {
		t.Fatal("outside press did not dismiss and reach reader")
	}
	h.MoveTo(ui.Point{X: 780, Y: 630})
	h.Advance(2 * time.Second)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("closed navigator keeps requesting frames")
	}
}

func TestNavigatorUnmountDismissesItsPanel(t *testing.T) {
	var state messagenav.NavigatorState
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			messagenav.Navigator(&state, []messagenav.Entry(nil), messagenav.NavigatorOptions{})
		})
	}, testkit.WithSize(500, 600))
	state.SetOpen(true)
	h.Frame()
	mounted.Set(false)
	h.Frame()
	if state.Open() {
		t.Fatal("unmounted trigger retained its popup")
	}
	mounted.Set(true)
	h.Frame()
	if state.Open() {
		t.Fatal("remount reopened old popup")
	}
}

func TestNavigatorSearchStartsAtFirstMatchWithPinnedFocus(t *testing.T) {
	var state messagenav.NavigatorState
	prefsSig := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
	var chosen []string
	entries := []messagenav.Entry{
		{ID: "first", Round: 4, Label: "Original turn"},
		{ID: "chapter", Round: 4, Label: "Later chapter", Kind: messagenav.Chapter},
	}
	h := testkit.New(t, func() {
		messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
			Options: messagenav.Options{
				Label: prop.Str("Turns"), ActiveID: prop.Str("chapter"),
				OnNavigate: func(id string) { chosen = append(chosen, id) },
			},
			Prefs: prefsSig,
		})
	}, testkit.WithSize(360, 540), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if err := h.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if editor, ok := h.AccessByRole(ui.RoleTextField, "Search conversation"); !ok || !editor.Focused {
		t.Fatal("opening did not focus search")
	}
	h.Type("#4")
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyDown)
	if !slices.Equal(chosen, []string{"first", "chapter"}) || !state.Open() {
		t.Fatalf("search and list navigation = %v, open = %v", chosen, state.Open())
	}
	if err := h.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyDown)
	if !slices.Equal(chosen, []string{"first", "chapter", "first"}) {
		t.Fatalf("returning to search retained the later source: %v", chosen)
	}
	h.Key(0, ui.KeyEscape)
	if trigger, ok := h.AccessByRole(ui.RoleButton, "Open turn directory"); state.Open() || !ok || !trigger.Focused {
		t.Fatal("Escape did not close the pinned panel and focus its trigger")
	}
}

func TestNavigatorEscapeFromRailClosesPinnedPanel(t *testing.T) {
	var state messagenav.NavigatorState
	prefsSig := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
	entries := []messagenav.Entry{{ID: "original", Label: "Original source"}}
	var chosen []string
	h := testkit.New(t, func() {
		messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
			Options: messagenav.Options{
				Label: prop.Str("Turns"), OnNavigate: func(id string) { chosen = append(chosen, id) },
			},
			Prefs: prefsSig,
		})
	}, testkit.WithSize(800, 550), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if err := h.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Original source"); err != nil {
		t.Fatal(err)
	}
	if !state.Open() || !slices.Equal(chosen, []string{"original"}) {
		t.Fatalf("rail click while pinned: open=%v navigations=%v", state.Open(), chosen)
	}
	h.Key(0, ui.KeyEscape)
	if trigger, ok := h.AccessByRole(ui.RoleButton, "Open turn directory"); state.Open() || !ok || !trigger.Focused {
		t.Fatal("Escape from the rail did not close the pinned panel and focus its trigger")
	}
}

func TestNavigatorSmallWindowAndHostFailure(t *testing.T) {
	var state messagenav.NavigatorState
	state.SetOpen(true)
	h := testkit.New(t, func() {
		messagenav.Navigator(&state, []messagenav.Entry{{ID: "a", Round: 1, Label: "A long source prompt that wraps in the narrow directory"}}, messagenav.NavigatorOptions{
			TotalTurns: func() int { return -1 }, SavedTurns: func() int { return -1 },
			Error:      prop.Str("Index unavailable"),
			Refreshing: prop.True,
			OnRefresh:  func() { t.Fatal("busy refresh activated") },
		})
	}, testkit.WithSize(300, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	panel, ok := h.AccessByRole(ui.RolePopup, "Turns & chapters")
	if !ok || panel.Bounds.X < 0 || panel.Bounds.Y < 0 || panel.Bounds.X+panel.Bounds.W > 300 || panel.Bounds.Y+panel.Bounds.H > 400 {
		t.Fatalf("popup outside small window: %+v", panel)
	}
	if !h.HasText("Index unavailable") {
		t.Fatal("host failure was hidden")
	}
	refresh, ok := h.AccessByRole(ui.RoleButton, "Refresh directory")
	if !ok || !refresh.Disabled || !refresh.Busy {
		t.Fatal("refreshing state lost native availability")
	}
}

func TestNavigatorKeepsDistinctPopupOwnersAcrossResizeAndReopen(t *testing.T) {
	var first, second messagenav.NavigatorState
	first.SetOpen(true)
	first.Directory.SetQuery("#4")
	firstPrefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
	secondPrefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			messagenav.Navigator(&first, []messagenav.Entry{{ID: "a", Round: 4, Label: "First source"}}, messagenav.NavigatorOptions{
				Options: messagenav.Options{Label: prop.Str("First directory")},
				Prefs:   firstPrefs,
			})
			messagenav.Navigator(&second, []messagenav.Entry{{ID: "b", Round: 7, Label: "Second source"}}, messagenav.NavigatorOptions{
				Options: messagenav.Options{Label: prop.Str("Second directory")},
				Prefs:   secondPrefs,
			})
		})
	}, testkit.WithSize(820, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	second.SetOpen(true)
	h.Frame()
	check := func(label string, width, height float32) {
		t.Helper()
		const edge = 12
		popup, ok := h.AccessByRole(ui.RolePopup, label)
		r := popup.Bounds
		if !ok || r.W <= 0 || r.H <= 0 || r.X < edge || r.Y < edge || r.X+r.W > width-edge || r.Y+r.H > height-edge {
			t.Fatalf("popup %q outside %dx%d: %+v", label, int(width), int(height), r)
		}
	}
	check("First directory", 820, 500)
	check("Second directory", 820, 500)
	h.Resize(320, 132)
	h.Frame()
	check("First directory", 320, 132)
	check("Second directory", 320, 132)
	h.Resize(820, 500)
	h.SetWindowHidden(true)
	h.SetWindowHidden(false)
	if first.Open() || second.Open() || first.Directory.Query() != "#4" || !firstPrefs.Peek().Pinned {
		t.Fatal("hide/show did not dismiss both popups and retain query and pin")
	}
	first.SetOpen(true)
	h.Frame()
	check("First directory", 820, 500)
	if field, ok := h.AccessByRole(ui.RoleTextField, "Search conversation"); !ok || !field.Focused {
		t.Fatal("reopen did not focus the retained search")
	}
}

// BenchmarkNavigatorWarmFrame measures steady-state warm frames for Navigator
// across closed, open, and pre-filtered directory states.
func BenchmarkNavigatorWarmFrame(b *testing.B) {
	for _, count := range []int{100, 10000} {
		entries := make([]messagenav.Entry, count)
		for i := range entries {
			entries[i] = messagenav.Entry{
				ID: fmt.Sprint(i), Round: i + 1, Label: fmt.Sprintf("Source %d", i+1),
				Detail: "Arrange the photographs and notes for the journal.", Reverted: i%8 == 0,
			}
		}
		for _, panel := range []string{"closed", "open", "literal", "numeric"} {
			b.Run(fmt.Sprintf("%d/%s", count, panel), func(b *testing.B) {
				var state messagenav.NavigatorState
				state.SetOpen(panel != "closed")
				switch panel {
				case "literal":
					state.Directory.SetQuery("journal")
				case "numeric":
					state.Directory.SetQuery(fmt.Sprintf("#%d", count))
				}
				h := testkit.New(b, func() {
					messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
						Options: messagenav.Options{ActiveID: prop.Str(entries[count-1].ID)},
					})
				}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
				h.Advance(time.Second)
				h.Frame()
				b.ReportAllocs()
				for b.Loop() {
					h.Frame()
				}
			})
		}
	}
}

func TestNavigatorUnmountClosesReplacementAndRemovesItsPaintedPopup(t *testing.T) {
	var a, b messagenav.NavigatorState
	a.SetOpen(true)
	b.SetOpen(true)
	ownerSig := ui.NewSignal(&a)
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(s.Hex("#ccddee"))).Children(func() {
			ui.Show(mounted, func() {
				ui.DynamicOn(ownerSig.Get, func(st *messagenav.NavigatorState) {
					messagenav.Navigator(st, []messagenav.Entry(nil), messagenav.NavigatorOptions{
						Options:     messagenav.Options{Label: prop.Str("Sources")},
						PanelHeight: 200,
					})
				})
			})
		})
	}, testkit.WithSize(640, 480))
	ownerSig.Set(&b)
	h.Frame()
	h.Advance(time.Second)
	if a.Open() || !b.Open() {
		t.Errorf("replacement should close A and leave B open: A=%v B=%v", a.Open(), b.Open())
	}
	popup, ok := h.AccessByRole(ui.RolePopup, "Sources")
	if !ok {
		t.Fatal("replacement popup did not open")
	}
	x, y := int(popup.Bounds.X+popup.Bounds.W)-14, int(popup.Bounds.Y)+20
	canvas := h.Image().RGBAAt(639, y)
	if h.Image().RGBAAt(x, y) == canvas {
		t.Fatal("sample misses the painted directory")
	}
	b.SetOpen(false)
	h.Frame()
	if h.Image().RGBAAt(x, y) == canvas {
		t.Fatal("ordinary close lost the directory exit animation")
	}
	h.Advance(time.Second)
	b.SetOpen(true)
	h.Frame()
	h.Advance(time.Second)
	if h.Image().RGBAAt(x, y) == canvas {
		t.Fatal("directory did not reopen before unmount")
	}
	mounted.Set(false)
	h.Frame()
	if b.Open() || h.Image().RGBAAt(x, y) != canvas {
		t.Fatalf("after unmount: state open=%v, directory painted=%v", b.Open(), h.Image().RGBAAt(x, y) != canvas)
	}
}

func TestNavigatorHostCloseReturnsFocusFromDirectory(t *testing.T) {
	var state messagenav.NavigatorState
	h := testkit.New(t, func() {
		messagenav.Navigator(&state, []messagenav.Entry(nil), messagenav.NavigatorOptions{})
	}, testkit.WithSize(640, 480))
	h.SetLocale("en")
	if err := h.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if !state.Open() || !h.Focused("Search conversation") {
		t.Fatal("directory did not take focus")
	}
	state.SetOpen(false)
	h.Frame()
	if !h.Focused("Open turn directory") {
		t.Fatal("closing the directory left focus on its exit copy")
	}
}

func TestNavigatorLatestArrowFollowsReadingDirection(t *testing.T) {
	var state messagenav.NavigatorState
	state.SetOpen(true)
	prefsSig := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			messagenav.Navigator(&state, []messagenav.Entry{{ID: "first", Round: 1, Label: "Opening"}}, messagenav.NavigatorOptions{
				Prefs: prefsSig, OnLatest: func() {},
			})
		})
	}, testkit.WithSize(640, 600), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		h.SetDirection(dir)
		h.Frame()
		btn, ok := h.AccessByRole(ui.RoleButton, "Return to latest")
		if !ok {
			t.Fatal("Latest action missing")
		}
		img := h.Image()
		left := int(btn.Bounds.X + btn.Bounds.W - 6 - 14)
		if dir == ui.RightToLeft {
			left = int(btn.Bounds.X + 6)
		}
		top := int(btn.Bounds.Y + (btn.Bounds.H-14)/2)
		background := int(img.RGBAAt(left, top).R)
		minX, maxX := 14, -1
		for y := range 14 {
			for x := range 14 {
				if int(img.RGBAAt(left+x, top+y).R) < background-20 {
					minX, maxX = min(minX, x), max(maxX, x)
				}
			}
		}
		ink, moment := 0, 0
		for y := range 14 {
			if y >= 5 && y <= 8 {
				continue
			}
			for x := range 14 {
				weight := max(0, background-int(img.RGBAAt(left+x, top+y).R))
				moment += weight * (2*x - minX - maxX)
				ink += weight
			}
		}
		if ink < 100 || (moment > 0) != (dir == ui.LeftToRight) {
			t.Fatalf("%v: latest glyph ink=%d, arrowhead moment=%d, bounds=%+v", dir, ink, moment, btn.Bounds)
		}
	}
}

func TestNavigatorRetiresDirectoryWithUnavailableTrigger(t *testing.T) {
	for _, cause := range []string{"hidden", "disabled", "disabled after children"} {
		t.Run(cause, func(t *testing.T) {
			var state messagenav.NavigatorState
			state.Directory.SetQuery("#4")
			prefsSig := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
			unavailable := ui.NewSignal(false)
			h := testkit.New(t, func() {
				route := ui.Column().Style(s.Size(s.Fill, s.Fill)).
					Hidden(func() bool { return unavailable.Get() && cause == "hidden" })
				if cause == "disabled" {
					route.Disabled(unavailable)
				}
				route.Children(func() {
					messagenav.Navigator(&state, []messagenav.Entry(nil), messagenav.NavigatorOptions{
						Options: messagenav.Options{Label: prop.Str("Sources")},
						Prefs:   prefsSig,
					})
				})
				if cause == "disabled after children" {
					route.Disabled(unavailable)
				}
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			if err := h.Click("Open turn directory"); err != nil {
				t.Fatal(err)
			}
			if !state.Open() {
				t.Fatal("directory did not open")
			}
			unavailable.Set(true)
			h.Frame()
			if cause != "hidden" {
				// Ancestor Disabled is observed on the paint pass via the
				// zero-focus probe and retired cleanly on the next frame.
				h.Frame()
			}
			if _, popup := h.AccessByRole(ui.RolePopup, "Sources"); state.Open() || popup {
				t.Fatalf("unavailable trigger: open=%v popup=%v", state.Open(), popup)
			}
			if cause != "hidden" {
				if trigger, ok := h.AccessByRole(ui.RoleButton, "Open turn directory"); !ok || trigger.Expanded {
					t.Fatal("disabled directory trigger must be present and collapsed")
				}
			}
			unavailable.Set(false)
			h.Frame()
			if cause != "hidden" {
				h.Frame()
			}
			if state.Open() || !prefsSig.Peek().Pinned || state.Directory.Query() != "#4" {
				t.Fatal("restoring the trigger lost presentation preferences or reopened the directory")
			}
			if err := h.Click("Open turn directory"); err != nil || !h.Focused("Search conversation") {
				t.Fatalf("could not reopen and focus the search field: %v", err)
			}
		})
	}
}

func TestNavigatorReleaseAsParentDisables(t *testing.T) {
	for _, action := range []string{"Refresh directory", "Return to latest", "Pin directory", "Include reverted history"} {
		t.Run(action, func(t *testing.T) {
			var state messagenav.NavigatorState
			state.SetOpen(true)
			prefsSig := ui.NewSignal(messagenav.NavigatorPrefs{})
			disabled := ui.NewSignal(false)
			calls := 0
			h := testkit.New(t, func() {
				route := ui.Column().Style(s.Size(s.Fill, s.Fill))
				route.Children(func() {
					messagenav.Navigator(&state, []messagenav.Entry(nil), messagenav.NavigatorOptions{
						Prefs:         prefsSig,
						OnPrefsChange: func(messagenav.NavigatorPrefs) { calls++ },
						OnRefresh:     func() { calls++ },
						OnLatest:      func() { calls++ },
					})
				})
				route.Disabled(disabled)
			}, testkit.WithSize(640, 600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			row, ok := h.Find(action)
			if !ok {
				t.Fatalf("missing %q", action)
			}
			pt := ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2}
			h.Press(pt, 0)
			disabled.Set(true)
			h.Release(pt)
			p := prefsSig.Peek()
			if calls != 0 || state.Open() || p.Pinned || p.IncludeReverted {
				t.Fatalf("disabled release: callbacks=%d open=%v pinned=%v includeReverted=%v", calls, state.Open(), p.Pinned, p.IncludeReverted)
			}
		})
	}
}

func TestNavigatorCentersActiveTurnOnOpen(t *testing.T) {
	entries := make([]messagenav.Entry, 12)
	for i := range entries {
		entries[i] = messagenav.Entry{
			ID:     fmt.Sprintf("turn-%d", i+1),
			Round:  i + 1,
			Label:  fmt.Sprintf("Conversation turn %d", i+1),
			Detail: "Detailed notes for the turn.",
			Meta:   fmt.Sprintf("Turn %d", i+1),
		}
	}
	var state messagenav.NavigatorState
	h := testkit.New(t, func() {
		messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
			Options:     messagenav.Options{Label: prop.Str("Turns"), ActiveID: prop.Str("turn-8")},
			PanelHeight: 340,
		})
	}, testkit.WithSize(640, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if err := h.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	popup, ok := h.AccessByRole(ui.RolePopup, "Turns")
	if !ok {
		t.Fatal("missing directory popup")
	}
	var list, active ui.AccessInfo
	var foundList, foundActive bool
	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleList && a.Name == "Turns" && a.Bounds.X >= popup.Bounds.X {
			list, foundList = a, true
		}
		if a.Role == ui.RoleButton && a.Name == "Conversation turn 8" && a.Bounds.X >= popup.Bounds.X {
			active, foundActive = a, true
		}
	}
	if !foundList {
		t.Fatal("missing directory list inside popup")
	}
	if !foundActive || active.Offscreen {
		t.Fatalf("active turn missing or offscreen on open: %+v", active)
	}
	listMid := list.Bounds.Y + list.Bounds.H/2
	activeMid := active.Bounds.Y + active.Bounds.H/2
	bottomClearance := (list.Bounds.Y + list.Bounds.H) - (active.Bounds.Y + active.Bounds.H)
	if bottomClearance < 36 || activeMid < listMid-60 || activeMid > listMid+60 {
		t.Fatalf("active turn was not centered clear of bottom fade: active=%+v list=%+v clearance=%g", active.Bounds, list.Bounds, bottomClearance)
	}
}

func TestDirectorySearchHighlightsFirstMatchBeforeEnter(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "Opening summary", Detail: "Start"},
		{ID: "t2", Round: 2, Label: "Alpha report", Detail: "Shared filter keyword"},
		{ID: "t3", Round: 3, Label: "Beta report", Detail: "Shared filter keyword"},
	}
	var state messagenav.NavigatorState
	var navigated string
	h := testkit.New(t, func() {
		messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
			Options: messagenav.Options{
				Label:      prop.Str("Turns"),
				ActiveID:   prop.Str("t1"),
				OnNavigate: func(id string) { navigated = id },
			},
		})
	}, testkit.WithSize(640, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if err := h.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	h.Type("report")
	if navigated != "" {
		t.Fatalf("typing navigated early to %q", navigated)
	}
	if !h.Focused("Search conversation") {
		t.Fatal("search input lost focus while typing")
	}
	popup, ok := h.AccessByRole(ui.RolePopup, "Turns")
	if !ok {
		t.Fatal("missing directory popup")
	}
	findRow := func(name string) (ui.AccessInfo, bool) {
		for _, a := range h.AccessAll() {
			if a.Role == ui.RoleButton && a.Name == name && a.Bounds.X >= popup.Bounds.X {
				return a, true
			}
		}
		return ui.AccessInfo{}, false
	}
	first, ok := findRow("Alpha report")
	if !ok || !first.Checked {
		t.Fatalf("first matching search result not marked selected while typing: %+v", first)
	}
	second, ok := findRow("Beta report")
	if !ok || second.Checked {
		t.Fatalf("second matching search result unexpectedly selected: %+v", second)
	}
	img := h.Image()
	firstBg := img.RGBAAt(int(first.Bounds.X+first.Bounds.W-10), int(first.Bounds.Y+first.Bounds.H/2))
	secondBg := img.RGBAAt(int(second.Bounds.X+second.Bounds.W-10), int(second.Bounds.Y+second.Bounds.H/2))
	if firstBg == secondBg {
		t.Fatalf("first search match has no distinct visual highlight before Enter: first=%v second=%v", firstBg, secondBg)
	}
	h.Key(0, ui.KeyEnter)
	if navigated != "t2" {
		t.Fatalf("Enter navigated to %q, want highlighted first match t2", navigated)
	}
}
