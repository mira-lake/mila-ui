package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLoadingButtonDemoCompletesAndReplays(t *testing.T) {
	for _, form := range []string{"text", "icon-text", "icon"} {
		for _, language := range []string{"zh-Hans", "en"} {
			for _, reduced := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/reduced=%v", form, language, reduced), func(t *testing.T) {
					d := newButtonExample()
					d.Reduced.Set(reduced)
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(false))
						var icon *ui.SVG
						if form != "text" {
							icon = icons.Download()
						}
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderLoadingButton(d, icon, form == "icon") })
					}, 390, 240)
					tt.SetLocale(language)
					label, done := galleryText(language, "loadingSpec01"), galleryText(language, "loadingSpecDone")
					before, ok := tt.AccessByRole(ui.RoleButton, label)
					if !ok || before.Busy || before.Disabled {
						t.Fatal("idle action missing")
					}
					mustClick(t, tt, label)
					busy, _ := tt.AccessByRole(ui.RoleButton, label)
					if !busy.Busy || !busy.Disabled || busy.Bounds != before.Bounds {
						t.Fatalf("busy state changed geometry or allowed activation: %+v", busy)
					}
					due := d.Loading.Due.Peek()
					_ = tt.Click(label)
					if d.Loading.Due.Peek() != due {
						t.Fatal("duplicate click restarted pending work")
					}
					tt.Advance(600 * time.Millisecond)
					pending, ok := tt.AccessByRole(ui.RoleButton, label)
					if !ok || !pending.Busy {
						t.Fatal("completed before the simulated result")
					}
					tt.Advance(700 * time.Millisecond)
					completed, ok := tt.AccessByRole(ui.RoleButton, done)
					if !ok || completed.Busy || completed.Disabled || completed.Bounds != before.Bounds {
						t.Fatalf("completion missing or moved the button: %+v", completed)
					}
					tt.Advance(5 * time.Second)
					if _, ok := tt.AccessByRole(ui.RoleButton, done); !ok {
						t.Fatal("completion feedback disappeared")
					}
					mustClick(t, tt, done)
					restarted, ok := tt.AccessByRole(ui.RoleButton, label)
					if !ok || !restarted.Busy || !d.Loading.Due.Peek().After(due) {
						t.Fatal("completed action did not start a fresh attempt")
					}
				})
			}
		}
	}
}

func TestLoadingButtonDirectoryPreviewIsInteractiveAndIndependent(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=Button-08")
	tt := newGalleryTester(t, s.View, 1440, 844)
	mustClick(t, tt, "提交")
	tt.Advance(1300 * time.Millisecond)
	completed, ok := tt.AccessByRole(ui.RoleButton, "已提交")
	if !ok || completed.Busy {
		t.Fatal("directory preview never completed")
	}
	s.RestoreBrowserLocation("#components/button-loading")
	tt.Frame()
	if action, ok := tt.AccessByRole(ui.RoleButton, "提交"); !ok || action.Busy {
		t.Fatal("preview result leaked into detail example")
	}
	mustClick(t, tt, "提交")
	tt.Advance(1300 * time.Millisecond)
	completed, ok = tt.AccessByRole(ui.RoleButton, "已提交")
	if !ok || completed.Busy {
		t.Fatal("detail example never completed")
	}
	shot(t, tt, "button08-complete")
	if !s.ButtonFamily.Examples["button-loading-replace"].Loading.Due.Peek().IsZero() || !s.ButtonFamily.Examples["button-loading-icon"].Loading.Due.Peek().IsZero() {
		t.Fatal("result leaked between detail examples")
	}
}

func TestLoadingButtonCodeTracksConfiguration(t *testing.T) {
	s := New()
	defer s.Close()
	want := compiledExample("Button-08")
	for _, expected := range []string{
		"model.TextDue",
		"model.ReplaceDue",
		"model.IconDue",
		"IconOnly: true",
		"EndIcon:",
		"icons.Check()",
	} {
		if !strings.Contains(want, expected) {
			t.Fatalf("Button-08 compiled source missing %s:\n%s", expected, want)
		}
	}
	if strings.Contains(want, "model.Due") {
		t.Fatalf("Button-08 must not share model.Due:\n%s", want)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "loading.go", "package example\nfunc view() {\n"+want+"\n}", 0); err != nil {
		t.Fatal(err)
	}
	d := s.buttonExample("button-loading-text")
	for _, language := range []string{"zh-Hans", "en"} {
		s.locale = language
		for _, v := range []bool{false, true} {
			d.Disabled.Set(v)
			d.Reduced.Set(v)
			detail := s.buttonDetail("button-loading")
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("Button-08 snippet drifted (lang=%s v=%t dynamic=%v)", language, v, detail.BuildCode != nil)
			}
		}
	}
}

func TestLoadingButtonGalleryStopsHiddenAndReconcilesOnReturn(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	const route = "#components/Button-08"
	s.RestoreBrowserLocation(route)
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		s.View()
	}, 1280, 900, reducedMotionTesterOptions)
	tt.SetLocale("zh-Hans")

	startLabel := galleryText("zh-Hans", "loadingSpec01")
	doneLabel := galleryText("zh-Hans", "loadingSpecDone")
	mustClick(t, tt, startLabel)
	d := buttonExampleState(&s.ButtonFamily.Examples, "button-loading-text")
	if d.Loading.Due.Peek().IsZero() {
		t.Fatal("loading did not start")
	}
	due := d.Loading.Due.Peek()

	// Leaving the route before the deadline must not schedule hidden wakes and
	// must preserve the original deadline on return.
	s.RestoreBrowserLocation("#components?q=unmatched-component")
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	before := builds
	assertButtonStageIdle(t, tt, 400*time.Millisecond)
	if builds != before {
		t.Fatalf("hidden Button-08 rebuilt before deadline: %d -> %d pending=%v", before, builds, tt.FrameRequested())
	}
	s.RestoreBrowserLocation(route)
	tt.Frame()
	if busy, ok := tt.AccessByRole(ui.RoleButton, startLabel); !ok || !busy.Busy || d.Loading.Due.Peek() != due {
		t.Fatalf("return lost busy state or deadline: %+v found=%v", busy, ok)
	}

	// Leaving the route across the deadline must stay idle while hidden and
	// reconcile to completed immediately on visible return.
	s.RestoreBrowserLocation("#components?q=unmatched-component")
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	before = builds
	assertButtonStageIdle(t, tt, 1300*time.Millisecond)
	if builds != before {
		t.Fatalf("hidden Button-08 woke past deadline: %d -> %d pending=%v", before, builds, tt.FrameRequested())
	}
	if d.Loading.Due.Peek() != due || d.Loading.Done.Peek() {
		t.Fatal("hidden route changed the pending job")
	}
	s.RestoreBrowserLocation(route)
	tt.Frame()
	if done, ok := tt.AccessByRole(ui.RoleButton, doneLabel); !ok || done.Busy || done.Disabled {
		t.Fatalf("route return did not reconcile elapsed loading deadline: %+v found=%v", done, ok)
	}

	// Window-hidden on the active route must also suppress wakes and reconcile on unhide.
	mustClick(t, tt, doneLabel)
	if !d.Loading.Due.Peek().After(due) || tt.Timers() == 0 || d.Loading.Done.Peek() {
		t.Fatal("completed loading action did not restart")
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	before = builds
	assertButtonStageIdle(t, tt, 1300*time.Millisecond)
	if builds != before {
		t.Fatalf("window-hidden Button-08 woke past deadline: %d -> %d pending=%v", before, builds, tt.FrameRequested())
	}
	tt.SetWindowHidden(false)
	tt.Frame()
	if done, ok := tt.AccessByRole(ui.RoleButton, doneLabel); !ok || done.Busy || done.Disabled {
		t.Fatalf("window unhide did not reconcile elapsed loading deadline: %+v found=%v", done, ok)
	}
}

func TestLoadingButtonDemoDeadlineAcrossRemount(t *testing.T) {
	d := newButtonExample()
	mounted := ui.NewSignal(true)
	tt := newGalleryTester(t, func() { ui.Show(mounted, func() { renderLoadingButton(d, nil, false) }) }, 420, 140)
	tt.SetLocale("en")
	start, done := galleryText("en", "loadingSpec01"), galleryText("en", "loadingSpecDone")
	mustClick(t, tt, start)
	tt.MoveTo(ui.Point{X: 400, Y: 130})
	due := d.Loading.Due.Peek()
	for i := range 2 {
		mounted.Set(false)
		// Let the last requested progress paint expire before measuring idle.
		tt.Advance(80 * time.Millisecond)
		if tt.Timers() != 0 {
			t.Fatalf("unmount %d left %d active timers", i, tt.Timers())
		}
		assertButtonStageIdle(t, tt, 700*time.Millisecond)
		if d.Loading.Done.Peek() || tt.FrameRequested() {
			t.Fatal("unmounted job woke")
		}
		mounted.Set(true)
		tt.Frame()
		if i == 0 {
			if b, ok := tt.AccessByRole(ui.RoleButton, start); !ok || !b.Busy || d.Loading.Due.Peek() != due {
				t.Fatal("remounted job did not retain its deadline")
			}
		}
	}
	if b, ok := tt.AccessByRole(ui.RoleButton, done); !ok || b.Busy || b.Disabled {
		t.Fatalf("overdue result missing on return: %+v", b)
	}
	mustClick(t, tt, done)
	tt.MoveTo(ui.Point{X: 400, Y: 130})
	tt.SetWindowHidden(true)
	tt.Advance(80 * time.Millisecond)
	if tt.Timers() != 0 {
		t.Fatal("hidden window kept the replay alive")
	}
	tt.Advance(2 * time.Second)
	tt.SetWindowHidden(false)
	tt.Frame()
	if b, ok := tt.AccessByRole(ui.RoleButton, done); !ok || b.Busy || b.Disabled {
		t.Fatalf("replayed result missing on unhide: %+v", b)
	}
}

func assertButtonStageIdle(t *testing.T, tt *ui.Tester, wait time.Duration) {
	t.Helper()
	before := tt.Stats()
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("stage still active before idle interval: timers=%d pending=%v", tt.Timers(), tt.FrameRequested())
	}
	tt.Advance(wait)
	// Advance requests one final frame, skipped if nothing needs painting.
	after := tt.Stats()
	if after.Frames > before.Frames+1 || after.Made != before.Made || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("hidden stage kept waking: frames=%d new nodes=%d timers=%d pending=%v", after.Frames-before.Frames, after.Made-before.Made, tt.Timers(), tt.FrameRequested())
	}
}

func TestButtonDeadlineWhileDisabledAndInactive(t *testing.T) {
	due := ui.NewSignal(time.Time{})
	completed := 0
	var now func() time.Time
	tt := newGalleryTester(t, func() {
		now = ui.Current().Now
		target := button.Button("Loading", button.Options{}).Disabled(true)
		bindButtonDeadline(target, due, func() {
			completed++
			due.Set(time.Time{})
		})
	}, 320, 120, reducedMotionTesterOptions)
	tt.SetWindowActive(false)
	due.Set(now().Add(time.Second))
	tt.Advance(2 * time.Second)
	for range 2 {
		tt.Frame()
	}
	if completed != 1 || galleryPending(tt) {
		t.Fatalf("disabled stage: completions=%d, pending=%v", completed, galleryPending(tt))
	}
}
