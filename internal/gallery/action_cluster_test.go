package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestActionClusterGalleryFormsRenderAndInteract(t *testing.T) {
	for i := range actionClusterIDs {
		state := New()
		state.ComponentsOnly = true
		state.Page = actionClusterBasePage + i
		state.ActionClusters.Forms[i].ReduceMotion = true

		tt := ui.NewTester(func(c *ui.Context) {
			state.View(c)
		}, 960, 720)

		if len(tt.Texts()) == 0 {
			t.Fatalf("ActionCluster form %d rendered no text", i)
		}
	}
}

func TestActionClusterUsageSourceParityAndCaching(t *testing.T) {
	d := newActionClusterFamily().Forms[1]
	cornerSrc := d.source(1)
	if !strings.Contains(cornerSrc, `ID: "note", Label: "Quick note", Icon: icons.StickyNote(), Shortcut: "1", Active: model.NoteVisible`) {
		t.Fatalf("ActionCluster-02 missing Active binding on note item:\n%s", cornerSrc)
	}
	if !strings.Contains(cornerSrc, `ID: "term", Label: "Open terminal", Icon: icons.Terminal(), Shortcut: "2", Active: model.TermVisible`) {
		t.Fatalf("ActionCluster-02 missing Active binding on term item:\n%s", cornerSrc)
	}
	if strings.Contains(cornerSrc, `ID: "task", Label: "New task", Icon: icons.ListPlus(), Shortcut: "3", Active:`) {
		t.Fatalf("ActionCluster-02 should not add Active binding to one-shot task item:\n%s", cornerSrc)
	}

	rail := newActionClusterFamily().Forms[2]
	railDefault := rail.source(2)
	for _, want := range []string{
		`&model.HeaderOpen`,
		`actioncluster.LayoutLineDown`,
		`toggleSessionTool`,
		`&model.BotOpen`,
		`actioncluster.LayoutLineUp`,
		`Status: botStatus(`,
		`Pulse: model.BotBuildOn`,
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

	rail.HoverOpen = true
	rail.ReduceMotion = true
	railToggled := rail.source(2)
	if railToggled == railDefault || !strings.Contains(railToggled, "HoverOpen:    true") || !strings.Contains(railToggled, "ReduceMotion: true") {
		t.Fatalf("ActionCluster-03 snippet did not reflect HoverOpen/ReduceMotion toggles:\n%s", railToggled)
	}
}

func TestActionClusterCopiedUsage(t *testing.T) {
	corner := newActionClusterFamily().Forms[1]
	railDefault := newActionClusterFamily().Forms[2]
	railToggled := newActionClusterFamily().Forms[2]
	railToggled.HoverOpen = true
	railToggled.ReduceMotion = true

	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
)
func TestCopiedActionClusterUsage(t *testing.T) {
	t.Run("corner", func(t *testing.T) {
		var model struct {
			Open        bool
			NoteVisible bool
			TermVisible bool
		}
		handleQuickTool := func(id string) {
			switch id {
			case "note":
				model.NoteVisible = !model.NoteVisible
			case "term":
				model.TermVisible = !model.TermVisible
			}
		}
		tt := ui.NewTester(func(c *ui.Context) {
` + corner.source(1) + `
		}, 480, 320)
		tt.Frame()
	})
	t.Run("rail-default", func(t *testing.T) {
		var model struct {
			HeaderOpen bool
			Compact    bool
			Refresh    bool
			KeepAlive  bool
			BotOpen    bool
			BotBuildOn bool
			BotTestOn  bool
			BotAlertOn bool
		}
		model.Compact = true
		model.BotBuildOn = true
		toggleSessionTool := func(string) {}
		toggleGuardBot := func(string) {}
		tt := ui.NewTester(func(c *ui.Context) {
` + railDefault.source(2) + `
		}, 640, 360)
		tt.Frame()
	})
	t.Run("rail-toggled", func(t *testing.T) {
		var model struct {
			HeaderOpen bool
			Compact    bool
			Refresh    bool
			KeepAlive  bool
			BotOpen    bool
			BotBuildOn bool
			BotTestOn  bool
			BotAlertOn bool
		}
		toggleSessionTool := func(string) {}
		toggleGuardBot := func(string) {}
		tt := ui.NewTester(func(c *ui.Context) {
` + railToggled.source(2) + `
		}, 640, 360)
		tt.Frame()
	})
}
`
	testCopiedUsage(t, source, "TestCopiedActionClusterUsage")
}
