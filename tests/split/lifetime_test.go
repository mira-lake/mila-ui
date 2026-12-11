package split_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSplitNativeRailLifetime(t *testing.T) {
	width := ui.NewSignal(float32(480))
	mode := ui.NewSignal(split.SplitBoth)
	h := testkit.New(t, func() {
		size := ui.Current().Size()
		split.SplitLayout(split.Options{
			WidthFunc: func() float32 { return size.Get().Width },
			SideWidth: width,
			Reset:     480,
			ModeFunc:  mode.Get,
		}, func() { ui.Text("main") }, func() { ui.Text("side") }).Key("split").Style(s.Height(s.Fill))
	}, testkit.WithSize(720, 240), testkit.WithMode(theme.AppearanceLight))

	h.Key(0, ui.KeyTab)
	if !h.Focused("Divider") {
		t.Fatal("Tab did not focus the native rail")
	}
	h.Key(0, ui.KeyLeft)
	if width.Peek() != 490 {
		t.Fatalf("left arrow set side width to %v, want 490", width.Peek())
	}
	h.Resize(240, 240)
	h.Frame()
	r, ok := h.Find("Divider")
	if !ok {
		t.Fatal("compressed native rail missing")
	}
	h.Press(ui.Point{X: r.X, Y: 100}, 0)
	if width.Peek() != 490 {
		t.Fatalf("press while compressed overwrote retained width: %v", width.Peek())
	}
	h.MoveTo(ui.Point{X: r.X + 20, Y: 100})
	if width.Peek() != 179 {
		t.Fatalf("drag did not start from the displayed width: %v, want 179", width.Peek())
	}
	h.CancelPress()
	h.MoveTo(ui.Point{X: r.X + 40, Y: 100})
	h.Release(ui.Point{X: r.X + 40, Y: 100})
	if width.Peek() != 490 {
		t.Fatalf("canceled drag did not restore drag-start width: %v, want 490", width.Peek())
	}

	h.Resize(720, 240)
	h.Frame()
	for _, hiddenMode := range []split.SplitMode{split.SplitMain, split.SplitSide} {
		r, ok = h.Find("Divider")
		if !ok {
			t.Fatal("restored native rail missing")
		}
		saved := width.Peek()
		h.Advance(time.Second) // The next press is not a double-click reset.
		h.Press(ui.Point{X: r.X, Y: 100}, 0)
		mode.Set(hiddenMode)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleSplitter, ""); ok || h.Focused("Divider") {
			t.Fatalf("mode %v: hidden rail remained accessible or focused", hiddenMode)
		}
		h.MoveTo(ui.Point{X: r.X - 30, Y: 100})
		h.Release(ui.Point{X: r.X - 30, Y: 100})
		h.Key(0, ui.KeyLeft)
		if width.Peek() != saved {
			t.Fatalf("mode %v: hidden rail continued resizing: %v, want %v", hiddenMode, width.Peek(), saved)
		}
		mode.Set(split.SplitBoth)
		h.Frame()
		h.Key(0, ui.KeyLeft)
		if width.Peek() != saved {
			t.Fatalf("restored rail reused hidden focus: %v, want %v", width.Peek(), saved)
		}
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyLeft)
		if width.Peek() != saved+10 {
			t.Fatalf("restored rail did not accept fresh keyboard focus: %v, want %v", width.Peek(), saved+10)
		}
	}
}

func TestSplitNativeRailFollowsKeyedReorder(t *testing.T) {
	widths := [2]*ui.Signal[float32]{ui.NewSignal(float32(180)), ui.NewSignal(float32(220))}
	order := ui.NewSignalFunc([]int{0, 1}, slices.Equal)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.For(order, func(i int) int { return i }, func(i int) {
				split.SplitLayout(split.Options{
					Width:     720,
					SideWidth: widths[i],
					Reset:     180,
				}, func() { ui.Text("main") }, func() { ui.Text("side") }).Style(s.Height(160))
			})
		})
	}, testkit.WithSize(720, 320), testkit.WithMode(theme.AppearanceLight))

	r, ok := h.Find("Divider")
	if !ok {
		t.Fatal("native rail missing")
	}
	h.Press(ui.Point{X: r.X, Y: 100}, 0)
	order.Set([]int{1, 0})
	h.Frame()
	h.MoveTo(ui.Point{X: r.X + 30, Y: 260})
	h.Release(ui.Point{X: r.X + 30, Y: 260})
	if got := [2]float32{widths[0].Peek(), widths[1].Peek()}; got != [2]float32{150, 220} {
		t.Fatalf("captured rail changed owner after reorder: %v", got)
	}
	h.Key(0, ui.KeyLeft)
	if got := [2]float32{widths[0].Peek(), widths[1].Peek()}; got != [2]float32{160, 220} {
		t.Fatalf("focused rail changed owner after reorder: %v", got)
	}
}

func TestSplitReopenedRailRequiresNewPress(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode split.SplitMode
	}{
		{"main-only", split.SplitMain},
		{"side-only", split.SplitSide},
	} {
		t.Run(tc.name, func(t *testing.T) {
			width := ui.NewSignal(float32(180))
			mode := ui.NewSignal(split.SplitBoth)
			h := testkit.New(t, func() {
				split.SplitLayout(split.Options{
					Width:     720,
					SideWidth: width,
					Reset:     180,
					ModeFunc:  mode.Get,
				}, func() { ui.Text("main") }, func() { ui.Text("side") }).Style(s.Height(s.Fill))
			}, testkit.WithSize(720, 240), testkit.WithMode(theme.AppearanceLight))

			rail, ok := h.Find("Divider")
			if !ok {
				t.Fatal("native rail missing")
			}
			x := rail.X
			h.Press(ui.Point{X: x, Y: 100}, 0)
			h.MoveTo(ui.Point{X: x - 20, Y: 100})
			if width.Peek() != 200 {
				t.Fatalf("visible drag set side width to %v, want 200", width.Peek())
			}
			mode.Set(tc.mode)
			h.Frame()
			if width.Peek() != 180 {
				t.Fatalf("hiding rail mid-drag did not restore drag-start width: %v, want 180", width.Peek())
			}
			h.MoveTo(ui.Point{X: x - 40, Y: 100})
			mode.Set(split.SplitBoth)
			h.Frame()
			h.MoveTo(ui.Point{X: x - 60, Y: 100})
			if width.Peek() != 180 {
				t.Errorf("reopened rail resumed the old drag: width %v, want 180", width.Peek())
			}
			h.Release(ui.Point{X: x - 70, Y: 100})
			h.Key(0, ui.KeyLeft)
			if width.Peek() != 180 || h.Focused("Divider") {
				t.Fatalf("old release or focus affected reopened rail: width=%v, focused=%v", width.Peek(), h.Focused("Divider"))
			}

			rail, ok = h.Find("Divider")
			if !ok {
				t.Fatal("reopened native rail missing")
			}
			h.Press(ui.Point{X: rail.X, Y: 100}, 0)
			h.MoveTo(ui.Point{X: rail.X + 20, Y: 100})
			h.Release(ui.Point{X: rail.X + 20, Y: 100})
			if width.Peek() != 160 || !h.Focused("Divider") {
				t.Fatalf("fresh drag did not resize and focus the reopened rail: width=%v, focused=%v", width.Peek(), h.Focused("Divider"))
			}
		})
	}
}

func TestSplitRetainsPanesAcrossModesAndKeyedReorder(t *testing.T) {
	type layoutItem struct {
		key    string
		width  *ui.Signal[float32]
		mode   *ui.Signal[split.SplitMode]
		draft  [2]*ui.Signal[string]
		mounts [2]int
	}
	layouts := [2]layoutItem{
		{
			key:   "first",
			width: ui.NewSignal(float32(180)),
			mode:  ui.NewSignal(split.SplitBoth),
			draft: [2]*ui.Signal[string]{ui.NewSignal(""), ui.NewSignal("")},
		},
		{
			key:   "second",
			width: ui.NewSignal(float32(220)),
			mode:  ui.NewSignal(split.SplitBoth),
			draft: [2]*ui.Signal[string]{ui.NewSignal(""), ui.NewSignal("")},
		},
	}
	order := ui.NewSignalFunc([]int{0, 1}, slices.Equal)

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.For(order, func(i int) string { return layouts[i].key }, func(i int) {
				d := &layouts[i]
				pane := func(p int) func() {
					return func() {
						d.mounts[p]++
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
							label := d.key + "-main"
							if p == 1 {
								label = d.key + "-side"
							}
							ui.TextInput(d.draft[p]).Label(label).Style(s.Width(s.Fill))
							ui.Button("close-" + label).OnClick(func() {
								if p == 0 {
									d.mode.Set(split.SplitSide)
								} else {
									d.mode.Set(split.SplitMain)
								}
							})
						})
					}
				}
				split.SplitLayout(split.Options{
					WidthFunc: func() float32 { return size.Get().Width },
					SideWidth: d.width,
					Reset:     180,
					ModeFunc:  d.mode.Get,
				}, pane(0), pane(1)).Style(s.Height(160))
			})
		})
	}, testkit.WithSize(720, 320), testkit.WithMode(theme.AppearanceDark))

	for _, label := range []string{"first-main", "first-side", "second-main", "second-side"} {
		h.MustClick(label)
		h.Type(label)
	}
	for p, label := range []string{"first-main", "first-side"} {
		h.MustClick(label)
		modes := [2]split.SplitMode{split.SplitMain, split.SplitSide}
		for i, m := range []split.SplitMode{modes[p], modes[1-p], split.SplitBoth} {
			layouts[0].mode.Set(m)
			h.Frame()
			field, ok := h.AccessNamed(label)
			visible, wantFocus := i != 1, i == 0
			if ok != visible || field.Focused != wantFocus {
				t.Fatalf("%s in mode %v: accessible=%v focused=%v, want %v and %v", label, m, ok, field.Focused, visible, wantFocus)
			}
		}
	}
	h.MustClick("close-first-main")
	if layouts[0].mode.Peek() != split.SplitSide || layouts[1].mode.Peek() != split.SplitBoth {
		t.Fatal("deferred pane action changed the wrong layout")
	}
	for _, m := range []split.SplitMode{split.SplitMain, split.SplitSide, split.SplitBoth} {
		layouts[0].mode.Set(m)
		layouts[1].mode.Set(m)
		cur := order.Peek()
		order.Set([]int{cur[1], cur[0]})
		h.Resize(100, 320)
		h.Frame()
		h.Resize(720, 320)
		h.Frame()
		for i := range layouts {
			if layouts[i].mounts != [2]int{1, 1} {
				t.Fatalf("%s pane remounted in mode %v: mounts=%v", layouts[i].key, m, layouts[i].mounts)
			}
		}
	}
	if layouts[0].width.Peek() != 180 || layouts[1].width.Peek() != 220 {
		t.Fatalf("compression/presentation changed widths: %v, %v", layouts[0].width.Peek(), layouts[1].width.Peek())
	}
	for i := range layouts {
		for p, suffix := range []string{"main", "side"} {
			label := layouts[i].key + "-" + suffix
			if layouts[i].draft[p].Peek() != label {
				t.Fatalf("%s draft changed: %q", label, layouts[i].draft[p].Peek())
			}
			h.MustClick(label)
			h.Key(ui.Ctrl, ui.KeyZ)
			if layouts[i].draft[p].Peek() != "" {
				t.Fatalf("%s lost native undo across hiding/reorder: %q", label, layouts[i].draft[p].Peek())
			}
		}
	}
}

func TestSplitSlotsMountOnceAndSettleWhenIdle(t *testing.T) {
	width := ui.NewSignal(float32(180))
	mode := ui.NewSignal(split.SplitBoth)
	var slots [2]int
	h := testkit.New(t, func() {
		split.SplitLayout(split.Options{
			Width:     720,
			SideWidth: width,
			Reset:     180,
			ModeFunc:  mode.Get,
		}, func() { slots[0]++; ui.Text("main") }, func() { slots[1]++; ui.Text("side") }).Key("split").Style(s.Height(s.Fill))
	}, testkit.WithSize(720, 240), testkit.WithMode(theme.AppearanceLight))

	for _, m := range []split.SplitMode{split.SplitBoth, split.SplitMain, split.SplitSide, split.SplitBoth} {
		mode.Set(m)
		h.Frame()
		if slots != [2]int{1, 1} {
			t.Fatalf("mode %v: slots mounted %v times, want [1 1]", m, slots)
		}
		h.Advance(time.Second)
		if h.FrameRequested() || h.Timers() > 0 {
			t.Fatalf("mode %v: idle pending=%v timers=%d", m, h.FrameRequested(), h.Timers())
		}
	}
}
