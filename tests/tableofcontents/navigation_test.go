package tableofcontents_test

import (
	"fmt"
	"image/color"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProgressBoundaries(t *testing.T) {
	items := []tableofcontents.Item{{ID: "a", Position: 100}, {ID: "b", Position: 500}, {ID: "tail", Position: 950}}
	for _, tc := range []struct {
		y     float32
		index int
	}{{0, -1}, {100, 0}, {500, 1}, {800, 2}} {
		i, f := tableofcontents.Progress(items, tableofcontents.Reading{Y: tc.y, Max: 800, Height: 200})
		if i != tc.index || f < 0 || f > 1 {
			t.Fatalf("y=%g got %d %g", tc.y, i, f)
		}
	}
	if i, _ := tableofcontents.Progress(nil, tableofcontents.Reading{}); i != -1 {
		t.Fatal(i)
	}
}
func TestNavigationIdentityKeyboardAndIdle(t *testing.T) {
	var s tableofcontents.State
	var chosen string
	items := []tableofcontents.Item{{ID: "a", Label: "Repeated", Level: 1}, {ID: "b", Label: "重复 Unicode 中文 heading wraps across multiple lines", Level: 3, Position: 400}, {ID: "c", Label: "Repeated", Level: 2, Position: 800}}
	r := tableofcontents.Reading{Max: 900, Height: 200}
	o := tableofcontents.Options{Height: 150, OnNavigate: func(id string) { chosen = id }}
	tt := ui.NewTester(func(c *ui.Context) { tableofcontents.Navigation(c, &s, items, r, o) }, 180, 220)
	if err := tt.Click(items[1].Label); err != nil {
		t.Fatal(err)
	}
	if chosen != "b" {
		t.Fatal(chosen)
	}
	// Reordering the live headings preserves focus by ID.
	items[1], items[2] = items[2], items[1]
	items[1].Position, items[2].Position = 400, 800
	tt.Frame()
	chosen = ""
	tt.Key(0, ui.KeyEnter)
	if chosen != "b" {
		t.Fatalf("focus followed the previous index: activated %q", chosen)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if chosen != "a" {
		t.Fatal(chosen)
	}
	r.Y = 650
	tt.Frame()
	tt.Advance(time.Second)
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("static navigation keeps animating")
	}
	items = []tableofcontents.Item{{ID: "new", Label: "Replacement"}}
	tt.Frame()
	tt.Advance(time.Second)
	if err := tt.Click("Replacement"); err != nil {
		t.Fatal(err)
	}
	if chosen != "new" {
		t.Fatal(chosen)
	}
}

func TestRowTurnoverKeepsWindowHandlesBounded(t *testing.T) {
	var state tableofcontents.State
	var rows []tableofcontents.Item
	setRow := func(id string) { rows = []tableofcontents.Item{{ID: id, Label: id}} }
	setRow("Initial row")
	var registered int
	tt := ui.NewTester(func(c *ui.Context) {
		tableofcontents.Navigation(c, &state, rows, tableofcontents.Reading{}, tableofcontents.Options{ReduceMotion: true})
		// MyGo registers native focus handles for the lifetime of the window.
		registered = reflect.ValueOf(c).Elem().FieldByName("rt").Elem().FieldByName("refs").Len()
	}, 640, 480)
	tt.Frame()
	want := registered
	for i := range 10 {
		id := fmt.Sprintf("Replacement %d", i)
		setRow(id)
		tt.Frame()
		if !tt.HasText(id) {
			t.Fatalf("replacement %q did not render", id)
		}
		if registered != want {
			t.Fatalf("replacement %d registered %d handles, want %d", i, registered, want)
		}
	}
}

func TestNavigationHoverAndPressUseSemanticSurfaces(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			a := theme.NewAppearance(options)
			tok := theme.TokensForAppearance(a)
			var state tableofcontents.State
			var activated string
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				tableofcontents.Navigation(c, &state, []tableofcontents.Item{{ID: "intro", Label: "Introduction"}},
					tableofcontents.Reading{ActiveID: "intro"},
					tableofcontents.Options{OnNavigate: func(id string) { activated = id }})
			}, 320, 140)
			row, ok := tt.AccessByRole(ui.RoleButton, "Introduction")
			if !ok {
				t.Fatal("heading button is missing")
			}
			x, y := row.Bounds.X+row.Bounds.W-16, row.Bounds.Y+row.Bounds.H/2
			check := func(state string, want ui.Color) {
				t.Helper()
				got := tt.Image().RGBAAt(int(x), int(y))
				if got != (color.RGBA{want.R, want.G, want.B, want.A}) {
					t.Fatalf("%s heading face = %v, want %v", state, got, want)
				}
			}
			tt.Move(x, y)
			check("hovered", tok.Surface.Hover)
			tt.Press(x, y)
			check("pressed", tok.Surface.Pressed)
			tt.Release(x, y)
			if activated != "intro" {
				t.Fatalf("heading activated %q, want intro", activated)
			}
		})
	}
}

func TestNavigationRetiresHandlesOnUnmountAndStateReplacement(t *testing.T) {
	for _, unmount := range []bool{false, true} {
		t.Run(fmt.Sprintf("unmount=%t", unmount), func(t *testing.T) {
			state := new(tableofcontents.State)
			mounted := true
			items := []tableofcontents.Item{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: "Third"}}
			var registered int
			tt := ui.NewTester(func(c *ui.Context) {
				if mounted {
					tableofcontents.Navigation(c, state, items, tableofcontents.Reading{}, tableofcontents.Options{ReduceMotion: true})
				}
				registered = reflect.ValueOf(c).Elem().FieldByName("rt").Elem().FieldByName("refs").Len()
			}, 500, 260)
			// One viewport, one origin and one handle per row, with room for the
			// previous frame's handles during a same-slot replacement.
			bound := 2 * (len(items) + 2)
			for range 12 {
				if unmount {
					mounted = false
					tt.Frame()
				}
				state = new(tableofcontents.State)
				mounted = true
				tt.Frame()
				if !tt.HasText("Third") || registered > bound {
					t.Fatalf("registered %d handles after turnover, bound %d", registered, bound)
				}
			}
		})
	}
}

func TestNavigationMirrorsNestedPaddingAndProgressLane(t *testing.T) {
	items := []tableofcontents.Item{{ID: "first", Label: "Chapter", Level: 1}, {ID: "nested", Label: "Section", Level: 3, Position: 80}, {ID: "end", Label: "End", Level: 2, Position: 160}}
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(dir), func(t *testing.T) {
			var state tableofcontents.State
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				tableofcontents.Navigation(c, &state, items, tableofcontents.Reading{Y: 115, Max: 180, Height: 30}, tableofcontents.Options{Height: 120, ReduceMotion: true})
			}, 156, 180)
			tt.SetDirection(dir)
			tt.Frame()
			img := tt.Image()
			inkInset := func(label string, laneClearance int) int {
				t.Helper()
				btn, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("heading %q missing", label)
				}
				for x := laneClearance; x < int(btn.Bounds.W); x++ {
					at := int(btn.Bounds.X) + x
					if dir == ui.RightToLeft {
						at = int(btn.Bounds.X+btn.Bounds.W) - 1 - x
					}
					for y := int(btn.Bounds.Y) + 6; y < int(btn.Bounds.Y+btn.Bounds.H)-5; y++ {
						pixel := img.RGBAAt(at, y)
						if pixel.R < 175 && pixel.G < 175 && pixel.B < 175 {
							return x
						}
					}
				}
				t.Fatalf("heading %q did not paint", label)
				return 0
			}
			if p, q := inkInset("Chapter", 16), inkInset("Section", 36); p < 24 || p > 27 || q < 48 || q > 51 {
				t.Fatalf("logical start ink insets are %v and %v, want close to 24 and 48", p, q)
			}
			accent := theme.TokensForAppearance(appearance).Selection.Mark
			want := color.RGBA{accent.R, accent.G, accent.B, accent.A}
			pixels := 0
			for y := 25; y < 135; y++ {
				for x := 0; x < 40; x++ {
					at := x
					if dir == ui.RightToLeft {
						at = img.Bounds().Dx() - 1 - x
					}
					if img.RGBAAt(at, y) == want {
						pixels++
					}
				}
			}
			if pixels < 10 {
				t.Fatalf("missing mirrored reading accent and marker, found %d pixels", pixels)
			}
		})
	}
}

func TestNavigationFocusForRepeatedAndEmptyIDs(t *testing.T) {
	items := []tableofcontents.Item{
		{ID: "part", Label: "Overview"},
		{Label: "First untitled section"},
		{ID: "part", Label: "Details"},
		{Label: "Second untitled section"},
		{ID: "part#2", Label: "Appendix"},
	}
	var state tableofcontents.State
	var chosen []string
	o := tableofcontents.Options{Height: 210, OnNavigate: func(id string) { chosen = append(chosen, id) }}
	tt := ui.NewTester(func(c *ui.Context) {
		tableofcontents.Navigation(c, &state, items, tableofcontents.Reading{}, o)
	}, 320, 280)
	if err := tt.Click("Overview"); err != nil {
		t.Fatal(err)
	}
	for i, item := range items {
		if i > 0 {
			tt.Key(0, ui.KeyDown)
		}
		chosen = nil
		tt.Key(0, ui.KeyEnter)
		if !tt.Focused(item.Label) || len(chosen) != 1 || chosen[0] != item.ID {
			t.Fatalf("row %q: focused=%v, navigation=%q", item.Label, tt.Focused(item.Label), chosen)
		}
	}
	// Move an unrelated heading before the focused second occurrence.
	tt.Key(0, ui.KeyUp)
	items = append([]tableofcontents.Item{items[4]}, items[:4]...)
	tt.Frame()
	if !tt.Focused("Second untitled section") {
		t.Fatal("moving a different ID lost the focused heading")
	}
	tt.Key(0, ui.KeyHome)
	if !tt.Focused("Appendix") {
		t.Fatal("Home did not follow the new order")
	}
}

func TestReplacedHeadingDoesNotReceivePendingClick(t *testing.T) {
	var state tableofcontents.State
	items := []tableofcontents.Item{{ID: "start", Label: "Introduction"}}
	var chosen []string
	tt := ui.NewTester(func(c *ui.Context) {
		tableofcontents.Navigation(c, &state, items, tableofcontents.Reading{}, tableofcontents.Options{
			OnNavigate: func(id string) { chosen = append(chosen, id) },
		})
	}, 260, 180)
	box := directoryButton(t, tt, "Introduction").Bounds
	x, y := box.X+box.W/2, box.Y+box.H/2
	tt.Press(x, y)
	items[0] = tableofcontents.Item{ID: "end", Label: "Conclusion"}
	tt.Frame()
	tt.Release(x, y)
	if len(chosen) != 0 {
		t.Fatalf("replacing a pressed heading navigated to %q", chosen)
	}
}

func TestNavigationWithoutCallerState(t *testing.T) {
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		tableofcontents.Navigation(c, nil, []tableofcontents.Item{{ID: "first", Label: "First"}}, tableofcontents.Reading{}, tableofcontents.Options{OnNavigate: func(id string) { chosen = id }})
	}, 200, 140)
	tt.Frame()
	if err := tt.Click("First"); err != nil || chosen != "first" {
		t.Fatalf("activation = %q, %v", chosen, err)
	}
}
