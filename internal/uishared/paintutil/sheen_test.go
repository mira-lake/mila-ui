package paintutil

import (
	"runtime"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaintIconSheenStrokeOnlyCadenceAndThemes(t *testing.T) {
	ui.TakeTurn(t)
	base := time.Unix(0, 0)
	svg, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M13 21h6a2 2 0 0 0 2-2V5a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v6"/><path d="M9 15 3 9"/><path d="M3 15V9h6"/></svg>`))
	if err != nil {
		t.Fatalf("parse test svg: %v", err)
	}
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}

	for _, mode := range modes {
		tok := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Tokens()
		baseInk, hiInk := IconSheenColors(tok)
		bg := s.RGB(18, 18, 20)
		if mode == theme.AppearanceLight {
			bg = s.RGB(242, 242, 240)
		} else if mode == theme.AppearanceBlack {
			bg = s.RGB(0, 0, 0)
		}

		var activeRest bool
		var wakeRest time.Duration
		ttRest := ui.NewTesterWith(func() {
			ui.Box().Style(s.Size(32), s.Background(bg)).DrawOver(func(p *ui.Painter, _ ui.Rect) {
				activeRest, wakeRest = PaintIconSheen(p, svg, ui.Rect{X: 9, Y: 9, W: 14, H: 14}, base.Add(IconSheenSweepDuration+time.Second), baseInk, hiInk, false)
			})
		}, 32, 32, ui.TesterOptions{})
		ttRest.Frame()
		if activeRest {
			ttRest.Close()
			t.Fatalf("mode=%v rest phase reported active=true", mode)
		}
		wantWake := IconSheenRestDuration - time.Second
		if wakeRest < wantWake-5*time.Millisecond || wakeRest > wantWake+5*time.Millisecond {
			ttRest.Close()
			t.Fatalf("mode=%v rest wake=%v, want ~%v", mode, wakeRest, wantWake)
		}
		imgRest := ttRest.Image()
		ttRest.Close()

		var activeMid bool
		var wakeMid time.Duration
		ttMid := ui.NewTesterWith(func() {
			ui.Box().Style(s.Size(32), s.Background(bg)).DrawOver(func(p *ui.Painter, _ ui.Rect) {
				activeMid, wakeMid = PaintIconSheen(p, svg, ui.Rect{X: 9, Y: 9, W: 14, H: 14}, base.Add(IconSheenSweepDuration/2), baseInk, hiInk, false)
			})
		}, 32, 32, ui.TesterOptions{})
		ttMid.Frame()
		if !activeMid || wakeMid != 0 {
			ttMid.Close()
			t.Fatalf("mode=%v mid-sweep: active=%v wake=%v, want true/0", mode, activeMid, wakeMid)
		}
		imgMid := ttMid.Image()
		ttMid.Close()

		// Only icon stroke pixels change between rest and mid-sweep; surrounding background stays identical.
		sameBG := func(px interface {
			RGBA() (uint32, uint32, uint32, uint32)
		}) bool {
			r, g, b, _ := px.RGBA()
			return uint8(r>>8) == bg.R && uint8(g>>8) == bg.G && uint8(b>>8) == bg.B
		}
		strokeChanged := false
		for y := 9; y < 23; y++ {
			for x := 9; x < 23; x++ {
				pr := imgRest.RGBAAt(x, y)
				pm := imgMid.RGBAAt(x, y)
				if sameBG(pr) {
					if !sameBG(pm) {
						t.Fatalf("mode=%v background pixel (%d,%d) was painted during icon-only sheen: %v", mode, x, y, pm)
					}
					continue
				}
				if pm != pr {
					strokeChanged = true
				}
			}
		}
		if !strokeChanged {
			t.Fatalf("mode=%v mid-sweep did not illuminate icon strokes", mode)
		}
		if out := imgMid.RGBAAt(2, 2); !sameBG(out) {
			t.Fatalf("mode=%v sheen bled outside icon rect: got %v want %v", mode, out, bg)
		}
	}
}

func TestWideIconSheenBoundedPaint(t *testing.T) {
	ui.TakeTurn(t)
	svg, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M0 0h24v24H0Z"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	base, highlight := IconSheenColors(*theme.Resolve(theme.AppearanceLight, false))
	var bytes uint64
	var active bool
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(s.Fill)).Draw(func(p *ui.Painter, _ ui.Rect) {
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			active, _ = PaintIconSheen(p, svg, ui.Rect{W: 4096, H: 32}, time.Unix(0, 0).Add(IconSheenSweepDuration/2), base, highlight, false)
			runtime.ReadMemStats(&b)
			bytes = b.TotalAlloc - a.TotalAlloc
		})
	}, 160, 60)
	defer tt.Close()
	if !active || bytes > 1<<20 {
		t.Fatalf("wide icon sweep allocated %d bytes", bytes)
	}
}

func TestEqualSheenColorsStayIdle(t *testing.T) {
	ui.TakeTurn(t)
	svg, err := ui.ParseSVG([]byte(`<svg viewBox="0 0 24 24"><path d="M0 0L10 10"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(32)).Draw(func(p *ui.Painter, r ui.Rect) {
			for _, d := range []time.Duration{IconSheenSweepDuration / 2, 2 * time.Second} {
				if active, wake := PaintIconSheen(p, svg, r, time.Unix(0, 0).Add(d), s.Palette.Text, s.Palette.Text, false); active || wake != 0 {
					t.Errorf("active=%v wake=%v", active, wake)
				}
			}
		})
	}, 32, 32)
	defer tt.Close()
	tt.Frame()
}
