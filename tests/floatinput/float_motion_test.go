package floatinput_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatinput"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func floatMotionField(t *testing.T, value *ui.Signal[string], o floatinput.Options, rtl bool) *testkit.Harness {
	t.Helper()
	return testkit.New(t, func() {
		host := ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12))
		if rtl {
			host.Direction(ui.RightToLeft)
		}
		host.Children(func() {
			floatinput.Input(value, o)
			ui.Button("Outside")
		})
	}, testkit.WithSize(240, 150), testkit.WithMode(theme.AppearanceLight))
}

func TestFloatInputTrailingInkDuringLift(t *testing.T) {
	for _, tc := range []struct {
		name        string
		rtl, reveal bool
	}{
		{"icons", false, false}, {"reveal", false, true}, {"rtl", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			makeField := func(label string) *testkit.Harness {
				return floatMotionField(t, nil, floatinput.Options{
					Label: prop.Str(label), Icon: icons.Mail, EndIcon: icons.Mail, Password: tc.reveal, Reveal: ui.NewSignal(false),
				}, tc.rtl)
			}
			long := strings.Repeat("M", 33)
			a, b := makeField(long), makeField("ID")
			ed := a.MustAccessByRole(ui.RoleTextField, long).Bounds
			band := ui.Rect{X: ed.X + ed.W, Y: ed.Y + (ed.H-theme.IconDefault)/2, W: 216 - ed.X - ed.W, H: theme.IconDefault}
			if tc.rtl {
				band.X, band.W = 24, ed.X-24
			}
			for _, frames := range []int{4, 2, 15, 15} {
				if a.Focused(long) {
					a.MustClick("Outside")
					b.MustClick("Outside")
				} else {
					a.MustClick(long)
					b.MustClick("ID")
				}
				for i := range frames {
					a.Advance(12 * time.Millisecond)
					b.Advance(12 * time.Millisecond)
					if n := floatDiffPixels(a.Image(), b.Image(), band); n != 0 {
						t.Fatalf("label changed %d trailing pixels at frame %d in %v", n, i, band)
					}
				}
			}
		})
	}
}

func TestFloatInputFirstContentFrame(t *testing.T) {
	for name, style := range map[string]floatinput.Style{"notch": floatinput.Notch, "inside": floatinput.Inside} {
		for _, kind := range []string{"fill", "type", "compose"} {
			t.Run(name+"/"+kind, func(t *testing.T) {
				makeField := func(label string) *testkit.Harness {
					v := ui.NewSignal("")
					h := floatMotionField(t, v, floatinput.Options{Style: style, Label: prop.Str(label)}, false)
					if kind == "fill" {
						v.Set("MMMMMMMM")
						h.Frame()
					} else {
						h.MustClick(label)
						if kind == "type" {
							h.Type("MMMMMMMM")
						} else {
							h.Compose("MMMMMMMM", 8)
						}
					}
					return h
				}
				a, b := makeField("MMMMMMMM"), makeField("ID")
				ed := b.MustAccessByRole(ui.RoleTextField, "ID").Bounds
				// The two editors differ only in label. Their text rows must match.
				row := ui.Rect{X: ed.X + 8, Y: ed.Y + ed.H/2 - 7, W: ed.W - 16, H: 14}
				if style == floatinput.Inside {
					row.Y += 7
				}
				for i := range 4 {
					if n := floatDiffPixels(a.Image(), b.Image(), row); n != 0 {
						t.Fatalf("style=%d label changed %d text pixels in frame %d", style, n, i)
					}
					a.Advance(16 * time.Millisecond)
					b.Advance(16 * time.Millisecond)
				}
			})
		}
	}
}

func TestFloatInputNoLabelLift(t *testing.T) {
	for _, style := range []floatinput.Style{floatinput.Notch, floatinput.Inside} {
		value, label := ui.NewSignal(""), ui.NewSignal("")
		h := floatMotionField(t, value, floatinput.Options{Label: label.Get, Style: style}, false)
		idle := func() {
			t.Helper()
			h.SettleFrames(2)
			if h.Animating() || h.FrameRequested() {
				t.Errorf("style=%d empty label scheduled animation", style)
			}
		}
		value.Set("filled")
		idle()
		value.Set("")
		idle()
		label.Set("ID")
		value.Set("filled")
		h.Advance(320 * time.Millisecond)
		value.Set("")
		h.Advance(16 * time.Millisecond)
		if !h.Animating() {
			t.Fatal("label did not start returning")
		}
		label.Set("")
		idle()
	}
}

func TestFloatInputMotionReads(t *testing.T) {
	labels, hints, iconsRead := 0, 0, 0
	end := ui.NewSignal(icons.Globe())
	h := floatMotionField(t, nil, floatinput.Options{
		Label:       func() string { labels++; return "ID" },
		Placeholder: func() string { hints++; return "example" },
		EndIcon:     func() *ui.SVG { iconsRead++; return end.Get() },
	}, false)
	labels, hints, iconsRead = 0, 0, 0
	end.Set(icons.Mail())
	h.Frame()
	if iconsRead != 1 {
		t.Errorf("icon change read source %d times", iconsRead)
	}
	h.MustClick("ID")
	for range 20 {
		h.Advance(16 * time.Millisecond)
	}
	t.Logf("lift reads: label=%d hint=%d, replacement icon reads=%d", labels, hints, iconsRead)
	if labels > 1 || hints > 1 {
		t.Errorf("lift read label %d and hint %d times", labels, hints)
	}
	if got := h.MustAccessByRole(ui.RoleTextField, "ID").Placeholder; got != "example" {
		t.Errorf("raised hint=%q", got)
	}
}
