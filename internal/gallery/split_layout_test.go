package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/shell"
)

func TestResizableNativeInteraction(t *testing.T) {
	for index, id := range resizableIDs {
		t.Run(id, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			route := fmt.Sprintf("#components/Split-%02d", index+1)
			s.RestoreBrowserLocation(route)
			tt := newGalleryTester(t, s.View, 1440, 1000)
			if got := s.BrowserLocation(); got != route {
				t.Fatalf("unexpected form route %q, want %q", got, route)
			}
			d := &s.Layouts.Splits[index]
			before := d.First.Peek()
			divider, ok := tt.AccessByRole(ui.RoleSplitter, "")
			r := divider.Bounds
			if !ok || divider.Offscreen {
				t.Fatal("visible native divider missing")
			}
			x, y := r.X+r.W/2, r.Y+r.H/2
			dx, dy, back := float32(20), float32(0), ui.KeyLeft
			if index == 1 {
				dx, dy, back = 0, 20, ui.KeyUp
			}
			if index == 5 {
				dx, back = -20, ui.KeyRight
			}
			tt.Press(ui.Point{X: x, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x + dx, Y: y + dy})
			tt.Release(ui.Point{X: x + dx, Y: y + dy})
			if d.First.Peek() <= before {
				t.Fatalf("native pointer did not resize: %v -> %v", before, d.First.Peek())
			}
			dragged := d.First.Peek()
			tt.Key(0, back)
			if d.First.Peek() >= dragged {
				t.Fatalf("native keyboard did not resize: %v -> %v", dragged, d.First.Peek())
			}
			if index == 3 || index == 4 {
				first, second := d.First.Peek(), d.Second.Peek()
				tt.Key(0, ui.KeyTab)
				key := ui.KeyRight
				if index == 4 {
					key = ui.KeyDown
				}
				tt.Key(0, key)
				if d.Second.Peek() <= second || d.First.Peek() != first {
					t.Fatalf("inner divider did not resize independently: first %v -> %v, second %v -> %v", first, d.First.Peek(), second, d.Second.Peek())
				}
			}
			divider, ok = tt.AccessByRole(ui.RoleSplitter, "")
			if !ok {
				t.Fatal("native divider disappeared after resizing")
			}
			wide := divider.Bounds
			saved := d.First.Peek()
			tt.Resize(390, 1000)
			tt.Resize(1440, 1000)
			if d.First.Peek() != saved {
				t.Fatal("container resize overwrote user dimension")
			}
			if divider, ok := tt.AccessByRole(ui.RoleSplitter, ""); !ok || divider.Bounds != wide {
				t.Fatalf("restored divider bounds = %+v, want %+v", divider.Bounds, wide)
			}
		})
	}
}

func TestResizablePreviewFollowsContainer(t *testing.T) {
	for _, index := range []int{2, 5} {
		t.Run(resizableIDs[index], func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(fmt.Sprintf("#components/Split-%02d", index+1))
			tt := newGalleryTester(t, s.View, 390, 1000)
			dividerOffset := func() float32 {
				t.Helper()
				a, ok := tt.AccessByRole(ui.RoleText, "A")
				rail, found := tt.AccessByRole(ui.RoleSplitter, "")
				if !ok || a.Offscreen || !found || rail.Offscreen || rail.Bounds.X <= a.Bounds.X {
					t.Fatalf("missing leading pane or divider: A=%+v divider=%+v", a.Bounds, rail.Bounds)
				}
				return rail.Bounds.X - a.Bounds.X
			}
			narrow := dividerOffset()
			tt.Resize(1440, 1000)
			wide := dividerOffset()
			if wide <= narrow+100 {
				t.Fatalf("divider stayed at the initial width: narrow=%v wide=%v", narrow, wide)
			}
			tt.Resize(390, 1000)
			if got := dividerOffset(); got != narrow {
				t.Fatalf("narrow divider offset = %v, want %v", got, narrow)
			}
			before := s.Layouts.Splits[index].First.Peek()
			rail, _ := tt.AccessByRole(ui.RoleSplitter, "")
			p := ui.Point{X: rail.Bounds.X + rail.Bounds.W/2, Y: rail.Bounds.Y + rail.Bounds.H/2}
			tt.Press(p, 0)
			p.X += 12
			tt.MoveTo(p)
			tt.Release(p)
			if s.Layouts.Splits[index].First.Peek() == before || dividerOffset() <= narrow {
				t.Fatal("could not move the divider after shrinking the preview")
			}
		})
	}
}

func TestResizableThreePaneDragLimit(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Split-04")
	minimum := make(map[string]float32)
	tt := newGalleryTester(t, func() {
		s.View()
		c := ui.Current()
		attr := style.Of(style.Font(ui.Untrack(c.Theme).Font), style.FontSize(13), style.FontWeight(500))
		for _, label := range []string{"A", "B", "C"} {
			minimum[label] = c.ShapeText(label, attr, 0).Width
		}
	}, 1440, 1000)
	outer, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok || outer.Offscreen {
		t.Fatal("missing outer divider")
	}
	p := ui.Point{X: outer.Bounds.X + outer.Bounds.W/2, Y: outer.Bounds.Y + outer.Bounds.H/2}
	tt.Press(p, 0)
	p.X = 1439
	tt.MoveTo(p)
	tt.Release(p)
	var rails []ui.Rect
	for _, item := range tt.AccessAll() {
		if item.Role == ui.RoleSplitter && !item.Offscreen {
			rails = append(rails, item.Bounds)
		}
	}
	c, ok := tt.AccessByRole(ui.RoleText, "C")
	if len(rails) != 2 || !ok || c.Offscreen || c.Bounds.W == 0 || rails[0].X <= outer.Bounds.X || rails[1].X-rails[0].X != 41 || c.Bounds.X <= rails[1].X {
		t.Fatalf("extreme drag hid the inner split: original=%+v dividers=%+v C=%+v", outer.Bounds, rails, c.Bounds)
	}
	for _, label := range []string{"A", "B", "C"} {
		node, ok := tt.AccessByRole(ui.RoleText, label)
		if !ok || node.Offscreen || minimum[label] <= 0 || node.Bounds.W < minimum[label] {
			t.Errorf("pane %s needs %.1f for its label, got %+v", label, minimum[label], node.Bounds)
		}
	}
}

func TestResizableGalleryReopenDuringDrag(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Split-06")
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		s.View()
	}, 1440, 1000)
	d := &s.Layouts.Splits[5]
	divider, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok || divider.Offscreen {
		t.Fatal("visible native divider missing")
	}
	x, y := divider.Bounds.X+.5, divider.Bounds.Y+divider.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x - 20, Y: y})
	if d.First.Peek() != 200 {
		t.Fatalf("visible drag set B width to %v, want 200", d.First.Peek())
	}
	// Model a host presentation change while the pointer is still held.
	d.Mode.Set("only-a")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSplitter, ""); ok {
		t.Fatal("single-pane form exposed the divider")
	}
	if d.First.Peek() != 180 {
		t.Fatalf("hiding divider mid-drag did not restore drag-start width: B width=%v, want 180", d.First.Peek())
	}
	d.Mode.Set("both")
	tt.Frame()
	if divider, ok := tt.AccessByRole(ui.RoleSplitter, ""); !ok || divider.Focused {
		t.Fatalf("reopened divider present=%v, focused=%v", ok, divider.Focused)
	}
	tt.MoveTo(ui.Point{X: x - 40, Y: y})
	tt.Release(ui.Point{X: x - 50, Y: y})
	if d.First.Peek() != 180 {
		t.Fatalf("restored form resumed the old drag: B width=%v, want 180", d.First.Peek())
	}

	// Commit a fresh drag to 200, verify single-pane toggles keep it, then Reset restores 180.
	divider, _ = tt.AccessByRole(ui.RoleSplitter, "")
	x, y = divider.Bounds.X+.5, divider.Bounds.Y+divider.Bounds.H/2
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x - 20, Y: y})
	tt.Release(ui.Point{X: x - 20, Y: y})
	if d.First.Peek() != 200 {
		t.Fatalf("fresh drag did not commit B width 200: got %v", d.First.Peek())
	}

	for _, tc := range []struct {
		key  string
		mode split.SplitMode
	}{
		{"OnlyA", split.Main},
		{"OnlyB", split.Side},
		{"Both", split.Both},
	} {
		mustClick(t, tt, layoutCopy(s.locale, tc.key))
		if _, ok := tt.AccessByRole(ui.RoleSplitter, ""); ok != (tc.mode == split.Both) || d.mode() != tc.mode || d.First.Peek() != 200 {
			t.Fatalf("%s: mode=%v, divider present=%v, saved B width=%v", tc.key, d.mode(), ok, d.First.Peek())
		}
	}
	mustClick(t, tt, layoutCopy(s.locale, "Reset"))
	if d.First.Peek() != 180 || d.mode() != split.Both {
		t.Fatalf("reset left width=%v and mode=%v", d.First.Peek(), d.mode())
	}
	tt.Advance(time.Second)
	before, frames := builds, tt.Stats().Frames
	tt.Advance(2 * time.Second)
	if builds != before || tt.FrameRequested() || tt.Timers() != 0 || tt.Stats().Frames != frames {
		t.Fatalf("settled form rebuilt: %d -> %d, pending=%v", before, builds, tt.FrameRequested())
	}
}

func TestCodeLayoutSwitchesAndNarrowRecovery(t *testing.T) {
	d := new(layoutFamily).ensure().Code

	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		renderWindowShell(shellPlatformWindows, &d)
	}, 1200, 600)
	toolTabs := shellToolLabels("zh-Hans")
	for _, label := range []string{layoutCopy("zh-Hans", "ToggleA"), shellCopy("zh-Hans", "panelRevealTogglePanel"), layoutCopy("zh-Hans", "ToggleCards")} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !d.NavigationClosed.Peek() || !d.ToolClosed.Peek() || !d.CardsClosed.Peek() {
		t.Fatal("layout toggles did not close regions")
	}
	if err := tt.Click(toolTabs[1]); err != nil {
		t.Fatal(err)
	}
	if d.ToolID.Peek() != 1 || d.ToolClosed.Peek() {
		t.Fatal("tool switch did not select and reopen the inspector pane")
	}

	tt.Resize(338, 600)
	tt.Frame()
	if err := tt.Click(layoutCopy("zh-Hans", "ToggleA")); err != nil {
		t.Fatal(err)
	}
	if shell.Pane(d.NarrowPane.Peek()) != shell.PaneNavigation {
		t.Fatal("narrow navigation pane not reachable")
	}
	if err := tt.Click(toolTabs[0]); err != nil {
		t.Fatal(err)
	}
	if shell.Pane(d.NarrowPane.Peek()) != shell.PaneTool {
		t.Fatal("narrow inspector pane not reachable")
	}
	if err := tt.Click(layoutCopy("zh-Hans", "ToggleCards")); err != nil {
		t.Fatal(err)
	}
	if shell.Pane(d.NarrowPane.Peek()) != shell.PaneConversation || !d.CompactCards.Peek() {
		t.Fatal("floating panel control did not reveal its conversation owner")
	}
	if err := tt.Click(layoutCopy("zh-Hans", "ShowB")); err != nil {
		t.Fatal(err)
	}
	if shell.Pane(d.NarrowPane.Peek()) != shell.PaneConversation || d.Navigation.Peek() != 280 || d.Tool.Peek() != 340 {
		t.Fatal("narrow return lost saved widths")
	}
}

func TestLayoutGalleryRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	tt := newGalleryTester(t, s.View, 1440, 900)
	for _, code := range []string{"Split-01", "Split-02", "Split-03", "Split-04", "Split-05", "Split-06", "shell-layout"} {
		s.RestoreBrowserLocation("#components/" + code)
		tt.Frame()
		if e := catalogEntry(s.Code); e.Legacy || e.sections == nil {
			t.Fatalf("route missing structured form: %s", code)
		}
	}
}

func TestResizableUsageTracksPresentation(t *testing.T) {
	s := New()
	defer s.Close()
	for i := range resizableIDs {
		codeID := fmt.Sprintf("Split-%02d", i+1)
		want := compiledExample(codeID)
		d := &s.Layouts.ensure().Splits[i]
		for _, mode := range []string{"both", "only-a", "only-b"} {
			d.Mode.Set(mode)
			d.First.Set(d.First.Peek() + 10)
			detail := s.resizableSections(i)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (mode=%s): expected static compiled example, dynamic=%v", codeID, mode, detail.BuildCode != nil)
			}
		}
	}
	for platform, codeID := range map[shellPlatform]string{
		shellPlatformWindows: "ShellLayout-01",
		shellPlatformMac:     "ShellLayout-02",
		shellPlatformWeb:     "ShellLayout-03",
	} {
		detail := s.codeLayoutSections(platform)
		if detail.BuildCode != nil || detail.resolveCode() != compiledExample(codeID) {
			t.Fatalf("%s expected static compiled example, dynamic=%v", codeID, detail.BuildCode != nil)
		}
	}
}

func BenchmarkShellLayoutSoftware(b *testing.B) {
	d := new(layoutFamily).ensure().Code
	tt := newGalleryTester(b, func() { c := ui.Current(); c.SetTheme(theme.Theme(false)); renderWindowShell(shellPlatformWindows, &d) }, 1400, 600)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func TestResizableUnmountDuringDrag(t *testing.T) {
	d := newResizableDemo(5)
	visible := ui.NewSignal(true)
	tt := newGalleryTester(t, func() { ui.Show(visible, func() { renderResizable(5, &d, func() float32 { return 720 }) }) }, 720, 300)
	rail, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok {
		t.Fatal("missing divider")
	}
	p := ui.Point{X: rail.Bounds.X + rail.Bounds.W/2, Y: 150}
	tt.Press(p, 0)
	p.X -= 20
	tt.MoveTo(p)
	if d.First.Peek() != 200 {
		t.Fatalf("dragged width = %v", d.First.Peek())
	}
	visible.Set(false)
	tt.Frame()
	if d.First.Peek() != 180 || tt.Timers() != 0 {
		t.Fatalf("unmounted with width=%v timers=%d", d.First.Peek(), tt.Timers())
	}
	visible.Set(true)
	tt.Frame()
	p.X -= 40
	tt.MoveTo(p)
	tt.Release(p)
	if d.First.Peek() != 180 {
		t.Fatal("restored divider resumed a canceled drag")
	}
}

func TestResizableReadoutsTrackLiveGeometry(t *testing.T) {
	t.Run("horizontal-width", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Split-01")
		tt := newGalleryTester(t, s.View, 1440, 1000)

		aNode, okA := tt.AccessByRole(ui.RoleText, "A")
		wNode, okW := tt.AccessByRole(ui.RoleText, "180 DIP")
		if !okA || !okW || aNode.Offscreen || wNode.Offscreen {
			t.Fatalf("missing initial width readout beside A: A=%+v width=%+v", aNode, wNode)
		}
		if wNode.Bounds.X < aNode.Bounds.X+aNode.Bounds.W || wNode.Bounds.Y-aNode.Bounds.Y < -4 || wNode.Bounds.Y-aNode.Bounds.Y > 4 {
			t.Fatalf("width readout not aligned beside A: A=%+v width=%+v", aNode.Bounds, wNode.Bounds)
		}

		divider, ok := tt.AccessByRole(ui.RoleSplitter, "")
		if !ok || divider.Offscreen {
			t.Fatal("missing horizontal divider")
		}
		x, y := divider.Bounds.X+divider.Bounds.W/2, divider.Bounds.Y+divider.Bounds.H/2
		tt.Press(ui.Point{X: x, Y: y}, 0)
		tt.MoveTo(ui.Point{X: x + 40, Y: y})
		tt.Release(ui.Point{X: x + 40, Y: y})
		if !tt.HasText("220 DIP") {
			t.Fatalf("width readout did not track drag to 220 DIP: texts=%v", tt.Texts())
		}
		tt.Key(0, ui.KeyLeft)
		if !tt.HasText("210 DIP") {
			t.Fatalf("width readout did not track keyboard step to 210 DIP: texts=%v", tt.Texts())
		}
		mustClick(t, tt, layoutCopy(s.locale, "Reset"))
		if !tt.HasText("180 DIP") {
			t.Fatalf("width readout did not reset to 180 DIP: texts=%v", tt.Texts())
		}
		s.Layouts.Splits[0].First.Set(40)
		tt.Frame()
		readout, shown := tt.AccessByRole(ui.RoleText, "40 DIP")
		full, found := tt.Find("40 DIP")
		rail, present := tt.AccessByRole(ui.RoleSplitter, "")
		if !shown || !found || !present || full.Empty() || full.W != readout.Bounds.W || full.Y+full.H > rail.Bounds.Y {
			t.Fatalf("minimum-width reading was clipped: %v %v rail=%v", full, readout, rail)
		}
	})

	t.Run("proportional-percent", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Split-03")
		tt := newGalleryTester(t, s.View, 1440, 1000)

		for _, tc := range []struct {
			pane, want string
		}{
			{"A", "40%"},
			{"B", "60%"},
		} {
			paneNode, okP := tt.AccessByRole(ui.RoleText, tc.pane)
			pctNode, okPct := tt.AccessByRole(ui.RoleText, tc.want)
			if !okP || !okPct || paneNode.Offscreen || pctNode.Offscreen {
				t.Fatalf("missing initial percent %q beside %s: pane=%+v pct=%+v", tc.want, tc.pane, paneNode, pctNode)
			}
			if pctNode.Bounds.X < paneNode.Bounds.X+paneNode.Bounds.W {
				t.Fatalf("percent %q should sit right of %s: pane=%+v pct=%+v", tc.want, tc.pane, paneNode.Bounds, pctNode.Bounds)
			}
		}

		divider, ok := tt.AccessByRole(ui.RoleSplitter, "")
		if !ok || divider.Offscreen {
			t.Fatal("missing proportional divider")
		}
		x, y := divider.Bounds.X+divider.Bounds.W/2, divider.Bounds.Y+divider.Bounds.H/2
		tt.Press(ui.Point{X: x, Y: y}, 0)
		tt.MoveTo(ui.Point{X: x + 80, Y: y})
		tt.Release(ui.Point{X: x + 80, Y: y})
		wantA := splitShownPercent(s.Layouts.Splits[2].First.Peek(), 0)
		if wantA <= 40 || !tt.HasText(fmt.Sprintf("%d%%", wantA)) || !tt.HasText(fmt.Sprintf("%d%%", 100-wantA)) {
			t.Fatalf("percent readouts did not update consistently after drag (A=%d%%): texts=%v", wantA, tt.Texts())
		}
		mustClick(t, tt, layoutCopy(s.locale, "Reset"))
		if !tt.HasText("40%") || !tt.HasText("60%") {
			t.Fatalf("percent readouts did not reset to 40%%/60%%: texts=%v", tt.Texts())
		}
	})
}

func TestResizableRestoreDetailFirstFrame(t *testing.T) {
	width := ui.NewSignal[float32](180)
	tt := newGalleryTester(t, func() {
		ui.DynamicOn(width.Get, func(w float32) {
			ui.Column().Style(style.Width(w), style.Height(style.Fill)).Children(renderRestoreDetailPane)
		})
	}, 360, 300)
	for _, w := range []float32{180, 72, 40} {
		if width.Peek() != w {
			width.Set(w)
			tt.Frame()
		}
		first, ok := tt.Find("B")
		tt.Frame()
		next, _ := tt.Find("B")
		if !ok || first.X != min(theme.SpaceControl, w/8) || first != next {
			t.Errorf("width %v: first frame %+v, next %+v", w, first, next)
		}
	}
	tt.SetLocale("en")
	heading := galleryText("en", "drawerSection")
	title, ok := tt.Find(heading)
	if !ok || title.W < 30 {
		t.Fatalf("narrow detail heading = %+v", title)
	}
	tt.MoveTo(title.Center())
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, heading); !ok {
		t.Fatal("narrow detail heading did not expose its full name")
	}
}

func TestResizableRestoreShowsDistinctContentAndWrapping(t *testing.T) {
	for _, tc := range []struct {
		name   string
		locale string
		mode   theme.AppearanceMode
	}{
		{"light-en", "en", theme.AppearanceLight},
		{"dark-zh", "zh-Hans", theme.AppearanceDark},
		{"black-en", "en", theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.locale = tc.locale
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}))
			s.RestoreBrowserLocation("#components/Split-06")
			tt := newGalleryTester(t, s.View, 1440, 1000)
			tt.SetLocale(tc.locale)
			tt.Frame()

			listItem := flatCardCopy(tc.locale, "Checklist")
			detailText := galleryText(tc.locale, "drawerParagraph")
			saved := s.Layouts.Splits[5].First
			if !tt.HasText(listItem) || !tt.HasText(detailText) || saved.Peek() != 180 {
				t.Fatalf("missing initial list/detail or side width: saved=%v texts=%v", saved.Peek(), tt.Texts())
			}
			initialPara, ok := tt.Find(detailText)
			if !ok || initialPara.W <= 0 || initialPara.H <= 0 {
				t.Fatalf("missing wrapping detail paragraph bounds: %+v", initialPara)
			}
			heading := galleryText(tc.locale, "drawerSection")
			initialTitle, ok := tt.Find(heading)
			if !ok || initialTitle.Y+initialTitle.H > initialPara.Y {
				t.Fatalf("detail title=%+v paragraph=%+v", initialTitle, initialPara)
			}

			// Widen pane B by dragging the divider left, reducing the paragraph's wrapped height.
			divider, ok := tt.AccessByRole(ui.RoleSplitter, "")
			if !ok || divider.Offscreen {
				t.Fatal("missing restore split divider")
			}
			x, y := divider.Bounds.X+divider.Bounds.W/2, divider.Bounds.Y+divider.Bounds.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x - 140, Y: y})
			tt.Release(ui.Point{X: x - 140, Y: y})
			tt.Frame()
			widenedPara, ok := tt.Find(detailText)
			if wideTitle, found := tt.Find(heading); !found || tc.locale == "en" && initialTitle.H <= wideTitle.H {
				t.Fatalf("detail title did not reflow: initial=%+v widened=%+v", initialTitle, wideTitle)
			}
			if !ok || widenedPara.W-initialPara.W != 140 || widenedPara.H >= initialPara.H || saved.Peek() != 320 {
				t.Fatalf("widening pane B did not reflow detail paragraph or update width: initial=%+v widened=%+v", initialPara, widenedPara)
			}

			// Single-pane A shows list items only; single-pane B shows full-width detail only.
			mustClick(t, tt, layoutCopy(tc.locale, "OnlyA"))
			if _, ok := tt.Find(listItem); !ok {
				t.Fatal("Pane A only hid document list")
			}
			if p, ok := tt.AccessByRole(ui.RoleText, detailText); ok && !p.Offscreen {
				t.Fatalf("Pane A only kept detail paragraph visible: %+v", p)
			}

			mustClick(t, tt, layoutCopy(tc.locale, "OnlyB"))
			tt.Frame()
			fullPara, ok := tt.Find(detailText)
			if !ok || fullPara.W <= widenedPara.W+100 {
				t.Fatalf("Pane B only did not expand detail paragraph across full width: widened=%+v full=%+v", widenedPara, fullPara)
			}
			if item, ok := tt.AccessByRole(ui.RoleText, listItem); ok && !item.Offscreen {
				t.Fatalf("Pane B only kept list item visible: %+v", item)
			}

			// Compare the actual paragraph geometry separately from the saved divider position.
			mustClick(t, tt, layoutCopy(tc.locale, "Both"))
			tt.Frame()
			restoredPara, ok := tt.Find(detailText)
			if !ok || restoredPara.W != widenedPara.W || restoredPara.H != widenedPara.H || saved.Peek() != 320 {
				t.Fatalf("restoring both panes did not preserve detail wrapping/width: widened=%+v restored=%+v", widenedPara, restoredPara)
			}
		})
	}
}

func TestResizable01KeyboardFocusRingSymmetricAcrossBothPanes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}))
	s.RestoreBrowserLocation("#components/Split-01")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	for range 60 {
		if div, ok := tt.AccessByRole(ui.RoleSplitter, ""); ok && div.Focused {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	div, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok || !div.Focused {
		t.Fatalf("could not focus Split-01 splitter via Tab: %+v", div)
	}

	img := tt.Image()
	midY := int(div.Bounds.Y + div.Bounds.H/2)
	hasBlue := func(x0, x1 int) bool {
		for x := x0; x <= x1; x++ {
			p := img.RGBAAt(x, midY)
			if int(p.B)-int(p.R) > 20 {
				return true
			}
		}
		return false
	}
	// The ring surrounds the visible line, independently of the hit width.
	center := int(div.Bounds.Center().X)
	leftOK := hasBlue(center-8, center-4)
	rightOK := hasBlue(center+4, center+8)
	if !leftOK || !rightOK {
		t.Fatalf("Split-01 keyboard focus ring clipped on one side at y=%d (divider=%+v): left=%t right=%t",
			midY, div.Bounds, leftOK, rightOK)
	}
}

func TestResizableModuleDividerRetainsKeyboardControl(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/resizable")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	for range 12 {
		tt.Scroll(ui.Point{X: 750, Y: 700}, 0, 400)
	}
	d := s.Layouts.ModuleSplits[5]
	if d == nil {
		t.Fatal("missing last split")
	}
	var rail ui.AccessInfo
	for _, el := range tt.AccessAll() {
		if el.Role == ui.RoleSplitter && !el.Offscreen {
			rail = el
		}
	}
	if rail.Bounds.Empty() {
		t.Fatal("missing last divider")
	}
	tt.ClickAt(rail.Bounds.Center())
	for range 24 {
		tt.Key(0, ui.KeyRight)
	}
	limit := d.First.Peek()
	tt.Key(0, ui.KeyLeft)
	if d.First.Peek() <= limit {
		t.Fatalf("divider stopped responding at %v, initial bounds %v", limit, rail.Bounds)
	}
}

func TestShellCompactNavigationToggleReturnsToConversation(t *testing.T) {
	d := newCodeLayoutDemo()
	tt := newGalleryTester(t, func() { renderWindowShell(shellPlatformWindows, &d) }, 338, 600)
	for range 2 {
		mustClick(t, tt, layoutCopy("zh-Hans", "ToggleA"))
	}
	if shell.Pane(d.NarrowPane.Peek()) != shell.PaneConversation {
		t.Fatal("second toggle left navigation open")
	}
}

func TestShellInspectorToggleKeepsKeyboardRing(t *testing.T) {
	d := newCodeLayoutDemo()
	tt := newGalleryTester(t, func() { ui.Current().SetTheme(theme.Theme(false)); renderWindowShell(shellPlatformWindows, &d) }, 1200, 600)
	label := shellCopy("zh-Hans", "panelRevealTogglePanel")
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		el, ok := tt.AccessByRole(ui.RoleButton, label)
		r := el.Bounds
		if !ok || !el.Focused {
			t.Fatal("missing focused toggle")
		}
		img := tt.Image()
		for x := int(r.X) - 5; x < int(r.X)+2; x++ {
			p := img.RGBAAt(x, int(r.Y+r.H/2))
			if int(p.B)-int(p.R) > 30 {
				return
			}
		}
		t.Fatalf("no focus ring around %v", r)
	}
	check()
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	check()
}

func TestSplitNestedHandle(t *testing.T) {
	for _, tc := range []struct {
		dx, dy float32
		cursor style.CursorShape
	}{
		{-3.5, -6, style.CursorResizeEW}, {3.5, -6, style.CursorResizeEW},
		{6, -3.5, style.CursorResizeNS}, {6, 3.5, style.CursorResizeNS},
		// At the junction the nested handle starts just beyond the vertical line.
		{0, 0, style.CursorResizeEW}, {3.5, 0, style.CursorResizeNS},
	} {
		t.Run(fmt.Sprintf("%g/%g", tc.dx, tc.dy), func(t *testing.T) {
			d := newResizableDemo(4)
			tt := newGalleryTester(t, func() { renderResizable(4, &d, func() float32 { return 720 }) }, 720, 300)
			width, height := d.First.Peek(), d.Second.Peek()
			p := ui.Point{X: width + 0.5 + tc.dx, Y: height + 0.5 + tc.dy}
			tt.MoveTo(p)
			if tt.Cursor() != tc.cursor {
				t.Fatalf("cursor %v want %v at %+v", tt.Cursor(), tc.cursor, p)
			}
			tt.Press(p, 0)
			p.X += 20
			p.Y += 20
			tt.MoveTo(p)
			tt.Release(p)
			if tc.cursor == style.CursorResizeEW {
				width += 20
			} else {
				height += 20
			}
			if d.First.Peek() != width || d.Second.Peek() != height {
				t.Fatalf("drag resized to (%g,%g), want (%g,%g)", d.First.Peek(), d.Second.Peek(), width, height)
			}
		})
	}
}
