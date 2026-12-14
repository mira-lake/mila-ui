package disclosure_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/disclosure"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisclosureHeaderToggleAndFocusRestore(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceDark)
	open := ui.NewSignal(true)
	toggled := 0
	var header, body, innerBtn ui.Element

	tt := ui.NewTester(func() {
		tokens := theme.Adopt(mode)
		ui.Column().Style(s.Width(320), s.Gap(6)).Children(func() {
			body = ui.Box().Style(s.Width(s.Fill)).Hidden(func() bool { return !open.Get() })
			body.Children(func() {
				innerBtn = ui.ButtonBase().Style(s.Width(100), s.Height(28)).Label("Inner action")
			})
			header = disclosure.Header(open, disclosure.HeaderOptions{
				Title:    prop.Str("Details"),
				Tokens:   tokens,
				Body:     body,
				OnToggle: func(bool) { toggled++ },
			})
		})
	}, 360, 240)
	defer tt.Close()
	tt.Frame()

	if !header.Valid() {
		t.Fatal("Header returned invalid element")
	}

	// Focus inside body, then collapse programmatically -> focus restores to header.
	innerBtn.Focus()
	tt.Frame()
	if !innerBtn.Focused() {
		t.Fatal("expected inner button focused")
	}
	open.Set(false)
	tt.Frame()
	if !header.Focused() {
		t.Fatal("expected collapsing disclosure to restore focus to header trigger")
	}

	// Click header to expand.
	b := header.Bounds()
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Frame()
	if !open.Peek() || toggled != 1 {
		t.Fatalf("after click: open=%v toggled=%d, want true, 1", open.Peek(), toggled)
	}
}

func TestMeasurePreviewAndFadeOverlay(t *testing.T) {
	ui.TakeTurn(t)
	var metrics disclosure.PreviewMetrics
	var painted bool

	tt := ui.NewTester(func() {
		c := ui.Current()
		metrics = disclosure.MeasurePreview(c, "Line one\n\n\nLine four\nLine five", s.FontSize(14), 240, 3)
		box := ui.Box().Style(s.Width(200), s.Height(80))
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			disclosure.PaintFadeOverlay(p, r, s.RGB(20, 20, 20), 0.85, 24)
			painted = true
		})
	}, 320, 200)
	defer tt.Close()
	tt.Frame()

	if !metrics.Primed || !metrics.Overflow || !metrics.Trimmed {
		t.Fatalf("unexpected preview metrics: %+v", metrics)
	}
	if metrics.PreviewHeight <= 0 || metrics.PreviewHeight >= metrics.FullHeight || metrics.FadeHeight <= 0 {
		t.Fatalf("invalid heights in metrics: %+v", metrics)
	}
	if !painted {
		t.Fatal("PaintFadeOverlay draw callback did not run")
	}
}

func TestDisclosureHeaderBlocksMidPressAncestorDisabledRelease(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceDark)
	open := ui.NewSignal(false)
	parentDisabled := ui.NewSignal(false)
	toggled := 0
	var header ui.Element

	tt := ui.NewTester(func() {
		tokens := theme.Adopt(mode)
		ui.Column().Style(s.Width(320), s.Padding(8)).Disabled(parentDisabled).Children(func() {
			header = disclosure.Header(open, disclosure.HeaderOptions{
				Title:    prop.Str("Advanced"),
				Tokens:   tokens,
				OnToggle: func(bool) { toggled++ },
			})
		})
	}, 360, 160)
	defer tt.Close()
	tt.Frame()

	center := header.Bounds().Center()
	tt.Press(center, 0)
	parentDisabled.Set(true)
	tt.Release(center)
	tt.Frame()
	if open.Peek() || toggled != 0 {
		t.Fatalf("mid-press ancestor-disabled release toggled disclosure: open=%v toggled=%d", open.Peek(), toggled)
	}

	parentDisabled.Set(false)
	tt.Frame()
	tt.ClickAt(center)
	tt.Frame()
	if !open.Peek() || toggled != 1 {
		t.Fatalf("click after re-enabling ancestor failed: open=%v toggled=%d", open.Peek(), toggled)
	}
}
