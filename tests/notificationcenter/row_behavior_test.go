package notificationcenter_test

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"testing"
	"time"
	"weak"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRowActionDoubleClickDoesNotActOnReplacement(t *testing.T) {
	for _, tc := range []struct {
		name       string
		unreadOnly bool
		button     string
		remove     bool
	}{
		{name: "mark_read_in_unread", unreadOnly: true, button: "标为已读", remove: false},
		{name: "dismiss_in_unread", unreadOnly: true, button: "移除通知", remove: true},
		{name: "dismiss_in_all", unreadOnly: false, button: "移除通知", remove: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := []notificationcenter.Item{
				{ID: "a", Title: "Alpha", Preview: "First"},
				{ID: "b", Title: "Beta", Preview: "Second"},
				{ID: "c", Title: "Gamma", Preview: "Third"},
			}
			s := notificationcenter.NewState()
			if err := s.SetItems(items); err != nil {
				t.Fatal(err)
			}
			s.SetOpen(true)
			s.SetUnreadOnly(tc.unreadOnly)
			var intents []notificationcenter.Intent

			tt := tester(t, func() {
				ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.Padding(24)).Children(func() {
					notificationcenter.Center(s, notificationcenter.Options{
						OnIntent: func(in notificationcenter.Intent) {
							intents = append(intents, in)
							next := make([]notificationcenter.Item, 0, len(items))
							for _, it := range items {
								matched := false
								for _, id := range in.IDs {
									if it.ID == id {
										matched = true
										break
									}
								}
								if matched {
									if in.Remove {
										continue
									}
									it.Read = in.Read
								}
								next = append(next, it)
							}
							items = next
							if err := s.SetItems(items); err != nil {
								t.Fatal(err)
							}
						},
					})
				})
			}, 640, 720)
			tt.Advance(time.Second)

			rowA, ok := tt.AccessByRole(ui.RoleButton, "Alpha")
			if !ok {
				t.Fatal("missing Alpha row")
			}
			tt.MoveTo(rowA.Bounds.Center())
			tt.Frame()
			pt := buttonPoint(t, tt, tc.button)

			// Native double-click at the same point 115ms apart: first acts on Alpha,
			// second lands on Beta which shifted into Alpha's slot and must be ignored.
			tt.PressButton(pt, 0, 1)
			tt.ReleaseButton(pt, 0)
			tt.Advance(115 * time.Millisecond)
			tt.ClickCount(pt, 2)
			tt.Frame()

			if len(intents) != 1 || len(intents[0].IDs) != 1 || intents[0].IDs[0] != "a" {
				t.Fatalf("second click of double-click acted on replacement row: intents=%+v", intents)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Beta"); !ok {
				t.Fatal("Beta should remain untouched after stationary double-click")
			}

			// Positive check: pausing and clicking fresh at the same point acts on Beta.
			tt.Advance(600 * time.Millisecond)
			tt.ClickAt(pt)
			tt.Frame()
			if len(intents) != 2 || intents[1].IDs[0] != "b" {
				t.Fatalf("fresh click after pause did not act on Beta: intents=%+v", intents)
			}

			// Positive check: keyboard Enter still works immediately on Gamma.
			if err := tt.Focus("Third"); err != nil {
				t.Fatal(err)
			}
			for range 4 {
				tt.Key(0, ui.KeyTab)
				if b, ok := tt.AccessByRole(ui.RoleButton, tc.button); ok && b.Focused {
					break
				}
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if len(intents) != 3 || intents[2].IDs[0] != "c" {
				t.Fatalf("keyboard Enter did not act on Gamma: intents=%+v", intents)
			}
		})
	}

	// Positive check: double-clicking mark-read in All tab keeps the same row in place
	// and toggles it back on the second click.
	t.Run("same_row_toggle_in_all", func(t *testing.T) {
		items := []notificationcenter.Item{
			{ID: "a", Title: "Alpha"},
			{ID: "b", Title: "Beta"},
		}
		s := notificationcenter.NewState()
		if err := s.SetItems(items); err != nil {
			t.Fatal(err)
		}
		s.SetOpen(true)
		var intents []notificationcenter.Intent
		tt := tester(t, func() {
			notificationcenter.Center(s, notificationcenter.Options{
				OnIntent: func(in notificationcenter.Intent) {
					intents = append(intents, in)
					for i := range items {
						if items[i].ID == in.IDs[0] {
							items[i].Read = in.Read
						}
					}
					_ = s.SetItems(items)
				},
			})
		}, 640, 720, true)
		rowA, _ := tt.AccessByRole(ui.RoleButton, "Alpha")
		tt.MoveTo(rowA.Bounds.Center())
		tt.Frame()
		pt := buttonPoint(t, tt, "标为已读")
		tt.ClickAt(pt)
		tt.Advance(100 * time.Millisecond)
		tt.ClickCount(pt, 2)
		if len(intents) != 2 || !intents[0].Read || intents[1].Read {
			t.Fatalf("same-row toggle double-click failed: intents=%+v", intents)
		}
	})
}

func TestRemovingRowKeepsContentDuringExit(t *testing.T) {
	solidIcon := ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><rect x="2" y="2" width="20" height="20" fill="currentColor"/></svg>`))
	retired := weak.Make(solidIcon)

	s := notificationcenter.NewState()
	items := []notificationcenter.Item{
		{ID: "read-item", Title: "Completed report", Preview: "notes.pdf", Time: "2m", Read: true, Icon: solidIcon},
		{ID: "unread-item", Title: "Pending review", Preview: "diff.patch", Time: "5m", Read: false, Icon: solidIcon},
		{ID: "tail-item", Title: "Earlier event", Preview: "done", Time: "1d", Read: true},
	}
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	s.SetOpen(true)

	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.Padding(24)).Children(func() {
			notificationcenter.Center(s, notificationcenter.Options{})
		})
	}, 640, 720, false)
	tt.Advance(time.Second)

	tok := theme.TokensFor(theme.Theme(true))
	mark := tok.Selection.Mark

	hasUnreadDot := func(img *image.RGBA, area ui.Rect) bool {
		x0, y0 := int(area.X), int(area.Y)
		x1, y1 := int(area.X+area.W), int(area.Y+area.H)
		hits := 0
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				// Unread dot uses accent blue (Selection.Mark), strongly higher B than R.
				if int(px.B)-int(px.R) > 40 && int(px.B) > 100 && mark.B > mark.R {
					hits++
				}
			}
		}
		return hits >= 4
	}

	countBrightTextPixels := func(img *image.RGBA, area ui.Rect, bg color.RGBA, threshold int) int {
		x0, y0 := int(area.X), int(area.Y)
		x1, y1 := int(area.X+area.W), int(area.Y+area.H)
		count := 0
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				dr := int(px.R) - int(bg.R)
				dg := int(px.G) - int(bg.G)
				db := int(px.B) - int(bg.B)
				if dr*dr+dg*dg+db*db > threshold*threshold {
					count++
				}
			}
		}
		return count
	}

	// Capture title area of the read row before removing it.
	rowRead, ok := tt.AccessByRole(ui.RoleButton, "Completed report")
	if !ok {
		t.Fatal("missing read row")
	}
	titleBand := ui.Rect{
		X: rowRead.Bounds.X + 44,
		Y: rowRead.Bounds.Y,
		W: rowRead.Bounds.W - 104,
		H: 22,
	}
	panelBg := panelPixel(t, tt, 5)
	beforeText := countBrightTextPixels(tt.Image(), titleBand, panelBg, 25)
	if beforeText < 30 {
		t.Fatalf("expected title pixels before removal, got %d", beforeText)
	}
	if hasUnreadDot(tt.Image(), titleBand) {
		t.Fatal("read row unexpectedly showed unread dot before removal")
	}

	// Remove the read row; check both the first exit frame and mid-exit (~48ms of 100ms fade).
	if err := s.SetItems(items[1:]); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := countBrightTextPixels(tt.Image(), titleBand, panelBg, 25); got < 30 {
		t.Fatalf("exiting read row lost its title text on first exit frame: before=%d first=%d", beforeText, got)
	}
	if hasUnreadDot(tt.Image(), titleBand) {
		t.Fatal("exiting read row flashed an unread blue dot on first exit frame")
	}
	tt.Advance(32 * time.Millisecond)
	exitingImg := tt.Image()
	if midText := countBrightTextPixels(exitingImg, titleBand, panelBg, 10); midText < 20 {
		t.Fatalf("exiting read row lost its title text during exit fade: before=%d mid=%d", beforeText, midText)
	}
	if hasUnreadDot(exitingImg, titleBand) {
		t.Fatal("exiting read row flashed an unread blue dot during exit")
	}

	// Let exit settle, then remove all remaining rows and verify icon GC.
	tt.Advance(300 * time.Millisecond)
	if err := s.SetItems(nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	solidIcon = nil
	items = nil
	runtime.GC()
	if retired.Value() != nil {
		t.Fatal("exited row retained retired icon after exit cleanup")
	}
	runtime.KeepAlive(tt)
}

func TestRowPressKeepsContentUnscaledWithBackground(t *testing.T) {
	dark := ui.NewSignal(true)
	s := notificationcenter.NewState()
	if err := s.SetItems([]notificationcenter.Item{
		{ID: "export", Tone: notificationcenter.Success, Title: "Export ready", Preview: "notes.pdf", Detail: "Saved to workspace.", Time: "18m"},
		{ID: "other", Title: "Other notice", Preview: "summary", Time: "42m"},
	}); err != nil {
		t.Fatal(err)
	}
	s.SetOpen(true)

	tt := tester(t, func() {
		c := ui.Current()
		ui.Watch(dark.Get, func(isDark, _ bool) {
			c.SetTheme(theme.Theme(isDark))
		})
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.Padding(24)).Children(func() {
			notificationcenter.Center(s, notificationcenter.Options{})
		})
	}, 640, 720, false)
	tt.Advance(time.Second)

	// iconLeftEdge finds the leftmost pixel of the green Success icon well
	// (distinct from neutral hover/pressed backgrounds by green-minus-red chroma).
	iconLeftEdge := func(img *image.RGBA, r ui.Rect) (int, bool) {
		x0, x1 := int(r.X), int(r.X+44)
		y0, y1 := int(r.Y+4), int(r.Y+r.H-4)
		for x := x0; x < x1; x++ {
			for y := y0; y < y1; y++ {
				px := img.RGBAAt(x, y)
				if int(px.G)-int(px.R) > 12 {
					return x, true
				}
			}
		}
		return 0, false
	}

	// timeRightEdge finds the rightmost timestamp glyph pixel inside the
	// trailing timestamp area, ignoring neutral background borders by checking
	// distance from BOTH the hover and pressed backgrounds.
	timeRightEdge := func(img *image.RGBA, r ui.Rect, bgA, bgB color.RGBA) (int, bool) {
		x0, x1 := int(r.X+r.W-48), int(r.X+r.W)
		y0, y1 := int(r.Y+10), int(r.Y+r.H-10)
		far := func(px, bg color.RGBA) bool {
			dr := int(px.R) - int(bg.R)
			dg := int(px.G) - int(bg.G)
			db := int(px.B) - int(bg.B)
			return dr*dr+dg*dg+db*db > 24*24
		}
		for x := x1 - 1; x >= x0; x-- {
			for y := y0; y < y1; y++ {
				px := img.RGBAAt(x, y)
				if far(px, bgA) && far(px, bgB) {
					return x, true
				}
			}
		}
		return 0, false
	}

	checkPress := func(mode string) {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleButton, "Export ready")
		if !ok {
			t.Fatalf("%s: missing row", mode)
		}
		r := row.Bounds
		// Move pointer onto the row's left-center (avoiding right action toolbar) and settle hover.
		hoverPt := ui.Point{X: r.X + 80, Y: r.Y + r.H/2}
		tt.MoveTo(hoverPt)
		tt.Advance(200 * time.Millisecond)

		// Sample empty row interior background between text and timestamp (near bottom of row).
		bgSampleX := int(r.X + r.W/2)
		bgSampleY := int(r.Y + r.H - 3)
		hoverImg := tt.Image()
		hoverBg := hoverImg.RGBAAt(bgSampleX, bgSampleY)
		hoverMinL, okL := iconLeftEdge(hoverImg, r)
		if !okL {
			t.Fatalf("%s: failed to locate leading icon pixels", mode)
		}

		// Press and hold so any press scale spring settles completely.
		tt.Press(hoverPt, 0)
		tt.Advance(250 * time.Millisecond)
		pressImg := tt.Image()
		pressBg := pressImg.RGBAAt(bgSampleX, bgSampleY)
		if pressBg == hoverBg {
			t.Fatalf("%s: pressing row lost pressed background change (still %v)", mode, pressBg)
		}
		pressMinL, okL2 := iconLeftEdge(pressImg, r)
		hoverMaxR, okR := timeRightEdge(hoverImg, r, hoverBg, pressBg)
		pressMaxR, okR2 := timeRightEdge(pressImg, r, hoverBg, pressBg)
		if !okL2 || !okR || !okR2 {
			t.Fatalf("%s: missing icon/timestamp while pressed (okL2=%v okR=%v okR2=%v)", mode, okL2, okR, okR2)
		}
		if math.Abs(float64(pressMinL-hoverMinL)) > 1 || math.Abs(float64(pressMaxR-hoverMaxR)) > 1 {
			t.Fatalf("%s: row content shrank while pressed: left %d->%d right %d->%d",
				mode, hoverMinL, pressMinL, hoverMaxR, pressMaxR)
		}

		// Release outside the panel cancels expansion cleanly.
		tt.MoveTo(ui.Point{X: 4, Y: 4})
		tt.Release(ui.Point{X: 4, Y: 4})
		tt.Advance(200 * time.Millisecond)
		if b, _ := tt.AccessByRole(ui.RoleButton, "Export ready"); b.Expanded {
			t.Fatalf("%s: dragged-out press unexpectedly expanded row", mode)
		}
	}

	checkPress("dark")
	dark.Set(false)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	checkPress("light")

	// Positive check: normal single click expands the row and shows detail on first click.
	row, _ := tt.AccessByRole(ui.RoleButton, "Export ready")
	tt.ClickAt(ui.Point{X: row.Bounds.X + 80, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	if b, _ := tt.AccessByRole(ui.RoleButton, "Export ready"); !b.Expanded || !tt.HasText("Saved to workspace.") {
		t.Fatal("normal single click did not expand row")
	}
}
