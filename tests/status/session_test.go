package status_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSessionStatusNamesGeometryAndIndependentUnread(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, locale := range []string{"zh-Hans", "en"} {
			tone, unread := status.SessionRunning, false
			label := ""
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Row(c).Padding(12).Gap(12).AlignItems(ui.Center).Children(func() {
					status.SessionProgramTag(c, "Codex", unread)
					label = status.SessionStatusText(c, tone)
					status.SessionStatusDot(c, status.SessionStatusOptions{Tone: tone, Unread: unread, ReduceMotion: true})
				})
			}, 240, 80)
			tt.SetLocale(locale)
			var slot ui.Rect
			images := map[status.SessionTone][]byte{}
			for _, next := range []status.SessionTone{status.SessionRunning, status.SessionWaiting, status.SessionInterrupting, status.SessionAgents, status.SessionUnread, status.SessionIdle, status.SessionOffline, status.SessionError, status.SessionUnknown, "", "future"} {
				tone = next
				tt.Frame()
				info, ok := tt.AccessByRole(ui.RoleStatus, label)
				if !ok || info.Focusable || info.Bounds.W != 12 || info.Bounds.H != 14 {
					t.Fatalf("lost readable noninteractive status %q: %+v", next, info)
				}
				if slot.W == 0 {
					slot = info.Bounds
				} else if info.Bounds != slot {
					t.Fatal("a status change moved the marker slot")
				}
				images[next] = sessionStatusPixels(tt, slot)
			}
			if bytes.Equal(images[status.SessionUnknown], images[status.SessionOffline]) || bytes.Equal(images[status.SessionWaiting], images[status.SessionInterrupting]) {
				t.Fatal("unknown/released or waiting/interrupt-pending lost their static shape distinction")
			}
			if !bytes.Equal(images[""], images[status.SessionUnknown]) || !bytes.Equal(images["future"], images[status.SessionUnknown]) {
				t.Fatal("an absent or unsupported observation became known idle")
			}
			tone = status.SessionRunning
			tt.Frame()
			before := append([]byte(nil), tt.Image().Pix...)
			unread = true
			tt.Frame()
			if !bytes.Equal(images[status.SessionRunning], sessionStatusPixels(tt, slot)) || bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("unread replaced the running dot or failed to change the independent program tag")
			}
			if tone != status.SessionRunning || !unread {
				t.Fatal("rendering altered the host observations")
			}
		}
	}
}

func sessionStatusPixels(tt *ui.Tester, r ui.Rect) []byte {
	img := tt.Image()
	var pixels []byte
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			color := img.RGBAAt(x, y)
			pixels = append(pixels, color.R, color.G, color.B, color.A)
		}
	}
	return pixels
}

func TestSessionStatusCustomLabelPreservesUnread(t *testing.T) {
	for _, locale := range []struct{ tag, unread string }{
		{"en", "Unread replies"},
		{"zh-Hans", "有未读回复"},
	} {
		for _, observation := range []struct {
			tone   status.SessionTone
			unread bool
		}{
			{status.SessionIdle, true},
			{status.SessionUnread, false},
			{status.SessionRunning, true},
			{status.SessionUnknown, true},
			{status.SessionIdle, false},
		} {
			o := status.SessionStatusOptions{
				Tone: observation.tone, Unread: observation.unread,
				Label: "Review", ReduceMotion: true,
			}
			tt := ui.NewTester(func(c *ui.Context) {
				status.SessionStatusDot(c, o)
			}, 60, 40)
			tt.SetLocale(locale.tag)
			want := o.Label
			if o.Unread || o.Tone == status.SessionUnread {
				want += " · " + locale.unread
			}
			info, ok := tt.AccessByRole(ui.RoleStatus, "")
			if !ok || info.Name != want || info.Focusable {
				t.Errorf("%s, tone %q, unread %v: found=%v, name=%q, focusable=%v; want noninteractive %q", locale.tag, o.Tone, o.Unread, ok, info.Name, info.Focusable, want)
			}
		}
	}
}

func TestSessionStatusPaintOnlyMotionAndSettling(t *testing.T) {
	for _, tone := range []status.SessionTone{status.SessionRunning, status.SessionInterrupting} {
		builds, visible, unread := 0, true, true
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			if visible {
				status.SessionStatusDot(c, status.SessionStatusOptions{Tone: tone, Unread: unread})
			}
		}, 60, 40)
		initial := builds
		before := append([]byte(nil), tt.Image().Pix...)
		tt.Advance(550 * time.Millisecond)
		if bytes.Equal(before, tt.Image().Pix) {
			// The first sample can match when the wave turns between frames.
			tt.Advance(550 * time.Millisecond)
		}
		if builds != initial || bytes.Equal(before, tt.Image().Pix) || !unread {
			t.Fatal("breathing rebuilt the view, stayed static or acknowledged unread")
		}
		visible = false
		tt.Frame()
		tt.Advance(time.Second)
		if tt.FramePending() {
			t.Fatal("a hidden session marker kept requesting frames")
		}
	}
	for _, system := range []bool{false, true} {
		tt := ui.NewTesterWith(func(c *ui.Context) {
			status.SessionStatusDot(c, status.SessionStatusOptions{Tone: status.SessionInterrupting, ReduceMotion: !system})
		}, 60, 40, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: system}})
		before := append([]byte(nil), tt.Image().Pix...)
		tt.Advance(time.Second)
		if !bytes.Equal(before, tt.Image().Pix) || tt.FramePending() {
			t.Fatal("reduced motion was ignored")
		}
	}
	offscreen := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Size(60, 40).Children(func() {
			ui.Box(c).Height(200).Shrink(0)
			status.SessionStatusDot(c, status.SessionStatusOptions{Tone: status.SessionRunning})
		})
	}, 60, 40)
	offscreen.Advance(time.Second)
	if offscreen.FramePending() {
		t.Fatal("an offscreen status marker kept requesting frames")
	}
}

func TestSessionStatusClippedMotionSettlesAndResumes(t *testing.T) {
	for _, tone := range []status.SessionTone{status.SessionRunning, status.SessionInterrupting} {
		t.Run(string(tone), func(t *testing.T) {
			var spacer float32 = 41
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Scroll(c).Size(60, 40).Children(func() {
					ui.Box(c).Height(spacer).Shrink(0)
					status.SessionStatusDot(c, status.SessionStatusOptions{Tone: tone})
				})
			}, 60, 40)
			for _, y := range []float32{41, 39, 35, 39} {
				spacer = y
				tt.Frame()
				start := builds
				tt.Advance(2 * time.Second)
				if pending, want := tt.FramePending(), y == 35; pending != want || builds != start {
					t.Errorf("marker slot at y=%g: pending = %v, want %v; extra builds = %d", y, pending, want, builds-start)
				}
			}
		})
	}
}

func TestSessionStatusSemanticPaintAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := theme.TokensForAppearance(appearance)
				cases := []struct {
					session status.SessionTone
					mark    ui.Color
				}{
					{status.SessionIdle, tok.Border.Control},
					{status.SessionRunning, tok.Status.Info.Mark},
					{status.SessionWaiting, tok.Status.Warning.Mark},
					{status.SessionAgents, tok.Accent.Purple.Mark},
					{status.SessionUnread, tok.Accent.Green.Mark},
					{status.SessionError, tok.Status.Danger.Mark},
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Row(c).Fill().Padding(8).Gap(6).Background(tok.Surface.Canvas).Children(func() {
						for _, tc := range cases {
							status.SessionStatusDot(c, status.SessionStatusOptions{Tone: tc.session, Label: string(tc.session), ReduceMotion: true})
						}
						status.SessionProgramTag(c, "Program", true).Label("Program tag")
						ui.Box(c).Size(10, 18).Background(tok.Accent.Green.Surface).Label("Unread swatch")
					})
				}, 200, 48)
				tt.SetLocale("en")
				img := tt.Image()
				for _, tc := range cases {
					label := string(tc.session)
					if tc.session == status.SessionUnread {
						label += " · Unread replies"
					}
					node, ok := tt.AccessByRole(ui.RoleStatus, label)
					if !ok {
						t.Fatalf("missing %s status", tc.session)
					}
					b := node.Bounds
					mark := tc.mark
					if got := img.RGBAAt(int(b.X+b.W/2), int(b.Y+b.H/2)); got != (color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: 255}) {
						t.Errorf("%s mark = %v, want %v", tc.session, got, mark)
					}
					if ratio := theme.ContrastRatio(mark, tok.Surface.Canvas); ratio < theme.ContrastNonText {
						t.Errorf("%s mark contrast = %.2f", tc.session, ratio)
					}
				}
				tag, ok := tt.Find("Program tag")
				if !ok {
					t.Fatal("missing unread program tag")
				}
				got := img.RGBAAt(int(tag.X)+2, int(tag.Y+tag.H/2))
				swatch, ok := tt.Find("Unread swatch")
				if !ok {
					t.Fatal("missing unread swatch")
				}
				if want := img.RGBAAt(int(swatch.X)+2, int(swatch.Y+swatch.H/2)); got != want {
					t.Errorf("unread tag face = %v, want %v", got, want)
				}
				if ratio := theme.ContrastRatio(tok.Accent.Green.Text, ui.RGB(got.R, got.G, got.B)); ratio < theme.ContrastNormalText {
					t.Errorf("unread tag text contrast = %.2f", ratio)
				}
			})
		}
	}
}
