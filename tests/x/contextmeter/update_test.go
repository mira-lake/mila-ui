package contextmeter_test

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestWindowBudgetChanges(t *testing.T) {
	for _, kind := range []string{"zero", "restore", "remove", "add", "color"} {
		t.Run(kind, func(t *testing.T) {
			v := windowSnapshot(false)
			noReserve := func() { v.Remaining.Amount += v.Buffer.Amount; v.Buffer = nil }
			if kind == "restore" {
				v.Window.Amount = 0
				v.Window.Text = ""
			}
			if kind == "add" {
				noReserve()
			}
			if kind == "color" {
				v.Remaining.Text = "FREE"
				v.Buffer.Text = "BUFFER"
			}
			st := contextmeter.NewContextCapacityState(v)
			tt := windowTester(t, st, contextmeter.ContextWindowOptions{}).Tester
			tt.Advance(time.Second)
			var want []string
			switch kind {
			case "zero":
				v.Window.Amount = 0
				v.Window.Text = ""
				want = []string{"/ 0"}
			case "restore", "add":
				v = windowSnapshot(false)
				want = []string{"/ 475k", "128.6k 可用", "预留缓冲 · 28.0k"}
			case "remove":
				noReserve()
				want = []string{"156.6k 可用"}
			case "color":
				v.Categories[0].Color = v.Categories[1].Color
				want = []string{"FREE 可用", "预留缓冲 · BUFFER"}
			}
			st.Update(v.Ref, v)
			tt.Frame()
			for _, delay := range []time.Duration{0, 200 * time.Millisecond, time.Second} {
				tt.Advance(delay)
				for _, text := range want {
					if !slices.Contains(tt.Texts(), text) {
						t.Fatalf("want %q, got %v", text, tt.Texts())
					}
				}
			}
		})
	}
}

func TestHeaderEscapeClearsPin(t *testing.T) {
	for _, form := range []string{"window", "usage"} {
		t.Run(form, func(t *testing.T) {
			window := form == "window"
			v := contextPanelSnapshot()
			st := contextmeter.NewContextCapacityState(v)
			open := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(360)).Children(func() {
					if window {
						contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
					} else {
						contextmeter.ContextUsage(snapConst(v), open)
					}
				})
			}, testkit.WithSize(500, 900)).Tester
			if err := tt.Click("记忆文件, 20, 20.0%"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Focus("上下文"); err != nil {
				t.Fatal(err)
			}
			expanded := open.Peek
			if window {
				expanded = st.WindowExpanded
			}
			tt.Key(0, ui.KeyEscape)
			if !expanded() {
				t.Fatal("first Escape folded card")
			}
			tt.Key(0, ui.KeyEscape)
			if expanded() || !tt.Focused("上下文") {
				t.Fatal("second Escape did not return to header")
			}
		})
	}
}

func TestGridStationaryPointer(t *testing.T) {
	for _, which := range []string{"resize", "recover"} {
		t.Run(which, func(t *testing.T) {
			resize := which == "resize"
			st := newWindowState(false, true)
			tt := testkit.New(t, func() { contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{}) }, testkit.WithSize(360, 900)).Tester
			tt.SetLocale("en")
			tt.Advance(time.Second)
			m, _ := tt.AccessByRole(ui.RoleMeter, "")
			row := windowGridRow(t, tt, m.Bounds, 1)
			tt.MoveTo(ui.Point{X: row[4].X + row[4].W/2, Y: row[4].Y + row[4].H/2})
			check := func(want string) {
				tt.Advance(time.Second)
				tt.Frame()
				if !tt.HasText(want) || (tt.Cursor() == s.CursorPointer) != (!strings.HasPrefix(want, "About")) {
					t.Fatalf("want %s pointer=%v in %v", want, tt.Cursor() == s.CursorPointer, tt.Texts())
				}
			}
			check("System · 12.0k")
			if resize {
				tt.Resize(280, 900)
				check("Tools · 19.0k")
				return
			}
			set := func(known bool) { updateState(t, st, func(v *contextmeter.ContextSnapshot) { v.Used.Known = known }) }
			set(false)
			check("About 2.4k per cell")
			set(true)
			check("System · 12.0k")
			set(false)
			tt.Frame()
			tt.MoveTo(ui.Point{X: 1, Y: 890})
			set(true)
			check("About 2.4k per cell")
		})
	}
}

func pixelsInside(tt *ui.Tester, r ui.Rect) []color.RGBA {
	im := tt.Image()
	var out []color.RGBA
	for y := int(r.Y) + 1; y < int(r.Y+r.H)-1; y++ {
		for x := int(r.X) + 1; x < int(r.X+r.W)-1; x++ {
			out = append(out, im.RGBAAt(x, y))
		}
	}
	return out
}

func TestFullReadPressFeedback(t *testing.T) {
	for _, which := range []string{"space", "drag"} {
		t.Run(which, func(t *testing.T) {
			keyboard := which == "space"
			h := newCapacityReadHost(t, true)
			tt := h.view
			b, _ := tt.AccessByRole(ui.RoleButton, readFull)
			r := b.Bounds
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			tt.MoveTo(pt)
			if err := tt.Focus(readFull); err != nil {
				t.Fatal(err)
			}
			sample := func() []color.RGBA { tt.Advance(250 * time.Millisecond); return pixelsInside(tt, r) }
			idle := sample()
			if keyboard {
				tt.KeyPress(0, ui.KeySpace)
			} else {
				tt.Press(pt, 0)
			}
			down := sample()
			if slices.Equal(idle, down) {
				t.Fatal("no pressed feedback")
			}
			tt.MoveTo(ui.Point{X: 510, Y: 570})
			outside := sample()
			if !keyboard {
				if !slices.Equal(outside, down) {
					t.Error("lost captured press feedback")
				}
				tt.Release(ui.Point{X: 510, Y: 570})
				if len(h.reads) != 0 {
					t.Fatal("drag-out activated")
				}
				return
			}
			tt.MoveTo(pt)
			if !slices.Equal(down, sample()) {
				t.Error("lost held Space feedback")
			}
			tt.KeyRelease(0, ui.KeySpace)
			if len(h.reads) != 1 {
				t.Fatal("Space did not activate once")
			}
		})
	}
}

func capacityRows(n int) contextmeter.ContextSnapshot {
	v := contextTestSnapshot()
	v.Categories = nil
	for i := range n {
		id := fmt.Sprint(i)
		v.Categories = append(v.Categories, contextmeter.ContextCategory{ID: id, Name: id, Value: contextmeter.ContextAmount{Known: true, Amount: 464 / float64(n)}})
	}
	return v
}

func openedCapacity(t testing.TB, v contextmeter.ContextSnapshot, expanded bool) (*contextmeter.ContextCapacityState, *ui.Tester) {
	st := contextmeter.NewContextCapacityState(v)
	st.SetExpanded(expanded)
	st.SetOpen(true)
	tt := testkit.New(t, func() { contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{}) }, testkit.WithSize(500, 600), testkit.WithReduceMotion(true)).Tester
	tt.Advance(time.Second)
	return st, tt
}

func TestCapacityTargetRepaint(t *testing.T) {
	v := capacityRows(2)
	v.Compaction = contextmeter.ContextCompaction{ID: "job", Phase: contextmeter.ContextCompactionRunning}
	st, tt := openedCapacity(t, v, false)
	m, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok {
		t.Fatal(tt.Texts())
	}
	prev := pixelsInside(tt, m.Bounds)
	for _, target := range []contextmeter.ContextCompactionTarget{{CategoryID: "0", Amount: 200}, {CategoryID: "1", Amount: 200}, {CategoryID: "1", Amount: 50}} {
		v.Compaction.Targets = []contextmeter.ContextCompactionTarget{target}
		st.Update(v.Ref, v)
		tt.Frame()
		tt.Frame()
		next := pixelsInside(tt, m.Bounds)
		if slices.Equal(prev, next) {
			t.Errorf("unchanged for %+v", target)
		}
		prev = next
	}
}

func TestCapacityStableDetails(t *testing.T) {
	st, tt := openedCapacity(t, capacityRows(100), true)
	made := tt.Stats().Made
	updateState(t, st, func(v *contextmeter.ContextSnapshot) { v.Ref.Snapshot = "2" })
	tt.Frame()
	tt.Frame()
	if n := tt.Stats().Made - made; n != 0 {
		t.Fatalf("version change made %d nodes", n)
	}
}

func BenchmarkCapacityMetadata(b *testing.B) {
	v := capacityRows(100)
	st, tt := openedCapacity(b, v, true)
	busy := false
	for b.Loop() {
		v.Compaction.Detail = "busy"
		if busy {
			v.Compaction.Detail = ""
		}
		busy = !busy
		st.Update(v.Ref, v)
		tt.Frame()
	}
}

func BenchmarkScalarReadings(b *testing.B) {
	v := capacityRows(1000)
	v.Compaction.Targets = make([]contextmeter.ContextCompactionTarget, 1000)
	sig := ui.NewSignal(false)
	read := func() contextmeter.ContextSnapshot { _ = sig.Get(); return v }
	tt := testkit.New(b, func() { contextmeter.ContextPercent(read); contextmeter.ContextRing(read) }).Tester
	for b.Loop() {
		sig.Set(!sig.Peek())
		tt.Frame()
	}
}

func TestCapacityRowReassociation(t *testing.T) {
	for _, which := range []string{"focus", "hover"} {
		t.Run(which, func(t *testing.T) {
			focus := which == "focus"
			h := newCapacityReadHost(t, true)
			tt := h.view
			set := func(on bool) {
				updateState(t, h.state, func(v *contextmeter.ContextSnapshot) {
					v.CategoriesComparable = on
					if len(v.Categories) == 1 {
						v.Categories = append(v.Categories, contextmeter.ContextCategory{ID: "rest", Name: "Rest", Value: contextmeter.ContextAmount{Known: true, Amount: 364}})
					}
				})
				tt.Advance(time.Second)
			}
			set(true)
			m, _ := tt.AccessByRole(ui.RoleMeter, "")
			sample := func() []color.RGBA { tt.Advance(time.Second); return pixelsInside(tt, m.Bounds) }
			tt.MoveTo(ui.Point{X: 500, Y: 550})
			idle := sample()
			set(false)
			if focus {
				if err := tt.Focus(readTools); err != nil {
					t.Fatal(err)
				}
			} else {
				btn, ok := tt.AccessByRole(ui.RoleButton, readTools)
				if !ok {
					t.Fatal(tt.Texts())
				}
				tt.MoveTo(ui.Point{X: btn.Bounds.X + 8, Y: btn.Bounds.Y + 8})
			}
			set(true)
			if slices.Equal(idle, sample()) {
				t.Error("missing highlight on reassociation")
			}
			set(false)
			if focus {
				if err := tt.Focus(readFull); err != nil {
					t.Fatal(err)
				}
			} else {
				tt.MoveTo(ui.Point{X: 500, Y: 550})
			}
			set(true)
			if !slices.Equal(idle, sample()) {
				t.Error("stale highlight")
			}
		})
	}
}

func TestUsageHostPercentLabel(t *testing.T) {
	v := contextPanelSnapshot()
	v.Percent = "≈ 60%"
	tt := testkit.New(t, func() { contextmeter.ContextUsage(snapConst(v), ui.NewSignal(true)) }).Tester
	m, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok || !strings.Contains(m.Name, v.Percent) {
		t.Fatalf("meter %+v", m)
	}
}

func TestRingInterruptedColor(t *testing.T) {
	used := ui.NewSignal(65.)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(8)).Children(func() {
			contextmeter.ContextRing(func() contextmeter.ContextSnapshot {
				return contextmeter.ContextSnapshot{Used: contextmeter.ContextAmount{Known: true, Amount: used.Get()}, Window: contextmeter.ContextAmount{Known: true, Amount: 100}}
			})
		})
	}, testkit.WithSize(50, 50)).Tester
	tt.Advance(time.Second)
	for _, n := range []float64{75, 95} {
		used.Set(n)
		tt.Frame()
		tt.Advance(40 * time.Millisecond)
		prev := pixelsInside(tt, ui.Rect{X: 16, Y: 8, W: 8, H: 8})
		used.Set(65)
		tt.Frame()
		next := pixelsInside(tt, ui.Rect{X: 16, Y: 8, W: 8, H: 8})
		// Sample solid stroke ink, excluding the moving antialiased edge.
		darkest := func(pixels []color.RGBA) color.RGBA {
			ink := pixels[0]
			for _, p := range pixels {
				if int(p.R)+int(p.G)+int(p.B) < int(ink.R)+int(ink.G)+int(ink.B) {
					ink = p
				}
			}
			return ink
		}
		p, q := darkest(prev), darkest(next)
		if max(p.R, q.R)-min(p.R, q.R) > 30 || max(p.G, q.G)-min(p.G, q.G) > 30 {
			t.Fatalf("color jumped %v to %v", p, q)
		}
	}
}

func BenchmarkRingPaint(b *testing.B) {
	used := ui.NewSignal(65.)
	tt := testkit.New(b, func() {
		contextmeter.ContextRing(func() contextmeter.ContextSnapshot {
			return contextmeter.ContextSnapshot{Used: contextmeter.ContextAmount{Known: true, Amount: used.Get()}, Window: contextmeter.ContextAmount{Known: true, Amount: 100}}
		})
	}, testkit.WithSize(50, 50), testkit.WithReduceMotion(true)).Tester
	for b.Loop() {
		used.Set(131 - used.Peek())
		tt.Frame()
	}
}
