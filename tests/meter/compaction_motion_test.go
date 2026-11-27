package meter_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCompactionMotionAvailability(t *testing.T) {
	for _, form := range []string{"ring", "grid", "folded track", "busy button"} {
		t.Run(form, func(t *testing.T) {
			v := windowSnapshot(false)
			s := meter.NewContextCapacityState(v)
			open := form != "folded track"
			o := windowOptions(&open)
			o.Compaction = meter.ContextCompaction{Phase: meter.ContextCompactionRunning}
			if form == "busy button" {
				o.OnCompact = func() { t.Fatal("busy action activated") }
			} else {
				o.Compaction.Targets = []meter.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}}
			}
			var scroll ui.ScrollState
			var disabled, lateDisabled, hidden bool
			var handle ui.Handle
			draws := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Scroll(c).Fill().TrackScroll(&scroll).Scrollbars(false).Children(func() {
					ui.Column(c).Width(336).Shrink(0).Disabled(disabled).Hidden(hidden).Children(func() {
						var control ui.Element
						if form == "ring" {
							control = meter.ContextCapacityWith(c, s, meter.ContextCapacityOptions{Compaction: o.Compaction})
						} else {
							control = meter.ContextWindow(c, v, o)
						}
						control.Bind(&handle).Draw(func(*ui.Painter, ui.Rect) { draws++ })
					}).Disabled(disabled || lateDisabled)
					ui.Box(c).Height(600).Shrink(0)
				})
			}, 360, 520)
			if draws == 0 {
				t.Fatal("host drawing callback did not run")
			}

			check := func(state string, moving bool) {
				t.Helper()
				if tt.FramePending() != moving {
					t.Fatalf("%s: pending frame = %v, want %v", state, tt.FramePending(), moving)
				}
				before := bytes.Clone(tt.Image().Pix)
				changed := false
				for range 4 {
					tt.Advance(180 * time.Millisecond)
					changed = changed || !bytes.Equal(before, tt.Image().Pix)
				}
				if changed != moving || tt.FramePending() != moving {
					t.Fatalf("%s: pixels changed = %v, want %v", state, changed, moving)
				}
			}
			check("visible", true)
			disabled = true
			tt.Frame()
			check("disabled ancestor", false)
			disabled = false
			tt.Frame()
			check("enabled", true)
			lateDisabled = true
			tt.Frame()
			check("disabled after children", false)
			lateDisabled = false
			tt.Frame()
			check("enabled after children", true)
			tt.SetWindowActive(false)
			check("inactive window", false)
			tt.SetWindowActive(true)
			check("active window", true)
			tt.SetWindowHidden(true)
			check("hidden window", false)
			tt.SetWindowHidden(false)
			check("shown window", true)
			hidden = true
			tt.Frame()
			check("hidden ancestor", false)
			hidden = false
			tt.Frame()
			check("shown ancestor", true)
			scroll.Y = scroll.MaxY
			tt.Frame()
			check("scrolled out", false)
			scroll.Y = 0
			tt.Frame()
			check("scrolled in", true)
		})
	}
}

func TestContextWindowClippedTargetStopsFrames(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	o.Compaction = meter.ContextCompaction{Phase: meter.ContextCompactionRunning, Targets: []meter.ContextCompactionTarget{{CategoryID: "system", Amount: 12000}}}
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Fill().Scrollbars(false).TrackScroll(&scroll).Children(func() {
			meter.ContextWindow(c, v, o)
		})
	}, 360, 150)
	m, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok || !tt.FramePending() {
		t.Fatal("visible target did not animate")
	}
	// The affected cells occupy the first row. Leave the lower half of the
	// grid on screen while clipping that row.
	scroll.Y = m.Bounds.Y + m.Bounds.H/2
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("cells above the viewport kept the visible half of the grid animating")
	}
	scroll.Y = 0
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("scrolling the affected cells back into view did not resume their pulse")
	}
}

func TestContextWindowClippedBusyButtonStopsFrames(t *testing.T) {
	o := windowOptions(nil)
	o.Compaction = meter.ContextCompaction{Phase: meter.ContextCompactionRunning}
	o.OnCompact = func() {}
	height := float32(580)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Width(360).Height(height).Scrollbars(false).Children(func() {
			meter.ContextWindow(c, windowSnapshot(false), o)
		})
	}, 400, 600)
	busy, ok := tt.AccessByRole(ui.RoleButton, "正在生成摘要")
	if !ok || !tt.FramePending() {
		t.Fatal("visible busy button did not animate")
	}
	height = busy.Bounds.Y - 1
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("busy button just below the visible grid kept animating")
	}
	height = 580
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("revealing the busy button did not restart its animation")
	}
}

func TestContextWindowDisabledGridInspection(t *testing.T) {
	v := windowSnapshot(false)
	open, categories := true, true
	o := windowOptions(&open)
	o.CategoriesExpanded = &categories
	o.OnCompact = func() { t.Fatal("disabled compact button invoked the host") }
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(360).Disabled(disabled).Children(func() { meter.ContextWindow(c, v, o) })
	}, 420, 580)
	m, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok {
		t.Fatal("missing occupancy map")
	}
	cell := windowGridRow(t, tt, m.Bounds, 1)[0]
	x, y := cell.X+cell.W/2, cell.Y+cell.H/2
	const caption = "System · 12.0k"
	tt.SetWindowActive(false)
	tt.Move(x, y)
	if !tt.HasText(caption) || tt.Cursor() != ui.CursorPointer {
		t.Fatal("inactive window lost hover inspection")
	}
	tt.ClickAt(x, y)
	tt.Move(410, 570)
	if !tt.HasText(caption) {
		t.Fatal("map lost its click target while inactive")
	}
	tt.SetWindowActive(true)
	tt.Key(0, ui.KeyEscape)
	tt.Move(x, y)
	disabled = true
	tt.Frame()
	if tt.HasText(caption) || tt.Cursor() == ui.CursorPointer {
		t.Fatal("disabled map still offers pointer inspection")
	}
	tt.ClickAt(x, y)
	for _, label := range []string{"上下文", "分类明细", "压缩上下文"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !open || !categories {
		t.Fatal("disabled disclosure changed a host preference")
	}
	tt.Move(410, 570)
	disabled = false
	tt.Frame()
	if tt.HasText(caption) {
		t.Fatal("click on disabled map pinned a category")
	}
	tt.ClickAt(x, y)
	tt.Move(410, 570)
	if !tt.HasText(caption) {
		t.Fatal("enabled map did not resume click inspection")
	}
}

func TestFoldedContextWindowClipsCompactionPrefix(t *testing.T) {
	v := windowSnapshot(false)
	open := false
	o := windowOptions(&open)
	o.Compaction = meter.ContextCompaction{
		Phase: meter.ContextCompactionRunning, Targets: []meter.ContextCompactionTarget{{CategoryID: "messages", Amount: 10000}},
	}
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.ScrollHorizontal(c).Fill().TrackScroll(&scroll).Scrollbars(false).Children(func() {
			ui.Column(c).Width(420).Shrink(0).Children(func() { meter.ContextWindow(c, v, o) })
		})
	}, 150, 120)
	if !tt.FramePending() {
		t.Fatal("visible compaction prefix did not pulse")
	}
	// The rest of Messages still fills the viewport beyond its short prefix.
	scroll.X = 150
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("clipped prefix kept the rest of its segment animating")
	}
	scroll.X = 0
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("revealing the prefix did not restart its pulse")
	}
}

func TestContextWindowReceiptWakesOnlyVisibleAction(t *testing.T) {
	for _, state := range []string{"visible", "compact disabled", "folded", "late disabled", "inactive", "clipped footer"} {
		t.Run(state, func(t *testing.T) {
			v := windowSnapshot(true)
			open := state != "folded"
			o := windowOptions(&open)
			o.OnCompact = func() {}
			o.CompactDisabled = state == "compact disabled"
			builds := 0
			height := 600
			if state == "clipped footer" {
				height = 100
			}
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Scroll(c).Fill().Children(func() {
					meter.ContextWindow(c, v, o).Disabled(state == "late disabled")
				})
			}, 360, height)
			if state == "inactive" {
				tt.SetWindowActive(false)
			}
			o.Compaction = meter.ContextCompaction{Phase: meter.ContextCompactionDone}
			tt.Frame()
			before := builds
			tt.Advance(time.Second)
			wantWake := state == "visible" || state == "compact disabled"
			if woke := builds != before; woke != wantWake || tt.FramePending() {
				t.Fatalf("receipt expiry: builds %d -> %d, pending = %v", before, builds, tt.FramePending())
			}
		})
	}
}
