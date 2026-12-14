package threadpanel_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestCollaborationLiveProviderInk(t *testing.T) {
	icon, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" fill="currentColor"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	var state threadpanel.CollaborationState
	prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
	data := threadpanel.CollaborationData{CurrentID: "root", Members: []threadpanel.CollabMember{
		{ID: "root", Title: "Session", Relation: threadpanel.CollabRelationCurrent},
		{ID: "done", ParentID: "root", Title: "Reviewed", Relation: threadpanel.CollabRelationSubagent, Completed: true, ProviderIcon: icon},
	}}
	mode := ui.NewSignal(theme.AppearanceLight)
	tt := panelTester(t, func() {
		theme.Adopt(mode)
		threadpanel.CollaborationPanel(&state, ui.NewSignal(&data), threadpanel.CollaborationOptions{Prefs: &prefs})
	}, 420, 340, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	clickNamed(t, tt, "Completed · 1")
	for _, appearance := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		mode.Set(appearance)
		tt.Frame()
		row, ok := tt.AccessByRole(ui.RoleTreeItem, "Reviewed")
		if !ok {
			t.Fatal("theme switch lost the expanded row")
		}
		check := func(want s.Color) {
			t.Helper()
			x := row.Bounds.X + theme.SpaceTight + theme.IconSmall/2
			got := tt.Image().RGBAAt(int(x), int(row.Bounds.Center().Y))
			if got.R != want.R || got.G != want.G || got.B != want.B {
				t.Fatalf("mode %v provider pixel %v, want %v", appearance, got, want)
			}
		}
		tok := theme.Resolve(appearance, false)
		check(tok.Text.Muted)
		tt.MoveTo(row.Bounds.Center())
		check(tok.Text.Primary)
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		check(tok.Text.Muted)
	}
	tt.SetLocale("zh-Hans")
	if _, ok := tt.Find("已完成 · 1"); !ok {
		t.Fatal("completed disclosure kept its previous language")
	}
}

func TestFileViewLiveHeader(t *testing.T) {
	var state threadpanel.FileViewState
	var root ui.Element
	doc := &threadpanel.FileDocument{Path: "view.go", Revision: "1"}
	mode := ui.NewSignal(theme.AppearanceLight)
	docSig := ui.NewSignal(doc)
	tt := panelTester(t, func() {
		theme.Adopt(mode)
		root = threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{})
	}, 600, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.ClickAt(ui.Point{X: 150, Y: 130})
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
	var state threadpanel.FilesState
	data := threadpanel.FilesData{Document: &threadpanel.FileDocument{Path: "data.bin", Binary: true}}
	opts := threadpanel.FilesOptions{Width: 420, OnOpenInTab: func(string) {}}
	mounted := ui.NewSignal(true)
	hidden, disabled := ui.NewSignal(false), ui.NewSignal(false)
	policy := ui.NewSignal(motion.Policy{MaxFPS: 5})
	tt := panelTester(t, func() {
		motion.Adopt(policy)
		ui.Show(mounted.Get, func() {
			threadpanel.FilesPanel(&state, ui.NewSignal(&data), opts).Disabled(disabled).Hidden(hidden)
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
