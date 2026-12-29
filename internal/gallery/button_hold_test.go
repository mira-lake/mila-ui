package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestHoldButtonGalleryFormsAndHostReset(t *testing.T) {
	for i, id := range holdButtonIDs {
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%v", id, width, dark), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
					tt := newGalleryTester(t, s.View, float32(width), 844)
					kind := []string{"Archive", "Delete", "Duration"}[i]
					label := holdCopy("zh-Hans", kind+"Label")
					a, ok := tt.AccessByRole(ui.RoleButton, label)
					if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) || a.Bounds.Y+a.Bounds.H > 844 {
						t.Fatalf("first specimen is not usable: %+v", a)
					}
					// Use the specimen bounds; the navigation leaf has the same label.
					tt.Press(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}, 0)
					tt.Release(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
					d := buttonExampleState(&s.ButtonFamily.Examples, id)
					if d.Confirmed.Peek() {
						t.Fatal("click confirmed gallery action")
					}
					r := a.Bounds
					tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
					tt.Advance(2 * time.Second)
					if !d.Confirmed.Peek() || !tt.HasText(holdCopy("zh-Hans", kind+"Confirmed")) {
						t.Fatal("hold did not confirm")
					}
					tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
					mustClick(t, tt, holdCopy("zh-Hans", "Reset"))
					if d.Confirmed.Peek() {
						t.Fatal("demo reset failed")
					}
					if buttonExampleState(&s.ButtonFamily.Previews, id).Confirmed.Peek() {
						t.Fatal("document state leaked into card")
					}
					want := compiledExample(fmt.Sprintf("HoldButton-%02d", i+1))
					for _, longer := range []bool{false, true} {
						d.HoldLong.Set(longer)
						d.Disabled.Set(true)
						d.Reduced.Set(true)
						detail := s.holdButtonDetail(id)
						if detail.BuildCode != nil || detail.resolveCode() != want {
							t.Fatalf("%s code mismatch (dynamic=%v)", id, detail.BuildCode != nil)
						}
						if _, err := parser.ParseFile(token.NewFileSet(), "hold.go", "package example\nfunc view() {\n"+want+"\n}", 0); err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		}
	}
}

func TestHoldButtonStageCancelsAndRestarts(t *testing.T) {
	d := newButtonExample()
	d.Reduced.Set(true)
	tt := newGalleryTester(t, func() { renderHoldButton("button-hold-duration", d) }, 440, 120)
	tt.SetLocale("en")
	info, ok := tt.AccessByRole(ui.RoleButton, holdCopy("en", "DurationLabel"))
	if !ok {
		t.Fatal("missing timed action")
	}
	pt := info.Bounds.Center()
	tt.Press(pt, 0)
	tt.Advance(300 * time.Millisecond)
	tt.SetWindowHidden(true)
	tt.Advance(2 * time.Second)
	if tt.Timers() != 0 || d.Confirmed.Peek() {
		t.Fatal("hidden hold was not cancelled")
	}
	tt.SetWindowHidden(false)
	tt.Release(pt)
	d.HoldLong.Set(true)
	tt.Frame()
	tt.Press(pt, 0)
	tt.Advance(1100 * time.Millisecond)
	if d.Confirmed.Peek() {
		t.Fatal("old hold duration survived the setting change")
	}
	tt.Advance(450 * time.Millisecond)
	tt.Release(pt)
	if !d.Confirmed.Peek() || !tt.HasText(holdCopy("en", "DurationConfirmed")) {
		t.Fatal("long hold did not confirm")
	}
}

func TestHoldButtonDurationShowsHintBelowAction(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = locale
			s.RestoreBrowserLocation("#components/HoldButton-03")
			tt := newGalleryTester(t, s.View, 1280, 900)
			tt.SetLocale(locale)

			btn, ok := tt.AccessByRole(ui.RoleButton, holdCopy(locale, "DurationLabel"))
			if !ok {
				t.Fatal("missing hold button")
			}
			longOpt, ok := tt.AccessNamed(holdCopy(locale, "Long"))
			if !ok {
				t.Fatal("missing long duration option")
			}
			hint, ok := tt.AccessNamed(holdCopy(locale, "DurationHint"))
			if !ok {
				t.Fatal("missing inline duration hint")
			}
			if hint.Bounds.Y < btn.Bounds.Y+btn.Bounds.H || hint.Bounds.Y >= longOpt.Bounds.Y {
				t.Fatalf("duration hint should sit directly below button and above settings: btn=%+v hint=%+v opt=%+v", btn.Bounds, hint.Bounds, longOpt.Bounds)
			}

			mustClick(t, tt, holdCopy(locale, "Long"))
			longHint, ok := tt.AccessNamed(holdCopy(locale, "LongHint"))
			if !ok || longHint.Bounds.Y < btn.Bounds.Y+btn.Bounds.H || longHint.Bounds.Y >= longOpt.Bounds.Y {
				t.Fatalf("long duration hint did not update beneath button: (%v, %+v)", ok, longHint)
			}
			feedback := func(key string) ui.Rect {
				t.Helper()
				label := holdCopy(locale, key)
				r, ok := tt.Find(label)
				if !ok || r.Empty() || r.Y <= longOpt.Bounds.Y {
					t.Fatalf("missing feedback %q below settings: %v", label, r)
				}
				return r
			}
			pending := feedback("Pending")
			point := btn.Bounds.Center()
			tt.Press(point, 0)
			tt.Advance(300 * time.Millisecond)
			tt.Release(point)
			feedback("Pending")
			tt.Press(point, 0)
			tt.Advance(1600 * time.Millisecond)
			tt.Release(point)
			if done := feedback("Feedback"); done.Y != pending.Y || done.H != pending.H {
				t.Fatalf("confirmation shifted the feedback row: %v -> %v", pending, done)
			}
			mustClick(t, tt, holdCopy(locale, "Reset"))
			feedback("Pending")
		})
	}
}
