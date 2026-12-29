package gallery

import (
	"bytes"
	"go/parser"
	"go/token"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSlideConfirmCatalogRegistrationAndBilingualDetail(t *testing.T) {
	entry, ok := LookupCatalogCode("SlideConfirm-01")
	if !ok || entry.Code != "SlideConfirm-01" || entry.key != slideConfirmID || entry.NavigationGroup != "操作与导航" || entry.NavigationModule != "按钮" || entry.Topic != "button" {
		t.Fatalf("unexpected slide confirm registration: %+v ok=%v", entry, ok)
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly = true
			s.Dark = dark
			s.RestoreBrowserLocation("#components/SlideConfirm-01")
			tt := newGalleryTester(t, s.View, float32(width), 844)
			if !tt.HasText("SlideConfirm-01") || !tt.HasText(slideConfirmCopy("zh-Hans", "DangerLabel")) {
				t.Fatalf("missing zh-Hans copy at width=%d dark=%v", width, dark)
			}
			tt.SetLocale("en")
			if !tt.HasText("Slide to Confirm Button") || !tt.HasText(slideConfirmCopy("en", "DangerLabel")) {
				t.Fatalf("missing English copy at width=%d dark=%v", width, dark)
			}
			s.Close()
		}
	}
}

func TestSlideConfirmGalleryHostCycleResetAndHiddenStageParity(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SlideConfirm-01")
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		s.View()
	}, 1280, 900)
	tt.SetLocale("en")

	info, ok := tt.AccessByRole(ui.RoleSlider, slideConfirmCopy("en", "DangerLabel"))
	if !ok {
		t.Fatal("missing primary Danger SlideConfirm in gallery")
	}
	r := info.Bounds
	tt.Press(ui.Point{X: r.X + 28, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W - 16, Y: r.Y + r.H/2})
	tt.Release(ui.Point{X: r.X + r.W - 16, Y: r.Y + r.H/2})

	d := &s.SlideConfirms.Form
	if !d.Confirmed.Peek() || !d.busy() || d.Count.Peek() != 1 {
		t.Fatalf("gallery confirm did not enter host Busy cycle: confirmed=%v busy=%v count=%d", d.Confirmed.Peek(), d.busy(), d.Count.Peek())
	}
	if s.SlideConfirms.Preview.Confirmed.Peek() {
		t.Fatal("detail state leaked into directory card preview")
	}

	// Navigating away stops waking the hidden detail page; returning reconciles deadline.
	mustClick(t, tt, galleryText("en", "shellBack"))
	tt.Advance(time.Second) // settle navigation and shared press feedback
	before := builds
	assertButtonStageIdle(t, tt, 2*time.Second)
	if builds != before {
		t.Fatalf("hidden SlideConfirm-01 rebuilt %d times (pending=%v)", builds-before, tt.FrameRequested())
	}

	s.RestoreBrowserLocation("#components/SlideConfirm-01")
	tt.Frame()
	if d.busy() || !d.Confirmed.Peek() {
		t.Fatalf("returning did not reconcile elapsed host Busy deadline: busy=%v confirmed=%v", d.busy(), d.Confirmed.Peek())
	}

	// Explicit Reset button rearms the control.
	mustClick(t, tt, slideConfirmCopy("en", "Reset"))
	if d.Confirmed.Peek() || d.busy() {
		t.Fatal("Reset did not rearm SlideConfirm")
	}

	// Keyboard arming on Gallery's Danger control keeps keyboard Enter/Space copy
	// instead of being overwritten by the pointer-drag ArmedLabel.
	readyInfo, ok := tt.AccessByRole(ui.RoleSlider, slideConfirmCopy("en", "DangerLabel"))
	if !ok {
		t.Fatal("missing rearmed Danger SlideConfirm")
	}
	tt.ClickAt(ui.Point{X: readyInfo.Bounds.X + readyInfo.Bounds.W - 20, Y: readyInfo.Bounds.Y + readyInfo.Bounds.H/2})
	tt.Key(0, ui.KeyEnd)
	if !tt.HasText("Press Enter or Space to confirm") || tt.HasText(slideConfirmCopy("en", "DangerArmed")) {
		t.Fatal("gallery Danger SlideConfirm overwrote keyboard armed prompt with pointer ArmedLabel")
	}
	tt.Key(0, ui.KeyEscape)

	// Compiled code snippet parses cleanly and stays static across live settings.
	d.Disabled.Set(true)
	d.ReduceMotion.Set(true)
	d.Large.Set(true)
	detail := s.slideConfirmDetail()
	src := detail.resolveCode()
	if detail.BuildCode != nil || src != compiledExample("SlideConfirm-01") {
		t.Fatalf("SlideConfirm-01 code mismatch (dynamic=%v)", detail.BuildCode != nil)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "slide.go", "package example\nfunc view() {\n"+src+"\n}", 0); err != nil {
		t.Fatalf("compiled source failed to parse: %v\n%s", err, src)
	}
}

func TestSlideConfirmStagesReturnBusyAndVariants(t *testing.T) {
	family := new(slideConfirmFamily).ensure()
	d := &family.Form
	hidden := ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Hidden(hidden).Children(func() {
			renderSlideConfirmDanger(d)
			renderSlideConfirmVariants(d)
		})
	}, 440, 440)
	tt.SetLocale("en")
	slider := func(key string) ui.AccessInfo {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleSlider, slideConfirmCopy("en", key))
		if !ok || info.Offscreen {
			t.Fatalf("missing visible slider %q: %+v", key, info)
		}
		return info
	}
	drag := func(key string, fraction float32) {
		t.Helper()
		r := slider(key).Bounds
		start := ui.Point{X: r.X + r.H/2, Y: r.Center().Y}
		dest := ui.Point{X: r.X + r.W*fraction, Y: start.Y}
		tt.Press(start, 0)
		tt.MoveTo(dest)
		tt.Release(dest)
	}
	for _, other := range []int{1, 2} {
		a, b := slider("DangerLabel").Bounds, slider("PrimaryLabel").Bounds
		target := ui.Point{X: b.X + b.W - 18, Y: b.Center().Y}
		tt.Press(ui.Point{X: a.X + a.H/2, Y: a.Center().Y}, 0)
		tt.MoveTo(ui.Point{X: a.X + a.W - 18, Y: a.Center().Y})
		tt.PressButton(target, other, 1)
		tt.ReleaseButton(target, 0)
		tt.ReleaseButton(target, other)
		if d.busy() || d.Count.Peek() != 0 || d.Confirmed.Peek() || d.PrimaryConfirmed.Peek() || slider("DangerLabel").Now != 0 || slider("PrimaryLabel").Now != 0 {
			t.Fatalf("button %d stole capture and triggered a slide", other)
		}
	}
	drag("DangerLabel", .54)
	before := tt.Stats()
	frame := bytes.Clone(tt.Image().Pix)
	tt.Advance(90 * time.Millisecond)
	after := tt.Stats()
	if bytes.Equal(frame, tt.Image().Pix) || after.Made != before.Made || after.Measured != before.Measured || after.Arranged != before.Arranged {
		t.Fatalf("return should move only the painted grip: %+v -> %+v", before, after)
	}
	tt.Advance(time.Second)
	if slider("DangerLabel").Now != 0 || d.Count.Peek() != 0 || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("partial drag did not return to idle")
	}
	drag("DangerLabel", .97)
	if !slider("DangerBusy").Busy || d.Count.Peek() != 1 || !d.Confirmed.Peek() {
		t.Fatal("threshold did not start exactly one job")
	}
	due := d.due.Peek()
	hidden.Set(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("hidden slide kept waking")
	}
	hidden.Set(false)
	tt.Frame()
	if !slider("DangerBusy").Busy || d.due.Peek() != due {
		t.Fatal("showing the stage replaced its deadline")
	}
	tt.Advance(1150 * time.Millisecond)
	if !d.busy() {
		t.Fatal("host finished before its deadline")
	}
	tt.Advance(240 * time.Millisecond)
	if d.busy() || !d.Confirmed.Peek() || slider("DangerConfirmed").Busy || d.Count.Peek() != 1 {
		t.Fatal("host missed the original deadline")
	}
	d.resetDanger()
	d.Large.Set(true)
	d.ReduceMotion.Set(true)
	tt.Frame()
	if slider("DangerLabel").Bounds.H != 64 {
		t.Fatal("large track did not replace the medium track")
	}
	drag("DangerLabel", .97)
	if !d.busy() {
		t.Fatal("second action did not start")
	}
	d.resetDanger()
	tt.Frame()
	if tt.Timers() != 0 || d.busy() || d.Confirmed.Peek() {
		t.Fatal("reset left a pending job")
	}
	d.Async.Set(false)
	d.Disabled.Set(true)
	tt.Frame()
	if !slider("DangerLabel").Disabled || !slider("PrimaryLabel").Disabled || !slider("NeutralLabel").Disabled {
		t.Fatal("disabled state did not reach each track")
	}
	d.Disabled.Set(false)
	tt.Frame()
	drag("DangerLabel", .97)
	drag("PrimaryLabel", .97)
	drag("NeutralLabel", .97)
	if !d.Confirmed.Peek() || d.busy() || d.Count.Peek() != 3 || !d.PrimaryConfirmed.Peek() || !d.NeutralConfirmed.Peek() || d.PrimaryCount != 1 || d.NeutralCount != 1 {
		t.Fatal("synchronous confirmations did not latch independently")
	}
	d.resetVariants()
	tt.Advance(2 * time.Second)
	if slider("PrimaryLabel").Now != 0 || slider("NeutralLabel").Now != 0 || !d.Confirmed.Peek() || family.Module.Confirmed.Peek() || family.Preview.Confirmed.Peek() || tt.Timers() != 0 {
		t.Fatal("variant reset leaked across stages or left a wake")
	}
}

func TestSlideConfirmPrimaryDestinationFitsWithoutEllipsis(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = locale
			s.RestoreBrowserLocation("#components/SlideConfirm-01")
			var shapedW float32
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				tok := s.Appearance.Tokens()
				font := tok.Typography.UIFont
				if tok.Native != nil && tok.Native.Font != "" {
					font = tok.Native.Font
				}
				shapedW = c.ShapeText(slideConfirmCopy(c.Locale(), "PrimaryLabel"), style.Of(
					style.Font(font),
					style.FontSize(tok.Typography.Body),
					style.FontWeight(style.Semibold),
				), 0).Width
				s.View()
			}, 1440, 900)
			tt.SetLocale(locale)

			primary, ok := tt.AccessByRole(ui.RoleSlider, slideConfirmCopy(locale, "PrimaryLabel"))
			if !ok {
				t.Fatal("missing primary slide confirm")
			}
			danger, ok := tt.AccessByRole(ui.RoleSlider, slideConfirmCopy(locale, "DangerLabel"))
			if !ok {
				t.Fatal("missing danger slide confirm")
			}
			neutral, ok := tt.AccessByRole(ui.RoleSlider, slideConfirmCopy(locale, "NeutralLabel"))
			if !ok {
				t.Fatal("missing neutral slide confirm")
			}
			if danger.Bounds.W != primary.Bounds.W || primary.Bounds.W != neutral.Bounds.W {
				t.Fatalf("slide confirm tracks drifted out of alignment: danger=%.1f primary=%.1f neutral=%.1f", danger.Bounds.W, primary.Bounds.W, neutral.Bounds.W)
			}
			avail := primary.Bounds.W - 2*(primary.Bounds.H+8)
			if avail < shapedW {
				t.Fatalf("primary slide confirm truncates destination: avail=%.2f < text=%.2f (trackW=%.2f)", avail, shapedW, primary.Bounds.W)
			}
		})
	}
}
