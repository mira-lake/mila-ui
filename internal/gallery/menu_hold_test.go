package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pointIntoSessionMenu(t *testing.T, tt *ui.Tester, name, source string) {
	t.Helper()
	if source == "button" {
		mustClick(t, tt, galleryText("zh-Hans", "menuContextSessionActions", map[string]any{"name": name}))
	} else if err := tt.RightClick(name); err != nil {
		t.Fatal(err)
	}
	action, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy("zh-Hans", "Rename"))
	if !ok {
		t.Fatalf("%s: missing menu for %s", source, name)
	}
	tt.MoveTo(action.Bounds.Center())
}

func TestHoldMenuOpenOutlineOnBlack(t *testing.T) {
	d := new(holdMenuFamily).ensure().Form
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(app)
		renderHoldMenu(&d)
	}, 720, 540)
	edges := func() [2]color.RGBA {
		img := tt.Image()
		var out [2]color.RGBA
		for i, id := range contextSessionIDs {
			row, ok := tt.AccessByRole(ui.RoleListItem, contextSessionName("zh-Hans", id))
			if !ok {
				t.Fatalf("missing row %s", id)
			}
			out[i] = img.RGBAAt(int(row.Bounds.X+row.Bounds.W/4), galleryPixel(row.Bounds.Y))
		}
		return out
	}
	rest := edges()
	ink := app.Tokens().Action.GhostBorderPressed
	openEdge := color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: 255}
	for _, source := range []string{"button", "context"} {
		// Switch directly from the other row to the current one.
		for _, i := range []int{1, 0} {
			id := contextSessionIDs[i]
			pointIntoSessionMenu(t, tt, contextSessionName("zh-Hans", id), source)
			want := rest
			want[i] = openEdge
			if got := edges(); got != want || got == rest || d.Current.Peek() != "design" {
				t.Fatalf("%s on %s: open edges %v, want %v", source, id, got, want)
			}
		}
		tt.Key(0, ui.KeyEscape)
		if got := edges(); got != rest {
			t.Fatalf("%s: edges after Escape = %v, want %v", source, got, rest)
		}
	}
}

func TestHoldMenuTracksOpenRowWithoutSelectingIt(t *testing.T) {
	d := new(holdMenuFamily).ensure().Form
	tt := newGalleryTester(t, func() { renderHoldMenu(&d) }, 720, 540)
	name := contextSessionName("zh-Hans", "release")
	row, ok := tt.AccessByRole(ui.RoleListItem, name)
	if !ok {
		t.Fatal("missing target row")
	}
	fill := func() color.RGBA {
		return tt.Image().RGBAAt(int(row.Bounds.X+row.Bounds.W/4), int(row.Bounds.Y+6))
	}
	idle := fill()
	tt.MoveTo(row.Bounds.Center())
	hover := fill()
	if hover == idle {
		t.Fatal("no hover feedback")
	}
	for _, source := range []string{"button", "context"} {
		pointIntoSessionMenu(t, tt, name, source)
		if fill() != hover || d.Current.Peek() != "design" {
			t.Fatalf("%s: opened menu lost the anchor or changed selection", source)
		}
		tt.Key(0, ui.KeyEscape)
		if fill() != idle || d.Rows[1].IsOpen() || d.Rows[1].IsContextOpen() {
			t.Fatalf("%s: escape did not clear the anchor", source)
		}
	}
}

func TestHoldSessionMenuOriginalTargetAndGallery(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/%v", width, dark), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation("#components/ActionMenu-02")
				tt := newGalleryTester(t, s.View, float32(width), 844)
				name := contextSessionName("zh-Hans", "release")
				row, ok := tt.AccessByRole(ui.RoleListItem, name)
				if !ok || row.Bounds.Y+row.Bounds.H > 844 || row.Bounds.X+row.Bounds.W > float32(width) {
					t.Fatal("session row not visible")
				}
				if err := tt.RightClick(name); err != nil {
					t.Fatal(err)
				}
				if s.HoldMenus.Form.Current.Peek() != "design" {
					t.Fatal("right click selected another session")
				}
				mustClick(t, tt, menuCopy("zh-Hans", "HoldDelete"))
				if s.HoldMenus.Form.Last.Peek() != "" || !s.HoldMenus.Form.Rows[1].IsContextOpen() {
					t.Fatal("short click dispatched or closed")
				}
				action, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy("zh-Hans", "HoldDelete"))
				if !ok || action.Bounds.X < 0 || action.Bounds.X+action.Bounds.W > float32(width) {
					t.Fatal("menu row overflow")
				}
				r := action.Bounds
				tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
				tt.Advance(300 * time.Millisecond)
				shot(t, tt, fmt.Sprintf("hold-menu-%d-dark%v-half", width, dark))
				tt.Advance(300 * time.Millisecond)
				tt.Frame()
				if !strings.Contains(s.HoldMenus.Form.Last.Peek(), name) || s.HoldMenus.Form.Current.Peek() != "design" {
					t.Fatal("wrong original session")
				}
				if s.HoldMenus.Form.Rows[1].IsContextOpen() {
					t.Fatal("confirmed menu remained open")
				}
				if s.HoldMenus.Preview.Last.Peek() != "" {
					t.Fatal("document result leaked into preview")
				}
				tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				mustClick(t, tt, menuCopy("zh-Hans", "HoldDisabled"))
				if err := tt.RightClick(name); err != nil {
					t.Fatal(err)
				}
				disabledAction, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy("zh-Hans", "HoldDelete"))
				if !ok || !disabledAction.Disabled {
					t.Fatalf("live preview did not disable hold delete action: ok=%v acc=%+v", ok, disabledAction)
				}
				detail := s.holdMenuSections()
				source := detail.resolveCode()
				if detail.BuildCode != nil || source != compiledExample("ActionMenu-02") {
					t.Fatalf("ActionMenu-02 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
				}
				if !strings.Contains(source, "HoldDuration: 600 * time.Millisecond") {
					t.Fatal("usage missing hold duration")
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+source+"\n}", 0); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestMenuLongPressLosesCaptureToSibling(t *testing.T) {
	for _, button := range []int{1, 2} {
		t.Run(fmt.Sprint(button), func(t *testing.T) {
			d := new(holdMenuFamily).ensure().Form
			tt := newGalleryTester(t, func() { renderHoldMenu(&d) }, 720, 540)
			if err := tt.RightClick(contextSessionName("zh-Hans", "release")); err != nil {
				t.Fatal(err)
			}
			position := func(key string) ui.Point {
				t.Helper()
				item, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy("zh-Hans", key))
				if !ok || item.Offscreen {
					t.Fatalf("missing action %s", key)
				}
				r := item.Bounds
				return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			}
			remove, other := position("HoldDelete"), position("Pin")
			tt.MoveTo(remove)
			tt.PressButton(remove, 0, 1)
			tt.Advance(150 * time.Millisecond)
			tt.PressButton(other, button, 1)
			tt.ReleaseButton(remove, 0)
			tt.ReleaseButton(other, button)
			tt.Advance(time.Second)
			if d.Last.Peek() != "" || d.Current.Peek() != "design" || tt.Timers() != 0 {
				t.Fatalf("capture change dispatched an action or left a timer: current=%q action=%q timers=%d", d.Current.Peek(), d.Last.Peek(), tt.Timers())
			}
		})
	}
}

func TestMenuKeyboardHoldInterruptedBySiblingPress(t *testing.T) {
	for _, button := range []int{1, 2} {
		t.Run(fmt.Sprint(button), func(t *testing.T) {
			d := new(holdMenuFamily).ensure().Form
			tt := newGalleryTester(t, func() { renderHoldMenu(&d) }, 720, 540)
			name := contextSessionName("zh-Hans", "release")
			if err := tt.RightClick(name); err != nil {
				t.Fatal(err)
			}
			pin, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy("zh-Hans", "Pin"))
			if !ok || pin.Offscreen {
				t.Fatal("missing sibling action")
			}
			// Keep the pointer stationary on the sibling throughout the keyboard hold.
			other := pin.Bounds.Center()
			tt.MoveTo(other)
			tt.Key(0, ui.KeyEnd)
			remove := menuCopy("zh-Hans", "HoldDelete")
			if !tt.Focused(remove) {
				t.Fatal("delete did not receive keyboard focus")
			}
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(150 * time.Millisecond)
			if !tt.Focused(remove) || tt.Timers() == 0 {
				t.Fatal("keyboard hold was not active before the competing press")
			}
			tt.PressButton(other, button, 1)
			if !tt.Focused(remove) {
				t.Fatal("competing press moved focus away from delete")
			}
			tt.Advance(600 * time.Millisecond)
			if !tt.Focused(remove) || d.Last.Peek() != "" || !d.Rows[1].IsContextOpen() || d.Rows[1].ArmedID() != "" {
				t.Fatal("competing press did not cancel the focused keyboard hold")
			}
			tt.KeyRelease(0, ui.KeySpace)
			tt.ReleaseButton(other, button)
			if !tt.Focused(remove) || d.Last.Peek() != "" || tt.Timers() != 0 {
				t.Fatal("release moved focus, dispatched an action or retained a timer")
			}
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance((600 - 2*16) * time.Millisecond)
			tt.KeyRelease(0, ui.KeySpace)
			want := galleryText("zh-Hans", "menuContextObjectIntent", map[string]any{"action": menuCopy("zh-Hans", "Delete"), "name": name})
			if d.Last.Peek() != want || d.Current.Peek() != "design" || d.Rows[1].IsContextOpen() || tt.Timers() != 0 {
				t.Fatalf("fresh hold did not confirm the original target: last=%q timers=%d", d.Last.Peek(), tt.Timers())
			}
		})
	}
}
