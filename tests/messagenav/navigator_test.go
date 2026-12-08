package messagenav_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
)

func TestNavigatorKeepsScrolledTextClearOfFooter(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, height := range []int{340, 700} {
			t.Run(fmt.Sprintf("dark=%v/height=%d", dark, height), func(t *testing.T) {
				state := messagenav.NavigatorState{Open: true}
				prefs := messagenav.NavigatorPrefs{Pinned: true}
				state.Directory.Query = "journal"
				entries := make([]messagenav.Entry, 20)
				for i := range entries {
					entries[i] = messagenav.Entry{ID: fmt.Sprint(i), Round: i + 1, Label: fmt.Sprintf("Entry %d", i+1), Detail: fmt.Sprintf("Journal source %d: arrange the photographs and handwritten notes around one quiet moment from each day of the journey.", i+1)}
				}
				chosen := ""
				tt := ui.NewTester(func(c *ui.Context) {
					if dark {
						c.SetTheme(ui.DarkTheme())
					} else {
						c.SetTheme(ui.LightTheme())
					}
					messagenav.Navigator(c, &state, entries, messagenav.NavigatorOptions{Options: messagenav.Options{ReduceMotion: true, OnNavigate: func(id string) { chosen = id }}, Prefs: &prefs})
				}, 640, height)
				tt.SetLocale("en")
				first, ok := tt.Find(entries[0].Detail)
				if !ok {
					t.Fatal("matching source snippet missing")
				}
				if err := tt.Click(entries[0].Detail); err != nil {
					t.Fatal(err)
				}
				checkBoundary := func() {
					t.Helper()
					footer, ok := tt.AccessByRole(ui.RoleCheckBox, "Include reverted history")
					if !ok {
						t.Fatal("footer missing")
					}
					img := tt.Image()
					for y := int(footer.Bounds.Y) - 14; y < int(footer.Bounds.Y)-10; y++ {
						background := img.RGBAAt(int(footer.Bounds.X)+2, y)
						for x := int(footer.Bounds.X) + 36; x < int(footer.Bounds.X+footer.Bounds.W)-12; x++ {
							if img.RGBAAt(x, y) != background {
								t.Fatalf("source ink enters footer separation at %d,%d", x, y)
							}
						}
					}
					chosen = ""
					tt.ClickAt(footer.Bounds.X+100, footer.Bounds.Y-11)
					if chosen != "" {
						t.Fatalf("source takes presses in footer separation: %q", chosen)
					}
				}
				for range 4 {
					checkBoundary()
					tt.Wheel(first.X+first.W/2, first.Y+10, 0, 17)
				}
				tt.ClickAt(first.X+100, first.Y+10)
				tt.Key(0, ui.KeyEnd)
				if chosen != entries[len(entries)-1].ID || !state.Open {
					t.Fatalf("end navigation lost source or pinned panel: %q open=%v", chosen, state.Open)
				}
				last, ok := tt.Find(entries[len(entries)-1].Detail)
				footer, _ := tt.AccessByRole(ui.RoleCheckBox, "Include reverted history")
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
	var prefs messagenav.NavigatorPrefs
	chosen := ""
	refreshes, outside := 0, 0
	entries := []messagenav.Entry{
		{ID: "turn-a", Round: 1, Label: "Opening", Meta: "Turn 1"},
		{ID: "turn-b", Round: 4, Label: "Typography", Meta: "Turn 4"},
		{ID: "chapter-a", Round: 4, Kind: messagenav.Chapter, Label: "Paper", Meta: "Chapter · Turn 4"},
		{ID: "reverted", Round: 4, Label: "Old proposal", Meta: "Reverted · Turn 4", Reverted: true},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).FillWidth().Gap(30).Children(func() {
			messagenav.Navigator(c, &state, entries, messagenav.NavigatorOptions{Options: messagenav.Options{Label: "Turns", ActiveID: "turn-a", ReduceMotion: true, OnNavigate: func(id string) { chosen = id }}, Prefs: &prefs, TotalTurns: 2, SavedTurns: 3, OnRefresh: func() { refreshes++ }, OnLatest: func() { chosen = "latest" }})
			ui.Button(c, "Reader action").MarginStart(440).OnClick(func() { outside++ })
		})
	}, 800, 650)
	tt.SetLocale("en")
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if !state.Open {
		t.Fatal("trigger did not open")
	}
	tt.Move(16, 16)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "Open turn directory"); ok {
		t.Fatal("trigger tooltip covers the open directory")
	}
	if _, ok := tt.Find("Old proposal"); ok {
		t.Fatal("reverted source shown without opt-in")
	}
	if !tt.HasText("2 / 2 turns · 3 saved") {
		t.Fatal("missing original index facts")
	}
	if err := tt.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	tt.Type("#4")
	if chosen != "" {
		t.Fatal("typing navigated")
	}
	tt.Key(0, ui.KeyEnter)
	if chosen != "turn-b" || state.Open {
		t.Fatalf("number jump %q open=%v", chosen, state.Open)
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, "Open turn directory"); !ok || !a.Focused {
		t.Fatal("close did not restore trigger focus")
	}
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if state.Directory.Query != "#4" {
		t.Fatal("closing erased query")
	}
	if err := tt.Click("Pin directory"); err != nil {
		t.Fatal(err)
	}
	if !prefs.Pinned {
		t.Fatal("pin did not bind")
	}
	if err := tt.Click("Include reverted history"); err != nil {
		t.Fatal(err)
	}
	if !prefs.IncludeReverted {
		t.Fatal("history toggle did not bind")
	}
	if err := tt.Click("Old proposal"); err != nil {
		t.Fatal(err)
	}
	if chosen != "reverted" || !state.Open {
		t.Fatal("pinned source selection lost original identity or closed")
	}
	if err := tt.Click("Reader action"); err != nil {
		t.Fatal(err)
	}
	if outside != 1 || !state.Open {
		t.Fatal("pinned overlay blocked reader input or dismissed")
	}
	if err := tt.Click("Refresh directory"); err != nil {
		t.Fatal(err)
	}
	if refreshes != 1 {
		t.Fatal("refresh did not report one host intent")
	}
	if err := tt.Click("Return to latest"); err != nil {
		t.Fatal(err)
	}
	if chosen != "latest" || !state.Open {
		t.Fatal("pinned latest action closed")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Open {
		t.Fatal("Escape did not dismiss pinned panel")
	}
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Pin directory"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Reader action"); err != nil {
		t.Fatal(err)
	}
	if state.Open || outside != 2 {
		t.Fatal("outside press did not dismiss and reach reader")
	}
	tt.Move(780, 630)
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("closed navigator keeps requesting frames")
	}
}

func TestNavigatorUnmountDismissesItsPanel(t *testing.T) {
	var state messagenav.NavigatorState
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			messagenav.Navigator(c, &state, nil, messagenav.NavigatorOptions{})
		}
	}, 500, 600)
	state.Open = true
	tt.Frame()
	mounted = false
	tt.Frame()
	if state.Open {
		t.Fatal("unmounted trigger retained its popup")
	}
	mounted = true
	tt.Frame()
	if state.Open {
		t.Fatal("remount reopened old popup")
	}
}

func TestNavigatorSearchStartsAtFirstMatchWithPinnedFocus(t *testing.T) {
	var state messagenav.NavigatorState
	prefs := messagenav.NavigatorPrefs{Pinned: true}
	var chosen []string
	entries := []messagenav.Entry{
		{ID: "first", Round: 4, Label: "Original turn"},
		{ID: "chapter", Round: 4, Label: "Later chapter", Kind: messagenav.Chapter},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Navigator(c, &state, entries, messagenav.NavigatorOptions{
			Options: messagenav.Options{
				Label: "Turns", ActiveID: "chapter", ReduceMotion: true,
				OnNavigate: func(id string) { chosen = append(chosen, id) },
			},
			Prefs: &prefs,
		})
	}, 360, 540)
	tt.SetLocale("en")
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if editor, ok := tt.AccessByRole(ui.RoleTextField, "Search conversation"); !ok || !editor.Focused {
		t.Fatal("opening did not focus search")
	}
	tt.Type("#4")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyDown)
	if !slices.Equal(chosen, []string{"first", "chapter"}) || !state.Open {
		t.Fatalf("search and list navigation = %v, open = %v", chosen, state.Open)
	}
	if err := tt.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if !slices.Equal(chosen, []string{"first", "chapter", "first"}) {
		t.Fatalf("returning to search retained the later source: %v", chosen)
	}
	tt.Key(0, ui.KeyEscape)
	if trigger, ok := tt.AccessByRole(ui.RoleButton, "Open turn directory"); state.Open || !ok || !trigger.Focused {
		t.Fatal("Escape did not close the pinned panel and focus its trigger")
	}
}

func TestNavigatorEscapeFromRailClosesPinnedPanel(t *testing.T) {
	var state messagenav.NavigatorState
	prefs := messagenav.NavigatorPrefs{Pinned: true}
	entries := []messagenav.Entry{{ID: "original", Label: "Original source"}}
	var chosen []string
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Navigator(c, &state, entries, messagenav.NavigatorOptions{
			Options: messagenav.Options{
				Label: "Turns", ReduceMotion: true, OnNavigate: func(id string) { chosen = append(chosen, id) },
			},
			Prefs: &prefs,
		})
	}, 800, 550)
	tt.SetLocale("en")
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Original source"); err != nil {
		t.Fatal(err)
	}
	if !state.Open || !slices.Equal(chosen, []string{"original"}) {
		t.Fatalf("rail click while pinned: open=%v navigations=%v", state.Open, chosen)
	}
	tt.Key(0, ui.KeyEscape)
	if trigger, ok := tt.AccessByRole(ui.RoleButton, "Open turn directory"); state.Open || !ok || !trigger.Focused {
		t.Fatal("Escape from the rail did not close the pinned panel and focus its trigger")
	}
}

func TestNavigatorSmallWindowAndHostFailure(t *testing.T) {
	state := messagenav.NavigatorState{Open: true}
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Navigator(c, &state, []messagenav.Entry{{ID: "a", Round: 1, Label: "A long source prompt that wraps in the narrow directory"}}, messagenav.NavigatorOptions{Options: messagenav.Options{ReduceMotion: true}, TotalTurns: -1, SavedTurns: -1, Error: "Index unavailable", Refreshing: true, OnRefresh: func() { t.Fatal("busy refresh activated") }})
	}, 300, 400)
	tt.SetLocale("en")
	panel, ok := tt.AccessByRole(ui.RolePopup, "Turns & chapters")
	if !ok || panel.Bounds.X < 0 || panel.Bounds.Y < 0 || panel.Bounds.X+panel.Bounds.W > 300 || panel.Bounds.Y+panel.Bounds.H > 400 {
		t.Fatalf("popup outside small window: %+v", panel)
	}
	if !tt.HasText("Index unavailable") {
		t.Fatal("host failure was hidden")
	}
	refresh, ok := tt.AccessByRole(ui.RoleButton, "Refresh directory")
	if !ok || !refresh.Disabled || !refresh.Busy {
		t.Fatal("refreshing state lost native availability")
	}
}

func TestNavigatorKeepsDistinctPopupOwnersAcrossResizeAndReopen(t *testing.T) {
	first := messagenav.NavigatorState{Open: true}
	firstPrefs := messagenav.NavigatorPrefs{Pinned: true}
	first.Directory.Query = "#4"
	var second messagenav.NavigatorState
	secondPrefs := messagenav.NavigatorPrefs{Pinned: true}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
			messagenav.Navigator(c.Key("first"), &first, []messagenav.Entry{{ID: "a", Round: 4, Label: "First source"}}, messagenav.NavigatorOptions{
				Options: messagenav.Options{Label: "First directory", ReduceMotion: true},
				Prefs:   &firstPrefs,
			})
			messagenav.Navigator(c.Key("second"), &second, []messagenav.Entry{{ID: "b", Round: 7, Label: "Second source"}}, messagenav.NavigatorOptions{
				Options: messagenav.Options{Label: "Second directory", ReduceMotion: true},
				Prefs:   &secondPrefs,
			})
		})
	}, 820, 500)
	tt.SetLocale("en")
	second.Open = true
	tt.Frame()
	check := func(label string, width, height float32) {
		t.Helper()
		const edge = 12
		popup, ok := tt.AccessByRole(ui.RolePopup, label)
		r := popup.Bounds
		if !ok || r.W <= 0 || r.H <= 0 || r.X < edge || r.Y < edge || r.X+r.W > width-edge || r.Y+r.H > height-edge {
			t.Fatalf("popup %q outside %dx%d: %+v", label, int(width), int(height), r)
		}
	}
	check("First directory", 820, 500)
	check("Second directory", 820, 500)
	tt.SetSize(320, 132)
	check("First directory", 320, 132)
	check("Second directory", 320, 132)
	tt.SetSize(820, 500)
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	if first.Open || second.Open || first.Directory.Query != "#4" || !firstPrefs.Pinned {
		t.Fatal("hide/show did not dismiss both popups and retain query and pin")
	}
	first.Open = true
	tt.Frame()
	check("First directory", 820, 500)
	if field, ok := tt.AccessByRole(ui.RoleTextField, "Search conversation"); !ok || !field.Focused {
		t.Fatal("reopen did not focus the retained search")
	}
}

func BenchmarkNavigatorRebuild(b *testing.B) {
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
				state := messagenav.NavigatorState{Open: panel != "closed"}
				switch panel {
				case "literal":
					state.Directory.Query = "journal"
				case "numeric":
					state.Directory.Query = fmt.Sprintf("#%d", count)
				}
				tt := ui.NewTester(func(c *ui.Context) {
					messagenav.Navigator(c, &state, entries, messagenav.NavigatorOptions{
						Options: messagenav.Options{ActiveID: entries[count-1].ID, ReduceMotion: true},
					})
				}, 640, 480)
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					tt.Frame()
				}
			})
		}
	}
}

func TestNavigatorUnmountClosesReplacementAndRemovesItsPaintedPopup(t *testing.T) {
	a, b := messagenav.NavigatorState{Open: true}, messagenav.NavigatorState{Open: true}
	owner := &a
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.Hex("#ccddee")).Children(func() {
			if mounted {
				messagenav.Navigator(c.Key("navigator"), owner, nil, messagenav.NavigatorOptions{
					Options: messagenav.Options{Label: "Sources"}, PanelHeight: 200,
				})
			}
		})
	}, 640, 480)
	owner = &b
	tt.Frame()
	tt.Advance(time.Second)
	if a.Open || !b.Open {
		t.Errorf("replacement should close A and leave B open: A=%v B=%v", a.Open, b.Open)
	}
	popup, ok := tt.AccessByRole(ui.RolePopup, "Sources")
	if !ok {
		t.Fatal("replacement popup did not open")
	}
	x, y := int(popup.Bounds.X+popup.Bounds.W)-14, int(popup.Bounds.Y)+20
	canvas := tt.Image().RGBAAt(639, y)
	if tt.Image().RGBAAt(x, y) == canvas {
		t.Fatal("sample misses the painted directory")
	}
	mounted = false
	tt.Frame()
	if b.Open || tt.Image().RGBAAt(x, y) != canvas {
		t.Fatalf("after unmount: state open=%v, directory painted=%v", b.Open, tt.Image().RGBAAt(x, y) != canvas)
	}
}

func TestNavigatorHostCloseReturnsFocusFromDirectory(t *testing.T) {
	var state messagenav.NavigatorState
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Navigator(c, &state, nil, messagenav.NavigatorOptions{})
	}, 640, 480)
	tt.SetLocale("en")
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	if !state.Open || !tt.Focused("Search conversation") {
		t.Fatal("directory did not take focus")
	}
	state.Open = false
	tt.Frame()
	if !tt.Focused("Open turn directory") {
		t.Fatal("closing the directory left focus on its exit copy")
	}
}

func TestNavigatorLatestArrowFollowsReadingDirection(t *testing.T) {
	state := messagenav.NavigatorState{Open: true}
	prefs := messagenav.NavigatorPrefs{Pinned: true}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(ui.LightTheme())
		ui.Column(c).Padding(20).Children(func() {
			messagenav.Navigator(c, &state, []messagenav.Entry{{ID: "first", Round: 1, Label: "Opening"}}, messagenav.NavigatorOptions{
				Options: messagenav.Options{ReduceMotion: true}, Prefs: &prefs, OnLatest: func() {},
			})
		})
	}, 640, 600)
	tt.SetLocale("en")
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		tt.SetDirection(dir)
		btn, ok := tt.AccessByRole(ui.RoleButton, "Return to latest")
		if !ok {
			t.Fatal("Latest action missing")
		}
		img := tt.Image()
		// The 14-DIP arrow sits at inline-end with the row's 6-DIP
		// padding. Away from the middle shaft, ink favors the arrowhead.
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
			prefs := messagenav.NavigatorPrefs{Pinned: true}
			state.Directory.Query = "#4"
			unavailable := false
			tt := ui.NewTester(func(c *ui.Context) {
				route := ui.Column(c).Fill().Hidden(unavailable && cause == "hidden").Disabled(unavailable && cause == "disabled")
				route.Children(func() {
					messagenav.Navigator(c, &state, nil, messagenav.NavigatorOptions{
						Options: messagenav.Options{Label: "Sources", ReduceMotion: true},
						Prefs:   &prefs,
					})
				})
				if cause == "disabled after children" {
					route.Disabled(unavailable)
				}
			}, 640, 480)
			tt.SetLocale("en")
			if err := tt.Click("Open turn directory"); err != nil {
				t.Fatal(err)
			}
			if !state.Open {
				t.Fatal("directory did not open")
			}
			unavailable = true
			tt.Frame()
			if _, popup := tt.AccessByRole(ui.RolePopup, "Sources"); state.Open || popup {
				t.Fatalf("unavailable trigger: open=%v popup=%v", state.Open, popup)
			}
			if cause != "hidden" {
				if trigger, ok := tt.AccessByRole(ui.RoleButton, "Open turn directory"); !ok || trigger.Expanded {
					t.Fatal("disabled directory trigger must be present and collapsed")
				}
			}
			unavailable = false
			tt.Frame()
			if state.Open || !prefs.Pinned || state.Directory.Query != "#4" {
				t.Fatal("restoring the trigger lost presentation preferences or reopened the directory")
			}
			if err := tt.Click("Open turn directory"); err != nil || !tt.Focused("Search conversation") {
				t.Fatalf("could not reopen and focus the search field: %v", err)
			}
		})
	}
}

func TestNavigatorReleaseAsParentDisables(t *testing.T) {
	for _, action := range []string{"Refresh directory", "Return to latest", "Pin directory", "Include reverted history"} {
		t.Run(action, func(t *testing.T) {
			s := messagenav.NavigatorState{Open: true}
			var prefs messagenav.NavigatorPrefs
			disabled, calls := false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				route := ui.Column(c).Fill()
				route.Children(func() {
					messagenav.Navigator(c, &s, nil, messagenav.NavigatorOptions{
						Options:       messagenav.Options{ReduceMotion: true},
						Prefs:         &prefs,
						OnPrefsChange: func(messagenav.NavigatorPrefs) { calls++ },
						OnRefresh:     func() { calls++ }, OnLatest: func() { calls++ },
					})
				})
				route.Disabled(disabled)
			}, 640, 600)
			tt.SetLocale("en")
			row, ok := tt.Find(action)
			if !ok {
				t.Fatalf("missing %q", action)
			}
			x, y := row.X+row.W/2, row.Y+row.H/2
			tt.Press(x, y)
			disabled = true
			tt.Release(x, y)
			if calls != 0 || s.Open || prefs.Pinned || prefs.IncludeReverted {
				t.Fatalf("disabled release: callbacks=%d open=%v pinned=%v includeReverted=%v", calls, s.Open, prefs.Pinned, prefs.IncludeReverted)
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
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Navigator(c, &state, entries, messagenav.NavigatorOptions{
			Options:     messagenav.Options{Label: "Turns", ActiveID: "turn-8", ReduceMotion: true},
			PanelHeight: 340,
		})
	}, 640, 500)
	tt.SetLocale("en")
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	popup, ok := tt.AccessByRole(ui.RolePopup, "Turns")
	if !ok {
		t.Fatal("missing directory popup")
	}
	var list, active ui.AccessInfo
	var foundList, foundActive bool
	for _, a := range tt.AccessAll() {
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
	tt := ui.NewTester(func(c *ui.Context) {
		messagenav.Navigator(c, &state, entries, messagenav.NavigatorOptions{
			Options: messagenav.Options{
				Label:        "Turns",
				ActiveID:     "t1",
				ReduceMotion: true,
				OnNavigate:   func(id string) { navigated = id },
			},
		})
	}, 640, 500)
	tt.SetLocale("en")
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	tt.Type("report")
	if navigated != "" {
		t.Fatalf("typing navigated early to %q", navigated)
	}
	if !tt.Focused("Search conversation") {
		t.Fatal("search input lost focus while typing")
	}
	popup, ok := tt.AccessByRole(ui.RolePopup, "Turns")
	if !ok {
		t.Fatal("missing directory popup")
	}
	findRow := func(name string) (ui.AccessInfo, bool) {
		for _, a := range tt.AccessAll() {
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
	img := tt.Image()
	// Compare background pixels along the right side of each row away from text glyphs.
	firstBg := img.RGBAAt(int(first.Bounds.X+first.Bounds.W-10), int(first.Bounds.Y+first.Bounds.H/2))
	secondBg := img.RGBAAt(int(second.Bounds.X+second.Bounds.W-10), int(second.Bounds.Y+second.Bounds.H/2))
	if firstBg == secondBg {
		t.Fatalf("first search match has no distinct visual highlight before Enter: first=%v second=%v", firstBg, secondBg)
	}
	tt.Key(0, ui.KeyEnter)
	if navigated != "t2" {
		t.Fatalf("Enter navigated to %q, want highlighted first match t2", navigated)
	}
}
