package filepanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFileViewLiveHeader(t *testing.T) {
	var state filepanel.ViewState
	var root ui.Element
	doc := &filepanel.Document{Path: "view.go", Revision: "1"}
	mode := ui.NewSignal(theme.AppearanceLight)
	docSig := ui.NewSignal(doc)
	tt := panelTester(t, func() {
		theme.Adopt(mode)
		root = filepanel.View(&state, docSig, filepanel.ViewOptions{})
	}, 600, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	clickEditorBody(t, tt, doc.Path)
	tt.Type("draft")
	owner := root
	buf := state.Code.Buffer
	if buf == nil || buf.String() != "draft" {
		t.Fatal("missing typed draft")
	}
	if _, ok := tt.Find("Undo"); !ok {
		t.Fatal("missing undo action")
	}
	for _, appearance := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		mode.Set(appearance)
		tt.Frame()
		got := tt.Image().RGBAAt(2, 10)
		want := theme.Resolve(appearance, false).Surface.Subtle
		if got.R != want.R || got.G != want.G || got.B != want.B {
			t.Fatalf("mode %v header pixel %v, want %v", appearance, got, want)
		}
	}
	if state.Code.Buffer != buf || buf.String() != "draft" || !buf.CanUndo() {
		t.Fatal("appearance change reset the draft")
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.Find("撤销"); !ok {
		t.Fatal("undo action kept its previous language")
	}
	if root != owner || state.Code.Buffer != buf || buf.String() != "draft" || !buf.CanUndo() {
		t.Fatalf("language change replaced the view or discarded its draft history (sameRoot=%v sameBuf=%v text=%q canUndo=%v)", root == owner, state.Code.Buffer == buf, buf.String(), buf.CanUndo())
	}
}

func TestFilesPromoteSheenLifecycle(t *testing.T) {
	var state filepanel.State
	data := filepanel.Data{Document: &filepanel.Document{Path: "data.bin", Binary: true}}
	opts := filepanel.Options{Width: 420, OnOpenInTab: func(string) {}}
	mounted := ui.NewSignal(true)
	hidden, disabled := ui.NewSignal(false), ui.NewSignal(false)
	policy := ui.NewSignal(motion.Policy{MaxFPS: 5})
	tt := panelTester(t, func() {
		motion.Adopt(policy)
		ui.Show(mounted.Get, func() {
			filepanel.Panel(&state, ui.NewSignal(&data), opts).Disabled(disabled).Hidden(hidden)
		})
	}, 420, 300)
	tt.SetLocale("en")
	tt.Frame()
	pending := func() time.Duration {
		t.Helper()
		delay, ok := tt.NextTimer()
		if !ok || tt.Timers() != 1 || tt.FrameRequested() {
			t.Fatalf("timers %d, frame requested %t, want one scheduled paint", tt.Timers(), tt.FrameRequested())
		}
		return delay
	}
	stopped := func() {
		t.Helper()
		if tt.Timers() != 0 {
			t.Fatalf("stopped sheen retained %d timers", tt.Timers())
		}
	}
	if pending() < time.Second {
		t.Fatal("expected a quiet interval before the next sweep")
	}
	hidden.Set(true)
	tt.Frame()
	stopped()
	hidden.Set(false)
	tt.Frame()
	tt.Frame()
	pending()
	tt.SetWindowHidden(true)
	stopped()
	tt.SetWindowHidden(false)
	tt.Frame()
	tt.Advance(pending())
	if delay := pending(); delay <= 0 || delay > time.Second/5 {
		t.Fatalf("unexpected active sweep delay %v", delay)
	}
	before := tt.Stats()
	tt.Advance(time.Second / 5)
	after := tt.Stats()
	if before.Painted == after.Painted || before.Made != after.Made || before.Arranged != after.Arranged || before.Measured != after.Measured {
		t.Fatalf("expected paint-only sweep, stats %+v to %+v", before, after)
	}
	policy.Set(motion.Policy{MaxFPS: 10})
	tt.Frame()
	if delay := pending(); delay != time.Second/10 {
		t.Fatalf("new frame pace took effect after %v", delay)
	}
	disabled.Set(true)
	tt.Frame()
	stopped()
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	pending()
	tt.SetWindowActive(false)
	stopped()
	tt.SetWindowActive(true)
	tt.Frame()
	pending()
	policy.Set(motion.Policy{ReduceMotion: true})
	tt.Frame()
	stopped()
	policy.Set(motion.Policy{})
	tt.Frame()
	pending()
	mounted.Set(false)
	tt.Frame()
	stopped()
}
