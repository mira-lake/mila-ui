package gallery

import (
	"fmt"
	"image"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSessionMenuHoldAndPresentation(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			for _, language := range []string{"zh-Hans", "en"} {
				for _, keyboard := range []bool{false, true} {
					t.Run(fmt.Sprintf("%d/%v/%s/keyboard%v", width, dark, language, keyboard), func(t *testing.T) {
						s := New()
						defer s.Close()
						s.ComponentsOnly, s.Dark = true, dark
						s.RestoreBrowserLocation("#components/SessionMenu-01")
						tt := newGalleryTester(t, s.View, float32(width), 900)
						tt.SetLocale(language)
						caption, found := tt.Find(menuCopy(language, "TrailingModeLabel"))
						mode, shown := tt.AccessByRole(ui.RoleRadio, menuCopy(language, "TrailingWatermark"))
						if !found || !shown || caption.H <= 0 || caption.Y+caption.H > mode.Bounds.Y+.5 {
							t.Fatal("missing action source label")
						}
						d := &s.Menus.Forms[8]
						if !tt.HasText(menuCopy(language, "SessionTitle")) || !tt.HasText(menuCopy(language, "SessionDetail")) {
							t.Fatal("target title and metadata are missing")
						}
						mustClick(t, tt, menuCopy(language, "SessionTrigger"))
						// Reveal lifecycle actions through native scrolling/navigation.
						tt.Key(0, ui.KeyEnd)
						tt.Key(0, ui.KeyUp)
						tt.Advance(time.Second)
						mustClick(t, tt, menuCopy(language, "HoldDelete"))
						if d.Last.Peek() != "" || !d.Object.IsOpen() || d.Object.ArmedID() != "" {
							t.Fatal("short delete click dispatched, closed or armed a second click")
						}
						a, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy(language, "HoldDelete"))
						if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) || a.Bounds.Y < 0 || a.Bounds.Y+a.Bounds.H > 900 {
							t.Fatal("hold target is outside the viewport")
						}
						p := a.Bounds.Center()
						press := func() {
							if keyboard {
								tt.KeyPress(0, ui.KeySpace)
							} else {
								tt.Press(p, 0)
							}
						}
						release := func() {
							if keyboard {
								tt.KeyRelease(0, ui.KeySpace)
							} else {
								tt.Release(p)
							}
						}
						// Press and Advance each include a 16 ms frame. Sample both
						// sides of the deadline on separate holds to avoid an extra frame.
						press()
						tt.Advance((599 - 2*16) * time.Millisecond)
						if d.Last.Peek() != "" {
							t.Fatal("session delete fired early")
						}
						release()
						if d.Last.Peek() != "" || !d.Object.IsOpen() || d.Object.ArmedID() != "" {
							t.Fatal("releasing at 599 ms dispatched, closed or armed the menu")
						}
						press()
						tt.Advance((600 - 2*16) * time.Millisecond)
						// Only the original object's delete callback writes this receipt.
						// Closing the popup also clears the one-opening dispatch guard.
						if d.Last.Peek() != menuCopy(language, "Delete") || d.Object.IsOpen() || d.Object.DispatchedID() != "" || d.Object.ArmedID() != "" {
							t.Fatal("completed hold did not dispatch the original session deletion intent")
						}
						d.Last.Set("")
						release()
						tt.Advance(time.Second)
						if d.Last.Peek() != "" || d.Object.IsOpen() || tt.Timers() != 0 {
							t.Fatalf("release repeated the action or left a timer: last=%q timers=%d", d.Last.Peek(), tt.Timers())
						}
						tt.Key(0, ui.KeyF2)
						if d.Last.Peek() != menuCopy(language, "Rename") {
							t.Fatal("rename shortcut changed")
						}
						tt.Key(ui.Alt, ui.KeyE)
						if d.Last.Peek() != menuCopy(language, "Export") || s.Menus.Previews[8].Last.Peek() != "" {
							t.Fatal("export shortcut failed or detail state leaked into preview")
						}
						detail := s.menuSections(8)
						source := detail.resolveCode()
						if detail.BuildCode != nil || source != compiledExample("SessionMenu-01") {
							t.Fatalf("SessionMenu-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
						}
						if !strings.Contains(source, "HoldDuration: 600 * time.Millisecond") || !strings.Contains(source, "Icon: icons.Trash2()") || strings.Contains(source, "ConfirmLabel:") {
							t.Fatal("usage does not match the typed-icon hold interaction")
						}
						if !strings.Contains(source, "Radius(tok.Radius.Card)") || strings.Contains(source, "Radius(10)") {
							t.Fatal("session menu avatar usage snippet must use the scoped card radius")
						}
					})
				}
			}
		}
	}
}

func TestSessionMenuHoldFullRowFillAcrossThemes(t *testing.T) {
	shotDir := os.Getenv("MILA_HOLD_SHOTS")
	for _, entry := range []struct {
		id      string
		open    func(t *testing.T, tt *ui.Tester)
		checked func(s *State) bool
	}{
		{
			id: "SessionMenu-01",
			open: func(t *testing.T, tt *ui.Tester) {
				mustClick(t, tt, menuCopy("zh-Hans", "SessionTrigger"))
				tt.Key(0, ui.KeyEnd)
				tt.Key(0, ui.KeyUp)
				tt.Advance(time.Second)
			},
			checked: func(s *State) bool {
				return s.Menus.Forms[8].Last.Peek() == menuCopy("zh-Hans", "Delete") && !s.Menus.Forms[8].Object.IsOpen()
			},
		},
		{
			id: "ActionMenu-02",
			open: func(t *testing.T, tt *ui.Tester) {
				if err := tt.RightClick(contextSessionName("zh-Hans", "release")); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyEnd)
				tt.Advance(time.Second)
			},
			checked: func(s *State) bool {
				return strings.Contains(s.HoldMenus.Form.Last.Peek(), contextSessionName("zh-Hans", "release")) && !s.HoldMenus.Form.Rows[1].IsContextOpen()
			},
		},
	} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(fmt.Sprintf("%s/%s", entry.id, mode), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
				s.RestoreBrowserLocation("#components/" + entry.id)
				tt := newGalleryTester(t, s.View, 1280, 900)
				tt.SetLocale("zh-Hans")
				tok := s.Appearance.Tokens()
				entry.open(t, tt)
				row, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy("zh-Hans", "HoldDelete"))
				if !ok || row.Bounds.H < 36 {
					t.Fatalf("missing delete row: %+v", row)
				}
				r := row.Bounds
				if shotDir != "" {
					saveNativeEvidence(t, tt, shotDir, fmt.Sprintf("session-menu-%s-%s-idle.png", entry.id, mode))
				}

				// Press and compare 140ms vs 340ms frames: verify the advancing fill
				// spans the full row height (not a 3 DIP bottom bar) and moves right.
				tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
				tt.Advance(140 * time.Millisecond)
				img140 := cloneRGBA(tt.Image())
				if shotDir != "" {
					saveNativeEvidence(t, tt, shotDir, fmt.Sprintf("session-menu-%s-%s-140ms.png", entry.id, mode))
				}
				tt.Advance(200 * time.Millisecond)
				img340 := cloneRGBA(tt.Image())
				if shotDir != "" {
					saveNativeEvidence(t, tt, shotDir, fmt.Sprintf("session-menu-%s-%s-340ms.png", entry.id, mode))
				}
				minY, maxY, minX, maxX := diffBoundsInRect(img140, img340, r)
				spanH := maxY - minY + 1
				if spanH < int(r.H)-4 {
					t.Fatalf("hold progress changed height = %d DIP (y=%d..%d), want full row height >= %d (row %.0f)", spanH, minY, maxY, int(r.H)-4, r.H)
				}
				if minX <= int(r.X)+int(r.W*.18) || maxX < int(r.X)+int(r.W*.50) {
					t.Fatalf("hold progress boundary did not advance rightward across row: diff x=%d..%d in [%.0f..%.0f]", minX, maxX, r.X, r.X+r.W)
				}
				// Verify the filled band uses the restrained tinted danger fill
				// (not heavy solid crimson, not blue) and keeps DangerText >= 4.5:1.
				unfilledSample := img340.RGBAAt(int(r.X+r.W-12), int(r.Y+4))
				unfilledColor := style.RGB(unfilledSample.R, unfilledSample.G, unfilledSample.B)
				fillSample := img340.RGBAAt(int(r.X+r.W*.35), int(r.Y+4))
				got := style.RGB(fillSample.R, fillSample.G, fillSample.B)
				wantFill := theme.Composite(tok.Status.Danger.SurfaceHover, unfilledColor)
				if mode == theme.AppearanceBlack {
					wantFill = tok.Status.Danger.SurfacePressed
				}
				diff := func(a, b uint8) int {
					if a > b {
						return int(a - b)
					}
					return int(b - a)
				}
				if diff(got.R, wantFill.R) > 1 || diff(got.G, wantFill.G) > 1 || diff(got.B, wantFill.B) > 1 {
					t.Fatalf("filled band color = %v, want restrained danger fill %v", got, wantFill)
				}
				if ratio := theme.ContrastRatio(tok.Action.DangerText, got); ratio < theme.ContrastNormalText {
					t.Fatalf("DangerText contrast on filled band = %.2f (%v on %v), want >= 4.5:1", ratio, tok.Action.DangerText, got)
				}
				if shotDir != "" {
					tt.Advance(200 * time.Millisecond)
					saveNativeEvidence(t, tt, shotDir, fmt.Sprintf("session-menu-%s-%s-540ms.png", entry.id, mode))
				}

				// Early release must cancel without deleting.
				tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				tt.Advance(time.Second)
				if entry.checked(s) {
					t.Fatal("early release dispatched delete")
				}

				// Full 600ms hold must dispatch exactly once.
				tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
				tt.Advance(600 * time.Millisecond)
				tt.Frame()
				if !entry.checked(s) {
					t.Fatal("600ms hold did not dispatch delete and close menu")
				}
				if shotDir != "" {
					saveNativeEvidence(t, tt, shotDir, fmt.Sprintf("session-menu-%s-%s-done.png", entry.id, mode))
				}
				tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			})
		}
	}
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}

func diffBoundsInRect(a, b *image.RGBA, r ui.Rect) (minY, maxY, minX, maxX int) {
	minX, minY = int(r.X+r.W)+1, int(r.Y+r.H)+1
	maxX, maxY = -1, -1
	x0, x1 := max(0, int(r.X)), min(a.Bounds().Dx()-1, int(r.X+r.W))
	y0, y1 := max(0, int(r.Y)), min(a.Bounds().Dy()-1, int(r.Y+r.H))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	return minY, maxY, minX, maxX
}

func TestSessionMenuUsesAvailableHeight(t *testing.T) {
	for _, height := range []int{640, 1100} {
		for _, language := range []string{"zh-Hans", "en"} {
			t.Run(fmt.Sprintf("%d/%s", height, language), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/SessionMenu-01")
				tt := newGalleryTester(t, s.View, 1440, float32(height))
				tt.SetLocale(language)
				mustClick(t, tt, menuCopy(language, "SessionTrigger"))
				panel, ok := tt.AccessByRole(ui.RoleMenu, menuCopy(language, "SessionTrigger"))
				if !ok || panel.Bounds.Y < 12 || panel.Bounds.Y+panel.Bounds.H > float32(height)-12 {
					t.Fatalf("menu escaped the window edge margin: %+v", panel.Bounds)
				}
				if height == 1100 {
					for _, key := range []string{"SessionLabel", "Pin", "Rename", "Move", "Cwd", "AddDir", "Fork", "Config", "Queue", "Export", "Resume", "Quit", "Archive", "HoldDelete", "Details"} {
						label := menuCopy(language, key)
						row, ok := tt.AccessByRole(ui.RoleMenuItem, label)
						if !ok || row.Offscreen || row.Bounds.H < 36 {
							t.Fatalf("roomy window clipped %q: %+v", label, row)
						}
					}
				} else {
					last, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy(language, "Details"))
					if !ok || (!last.Offscreen && last.Bounds.H >= 36) {
						t.Fatal("constrained menu no longer has a bounded scroll viewport")
					}
				}
				tt.Key(0, ui.KeyEnd)
				last, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy(language, "Details"))
				if !ok || last.Offscreen || last.Bounds.H < 36 {
					t.Fatal("native navigation did not reveal the full last action")
				}
				tt.Key(0, ui.KeyEnter)
				if s.Menus.Forms[8].Last.Peek() != menuCopy(language, "Details") || s.Menus.Forms[8].Object.IsOpen() {
					t.Fatal("last action cannot dispatch after height fitting")
				}
			})
		}
	}
}
