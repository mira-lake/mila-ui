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
	host, rail ui.Element
	width      *ui.Signal[float32]
	target     *ui.Signal[*ui.Signal[float32]]
	disabled   *ui.Signal[bool]
	native     *ui.Signal[*ui.Theme]
	hover      *ui.Signal[s.Color]
	armed      ui.Reader[bool]
	onCommit   *ui.Signal[func(float32)]
	commits    []float32
	collapses  int
}

func newDivider(t *testing.T, physical bool, pose ...s.Attr) *dividerFixture {
	t.Helper()
	ui.TakeTurn(t)
	d := &dividerFixture{
		width:    ui.NewSignal(float32(200)),
		disabled: ui.NewSignal(false),
		native:   ui.NewSignal(theme.Resolve(theme.AppearanceLight, false).Native),
		hover:    ui.NewSignal(s.Color{}),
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
					w := width.Get()
					return seamdivider.Spec{
						Visible: true, Physical: physical, SeamX: w, Sign: 1, Width: width, Shown: w,
						DragMin: 120, DragMax: 360, DragCollapse: true, CollapseThreshold: 72,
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
