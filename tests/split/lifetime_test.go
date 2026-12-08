package split_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSplitNativeRailLifetime(t *testing.T) {
	width := float32(480)
	mode := split.SplitBoth
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		w, _ := c.Size()
		c.Key("split")
		split.SplitLayout(c, split.Options{
			Width: w, SideWidth: &width, Reset: 480, Mode: mode,
		}, func() { ui.Text(c, "main") }, func() { ui.Text(c, "side") }).FillHeight()
	}, 720, 240)

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Divider") {
		t.Fatal("Tab did not focus the native rail")
	}
	tt.Key(0, ui.KeyLeft)
	if width != 490 {
		t.Fatalf("left arrow set side width to %v, want 490", width)
	}
	tt.SetSize(240, 240)
	r, ok := tt.Find("Divider")
	if !ok {
		t.Fatal("compressed native rail missing")
	}
	tt.Press(r.X, 100)
	if width != 490 {
		t.Fatalf("press while compressed overwrote retained width: %v", width)
	}
	tt.Move(r.X+20, 100)
	if width != 179 {
		t.Fatalf("drag did not start from the displayed width: %v, want 179", width)
	}
	tt.CancelPress()
	tt.Move(r.X+40, 100)
	tt.Release(r.X+40, 100)
	if width != 490 {
		t.Fatalf("canceled drag did not restore drag-start width: %v, want 490", width)
	}

	tt.SetSize(720, 240)
	for _, hiddenMode := range []split.SplitMode{split.SplitMain, split.SplitSide} {
		r, ok = tt.Find("Divider")
		if !ok {
			t.Fatal("restored native rail missing")
		}
		saved := width
		tt.Advance(time.Second) // The next press is not a double-click reset.
		tt.Press(r.X, 100)
		mode = hiddenMode
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleSplitter, ""); ok || tt.Focused("Divider") {
			t.Fatalf("mode %v: hidden rail remained accessible or focused", mode)
		}
		tt.Move(r.X-30, 100)
		tt.Release(r.X-30, 100)
		tt.Key(0, ui.KeyLeft)
		if width != saved {
			t.Fatalf("mode %v: hidden rail continued resizing: %v, want %v", mode, width, saved)
		}
		mode = split.SplitBoth
		tt.Frame()
		tt.Key(0, ui.KeyLeft)
		if width != saved {
			t.Fatalf("restored rail reused hidden focus: %v, want %v", width, saved)
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyLeft)
		if width != saved+10 {
			t.Fatalf("restored rail did not accept fresh keyboard focus: %v, want %v", width, saved+10)
		}
	}
}

func TestSplitNativeRailFollowsKeyedReorder(t *testing.T) {
	widths := [2]float32{180, 220}
	order := [2]int{0, 1}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Children(func() {
			for _, i := range order {
				c.Key(i)
				split.SplitLayout(c, split.Options{
					Width: 720, SideWidth: &widths[i], Reset: 180,
				}, func() { ui.Text(c, "main") }, func() { ui.Text(c, "side") }).Height(160)
			}
		})
	}, 720, 320)
	r, ok := tt.Find("Divider")
	if !ok {
		t.Fatal("native rail missing")
	}
	tt.Press(r.X, 100)
	order = [2]int{1, 0}
	tt.Frame()
	tt.Move(r.X+30, 260)
	tt.Release(r.X+30, 260)
	if widths != [2]float32{150, 220} {
		t.Fatalf("captured rail changed owner after reorder: %v", widths)
	}
	tt.Key(0, ui.KeyLeft)
	if widths != [2]float32{160, 220} {
		t.Fatalf("focused rail changed owner after reorder: %v", widths)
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
			width := float32(180)
			mode := split.SplitBoth
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				split.SplitLayout(c, split.Options{
					Width: 720, SideWidth: &width, Reset: 180, Mode: mode,
				}, func() { ui.Text(c, "main") }, func() { ui.Text(c, "side") }).FillHeight()
			}, 720, 240)
			rail, ok := tt.Find("Divider")
			if !ok {
				t.Fatal("native rail missing")
			}
			x := rail.X
			tt.Press(x, 100)
			tt.Move(x-20, 100)
			if width != 200 {
				t.Fatalf("visible drag set side width to %v, want 200", width)
			}
			mode = tc.mode
			tt.Frame()
			if width != 180 {
				t.Fatalf("hiding rail mid-drag did not restore drag-start width: %v, want 180", width)
			}
			tt.Move(x-40, 100)
			mode = split.SplitBoth
			tt.Frame()
			tt.Move(x-60, 100)
			if width != 180 {
				t.Errorf("reopened rail resumed the old drag: width %v, want 180", width)
			}
			tt.Release(x-70, 100)
			tt.Key(0, ui.KeyLeft)
			if width != 180 || tt.Focused("Divider") {
				t.Fatalf("old release or focus affected reopened rail: width=%v, focused=%v", width, tt.Focused("Divider"))
			}

			rail, ok = tt.Find("Divider")
			if !ok {
				t.Fatal("reopened native rail missing")
			}
			tt.Press(rail.X, 100)
			tt.Move(rail.X+20, 100)
			tt.Release(rail.X+20, 100)
			if width != 160 || !tt.Focused("Divider") {
				t.Fatalf("fresh drag did not resize and focus the reopened rail: width=%v, focused=%v", width, tt.Focused("Divider"))
			}
		})
	}
}

func TestSplitRetainsPanesAcrossModesAndKeyedReorder(t *testing.T) {
	type layout struct {
		key        string
		width      float32
		mode       split.SplitMode
		draft      [2]string
		identities [2]*int
	}
	layouts := [2]layout{{key: "first", width: 180}, {key: "second", width: 220}}
	order := [2]int{0, 1}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		w, _ := c.Size()
		ui.Column(c).Fill().Children(func() {
			for _, i := range order {
				d := &layouts[i]
				pane := func(p int) func() {
					return func() {
						e := ui.Column(c).Fill()
						d.identities[p] = ui.Local(e, "identity", func() int { return p })
						e.Children(func() {
							label := d.key + "-main"
							if p == 1 {
								label = d.key + "-side"
							}
							ui.TextInput(c, &d.draft[p]).Label(label).FillWidth()
							ui.Button(c, "close-"+label).OnClick(func() {
								if p == 0 {
									d.mode = split.SplitSide
								} else {
									d.mode = split.SplitMain
								}
							})
						})
					}
				}
				c.Key(d.key)
				split.SplitLayout(c, split.Options{
					Width: w, SideWidth: &d.width, Reset: 180, Mode: d.mode,
				}, pane(0), pane(1)).Height(160)
			}
		})
	}, 720, 320)
	original := [2][2]*int{layouts[0].identities, layouts[1].identities}
	for _, label := range []string{"first-main", "first-side", "second-main", "second-side"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Type(label)
	}
	for p, label := range []string{"first-main", "first-side"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		modes := [2]split.SplitMode{split.SplitMain, split.SplitSide}
		for i, mode := range []split.SplitMode{modes[p], modes[1-p], split.SplitBoth} {
			layouts[0].mode = mode
			tt.Frame()
			field, ok := tt.Access(label)
			visible, wantFocus := i != 1, i == 0
			if ok != visible || field.Focused != wantFocus {
				t.Fatalf("%s in mode %v: accessible=%v focused=%v, want %v and %v", label, mode, ok, field.Focused, visible, wantFocus)
			}
		}
	}
	if err := tt.Click("close-first-main"); err != nil {
		t.Fatal(err)
	}
	if layouts[0].mode != split.SplitSide || layouts[1].mode != split.SplitBoth {
		t.Fatal("deferred pane action changed the wrong layout")
	}
	for _, mode := range []split.SplitMode{split.SplitMain, split.SplitSide, split.SplitBoth} {
		layouts[0].mode, layouts[1].mode = mode, mode
		order[0], order[1] = order[1], order[0]
		tt.SetSize(100, 320)
		tt.Frame()
		tt.SetSize(720, 320)
		for i := range layouts {
			if layouts[i].identities != original[i] {
				t.Fatalf("%s pane state replaced in mode %v", layouts[i].key, mode)
			}
		}
	}
	if layouts[0].width != 180 || layouts[1].width != 220 {
		t.Fatalf("compression/presentation changed widths: %v, %v", layouts[0].width, layouts[1].width)
	}
	for i := range layouts {
		for p, suffix := range []string{"main", "side"} {
			label := layouts[i].key + "-" + suffix
			if layouts[i].draft[p] != label {
				t.Fatalf("%s draft changed: %q", label, layouts[i].draft[p])
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if layouts[i].draft[p] != "" {
				t.Fatalf("%s lost native undo across hiding/reorder: %q", label, layouts[i].draft[p])
			}
		}
	}
}

func TestSplitSlotsBuildWhileHiddenAndSettleWhenIdle(t *testing.T) {
	width := float32(180)
	mode := split.SplitBoth
	builds := 0
	var slots [2]int
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		c.Key("split")
		split.SplitLayout(c, split.Options{
			Width: 720, SideWidth: &width, Reset: 180, Mode: mode,
		}, func() { slots[0]++; ui.Text(c, "main") }, func() { slots[1]++; ui.Text(c, "side") }).FillHeight()
	}, 720, 240)
	for _, m := range []split.SplitMode{split.SplitBoth, split.SplitMain, split.SplitSide, split.SplitBoth} {
		mode = m
		tt.Frame()
		if slots != [2]int{builds, builds} {
			t.Fatalf("mode %v: slots built %v times across %d builds", mode, slots, builds)
		}
		tt.Advance(time.Second)
		before := builds
		tt.Advance(2 * time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("mode %v: idle builds %d -> %d, pending=%v", mode, before, builds, tt.FramePending())
		}
	}
}
