package seamdivider_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type dividerFixture struct {
	*ui.Tester
	host, rail           ui.Element
	width                *ui.Signal[float32]
	target               *ui.Signal[*ui.Signal[float32]]
	disabled             *ui.Signal[bool]
	reset, sign          *ui.Signal[float32]
	low, high, threshold *ui.Signal[float32]
	native               *ui.Signal[*ui.Theme]
	hover                *ui.Signal[s.Color]
	armed                ui.Reader[bool]
	onCommit             *ui.Signal[func(float32)]
	commits              []float32
	collapses            int
}

func newDivider(t *testing.T, physical bool, pose ...s.Attr) *dividerFixture {
	t.Helper()
	ui.TakeTurn(t)
	d := &dividerFixture{
		width:     ui.NewSignal(float32(200)),
		low:       ui.NewSignal(float32(120)),
		high:      ui.NewSignal(float32(360)),
		threshold: ui.NewSignal(float32(72)),
		disabled:  ui.NewSignal(false),
		reset:     ui.NewSignal(float32(0)),
		sign:      ui.NewSignal(float32(1)),
		native:    ui.NewSignal(theme.Resolve(theme.AppearanceLight, false).Native),
		hover:     ui.NewSignal(s.Color{}),
	}
	d.target = ui.NewSignal(d.width)
	d.onCommit = ui.NewSignalFunc(func(v float32) { d.commits = append(d.commits, v) }, nil)
	d.Tester = ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		d.host = ui.Themed(d.native).Style(s.Size(s.Fill, s.Fill)).Style(pose...).Disabled(d.disabled)
		d.host.Children(func() {
			ui.Button("Sibling").Style(s.Position(s.Absolute), s.Left(10), s.Top(10))
			d.armed = seamdivider.Render(seamdivider.Options{
				Key: "pane", Ref: &d.rail,
				Read: func() seamdivider.Spec {
					width := d.target.Get()
					w := max(d.low.Get(), min(width.Get(), d.high.Get()))
					return seamdivider.Spec{
						Visible: true, Physical: physical, SeamX: w, Sign: d.sign.Get(), Reset: d.reset.Get(),
						Width: width, Shown: w,
						DragMin: d.low.Get(), DragMax: d.high.Get(), DragCollapse: true, CollapseThreshold: d.threshold.Get(),
						HoverColor: d.hover.Get(),
						OnCommit:   d.onCommit.Get(),
						OnCollapse: func() { d.collapses++ },
					}
				},
			})
		})
	}, 600, 300)
	t.Cleanup(func() {
		internaltest.AssertClean(t, d.Tester)
		d.Close()
	})
	return d
}

func (d *dividerFixture) point(x float32) ui.Point {
	wx, wy := d.host.LocalToWindow(x, 150)
	return ui.Point{X: wx, Y: wy}
}

func TestDividerTransformedDrag(t *testing.T) {
	for _, tc := range []struct {
		name        string
		physical    bool
		start, sign float32
	}{
		{"logical", false, 400, -1}, {"physical", true, 200, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDivider(t, tc.physical, s.Scale(0.75), s.Rotate(20))
			d.SetDirection(ui.RightToLeft)
			d.Frame()
			d.Press(d.point(tc.start), 0)
			for _, delta := range []float32{24, 50, 36} {
				d.MoveTo(d.point(tc.start + delta))
				want := 200 + tc.sign*delta
				if math.Abs(float64(d.width.Peek()-want)) > 0.001 {
					t.Fatalf("delta %v: width=%v want %v", delta, d.width.Peek(), want)
				}
			}
			d.Release(d.point(tc.start + 36))
			if len(d.commits) != 1 || d.commits[0] != d.width.Peek() {
				t.Fatalf("commits=%v", d.commits)
			}
			d.Key(0, ui.KeyRight)
			if len(d.commits) != 2 || d.width.Peek() != d.commits[0]+tc.sign*10 {
				t.Fatalf("keyboard commits=%v width=%v", d.commits, d.width.Peek())
			}
		})
	}
}

func TestDividerInterruptedPreview(t *testing.T) {
	for _, cause := range []string{"focus", "secondary", "middle", "disabled", "rail disabled", "singular", "source", "overwrite", "replace preview", "key"} {
		t.Run(cause, func(t *testing.T) {
			d := newDivider(t, false)
			d.Press(d.point(200), 0)
			d.MoveTo(d.point(60))
			if !d.armed.Peek() || d.width.Peek() != 120 {
				t.Fatal("expected armed preview")
			}
			want := float32(200)
			commits := 0
			next := ui.NewSignal(float32(260))
			release := d.point(60)
			button := 0
			switch cause {
			case "focus":
				if err := d.Focus("Sibling"); err != nil {
					t.Fatal(err)
				}
			case "secondary", "middle":
				button = 1
				release = d.point(120)
				if cause == "middle" {
					button = 2
					r, ok := d.Find("Sibling")
					if !ok {
						t.Fatal("missing sibling")
					}
					release = r.Center()
				}
				d.PressButton(release, button, 1)
			case "disabled":
				d.disabled.Set(true)
			case "rail disabled":
				d.rail.Disabled(true)
			case "singular":
				d.host.Style(s.Skew(45, 45))
			case "source":
				d.target.Set(next)
			case "replace preview":
				want = 235
				d.width.Set(want)
			case "overwrite":
				want = 235
				d.width.Set(want)
				d.target.Set(next)
			case "key":
				d.Key(0, ui.KeyRight)
				want = 130
				commits = 1
			}
			d.ReleaseButton(release, 0)
			if button != 0 {
				d.ReleaseButton(release, button)
			}
			if d.armed.Peek() || d.width.Peek() != want || next.Peek() != 260 || d.collapses != 0 || len(d.commits) != commits {
				t.Fatalf("armed=%t width=%v next=%v collapses=%d commits=%v", d.armed.Peek(), d.width.Peek(), next.Peek(), d.collapses, d.commits)
			}
		})
	}
}

func TestDividerDynamicTheme(t *testing.T) {
	d := newDivider(t, false)
	d.MoveTo(d.point(200))
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		tok := theme.Resolve(mode, false)
		d.native.Set(tok.Native)
		d.Frame()
		got := d.Image().RGBAAt(200, 150)
		want := seamdivider.HoverColor(*tok)
		if got.R != want.R || got.G != want.G || got.B != want.B {
			t.Errorf("mode=%v hover=%v want %v", mode, got, want)
		}
	}
	d.hover.Set(s.Palette.Text)
	d.native.Set(theme.Resolve(theme.AppearanceDark, false).Native)
	d.Frame()
	got := d.Image().RGBAAt(200, 150)
	want := d.native.Peek().Resolve(s.Palette.Text)
	if got.R != want.R || got.G != want.G || got.B != want.B {
		t.Errorf("text override=%v want %v", got, want)
	}
}

func TestDividerScaledCollapseBoundary(t *testing.T) {
	d := newDivider(t, false, s.Scale(0.5))
	d.Press(d.point(200), 0)
	for _, x := range []float32{72, 70, 110, 72, 71} {
		d.MoveTo(d.point(x))
		if d.armed.Peek() != (x < 72) || d.width.Peek() != 120 {
			t.Fatalf("x=%v: armed=%v width=%v", x, d.armed.Peek(), d.width.Peek())
		}
	}
	d.Release(d.point(71))
	if d.width.Peek() != 200 || d.armed.Peek() || d.collapses != 1 || len(d.commits) != 0 {
		t.Fatalf("width=%v armed=%v collapses=%d commits=%v", d.width.Peek(), d.armed.Peek(), d.collapses, d.commits)
	}
	d.Frame()
	if d.FrameRequested() || d.Timers() != 0 {
		t.Fatalf("idle: frame=%v timers=%d", d.FrameRequested(), d.Timers())
	}
}

func TestDividerUsesLiveCommitAndAllowsRebinding(t *testing.T) {
	d := newDivider(t, false)
	next := ui.NewSignal(float32(270))
	d.Press(d.point(200), 0)
	d.MoveTo(d.point(240))
	var commits []float32
	d.onCommit.Set(func(w float32) {
		commits = append(commits, w)
		d.target.Set(next)
	})
	d.Release(d.point(240))
	d.Drag(d.point(270), d.point(300))
	if len(d.commits) != 0 || len(commits) != 2 || commits[0] != 240 || commits[1] != 300 || d.width.Peek() != 240 || next.Peek() != 300 {
		t.Fatalf("old=%v new=%v widths=%v/%v", d.commits, commits, d.width.Peek(), next.Peek())
	}
}

func TestDividerRetainsScopedColorWhenDimmingChanges(t *testing.T) {
	ui.TakeTurn(t)
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Action.Primary = tok.Text.Primary
	var native *ui.Signal[*ui.Theme]
	width := ui.NewSignal(float32(100))
	tt := ui.NewTester(func() {
		theme.WithTokens(ui.NewSignal(&tok), func() {
			native = ui.NewSignal(ui.Untrack(ui.Current().Theme))
			ui.Themed(native).Style(s.Size(s.Fill)).Children(func() {
				seamdivider.Render(seamdivider.Options{Key: "seam", Read: func() seamdivider.Spec {
					return seamdivider.Spec{Visible: true, SeamX: width.Get(), Width: width, Shown: width.Get(), Sign: 1, DragMin: 50, DragMax: 150}
				}})
			})
		}).Style(s.Size(s.Fill))
	}, 200, 100)
	defer tt.Close()
	tt.MoveTo(ui.Point{X: 100, Y: 50})
	base := tt.Image().RGBAAt(100, 50)
	adjusted := *native.Peek()
	adjusted.DisableAutoDimming = !adjusted.DisableAutoDimming
	native.Set(&adjusted)
	tt.Frame()
	if got := tt.Image().RGBAAt(100, 50); got != base {
		t.Fatalf("divider lost scoped color: %v -> %v", base, got)
	}
}

func TestDividerKeyTakesOverPreview(t *testing.T) {
	for _, tc := range []struct {
		name              string
		key               ui.Key
		move, reset, want float32
	}{
		{"home", ui.KeyHome, 60, 0, 120},
		{"end", ui.KeyEnd, 400, 0, 360},
		{"reset to preview", ui.KeyEnter, 240, 240, 240},
		{"reset to original", ui.KeyEnter, 240, 200, 200},
		{"return to original", ui.KeyLeft, 210, 0, 200},
		{"no reset", ui.KeyEnter, 240, 0, 250},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDivider(t, false)
			d.reset.Set(tc.reset)
			d.Press(d.point(200), 0)
			d.MoveTo(d.point(tc.move))
			d.Key(0, tc.key)
			d.MoveTo(d.point(250))
			d.Release(d.point(250))
			ok := len(d.commits) == 1 && d.commits[0] == tc.want
			if tc.want == 200 {
				ok = len(d.commits) == 0
			}
			if !ok || d.width.Peek() != tc.want || d.armed.Peek() || d.collapses != 0 {
				t.Fatalf("width=%v want=%v commits=%v armed=%t collapses=%d", d.width.Peek(), tc.want, d.commits, d.armed.Peek(), d.collapses)
			}
		})
	}
}

func TestDividerDragEligibility(t *testing.T) {
	for _, cause := range []string{"logical", "physical", "sign", "inactive", "armed"} {
		t.Run(cause, func(t *testing.T) {
			d := newDivider(t, cause == "physical")
			d.Press(d.point(200), 0)
			x := float32(240)
			if cause == "armed" {
				x = 60
			}
			d.MoveTo(d.point(x))
			switch cause {
			case "sign":
				d.sign.Set(-1)
			case "inactive":
				d.SetWindowActive(false)
			default:
				d.SetDirection(ui.RightToLeft)
			}
			d.Frame()
			if cause != "physical" && (d.width.Peek() != 200 || d.armed.Peek()) {
				t.Errorf("preview survived interruption: width=%v armed=%t", d.width.Peek(), d.armed.Peek())
			}
			d.MoveTo(d.point(x + 1))
			d.Release(d.point(x + 1))
			if cause == "physical" {
				if d.width.Peek() != 241 || len(d.commits) != 1 || d.commits[0] != 241 {
					t.Fatalf("physical width=%v commits=%v", d.width.Peek(), d.commits)
				}
			} else if d.width.Peek() != 200 || len(d.commits) != 0 || d.collapses != 0 {
				t.Fatalf("width=%v commits=%v collapses=%d", d.width.Peek(), d.commits, d.collapses)
			}
		})
	}
}

func TestDividerReleaseAtOriginCancelsArmedPreview(t *testing.T) {
	d := newDivider(t, true)
	d.Frame()
	start := d.point(200)
	d.Press(start, 0)
	d.MoveTo(d.point(60))
	if !d.armed.Peek() || d.width.Peek() != 120 {
		t.Fatalf("expected armed preview at minimum, got %v", d.width.Peek())
	}
	// A release may reach the origin without an intervening move.
	d.Release(start)
	if d.width.Peek() != 200 || d.armed.Peek() || len(d.commits) != 0 || d.collapses != 0 {
		t.Fatalf("width=%v armed=%v commits=%v collapses=%v", d.width.Peek(), d.armed.Peek(), d.commits, d.collapses)
	}
}

func TestDividerReturnToClampedWidthPreservesPreference(t *testing.T) {
	d := newDivider(t, true)
	d.width.Set(500)
	d.Frame()
	d.Press(d.point(360), 0)
	d.MoveTo(d.point(300))
	if d.width.Peek() != 300 {
		t.Fatalf("preview width = %v", d.width.Peek())
	}
	d.MoveTo(d.point(380))
	d.Release(d.point(380))
	if d.width.Peek() != 500 || len(d.commits) != 0 {
		t.Fatalf("clamped return width=%v commits=%v", d.width.Peek(), d.commits)
	}
}

func TestDividerHostReclaimsPreview(t *testing.T) {
	d := newDivider(t, true)
	d.Press(d.point(200), 0)
	d.MoveTo(d.point(60))
	if !d.armed.Peek() {
		t.Fatal("expected armed preview")
	}
	d.width.Set(235)
	d.Frame()
	if d.armed.Peek() {
		t.Error("external width did not disarm collapse")
	}
	d.width.Set(120)
	d.Frame()
	d.Release(d.point(60))
	if d.width.Peek() != 120 || d.collapses != 0 || len(d.commits) != 0 {
		t.Fatalf("width=%v collapses=%d commits=%v", d.width.Peek(), d.collapses, d.commits)
	}
}

func TestDividerLiveThreshold(t *testing.T) {
	d := newDivider(t, true)
	d.Press(d.point(200), 0)
	d.MoveTo(d.point(60))
	for _, limit := range []float32{72, 40, 72, 40} {
		d.threshold.Set(limit)
		d.Frame()
		if d.armed.Peek() != (limit > 60) {
			t.Errorf("limit=%v armed=%t", limit, d.armed.Peek())
		}
	}
	d.Release(d.point(60))
	if d.collapses != 0 || len(d.commits) != 1 || d.commits[0] != 120 {
		t.Fatalf("collapses=%d commits=%v", d.collapses, d.commits)
	}
}

func TestDividerReleaseUsesCurrentBounds(t *testing.T) {
	for _, tc := range []struct {
		name               string
		x, low, high, want float32
	}{
		{"maximum", 310, 120, 260, 260}, {"minimum", 150, 180, 360, 180}, {"unchanged", 310, 120, 200, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDivider(t, true)
			d.Press(d.point(200), 0)
			d.MoveTo(d.point(tc.x))
			d.low.Set(tc.low)
			d.high.Set(tc.high)
			d.Frame()
			d.Release(d.point(tc.x))
			if d.width.Peek() != tc.want || tc.want == 200 && len(d.commits) != 0 || tc.want != 200 && (len(d.commits) != 1 || d.commits[0] != tc.want) {
				t.Fatalf("width=%v commits=%v want %v", d.width.Peek(), d.commits, tc.want)
			}
		})
	}
}

func TestDividerAccessibleRange(t *testing.T) {
	d := newDivider(t, false)
	check := func(lo, hi, now float64) {
		t.Helper()
		a, ok := d.AccessByRole(ui.RoleSplitter, "Divider")
		if !ok || a.Min != lo || a.Max != hi || a.Now != now || a.Step != 10 {
			t.Errorf("splitter found=%v min=%v max=%v now=%v step=%v", ok, a.Min, a.Max, a.Now, a.Step)
		}
	}
	check(120, 360, 200)
	d.Press(d.point(200), 0)
	d.MoveTo(d.point(220))
	check(120, 360, 220)
	d.Release(d.point(220))
	d.Key(0, ui.KeyRight)
	check(120, 360, 230)
	d.Key(0, ui.KeyEnd)
	check(120, 360, 360)
	d.low.Set(130)
	d.high.Set(210)
	d.Frame()
	check(130, 210, 210)
	native := *d.native.Peek()
	native.Spacing = 6
	d.native.Set(&native)
	d.Frame()
	d.Key(0, ui.KeyLeft)
	a, ok := d.AccessByRole(ui.RoleSplitter, "Divider")
	if !ok || a.Step != 15 || a.Now != 195 {
		t.Errorf("new spacing: step=%v now=%v", a.Step, a.Now)
	}
}

func BenchmarkDividerPreview(b *testing.B) {
	ui.TakeTurn(b)
	width := ui.NewSignal(float32(200))
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		seamdivider.Render(seamdivider.Options{Read: func() seamdivider.Spec {
			w := width.Get()
			return seamdivider.Spec{Width: width, Visible: true, Shown: w, Sign: 1, SeamX: w, DragMin: 120, DragMax: 360}
		}})
	}, 600, 300)
	defer tt.Close()
	for b.Loop() {
		width.Set(401 - width.Peek())
		ui.Flush()
	}
}

func TestDividerRejectsNonFinitePointer(t *testing.T) {
	for name, end := range map[string]ui.Point{
		"nan":       {X: float32(math.NaN()), Y: 150},
		"infinite":  {X: float32(math.Inf(1)), Y: 150},
		"invalid y": {X: 250, Y: float32(math.Inf(-1))},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDivider(t, true)
			d.Press(d.point(200), 0)
			d.MoveTo(d.point(220))
			d.Release(end)
			if d.width.Peek() != 200 || len(d.commits) != 0 || d.collapses != 0 {
				t.Fatalf("width=%v commits=%v collapses=%d", d.width.Peek(), d.commits, d.collapses)
			}
		})
	}
}
