package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestContextWindowGalleryRegistrationAndReceipts(t *testing.T) {
	entry := catalogEntry(229)
	if entry.ID != contextWindowID || entry.Code != "ContextMeter-03" || entry.sections == nil || entry.Legacy {
		t.Fatalf("bad registration: %+v", entry)
	}
	for _, form := range []struct {
		code     string
		locators []string
	}{
		{entry.Code, []string{"ContextMeter-03", "context-window-compaction", "229"}},
		{"ContextMeter-01", []string{"ContextMeter-01", contextPercentID, "230"}},
	} {
		for _, locator := range form.locators {
			resolved, ok := catalogLocator(locator)
			if !ok || resolved.Code != form.code {
				t.Errorf("%q resolved to %q, want %q", locator, resolved.Code, form.code)
				continue
			}
			results := SearchCatalog(locator, "")
			if len(results) == 0 || results[0].Code != form.code {
				t.Errorf("%q did not rank %s first", locator, form.code)
			}
			var state State
			state.RestoreBrowserLocation("#components/" + locator)
			if state.Page != resolved.Index || state.Mode != "" {
				t.Errorf("%q did not open %s", locator, form.code)
			}
		}
	}
	for _, registered := range Catalog() {
		if registered.Code == "ContextWindow-02" || registered.Code == "ContextGauge-01" {
			t.Errorf("retired form is still registered: %s", registered.Code)
		}
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ContextMeter-03")
	tt := newGalleryTester(t, s.View, 1280, 1400)
	d := &s.ContextWindows.Form
	wantCode := compiledExample("ContextMeter-03")
	if !strings.Contains(wantCode, "contextmeter.ContextWindow") || !strings.Contains(wantCode, `ModelIcon: brands.OpenAI(), Reasoning: "xhigh"`) || !strings.Contains(wantCode, "OnCompact: model.RequestCompact") {
		t.Fatal("missing public usage, model identity or compaction callback")
	}
	for _, locale := range []string{"zh-Hans", "en"} {
		s.locale = locale
		detail := s.contextWindowSections()
		if detail.BuildCode != nil || detail.resolveCode() != wantCode {
			t.Fatalf("ContextMeter-03 expected static compiled example in %s: dynamic=%v", locale, detail.BuildCode != nil)
		}
	}
	s.locale = "zh-Hans"
	mustClick(t, tt, "文件与记忆, 21.2k, 4.5%")
	tt.Advance(250 * time.Millisecond)
	mustClick(t, tt, "压缩上下文")
	if d.Compaction.Peek().Phase != contextmeter.ContextCompactionRunning || (s.ContextWindows.Preview.Compaction != nil && s.ContextWindows.Preview.Compaction.Peek().Phase != contextmeter.ContextCompactionIdle) {
		t.Fatal("intent crossed consumer/preview ownership")
	}
	tt.Advance(9 * time.Second)
	if !d.Completed.Peek() || !tt.HasText("122.0k") || !tt.HasText("325.0k 可用") {
		t.Fatal("successful receipt lost snapshot")
	}
	firstID := d.Compaction.Peek().ID
	mustClick(t, tt, "压缩上下文")
	if d.Compaction.Peek().ID == firstID || d.Compaction.Peek().Phase != contextmeter.ContextCompactionRunning {
		t.Fatal("second compaction did not start a new request")
	}
	tt.Advance(9 * time.Second)
	if d.Compaction.Peek().Released.Amount != 15000 || !tt.HasText("107.0k") {
		t.Fatal("second compaction did not update the retained snapshot")
	}
	mustClick(t, tt, windowCopy("zh-Hans", "Reset"))
	tt.Advance(time.Second)
	mustClick(t, tt, "压缩上下文")
	tt.Advance(2 * time.Second)
	mustClick(t, tt, windowCopy("zh-Hans", "Cancel"))
	tt.Advance(time.Second)
	if d.Completed.Peek() || d.Compaction.Peek().Phase != contextmeter.ContextCompactionCancelled || !tt.HasText("318.4k") {
		t.Fatal("cancel was overwritten by a former scheduled receipt")
	}
	cancelledID := d.Compaction.Peek().ID
	mustClick(t, tt, windowCopy("zh-Hans", "FailNext"))
	mustClick(t, tt, "压缩上下文")
	tt.Advance(6 * time.Second)
	if d.Completed.Peek() || d.Compaction.Peek().ID == cancelledID || d.Compaction.Peek().Phase != contextmeter.ContextCompactionRunning {
		t.Fatal("the cancelled request's deadline completed or replaced the retry")
	}
	tt.Advance(3 * time.Second)
	if d.Completed.Peek() || d.Compaction.Peek().Phase != contextmeter.ContextCompactionFailed || !tt.HasText("318.4k") {
		t.Fatal("failure changed observed usage")
	}
}

func TestContextWindowGalleryResetClearsReceipt(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ContextMeter-03")
	tt := newGalleryTester(t, s.View, 1280, 1400)

	mustClick(t, tt, "压缩上下文")
	tt.Advance(9 * time.Second)
	available, ok := tt.AccessNamed("325.0k 可用")
	if !ok || !available.Focusable || !strings.Contains(available.Description, "196.4k") {
		t.Fatalf("successful receipt is missing: %+v", available)
	}
	mustClick(t, tt, windowCopy("zh-Hans", "Reset"))
	tt.Advance(time.Second)
	available, ok = tt.AccessNamed("128.6k 可用")
	if !ok || available.Focusable || available.Description != "" {
		t.Fatalf("reset retained a receipt from the previous example: %+v", available)
	}
}

func TestContextWindowGalleryStopsAtRetainedMessages(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ContextMeter-03")
	d := &s.ContextWindows.Form
	// Start with the last token of the fixture's older prefix.
	d.init()
	d.Completed.Set(true)
	d.extraReleased.Set(29999)
	tt := newGalleryTester(t, s.View, 1280, 1400)

	mustClick(t, tt, "压缩上下文")
	tt.Advance(9 * time.Second)
	if d.Compaction.Peek().Released.Amount != 1 || !tt.HasText("92.0k") {
		t.Fatal("last older token did not produce its receipt and updated reading")
	}
	action, ok := tt.AccessByRole(ui.RoleButton, "压缩上下文")
	if !ok || !action.Disabled {
		t.Fatal("compaction remained available with only the retained messages left")
	}
}

func contextWindowEvidence(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MILA_CONTEXT_EVIDENCE")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, tt.Image())
	e := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if e != nil {
		t.Fatal(e)
	}
}
func TestContextWindowNativeLayoutsAndEvidence(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, dark := range []bool{false, true} {
			d := contextWindowDemo{}
			d.init()
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(dark))
				ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() { renderContextWindow(&d) })
			}, float32(width), 1000)
			name := fmt.Sprintf("window-01-%d-dark%t-", width, dark)
			meter, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
			if !ok || meter.Bounds.X < 16 || meter.Bounds.X+meter.Bounds.W > float32(width)-16 {
				t.Fatalf("map escaped host: %+v", meter)
			}
			contextWindowEvidence(t, tt, name+"initial")
			d.Open.Set(false)
			tt.Frame()
			tt.Advance(time.Second)
			contextWindowEvidence(t, tt, name+"closed")
			d.Open.Set(true)
			tt.Frame()
			tt.Advance(time.Second)
			mustClick(t, tt, "压缩上下文")
			tt.Frame()
			tt.Advance(250 * time.Millisecond)
			contextWindowEvidence(t, tt, name+"running")
			tt.Advance(8 * time.Second)
			contextWindowEvidence(t, tt, name+"releasing")
			tt.Advance(time.Second)
			contextWindowEvidence(t, tt, name+"completed")
			d.Completed.Set(false)
			d.Compaction.Set(&contextmeter.ContextCompaction{ID: "failed", Phase: contextmeter.ContextCompactionFailed})
			tt.Frame()
			tt.Advance(time.Second)
			contextWindowEvidence(t, tt, name+"failed")
			d.Unknown.Set(true)
			tt.Frame()
			tt.Advance(time.Second)
			contextWindowEvidence(t, tt, name+"unknown")
		}
	}
}
func TestContextWindowGalleryIdleAndHidden(t *testing.T) {
	for _, route := range []string{"ContextMeter-03", "module/context"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + route)
		builds := 0
		tt := newGalleryTester(t, func() { builds++; s.View() }, 1280, 1100)
		tt.Advance(2 * time.Second)
		before := builds
		tt.Advance(time.Second)
		if builds != before || galleryPending(tt) {
			t.Fatalf("idle %s did not settle", route)
		}
		contextWindowEvidence(t, tt, "gallery-"+strings.ReplaceAll(route, "/", "-"))
		d := &s.ContextWindows.Form
		if route == "ContextMeter-03" {
			mustClick(t, tt, "压缩上下文")
			if d.Compaction.Peek().Phase != contextmeter.ContextCompactionRunning {
				t.Fatal("leaving route did not have an active request")
			}
		}
		s.RestoreBrowserLocation("#components/Button-01")
		tt.Frame()
		tt.Advance(9 * time.Second)
		before = builds
		tt.Advance(time.Second)
		if builds != before || galleryPending(tt) {
			t.Fatalf("hidden %s kept rebuilding", route)
		}
		if route == "ContextMeter-03" {
			if d.Completed.Peek() || (s.ContextWindows.Preview.Compaction != nil && s.ContextWindows.Preview.Compaction.Peek().Phase != contextmeter.ContextCompactionIdle) {
				t.Fatal("a departed form's request executed in another route or preview")
			}
			s.RestoreBrowserLocation("#components/ContextMeter-03")
			tt.Frame()
			tt.Advance(time.Second)
			if !d.Completed.Peek() || !tt.HasText("122.0k") {
				t.Fatal("returning to the original form lost its pending request")
			}
		}
		tt.Close()
		s.Close()
	}
}
