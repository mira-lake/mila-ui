package gallery

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActionClusterGalleryFormsRenderAndInteract(t *testing.T) {
	for i := range actionClusterIDs {
		state := New()
		t.Cleanup(state.Close)
		state.ComponentsOnly = true
		state.Code = fmt.Sprintf("ActionCluster-%02d", i+1)
		state.ActionClusters.ensure().Forms[i].ReduceMotion.Set(true)

		tt := newGalleryTester(t, func() {
			state.View()
		}, 960, 720)

		if len(tt.Texts()) == 0 {
			t.Fatalf("ActionCluster form %d rendered no text", i)
		}
	}
}

func TestActionClusterUsageSourceParityAndCaching(t *testing.T) {
	s := New()
	defer s.Close()
	for i, code := range []string{"ActionCluster-01", "ActionCluster-02", "ActionCluster-03"} {
		want := compiledExample(code)
		d := &s.ActionClusters.ensure().Forms[i]
		for _, lang := range []string{"zh-Hans", "en"} {
			s.locale = lang
			d.HoverOpen.Set(lang == "en")
			d.ReduceMotion.Set(lang == "en")
			detail := s.actionClusterSections(i)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s drifted (lang=%s dynamic=%v):\ngot:\n%s\nwant:\n%s", code, lang, detail.BuildCode != nil, detail.resolveCode(), want)
			}
		}
	}

	cornerSrc := compiledExample("ActionCluster-02")
	if !strings.Contains(cornerSrc, `ID: "note", Label: "Quick note", Icon: icons.StickyNote(), Shortcut: "1", Active: model.NoteVisible.Get()`) {
		t.Fatalf("ActionCluster-02 missing Active binding on note item:\n%s", cornerSrc)
	}
	if !strings.Contains(cornerSrc, `ID: "term", Label: "Open terminal", Icon: icons.Terminal(), Shortcut: "2", Active: model.TermVisible.Get()`) {
		t.Fatalf("ActionCluster-02 missing Active binding on term item:\n%s", cornerSrc)
	}
	if strings.Contains(cornerSrc, `ID: "task", Label: "New task", Icon: icons.ListPlus(), Shortcut: "3", Active:`) {
		t.Fatalf("ActionCluster-02 should not add Active binding to one-shot task item:\n%s", cornerSrc)
	}

	railSrc := compiledExample("ActionCluster-03")
	for _, want := range []string{
		`actioncluster.Cluster(model.HeaderOpen,`,
		`actioncluster.LayoutLineDown`,
		`toggleSessionTool`,
		`actioncluster.Cluster(model.BotOpen,`,
		`actioncluster.LayoutLineUp`,
		`Status: botStatus(`,
		`Pulse: model.BotBuildOn.Get()`,
		`toggleGuardBot`,
	} {
		if !strings.Contains(railSrc, want) {
			t.Fatalf("ActionCluster-03 snippet missing %q:\n%s", want, railSrc)
		}
	}
}

func TestActionClusterCopiedUsage(t *testing.T) {
	railTest := func(name, source string, active bool) string {
		return `
	t.Run("` + name + `", func(t *testing.T) {
		model := struct {
			HeaderOpen, Compact, Refresh, KeepAlive *ui.Signal[bool]
			BotOpen, BotBuildOn, BotTestOn, BotAlertOn *ui.Signal[bool]
		}{
			HeaderOpen: ui.NewSignal(false), Compact: ui.NewSignal(` + strconv.FormatBool(active) + `),
			Refresh: ui.NewSignal(false), KeepAlive: ui.NewSignal(false),
			BotOpen: ui.NewSignal(false), BotBuildOn: ui.NewSignal(` + strconv.FormatBool(active) + `),
			BotTestOn: ui.NewSignal(false), BotAlertOn: ui.NewSignal(false),
		}
		toggleSessionTool := func(string) {}
		toggleGuardBot := func(string) {}
		tt := ui.NewTester(func() {
` + source + `
		}, 640, 360)
		defer tt.Close()
		tt.Frame()
		_, session := tt.AccessNamed("Session tools")
		_, bots := tt.AccessNamed("Guard bots")
		if !session || !bots {
			t.Fatal("copied rail triggers missing")
		}
	})
`
	}
	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/actioncluster"
)
func TestCopiedActionClusterUsage(t *testing.T) {
	t.Run("corner", func(t *testing.T) {
		model := struct {
			Open, NoteVisible, TermVisible *ui.Signal[bool]
		}{
			Open: ui.NewSignal(false), NoteVisible: ui.NewSignal(false), TermVisible: ui.NewSignal(false),
		}
		handleQuickTool := func(id string) {
			switch id {
			case "note":
				model.NoteVisible.Set(!model.NoteVisible.Peek())
			case "term":
				model.TermVisible.Set(!model.TermVisible.Peek())
			}
		}
		tt := ui.NewTester(func() {
` + compiledExample("ActionCluster-02") + `
		}, 480, 320)
		defer tt.Close()
		tt.Frame()
		if err := tt.Click("Quick tools"); err != nil { t.Fatal(err) }
		tt.Key(0, ui.Key1)
		if !model.NoteVisible.Peek() { t.Fatal("copied shortcut did not activate note") }
	})
` + railTest("rail", compiledExample("ActionCluster-03"), true) + "}\n"
	testCopiedUsage(t, source, "TestCopiedActionClusterUsage")
}

func TestActionClusterFanSettingsWrapByGroup(t *testing.T) {
	s := New()
	defer s.Close()
	tt := newGalleryTester(t, s.actionClusterSections(0).Stages[0].Settings, 1100, 180)
	tt.SetLocale("en")
	for _, width := range []float32{1100, 700} {
		tt.Resize(width, 180)
		tt.Frame()
		row := func(key string) float32 {
			t.Helper()
			a, ok := tt.AccessNamed(actionClusterCopy("en", key))
			if !ok || a.Offscreen || a.Bounds.X+a.Bounds.W > width {
				t.Fatalf("%s outside settings at width %v: %+v", key, width, a)
			}
			return a.Bounds.Center().Y
		}
		layout, checks := row("LayoutLabel"), row("OptShortcuts")
		if layout != row("SizeLabel") || checks != row("OptHover") || checks != row("OptReduceMotion") ||
			(width == 1100 && layout != checks) || (width == 700 && layout >= checks) {
			t.Fatalf("misaligned settings at width %v: layout=%v checks=%v", width, layout, checks)
		}
	}
}

func TestActionClusterSettingsAndActivation(t *testing.T) {
	family := new(actionClusterFamily).ensure()
	for i, name := range actionClusterIDs {
		t.Run(name, func(t *testing.T) {
			d := &family.Forms[i]
			d.ReduceMotion.Set(true)
			tt := newGalleryTester(t, func() {
				switch i {
				case 0:
					renderActionClusterFan(d)
				case 1:
					renderActionClusterCorner(d)
				case 2:
					renderActionClusterRail(d, 900)
				}
			}, 900, 520)
			tt.SetLocale("en")
			text := func(key string) string { return actionClusterCopy("en", key) }
			switch i {
			case 0:
				d.ShowShortcut.Set(true)
				d.SizeKey.Set("large")
				d.LayoutKey.Set("line-up")
				tt.Frame()
				trigger, ok := tt.AccessNamed(text("OpenQuick"))
				if !ok || trigger.Bounds.W != 52 {
					t.Fatalf("large trigger: %+v", trigger)
				}
				mustClick(t, tt, text("ExpandBtn"))
				tt.Frame()
				tt.Key(0, ui.Key1)
				if d.FanOpen.Peek() || !tt.HasText(text("ActNewFile")+" (1)") || family.Modules[i].FanCount.Peek() != 0 {
					t.Fatalf("fan shortcut did not update just this form: %v", tt.Texts())
				}
			case 1:
				hold, ok := tt.AccessNamed(text("HoldToPeek"))
				if !ok {
					t.Fatal("missing hold button")
				}
				tt.Press(hold.Bounds.Center(), 0)
				if !d.CornerOpen.Peek() {
					t.Fatal("press did not open the corner cluster")
				}
				tt.Release(hold.Bounds.Center())
				if d.CornerOpen.Peek() {
					t.Fatal("release left the corner cluster open")
				}
				other, ok := tt.AccessNamed(text("CornerTrigger"))
				if !ok {
					t.Fatal("missing corner trigger")
				}
				for _, button := range []int{1, 2} {
					tt.Press(hold.Bounds.Center(), 0)
					if !d.CornerOpen.Peek() {
						t.Fatal("new press did not start a fresh preview")
					}
					tt.PressButton(other.Bounds.Center(), button, 1)
					if d.CornerOpen.Peek() {
						t.Fatal("second press did not end the preview")
					}
					tt.ReleaseButton(other.Bounds.Center(), 0)
					tt.ReleaseButton(other.Bounds.Center(), button)
					if d.CornerOpen.Peek() {
						t.Fatalf("hold survived losing capture to button %d", button)
					}
				}
				mustClick(t, tt, text("CornerTrigger"))
				tt.Frame()
				tt.Key(0, ui.Key1)
				if !d.NoteVisible.Peek() || !tt.HasText(text("NoteOpen")) {
					t.Fatalf("note action: %v", tt.Texts())
				}
			case 2:
				mustClick(t, tt, text("HeaderTrigger"))
				tt.Frame()
				mustClick(t, tt, text("HeaderRefresh"))
				if !d.HeaderOpen.Peek() || !d.WarmRefresh.Peek() || !tt.HasText(text("HeaderCompact")+" · "+text("HeaderRefresh")) {
					t.Fatalf("session stack: %v", tt.Texts())
				}
				tt.Key(0, ui.KeyEscape)
				mustClick(t, tt, text("BotTrigger"))
				tt.Frame()
				mustClick(t, tt, text("BotTest"))
				if !d.BotOpen.Peek() || !d.BotTestOn.Peek() || !tt.HasText("3 / 3") {
					t.Fatalf("bot stack: %v", tt.Texts())
				}
				tt.Key(0, ui.KeyEscape)
			}
			tt.MoveTo(ui.Point{})
			tt.Advance(time.Second)
			if tt.Timers() != 0 || tt.FrameRequested() {
				t.Fatal("closed cluster kept waking")
			}
		})
	}
}

func TestActionClusterFanRejectsStolenPress(t *testing.T) {
	for _, secondary := range []int{1, 2} {
		t.Run(strconv.Itoa(secondary), func(t *testing.T) {
			d := new(actionClusterFamily).ensure().Forms[0]
			d.ReduceMotion.Set(true)
			tt := newGalleryTester(t, func() { renderActionClusterFan(&d) }, 900, 500)
			tt.SetLocale("en")
			expand, ok := tt.AccessNamed(actionClusterCopy("en", "ExpandBtn"))
			if !ok {
				t.Fatal("missing external toggle")
			}
			trigger, ok := tt.AccessNamed(actionClusterCopy("en", "OpenQuick"))
			if !ok {
				t.Fatal("missing fan trigger")
			}
			tt.Press(expand.Bounds.Center(), 0)
			at := trigger.Bounds.Center()
			tt.PressButton(at, secondary, 1)
			tt.ReleaseButton(at, 0)
			tt.ReleaseButton(at, secondary)
			if d.FanOpen.Peek() || d.FanCount.Peek() != 0 {
				t.Fatalf("button %d activated the fan without a primary press on its trigger", secondary)
			}
			tt.ClickAt(at)
			if !d.FanOpen.Peek() {
				t.Fatal("lost fresh press after capture changed")
			}
		})
	}
}

func TestActionClusterRailClearanceAndHitTargets(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := theme.Resolve(theme.AppearanceLight, false)
	insetBg := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: tok.Surface.Inset.A}

	// Scan outward from an interior point of an inset box to find its exact pixel frame.
	insetFrameAt := func(img *image.RGBA, seedX, seedY int) (ui.Rect, bool) {
		b := img.Bounds()
		if seedX < b.Min.X || seedX >= b.Max.X || seedY < b.Min.Y || seedY >= b.Max.Y {
			return ui.Rect{}, false
		}
		// Step downward from below the label to find a guaranteed inset-fill pixel.
		y0 := seedY
		for y0 < b.Max.Y && img.RGBAAt(seedX, y0) != insetBg {
			y0++
		}
		if y0 >= b.Max.Y {
			return ui.Rect{}, false
		}
		left, right := seedX, seedX
		for left > b.Min.X && img.RGBAAt(left-1, y0) == insetBg {
			left--
		}
		for right+1 < b.Max.X && img.RGBAAt(right+1, y0) == insetBg {
			right++
		}
		// Scan the left padding gutter vertically (clear of text) and a clean lower row horizontally.
		scanX := left + 4
		top, bottom := y0, y0
		for top > b.Min.Y && img.RGBAAt(scanX, top-1) == insetBg {
			top--
		}
		for bottom+1 < b.Max.Y && img.RGBAAt(scanX, bottom+1) == insetBg {
			bottom++
		}
		return ui.Rect{
			X: float32(left),
			Y: float32(top),
			W: float32(right - left + 1),
			H: float32(bottom - top + 1),
		}, true
	}

	for _, tc := range []struct {
		name      string
		width     float32
		twoColumn bool
	}{
		{name: "two-column", width: 900, twoColumn: true},
		{name: "single-column", width: 520, twoColumn: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := new(actionClusterFamily).ensure().Forms[2]
			d.ReduceMotion.Set(true)
			tt := newGalleryTester(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
					renderActionClusterRail(&d, tc.width-32)
				})
			}, tc.width, 720)
			tt.SetLocale("en")
			text := func(key string) string { return actionClusterCopy("en", key) }

			headerLabel, ok := tt.Find(text("ActiveModesLabel"))
			if !ok {
				t.Fatal("missing Card A active modes label")
			}
			botLabel, ok := tt.Find(text("BotsRunning") + ": 2 / 3")
			if !ok {
				t.Fatal("missing Card B active guards label")
			}
			if tc.twoColumn && math.Abs(float64(headerLabel.Y-botLabel.Y)) > 4 {
				t.Fatalf("two-column inset labels misaligned: left=%+v right=%+v", headerLabel, botLabel)
			}
			if !tc.twoColumn && botLabel.Y <= headerLabel.Y+100 {
				t.Fatalf("single-column cards did not stack: left=%+v right=%+v", headerLabel, botLabel)
			}

			// Measure both inset boxes before opening either cluster so open circles do not affect the scan.
			img := tt.Image()
			headerInset, ok := insetFrameAt(img, int(headerLabel.X)+2, int(headerLabel.Y+headerLabel.H)+72)
			if !ok {
				t.Fatal("could not measure Card A inset stage frame")
			}
			botInset, ok := insetFrameAt(img, int(botLabel.X)+2, int(botLabel.Y+botLabel.H)+72)
			if !ok {
				t.Fatal("could not measure Card B inset stage frame")
			}

			assertInsideInset := func(card string, inset ui.Rect, name string, r ui.Rect) {
				t.Helper()
				const minClearance = float32(12)
				if r.X < inset.X+minClearance || r.Y < inset.Y+minClearance ||
					r.X+r.W > inset.X+inset.W-minClearance || r.Y+r.H > inset.Y+inset.H-minClearance {
					t.Fatalf("%s %q bounds %+v do not clear inset %+v by %.0f DIP", card, name, r, inset, minClearance)
				}
			}

			// Card A: expand downward and check trigger, all 3 items, spacing, and clicks.
			headerTrig, ok := tt.AccessNamed(text("HeaderTrigger"))
			if !ok {
				t.Fatal("missing Card A trigger")
			}
			assertInsideInset("Card A", headerInset, "trigger", headerTrig.Bounds)
			tt.ClickAt(headerTrig.Bounds.Center())
			tt.Frame()
			if !d.HeaderOpen.Peek() {
				t.Fatal("Card A cluster did not open")
			}
			headerItemNames := []string{text("HeaderCompact"), text("HeaderRefresh"), text("HeaderKeepAlive")}
			headerFlags := []*ui.Signal[bool]{d.CompactContext, d.WarmRefresh, d.KeepAlive}
			var prevCenter ui.Point
			for i, name := range headerItemNames {
				item, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, name)
				if !ok {
					t.Fatalf("missing Card A item %q", name)
				}
				assertInsideInset("Card A", headerInset, name, item.Bounds)
				if !item.Bounds.Intersect(headerLabel).Empty() {
					t.Fatalf("Card A item %q %+v overlapped readout %+v", name, item.Bounds, headerLabel)
				}
				if item.Bounds.W != actioncluster.SizeSmall.ItemDiameter() {
					t.Fatalf("Card A item %q diameter=%v, want %v", name, item.Bounds.W, actioncluster.SizeSmall.ItemDiameter())
				}
				if i > 0 {
					step := item.Bounds.Center().Y - prevCenter.Y
					wantStep := actioncluster.SizeSmall.ItemDiameter() + theme.SpaceTight
					if math.Abs(float64(step-wantStep)) > 0.5 {
						t.Fatalf("Card A item step=%v, want %v", step, wantStep)
					}
				}
				prevCenter = item.Bounds.Center()
				before := headerFlags[i].Peek()
				tt.ClickAt(item.Bounds.Center())
				if headerFlags[i].Peek() == before || !d.HeaderOpen.Peek() {
					t.Fatalf("clicking Card A item %q did not toggle while staying open", name)
				}
			}
			tt.Key(0, ui.KeyEscape)

			// Card B: expand upward and check trigger, all 3 items, spacing, and clicks.
			botTrig, ok := tt.AccessNamed(text("BotTrigger"))
			if !ok {
				t.Fatal("missing Card B trigger")
			}
			assertInsideInset("Card B", botInset, "trigger", botTrig.Bounds)
			tt.ClickAt(botTrig.Bounds.Center())
			tt.Frame()
			if !d.BotOpen.Peek() {
				t.Fatal("Card B cluster did not open")
			}
			botItemNames := []string{text("BotBuild"), text("BotTest"), text("BotAlert")}
			botFlags := []*ui.Signal[bool]{d.BotBuildOn, d.BotTestOn, d.BotAlertOn}
			for i, name := range botItemNames {
				item, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, name)
				if !ok {
					t.Fatalf("missing Card B item %q", name)
				}
				assertInsideInset("Card B", botInset, name, item.Bounds)
				if !item.Bounds.Intersect(botLabel).Empty() {
					t.Fatalf("Card B item %q %+v overlapped readout %+v", name, item.Bounds, botLabel)
				}
				if item.Bounds.W != actioncluster.SizeSmall.ItemDiameter() {
					t.Fatalf("Card B item %q diameter=%v, want %v", name, item.Bounds.W, actioncluster.SizeSmall.ItemDiameter())
				}
				if i > 0 {
					step := prevCenter.Y - item.Bounds.Center().Y
					wantStep := actioncluster.SizeSmall.ItemDiameter() + theme.SpaceTight
					if math.Abs(float64(step-wantStep)) > 0.5 {
						t.Fatalf("Card B item step=%v, want %v", step, wantStep)
					}
				}
				prevCenter = item.Bounds.Center()
				before := botFlags[i].Peek()
				tt.ClickAt(item.Bounds.Center())
				if botFlags[i].Peek() == before || !d.BotOpen.Peek() {
					t.Fatalf("clicking Card B item %q did not toggle while staying open", name)
				}
			}
		})
	}
}

func TestActionClusterCornerPeekShowsShortcutBadges(t *testing.T) {
	d := new(actionClusterFamily).ensure().Forms[1]
	d.ReduceMotion.Set(false)
	tt := newGalleryTester(t, func() { renderActionClusterCorner(&d) }, 900, 520)
	tt.SetLocale("en")
	hold, ok := tt.AccessNamed(actionClusterCopy("en", "HoldToPeek"))
	if !ok {
		t.Fatal("missing hold button")
	}
	tt.Press(hold.Bounds.Center(), 0)
	if !d.CornerOpen.Peek() {
		t.Fatal("press did not open corner cluster")
	}
	tt.Advance(900 * time.Millisecond)
	for _, badge := range []string{"1", "2", "3"} {
		if !tt.HasExactText(badge) {
			t.Fatalf("settled peek missing shortcut badge %q (texts=%q)", badge, tt.Texts())
		}
	}
	tt.Release(hold.Bounds.Center())
	tt.Advance(900 * time.Millisecond)
	for _, badge := range []string{"1", "2", "3"} {
		if tt.HasExactText(badge) {
			t.Fatalf("closed cluster kept shortcut %q", badge)
		}
	}
	if d.CornerOpen.Peek() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("released peek did not settle closed: open=%v timers=%d pending=%v", d.CornerOpen.Peek(), tt.Timers(), tt.FrameRequested())
	}
}

func TestActionClusterRailBotLegendVisible(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			d := new(actionClusterFamily).ensure().Forms[2]
			d.ReduceMotion.Set(true)
			tt := newGalleryTester(t, func() { renderActionClusterRail(&d, 900) }, 900, 520)
			tt.SetLocale(locale)
			for _, key := range []string{"BotLegendHealthy", "BotLegendWatching", "BotLegendWarning"} {
				want := actionClusterCopy(locale, key)
				if want == "" || !tt.HasText(want) {
					t.Fatalf("locale %s missing bot status dot legend %q (key %s); texts=%v", locale, want, key, tt.Texts())
				}
			}
		})
	}
}
