package contextmeter_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestCompactionMotionAvailability(t *testing.T) {
	for _, form := range []string{"ring", "grid", "folded track", "busy button"} {
		t.Run(form, func(t *testing.T) {
			v := windowSnapshot(false)
			v.Compaction = contextmeter.ContextCompaction{Phase: contextmeter.ContextCompactionRunning}
			var o contextmeter.ContextWindowOptions
			if form == "busy button" {
				o.OnCompact = func() { t.Fatal("busy action activated") }
			} else {
				v.Compaction.Targets = []contextmeter.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}}
			}
			st := contextmeter.NewContextCapacityState(v)
			st.SetWindowExpanded(form != "folded track")
			scroll := ui.NewScrollState()
			disabled := ui.NewSignal(false)
			lateDisabled := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			draws := 0
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
					col := ui.Column().Style(s.Width(336), s.NoShrink(true)).Disabled(disabled).Hidden(hidden)
					col.Children(func() {
						var control ui.Element
						if form == "ring" {
							control = contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{})
						} else {
							control = contextmeter.ContextWindow(st, o)
						}
						control.Draw(func(*ui.Painter, ui.Rect) { draws++ })
					})
					col.Disabled(func() bool { return disabled.Get() || lateDisabled.Get() })
					ui.Box().Style(s.Height(600), s.NoShrink(true))
				})
			}, testkit.WithSize(360, 520), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			if draws == 0 {
				t.Fatal("host drawing callback did not run")
			}

			check := func(state string, moving bool) {
				t.Helper()
				if !moving && tt.FrameRequested() && tt.Timers() == 0 && !tt.Animating() {
					tt.Frame()
				}
				if testkit.HasPendingWork(tt) != moving {
					t.Fatalf("%s: pending = %v, want %v (req=%v timers=%d anim=%v)", state, testkit.HasPendingWork(tt), moving, tt.FrameRequested(), tt.Timers(), tt.Animating())
				}
				before := bytes.Clone(tt.Image().Pix)
				changed := false
				for range 4 {
					tt.Advance(180 * time.Millisecond)
					changed = changed || !bytes.Equal(before, tt.Image().Pix)
				}
				if changed != moving || testkit.HasPendingWork(tt) != moving {
					t.Fatalf("%s: pixels changed = %v, want %v (pending=%v)", state, changed, moving, testkit.HasPendingWork(tt))
				}
			}
			check("visible", true)
			disabled.Set(true)
			tt.Frame()
			check("disabled ancestor", false)
			disabled.Set(false)
			tt.Frame()
			check("enabled", true)
			lateDisabled.Set(true)
			tt.Frame()
			check("disabled after children", false)
			lateDisabled.Set(false)
			tt.Frame()
			check("enabled after children", true)
			tt.SetWindowActive(false)
			check("inactive window", false)
			tt.SetWindowActive(true)
			check("active window", true)
			tt.SetWindowHidden(true)
			if form == "busy button" {
				// PixelButton's summary glyph and pixel face schedule Painter.RepaintAfter(41ms);
				// drain that single non-renewing SDK tail tick before asserting zero timers.
				tt.Advance(60 * time.Millisecond)
			}
			check("hidden window", false)
			tt.SetWindowHidden(false)
			check("shown window", true)
			hidden.Set(true)
			tt.Frame()
			if form == "busy button" {
				// Drain PixelButton's single non-renewing Painter.RepaintAfter(41ms) tick.
				tt.Advance(60 * time.Millisecond)
			}
			check("hidden ancestor", false)
			hidden.Set(false)
			tt.Frame()
			check("shown ancestor", true)
			scroll.ScrollTo(0, scroll.MaxY())
			tt.Frame()
			if form == "busy button" {
				tt.Advance(60 * time.Millisecond)
			}
			check("scrolled out", false)
			scroll.ScrollTo(0, 0)
			tt.Frame()
			check("scrolled in", true)
		})
	}
}

func TestContextWindowClippedTargetStopsFrames(t *testing.T) {
	v := windowSnapshot(false)
	v.Compaction = contextmeter.ContextCompaction{Phase: contextmeter.ContextCompactionRunning, Targets: []contextmeter.ContextCompactionTarget{{CategoryID: "system", Amount: 12000}}}
	st := contextmeter.NewContextCapacityState(v)
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Scrollbars(false).TrackScroll(scroll).Children(func() {
			contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
		})
	}, testkit.WithSize(360, 150), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	m, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok || !testkit.HasPendingWork(tt) {
		t.Fatal("visible target did not animate")
	}
	// The affected cells occupy the first row. Leave the lower half of the
	// grid on screen while clipping that row.
	scroll.ScrollTo(0, m.Bounds.Y+m.Bounds.H/2)
	tt.Frame()
	if testkit.HasPendingWork(tt) {
		t.Fatal("cells above the viewport kept the visible half of the grid animating")
	}
	scroll.ScrollTo(0, 0)
	tt.Frame()
	if !testkit.HasPendingWork(tt) {
		t.Fatal("scrolling the affected cells back into view did not resume their pulse")
	}
}

func TestContextWindowClippedBusyButtonStopsFrames(t *testing.T) {
	v := windowSnapshot(false)
	v.Compaction = contextmeter.ContextCompaction{Phase: contextmeter.ContextCompactionRunning}
	st := contextmeter.NewContextCapacityState(v)
	height := ui.NewSignal[float32](580)
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(360), s.Height(height.Get)).Scrollbars(false).Children(func() {
			contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{OnCompact: func() {}})
		})
	}, testkit.WithSize(400, 600), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	busy, ok := tt.AccessByRole(ui.RoleButton, "正在生成摘要")
	if !ok || !testkit.HasPendingWork(tt) {
		t.Fatal("visible busy button did not animate")
	}
	height.Set(busy.Bounds.Y - 1)
	tt.Frame()
	// Drain PixelButton's single non-renewing 24fps SDK tail tick before asserting idle.
	tt.Advance(60 * time.Millisecond)
	if testkit.HasPendingWork(tt) {
		t.Fatalf("busy button just below the visible grid kept animating (req=%v timers=%d anim=%v)", tt.FrameRequested(), tt.Timers(), tt.Animating())
	}
	tt.Advance(500 * time.Millisecond)
	if testkit.HasPendingWork(tt) {
		t.Fatalf("busy button just below the visible grid renewed timers (req=%v timers=%d anim=%v)", tt.FrameRequested(), tt.Timers(), tt.Animating())
	}
	height.Set(580)
	tt.Frame()
	if !testkit.HasPendingWork(tt) {
		t.Fatal("revealing the busy button did not restart its animation")
	}
}

func TestContextWindowDisabledGridInspection(t *testing.T) {
	st := newWindowState(false, true)
	o := contextmeter.ContextWindowOptions{
		OnCompact: func() { t.Fatal("disabled compact button invoked the host") },
	}
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Disabled(disabled).Children(func() { contextmeter.ContextWindow(st, o) })
	}, testkit.WithSize(420, 580), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	m, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok {
		t.Fatal("missing occupancy map")
	}
	cell := windowGridRow(t, tt, m.Bounds, 1)[0]
	x, y := cell.X+cell.W/2, cell.Y+cell.H/2
	const caption = "System · 12.0k"
	tt.SetWindowActive(false)
	tt.MoveTo(ui.Point{X: x, Y: y})
	if !tt.HasText(caption) || tt.Cursor() != s.CursorPointer {
		t.Fatal("inactive window lost hover inspection")
	}
	tt.ClickAt(ui.Point{X: x, Y: y})
	tt.MoveTo(ui.Point{X: 410, Y: 570})
	if !tt.HasText(caption) {
		t.Fatal("map lost its click target while inactive")
	}
	tt.SetWindowActive(true)
	tt.Key(0, ui.KeyEscape)
	tt.MoveTo(ui.Point{X: x, Y: y})
	disabled.Set(true)
	tt.Frame()
	if tt.HasText(caption) || tt.Cursor() == s.CursorPointer {
		t.Fatal("disabled map still offers pointer inspection")
	}
	tt.ClickAt(ui.Point{X: x, Y: y})
	for _, label := range []string{"上下文", "分类明细", "压缩上下文"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !st.WindowExpanded() || !st.CategoriesExpanded() {
		t.Fatal("disabled disclosure changed a host preference")
	}
	tt.MoveTo(ui.Point{X: 410, Y: 570})
	disabled.Set(false)
	tt.Frame()
	if tt.HasText(caption) {
		t.Fatal("click on disabled map pinned a category")
	}
	tt.ClickAt(ui.Point{X: x, Y: y})
	tt.MoveTo(ui.Point{X: 410, Y: 570})
	if !tt.HasText(caption) {
		t.Fatal("enabled map did not resume click inspection")
	}
}

func TestFoldedContextWindowClipsCompactionPrefix(t *testing.T) {
	v := windowSnapshot(false)
	v.Compaction = contextmeter.ContextCompaction{
		Phase: contextmeter.ContextCompactionRunning, Targets: []contextmeter.ContextCompactionTarget{{CategoryID: "messages", Amount: 10000}},
	}
	st := contextmeter.NewContextCapacityState(v)
	st.SetWindowExpanded(false)
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.ScrollBoth)).TrackScroll(scroll).Scrollbars(false).Children(func() {
			ui.Column().Style(s.Width(420), s.NoShrink(true)).Children(func() { contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{}) })
		})
	}, testkit.WithSize(150, 120), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	if !testkit.HasPendingWork(tt) {
		t.Fatal("visible compaction prefix did not pulse")
	}
	// The rest of Messages still fills the viewport beyond its short prefix.
	scroll.ScrollTo(150, 0)
	tt.Frame()
	if testkit.HasPendingWork(tt) {
		t.Fatal("clipped prefix kept the rest of its segment animating")
	}
	scroll.ScrollTo(0, 0)
	tt.Frame()
	if !testkit.HasPendingWork(tt) {
		t.Fatal("revealing the prefix did not restart its pulse")
	}
}

func TestContextWindowReceiptWakesOnlyVisibleAction(t *testing.T) {
	for _, state := range []string{"visible", "compact disabled", "folded", "late disabled", "inactive", "clipped footer"} {
		t.Run(state, func(t *testing.T) {
			st := newWindowState(true, state != "folded")
			o := contextmeter.ContextWindowOptions{
				OnCompact:       func() {},
				CompactDisabled: prop.Flag(state == "compact disabled"),
			}
			height := float32(600)
			if state == "clipped footer" {
				height = 100
			}
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					contextmeter.ContextWindow(st, o).Disabled(state == "late disabled")
				})
			}, testkit.WithSize(360, height), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.Frame()
			if state == "inactive" {
				tt.SetWindowActive(false)
			}
			updateState(t, st, func(s *contextmeter.ContextSnapshot) {
				s.Compaction = contextmeter.ContextCompaction{Phase: contextmeter.ContextCompactionDone}
			})
			tt.Frame()
			woke := testkit.HasPendingWork(tt)
			tt.Advance(time.Second)
			wantWake := state == "visible" || state == "compact disabled"
			if woke != wantWake || testkit.HasPendingWork(tt) {
				t.Fatalf("receipt expiry: woke=%v want=%v, settledPending=%v", woke, wantWake, testkit.HasPendingWork(tt))
			}
		})
	}
}
