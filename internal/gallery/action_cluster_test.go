package gallery

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestActionClusterGalleryFormsRenderAndInteract(t *testing.T) {
	for i := range actionClusterIDs {
		state := New()
		t.Cleanup(state.Close)
		state.ComponentsOnly = true
		state.Page = actionClusterBasePage + i
		state.ActionClusters.Forms[i].ReduceMotion.Set(true)

		tt := newGalleryTester(t, func() {
			state.View()
		}, 960, 720)

		if len(tt.Texts()) == 0 {
			t.Fatalf("ActionCluster form %d rendered no text", i)
		}
	}
}

func TestActionClusterUsageSourceParityAndCaching(t *testing.T) {
	d := newActionClusterFamily().Forms[1]
	cornerSrc := d.source(1)
	if !strings.Contains(cornerSrc, `ID: "note", Label: "Quick note", Icon: icons.StickyNote(), Shortcut: "1", Active: model.NoteVisible.Get()`) {
		t.Fatalf("ActionCluster-02 missing Active binding on note item:\n%s", cornerSrc)
	}
	if !strings.Contains(cornerSrc, `ID: "term", Label: "Open terminal", Icon: icons.Terminal(), Shortcut: "2", Active: model.TermVisible.Get()`) {
		t.Fatalf("ActionCluster-02 missing Active binding on term item:\n%s", cornerSrc)
	}
	if strings.Contains(cornerSrc, `ID: "task", Label: "New task", Icon: icons.ListPlus(), Shortcut: "3", Active:`) {
		t.Fatalf("ActionCluster-02 should not add Active binding to one-shot task item:\n%s", cornerSrc)
	}

	rail := newActionClusterFamily().Forms[2]
	railDefault := rail.source(2)
	for _, want := range []string{
		`actioncluster.Cluster(model.HeaderOpen,`,
		`actioncluster.LayoutLineDown`,
		`toggleSessionTool`,
		`actioncluster.Cluster(model.BotOpen,`,
		`actioncluster.LayoutLineUp`,
		`Status: botStatus(`,
		`Pulse: model.BotBuildOn.Get()`,
		`HoverOpen:    false`,
		`ReduceMotion: false`,
		`toggleGuardBot`,
	} {
		if !strings.Contains(railDefault, want) {
			t.Fatalf("ActionCluster-03 default snippet missing %q:\n%s", want, railDefault)
		}
	}
	if allocs := testing.AllocsPerRun(50, func() { _ = rail.source(2) }); allocs != 0 {
		t.Fatalf("ActionCluster-03 source allocated when unchanged: %g", allocs)
	}

	rail.HoverOpen.Set(true)
	rail.ReduceMotion.Set(true)
	railToggled := rail.source(2)
	if railToggled == railDefault || !strings.Contains(railToggled, "HoverOpen:    true") || !strings.Contains(railToggled, "ReduceMotion: true") {
		t.Fatalf("ActionCluster-03 snippet did not reflect HoverOpen/ReduceMotion toggles:\n%s", railToggled)
	}
}

func TestActionClusterCopiedUsage(t *testing.T) {
	corner := newActionClusterFamily().Forms[1]
	railDefault := newActionClusterFamily().Forms[2]
	railToggled := newActionClusterFamily().Forms[2]
	railToggled.HoverOpen.Set(true)
	railToggled.ReduceMotion.Set(true)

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
` + corner.source(1) + `
		}, 480, 320)
		defer tt.Close()
		tt.Frame()
		if err := tt.Click("Quick tools"); err != nil { t.Fatal(err) }
		tt.Key(0, ui.Key1)
		if !model.NoteVisible.Peek() { t.Fatal("copied shortcut did not activate note") }
	})
` + railTest("rail-default", railDefault.source(2), true) + railTest("rail-toggled", railToggled.source(2), false) + "}\n"
	testCopiedUsage(t, source, "TestCopiedActionClusterUsage")
}

func TestActionClusterSettingsAndActivation(t *testing.T) {
	family := newActionClusterFamily()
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
			d := newActionClusterFamily().Forms[0]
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
