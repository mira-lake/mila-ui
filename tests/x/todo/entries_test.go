package todo_test

import (
	"bytes"
	"math/rand/v2"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/goal"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
	"github.com/mira-lake/mila-ui/x/todo"
	"github.com/mira-lake/mila-ui/x/working"
)

var entryNames = [...]string{"Todos", "Goal", "Tasks"}

type entries struct {
	plan      todo.State
	target    goal.State
	tasks     taskmonitor.State
	mask      *ui.Signal[int]
	alternate [3]*ui.Signal[bool]
	slots     [3]ui.Element
}

func (e *entries) mount(i int) {
	e.alternate[i] = ui.NewSignal(false)
	visible := func() bool { return e.mask.Get()&(1<<i) != 0 }
	switch i {
	case 0:
		e.slots[i] = todo.Popover(&e.plan, func() []todo.Item {
			if !visible() {
				return nil
			}
			status := todo.Pending
			if e.alternate[i].Get() {
				status = todo.Completed
			}
			return []todo.Item{{ID: "a", Title: "Plan", Status: status}}
		}, todo.Options{Title: prop.Str("Todos"), HideCount: true, HideWhenEmpty: true})
	case 1:
		e.slots[i] = goal.Popover(&e.target, goal.Options{Status: func() goal.Status {
			if visible() {
				if e.alternate[i].Get() {
					return goal.Paused
				}
				return goal.Active
			}
			return goal.Inactive
		}})
	case 2:
		e.slots[i] = taskmonitor.Popover(&e.tasks, func() []taskmonitor.Task {
			if !visible() {
				return nil
			}
			status := taskmonitor.TaskRunning
			if e.alternate[i].Get() {
				status = taskmonitor.TaskFailed
			}
			return []taskmonitor.Task{{ID: "a", Title: "Build", Status: status}}
		}, taskmonitor.Options{Title: prop.Str("Tasks"), HideWhenEmpty: true})
	}
}

func TestEntryPresence(t *testing.T) {
	for i, name := range entryNames {
		t.Run(name, func(t *testing.T) {
			bit := 1 << i
			e := entries{mask: ui.NewSignal(bit)}
			owner := ui.NewSignal(0)
			h := testkit.New(t, func() {
				ui.Row().Style(s.Gap(8)).Children(func() {
					ui.Button("Before")
					ui.DynamicOn(owner.Get, func(int) {
						e.mount(i)
						// A flat witness behind the icon isolates the slot's opacity.
						e.slots[i].Style(s.Background(s.Palette.Accent))
					})
					ui.Button("After")
				})
			})
			h.SetLocale("en")
			gap := func() float32 {
				b := h.MustFind("Before")
				return h.MustFind("After").X - b.X - b.W
			}
			marker := func() uint8 {
				r := e.slots[i].Bounds()
				return h.Image().RGBAAt(int(r.X)+2, int(r.Y)+1).R
			}
			full, opaque := gap(), marker()
			h.SettleFrames(16)
			if gap() != full || full <= 24 || marker() != opaque {
				t.Fatalf("initial gap/color %v/%v settled at %v/%v", full, opaque, gap(), marker())
			}
			h.AssertIdle()
			owner.Set(1)
			h.Frame()
			if gap() != full || marker() != opaque || h.Animating() {
				t.Fatal("remounted entry replayed its entrance")
			}
			h.MustClickRole(ui.RoleButton, name)
			open := func() bool { return e.plan.IsOpen() || e.target.Open || e.tasks.Open() }
			if !open() {
				t.Fatal("popup did not open")
			}
			p := h.MustFind(name).Center()
			e.mask.Set(0)
			h.Frame()
			if open() {
				t.Fatal("popup still open")
			}
			if _, ok := h.Find(name); !ok {
				t.Fatal("trigger disappeared before its exit transition")
			}
			h.ClickAt(p)
			if open() || h.Focused(name) {
				t.Fatal("exiting entry accepted input")
			}
			h.MustFocus("Before")
			h.Key(0, ui.KeyTab)
			if !h.Focused("After") {
				t.Fatal("exit trapped Tab")
			}
			h.SettleFrames(25)
			if _, ok := h.Find(name); ok || gap() != 8 {
				t.Fatalf("exit left trigger=%v gap=%v", ok, gap())
			}
			h.MoveTo(ui.Point{})
			h.SettleFrames(40)
			h.AssertIdle()
			e.mask.Set(bit)
			h.SettleFrames(3)
			if faded := marker(); faded == opaque {
				t.Fatal("entry did not fade")
			}
			mid := gap()
			if mid <= 8 || mid >= full {
				t.Fatalf("no partial entry: %v / %v", mid, full)
			}
			e.mask.Set(0)
			h.SettleFrames(3)
			back := gap()
			if back <= 8 || back >= mid {
				t.Fatalf("exit jumped: %v -> %v", mid, back)
			}
			e.mask.Set(bit)
			h.SettleFrames(3)
			if gap() <= back || gap() >= full {
				t.Fatalf("re-entry jumped: %v -> %v", back, gap())
			}
			h.SettleFrames(30)
			if gap() != full {
				t.Fatalf("re-entry left gap %v", gap())
			}
			h.AssertIdle()
			p = h.MustFind(name).Center()
			h.Press(p, 0)
			e.mask.Set(0)
			h.Frame()
			e.mask.Set(bit)
			h.Frame()
			h.Release(p)
			if open() {
				t.Fatal("press survived a hidden entry")
			}
			h.SetReduceMotion(true)
			for _, n := range []int{0, bit} {
				e.mask.Set(n)
				h.Frame()
				if n == 0 && gap() != 8 || n != 0 && gap() != full {
					t.Fatalf("reduced motion gap %v", gap())
				}
			}
		})
	}
}

func TestEntryBarReflow(t *testing.T) {
	t.Run("fixed action", func(t *testing.T) { checkEntryBarReflow(t, true) })
	t.Run("entries only", func(t *testing.T) { checkEntryBarReflow(t, false) })
}

func checkEntryBarReflow(t *testing.T, fixedAction bool) {
	e := entries{mask: ui.NewSignal(0)}
	h := testkit.New(t, func() {
		working.Bar(func() working.BarData {
			return working.BarData{Visible: true, Status: "Working", Snapshot: working.MetricsSnapshot{Metrics: []working.Metric{
				{ID: working.MetricIDElapsed, Label: "Elapsed", Value: "12s", Known: true},
				{ID: working.MetricIDTotal, Label: "Total", Value: "24.8k", Known: true},
			}}}
		}, working.BarOptions{Trailing: func() {
			for i := range entryNames {
				e.mount(i)
			}
			if fixedAction {
				button.IconButton("Stop", icons.Square(), button.Style{Size: button.Compact, Variant: button.Quiet})
			}
		}})
	}, testkit.WithSize(720, 200))
	h.SetLocale("en")
	h.SettleFrames(6)
	stop := ui.Rect{X: 720}
	if fixedAction {
		stop = h.MustFind("Stop")
	} else if r := h.MustFind("Details"); r.X+r.W != 710 {
		t.Fatalf("empty bar left space after Details: %v", r)
	}
	base := h.MustFind("24.8k").X
	elapsed := h.MustFind("12s").X
	rng := rand.New(rand.NewPCG(91, 72))
	for range 48 {
		index := rng.IntN(3)
		bit := 1 << index
		mask := e.mask.Peek()
		change := mask&bit != 0 && rng.IntN(2) == 0
		if !change {
			mask ^= bit
		}
		// Collapse clips a full-sized button. Compare the actual pixels of
		// every control to its right, including the stop button.
		fixed := stop.X
		for i, name := range entryNames {
			if 1<<i > bit && mask&(1<<i) != 0 {
				fixed = min(fixed, h.MustFind(name).X)
			}
		}
		pixels := func() []byte {
			img := h.Image()
			var data []byte
			for y := 0; y < 36; y++ {
				data = append(data, img.Pix[img.PixOffset(int(fixed), y):img.PixOffset(720, y)]...)
			}
			return data
		}
		before := pixels()
		if change {
			e.alternate[index].Set(!e.alternate[index].Peek())
		} else {
			e.mask.Set(mask)
		}
		prev := h.MustFind("24.8k").X
		prevEdge := e.slots[index].LayoutBounds().X
		for frame := range 18 {
			h.Frame()
			if fixedAction {
				if r := h.MustFind("Stop"); r.X < stop.X-.001 || r.X > stop.X+.001 || r.Y != stop.Y || r.W != stop.W || r.H != stop.H {
					t.Fatalf("mask %d frame %d stop moved %v -> %v", mask, frame, stop, r)
				}
			}
			x := h.MustFind("24.8k").X
			if delta := h.MustFind("12s").X - elapsed - (x - base); delta < -.001 || delta > .001 {
				t.Fatalf("readouts diverged by %v", delta)
			}
			dx := x - prev
			if mask&bit != 0 {
				dx = -dx
			}
			travel := e.slots[index].Bounds().W + 4
			if !fixedAction && mask&^bit == 0 {
				travel += 15
			}
			if change && dx > .001 || dx < -.001 || dx > travel/2 {
				t.Fatalf("mask %d frame %d readout jumped %v -> %v", mask, frame, prev, x)
			}
			edge := e.slots[index].LayoutBounds().X
			if edge == prevEdge && dx > .001 {
				t.Fatalf("mask %d frame %d readings moved after the entry stopped", mask, frame)
			}
			prev, prevEdge = x, edge
			if !bytes.Equal(before, pixels()) {
				t.Fatalf("mask %d frame %d changed fixed controls", mask, frame)
			}
			right := stop.X
			details := h.MustFind("Details")
			for i := len(entryNames) - 1; i >= 0; i-- {
				r := e.slots[i].Shown()
				r.X += e.slots[i].Bounds().X
				if r.Empty() {
					continue
				}

				if (change || 1<<i != bit) && r.X+r.W > right+.001 || r.X+.001 < details.X+details.W {
					t.Fatalf("overlap at %v", r)
				}
				right = r.X
			}
		}
		// The baseline includes the stop button's 4 DIP gap, even with
		// all entries collapsed. The first slot has no preceding gap.
		want := base
		if !fixedAction && mask != 0 {
			want -= 15 // Divider and its two gaps.
		}
		for i, name := range entryNames {
			if mask&(1<<i) != 0 {
				want -= h.MustFind(name).W
				if i > 0 {
					want -= 4
				}
			}
		}
		if x := h.MustFind("24.8k").X; x < want-.001 || x > want+.001 {
			t.Fatalf("mask %d extra gap, x=%v base=%v", mask, x, base)
		}
	}
	h.AssertIdle()
}

func TestEntryExitContent(t *testing.T) {
	plan := ui.NewSignalFunc([]todo.Item{{ID: "a", Title: "First", Status: todo.Completed}, {ID: "b", Title: "Second"}}, nil)
	status := ui.NewSignal(goal.Blocked)
	jobs := ui.NewSignalFunc([]taskmonitor.Task{
		{ID: "a", Title: "Build", Status: taskmonitor.TaskRunning},
		{ID: "b", Title: "Test", Status: taskmonitor.TaskRunning},
	}, nil)
	var e entries
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Row().Children(func() {
				e.slots[0] = todo.Popover(&e.plan, plan, todo.Options{HideWhenEmpty: true})
			})
			ui.Row().Children(func() {
				e.slots[1] = goal.Popover(&e.target, goal.Options{Status: status.Get})
			})
			ui.Row().Children(func() {
				e.slots[2] = taskmonitor.Popover(&e.tasks, jobs, taskmonitor.Options{HideWhenEmpty: true})
			})
			// Isolate content from the fade. Only compare the unclipped half.
			for _, slot := range e.slots {
				slot.Style(s.Opacity(1))
			}
		})
	}, testkit.WithSize(240, 140))
	h.SettleFrames(16)
	if !h.HasText("1 / 2") || !h.HasText("2") {
		t.Fatalf("missing counts: %q", h.Texts())
	}
	before := h.Image()
	plan.Set(nil)
	status.Set(goal.Inactive)
	jobs.Set(nil)
	h.Frame()
	if !h.HasText("1 / 2") || !h.HasText("2") || h.HasText("—") {
		t.Errorf("counts changed on exit: %q", h.Texts())
	}
	after := h.Image()
	for i, slot := range e.slots {
		r := slot.Bounds()
		r.W /= 2
		if r.Empty() || !testkit.ImagesEqual(testkit.CropRGBA(before, r), testkit.CropRGBA(after, r)) {
			t.Errorf("%s changed on first exit frame", entryNames[i])
		}
	}
}

func TestEntryTeardownDuringFrame(t *testing.T) {
	for i, name := range entryNames {
		for _, when := range []string{"first", "close", "exit"} {
			t.Run(name+"/"+when, func(t *testing.T) {
				e := entries{mask: ui.NewSignal(1 << i)}
				show := ui.NewSignal(when != "close")
				var h *testkit.Harness
				var disposed bool
				h = testkit.New(t, func() {
					// Leave from an earlier hook in the same frame as the entry's.
					ui.AfterFrame(func() {
						if !show.Peek() || when == "exit" && e.mask.Peek() != 0 {
							return
						}
						if when == "close" {
							h.Close()
							return
						}
						show.Set(false)
						ui.Flush()
					})
					ui.Show(show, func() {
						e.mount(i)
						ui.OnCleanup(func() { disposed = true })
					})
				})
				switch when {
				case "close":
					// The tester must exist before the entry's first frame can close it.
					show.Set(true)
					h.Frame()
				case "exit":
					e.mask.Set(0)
					h.Frame()
				}
				if !disposed {
					t.Fatal("entry was not disposed during the frame")
				}
			})
		}
	}
}

func TestEntryLifecycleChurn(t *testing.T) {
	owner := ui.NewSignal(0)
	mask := ui.NewSignal(7)
	var replaceAfterFrame bool
	h := testkit.New(t, func() {
		ui.AfterFrame(func() {
			if replaceAfterFrame {
				replaceAfterFrame = false
				owner.Set(owner.Peek() + 1)
				ui.Flush()
			}
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Before")
			ui.DynamicOn(owner.Get, func(int) {
				e := entries{mask: mask}
				for i := range entryNames {
					e.mount(i)
				}
			})
			ui.Button("After")
		})
	}, testkit.WithSize(480, 100))
	h.SetLocale("en")
	rng := rand.New(rand.NewPCG(8, 35))
	var reduced, hidden bool
	for range 256 {
		switch rng.IntN(6) {
		case 0:
			owner.Set(owner.Peek() + 1)
			replaceAfterFrame = true
		case 1:
			hidden = !hidden
			h.SetWindowHidden(hidden)
		case 2:
			reduced = !reduced
			h.SetReduceMotion(reduced)
		default:
			mask.Set(mask.Peek() ^ (1 << rng.IntN(3)))
		}
		ui.Flush()
		if !hidden && rng.IntN(2) == 0 {
			h.Frame()
		}
	}
	mask.Set(0)
	h.SetWindowHidden(false)
	h.SetReduceMotion(false)
	h.SettleFrames(32)
	for _, name := range entryNames {
		if _, ok := h.Find(name); ok {
			t.Fatalf("retained empty %s", name)
		}
	}
	b := h.MustFind("Before")
	if gap := h.MustFind("After").X - b.X - b.W; gap != 8 {
		t.Fatalf("empty gap %v", gap)
	}
	h.AssertIdle()
}

func TestEntryBarCriticalWidths(t *testing.T) {
	newBar := func(t *testing.T, width float32, initialMask int) (*testkit.Harness, *entries) {
		t.Helper()
		e := &entries{mask: ui.NewSignal(initialMask)}
		h := testkit.New(t, func() {
			working.Bar(func() working.BarData {
				return working.BarData{Visible: true, Status: "Working", Snapshot: working.MetricsSnapshot{Metrics: []working.Metric{
					{ID: working.MetricIDElapsed, Label: "Elapsed", Value: "12s", Known: true},
					{ID: working.MetricIDTotal, Label: "Total", Value: "24.8k", Known: true},
				}}}
			}, working.BarOptions{Trailing: func() {
				for i := range entryNames {
					e.mount(i)
				}
			}})
		}, testkit.WithSize(width, 200))
		h.SetLocale("en")
		h.SettleFrames(20)
		h.AssertIdle()
		return h, e
	}

	t.Run("width320", func(t *testing.T) {
		for i, name := range entryNames {
			t.Run(name, func(t *testing.T) {
				bit := 1 << i
				h, e := newBar(t, 320, bit)
				if _, ok := h.Find("12s"); ok {
					t.Fatalf("expected reading hidden at 320 DIP while %s is shown", name)
				}

				runPhase := func(label string, dir int, frames int, allowInitialMake bool) {
					t.Helper()
					prevDetailsX := h.MustFind("Details").X
					prevRead, hasRead := h.Find("12s")
					flips := 0
					madeFrames := 0
					for frame := range frames {
						before := h.Stats()
						h.Frame()
						deltaMade := h.Stats().Made - before.Made
						detailsX := h.MustFind("Details").X
						if dx := (detailsX - prevDetailsX) * float32(dir); dx < -.001 {
							t.Fatalf("%s frame %d: Details moved backwards %v -> %v", label, frame, prevDetailsX, detailsX)
						}
						prevDetailsX = detailsX

						read, ok := h.Find("12s")
						if ok != hasRead {
							if dir > 0 && !ok {
								t.Fatalf("%s frame %d: reading disappeared while closing entry", label, frame)
							}
							if dir < 0 && ok {
								t.Fatalf("%s frame %d: reading reappeared while opening entry", label, frame)
							}
							flips++
							hasRead = ok
						} else if ok {
							if dx := (read.X - prevRead.X) * float32(dir); dx < -.001 {
								t.Fatalf("%s frame %d: reading moved backwards %v -> %v", label, frame, prevRead.X, read.X)
							}
						}
						if ok {
							prevRead = read
						}
						if deltaMade > 0 && !(allowInitialMake && frame == 0) {
							madeFrames++
							if dir < 0 {
								t.Fatalf("%s frame %d: rebuilt nodes while opening entry (Made+=%d)", label, frame, deltaMade)
							}
							if !ok {
								t.Fatalf("%s frame %d: reading built then immediately torn down (Made+=%d)", label, frame, deltaMade)
							}
						}
					}
					if flips > 1 {
						t.Fatalf("%s: reading toggled %d times", label, flips)
					}
					if madeFrames > 1 {
						t.Fatalf("%s: reading rebuilt across %d frames", label, madeFrames)
					}
				}

				// Full collapse then full expand.
				e.mask.Set(0)
				runPhase("collapse", +1, 20, false)
				if _, ok := h.Find("12s"); !ok {
					t.Fatal("collapse: reading did not appear after entry closed")
				}
				h.AssertIdle()

				e.mask.Set(bit)
				runPhase("expand", -1, 20, true)
				if _, ok := h.Find("12s"); ok {
					t.Fatal("expand: reading still shown after entry opened")
				}
				h.AssertIdle()

				// Mid-transition reversals in both directions.
				for _, step := range []int{2, 3, 4, 5} {
					e.mask.Set(0)
					runPhase("reverse-close-p1", +1, step, false)
					e.mask.Set(bit)
					runPhase("reverse-close-p2", -1, 20, true)
					h.AssertIdle()

					e.mask.Set(0)
					h.SettleFrames(20)
					h.AssertIdle()

					e.mask.Set(bit)
					runPhase("reverse-open-p1", -1, step, true)
					e.mask.Set(0)
					runPhase("reverse-open-p2", +1, 20, false)
					h.AssertIdle()

					e.mask.Set(bit)
					h.SettleFrames(20)
					h.AssertIdle()
				}
			})
		}
	})

	t.Run("width160", func(t *testing.T) {
		for i, name := range entryNames {
			t.Run(name, func(t *testing.T) {
				bit := 1 << i
				h, e := newBar(t, 160, bit)
				isTight := func() bool {
					return h.MustAccessByRole(ui.RoleStatus, "Working").Bounds.X < 20
				}
				if !isTight() {
					t.Fatalf("expected tight mode at 160 DIP while %s is shown", name)
				}

				runPhase := func(label string, wantTightEnd bool, frames int, skipFrame0Restyle bool) {
					t.Helper()
					prevTight := isTight()
					flips := 0
					for frame := range frames {
						before := h.Stats()
						h.Frame()
						deltaRestyled := h.Stats().Restyled - before.Restyled
						nowTight := isTight()
						changed := nowTight != prevTight
						if changed {
							if nowTight != wantTightEnd {
								t.Fatalf("%s frame %d: tight flipped wrong way %v -> %v", label, frame, prevTight, nowTight)
							}
							flips++
							prevTight = nowTight
						}
						if skipFrame0Restyle && frame == 0 {
							continue
						}
						if changed {
							if deltaRestyled > 5 {
								t.Fatalf("%s frame %d: tight bounced within frame (Restyled+=%d)", label, frame, deltaRestyled)
							}
						} else if deltaRestyled > 2 {
							t.Fatalf("%s frame %d: unexpected restyle without tight flip (Restyled+=%d)", label, frame, deltaRestyled)
						}
					}
					if flips > 1 {
						t.Fatalf("%s: tight flipped %d times", label, flips)
					}
					if frames >= 20 && isTight() != wantTightEnd {
						t.Fatalf("%s: tight=%v, want %v", label, isTight(), wantTightEnd)
					}
				}

				e.mask.Set(0)
				runPhase("collapse", false, 20, true)
				h.AssertIdle()

				e.mask.Set(bit)
				runPhase("expand", true, 20, true)
				h.AssertIdle()

				for _, step := range []int{2, 3, 4, 5} {
					e.mask.Set(0)
					runPhase("reverse-close-p1", false, step, true)
					e.mask.Set(bit)
					runPhase("reverse-close-p2", true, 20, true)
					h.AssertIdle()

					e.mask.Set(0)
					h.SettleFrames(20)
					h.AssertIdle()

					e.mask.Set(bit)
					runPhase("reverse-open-p1", true, step, true)
					e.mask.Set(0)
					runPhase("reverse-open-p2", false, 20, true)
					h.AssertIdle()

					e.mask.Set(bit)
					h.SettleFrames(20)
					h.AssertIdle()
				}
			})
		}
	})
}
