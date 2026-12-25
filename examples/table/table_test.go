package tableexamples_test

import (
	"cmp"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	tableexamples "github.com/mira-lake/mila-ui/examples/table"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleProjects() []tableexamples.Project {
	return []tableexamples.Project{
		{ID: "aurora", Name: "Aurora redesign", Owner: "Emma Collins", Status: "Review", Due: 16, Score: 92},
		{ID: "billing", Name: "Billing migration", Owner: "Noah Williams", Status: "Active", Due: 24, Score: 86},
		{ID: "cinder", Name: "Cinder analytics", Owner: "Inez Park", Status: "Risk", Due: 18, Score: 64},
	}
}

func compareProjects(a, b tableexamples.Project, order ui.SortOrder) int {
	n := cmp.Compare(a.Name, b.Name)
	switch order.Column {
	case "owner":
		n = cmp.Compare(a.Owner, b.Owner)
	case "due":
		n = cmp.Compare(a.Due, b.Due)
	case "score":
		n = cmp.Compare(a.Score, b.Score)
	}
	if order.Descending {
		return -n
	}
	return n
}

func renderProjectCell(row tableexamples.Project, colID string) {
	switch colID {
	case "name":
		ui.Text(row.Name)
	case "owner":
		ui.Text(row.Owner)
	case "status":
		ui.Text(row.Status)
	case "due":
		ui.Textf("11/%02d", row.Due)
	case "score":
		ui.Textf("%d", row.Score)
	}
}

func newTableModel() *tableexamples.Model {
	return &tableexamples.Model{
		Selected:    ui.NewSet[string](),
		Sort:        ui.NewSignal(ui.SortOrder{}),
		Layout:      ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal),
		Hidden:      ui.NewSet[string](),
		ColumnsOpen: ui.NewSignal(false),
	}
}

func TestTableExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Table-01", func(t *testing.T) {
		model := newTableModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				tableexamples.Table01(model, sampleProjects(), compareProjects, renderProjectCell)
			})
		}, 920, 440)
		defer tt.Close()

		if err := tt.Click("Select Aurora redesign"); err != nil {
			t.Fatalf("select row: %v", err)
		}
		if !model.Selected.Has("aurora") {
			t.Fatal("aurora not selected")
		}
	})

	t.Run("Table-02", func(t *testing.T) {
		model := newTableModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
				tableexamples.Table02(model, sampleProjects(), compareProjects, renderProjectCell)
			})
		}, 920, 480)
		defer tt.Close()

		if err := tt.Click("Columns"); err != nil {
			t.Fatalf("open Columns menu: %v", err)
		}
		if !model.ColumnsOpen.Peek() {
			t.Fatal("columns menu did not open")
		}
	})

	t.Run("Table-04", func(t *testing.T) {
		rows := ui.NewSignalFunc(sampleProjects(), nil)
		open := ui.NewSet[string]()
		sort := ui.NewSignal(ui.SortOrder{})
		tt := ui.NewTester(func() { theme.AdoptAppearance(app); tableexamples.Table04(rows, open, sort) }, 720, 400)
		defer tt.Close()
		if err := tt.Click("Aurora redesign"); err != nil {
			t.Fatal(err)
		}
		if !open.PeekHas("aurora") || !tt.HasExactText("Review") || !tt.HasExactText("Score") || !tt.HasExactText("92") {
			t.Fatal("project details missing")
		}
		click := func(label string) {
			t.Helper()
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
		}
		checkOrder := func(labels ...string) {
			t.Helper()
			var lastY float32
			for _, label := range labels {
				rect, ok := tt.Find(label)
				if !ok || rect.Y <= lastY {
					t.Fatalf("expected %q in order, got %q at %+v after y=%g", labels, label, rect, lastY)
				}
				lastY = rect.Y
			}
			if !open.PeekHas("aurora") || !open.PeekHas("billing") || !slices.Equal(rows.Peek(), sampleProjects()) {
				t.Fatal("sorting changed expanded keys or source rows")
			}
		}
		tt.Advance(time.Second)
		click("Billing migration")
		click("Owner")
		checkOrder("Aurora redesign", "Review", "Cinder analytics", "Billing migration", "Active")
		click("Owner")
		checkOrder("Billing migration", "Active", "Cinder analytics", "Aurora redesign", "Review")
		click("Project")
		checkOrder("Aurora redesign", "Review", "Billing migration", "Active", "Cinder analytics")
		click("Project")
		checkOrder("Cinder analytics", "Billing migration", "Active", "Aurora redesign", "Review")
		sort.Set(ui.SortOrder{})
		tt.Advance(time.Second)
		checkOrder("Aurora redesign", "Review", "Billing migration", "Active", "Cinder analytics")
	})

	t.Run("Table-03", func(t *testing.T) {
		model := &tableexamples.ValueBarModel{
			Sort:        ui.NewSignal(ui.SortOrder{Column: "hours", Descending: true}),
			EntranceKey: ui.NewSignal("initial"),
		}
		rows := []tableexamples.ModelRow{
			{ID: "claude", Name: "Claude Sonnet 4", Icon: brands.Claude(), Hours: 142.6, HoursKnown: true, TokensM: 18.4, TokensKnown: true, CostUSD: 64.20, CostKnown: true},
			{ID: "local", Name: "Local Llama", Hours: math.NaN(), HoursKnown: false, TokensM: math.NaN(), TokensKnown: false, CostUSD: math.NaN(), CostKnown: false},
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				tableexamples.Table03(model, rows)
			})
		}, 920, 420)
		defer func() {
			tt.Close()
			for kind, issues := range map[string][]string{
				"untracked reads": tt.Untracked(),
				"owned writes":    tt.OwnedWrites(),
				"static effects":  tt.StaticEffects(),
				"store writes":    tt.StoreWrites(),
			} {
				if len(issues) > 0 {
					t.Errorf("%s: %v", kind, issues)
				}
			}
		}()

		if !tt.HasText("Claude Sonnet 4") {
			t.Fatal("missing ranked model row")
		}
		if _, ok := tt.AccessNamed("$64.20"); !ok {
			t.Fatal("missing accessible cost label")
		}
	})
}

func TestTable03CostCellRTLAlignment(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})

	rows := []tableexamples.ModelRow{
		{ID: "claude", Name: "Claude Sonnet 4", Icon: brands.Claude(), Hours: 142.6, HoursKnown: true, TokensM: 18.4, TokensKnown: true, CostUSD: 64.20, CostKnown: true},
		{ID: "zero", Name: "Codex Mini", Hours: 0, HoursKnown: true, TokensM: 0, TokensKnown: true, CostUSD: 0, CostKnown: true},
		{ID: "local", Name: "Local Llama", Hours: math.NaN(), HoursKnown: false, TokensM: math.NaN(), TokensKnown: false, CostUSD: math.NaN(), CostKnown: false},
	}

	cellInkSpanX := func(t *testing.T, tt *ui.Tester, cell ui.Rect) (relMin, relMax int) {
		t.Helper()
		img := tt.Image()
		x0 := max(img.Bounds().Min.X, int(math.Floor(float64(cell.X))))
		x1 := min(img.Bounds().Max.X, int(math.Ceil(float64(cell.X+cell.W))))
		y0 := max(img.Bounds().Min.Y, int(math.Floor(float64(cell.Y)))+1)
		y1 := min(img.Bounds().Max.Y, int(math.Ceil(float64(cell.Y+cell.H)))-1)
		if x1 <= x0 || y1 <= y0 {
			t.Fatalf("empty cost cell bounds: %+v", cell)
		}
		bg := img.RGBAAt((x0+x1)/2, y0)
		minX, maxX := x1, -1
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if img.RGBAAt(x, y) != bg {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
				}
			}
		}
		if maxX < minX {
			t.Fatalf("no painted ink found inside cost cell %+v", cell)
		}
		return minX - x0, maxX - x0
	}

	checkDirection := func(t *testing.T, tt *ui.Tester, expectLeft bool) {
		t.Helper()
		costNode, ok := tt.AccessNamed("$64.20")
		if !ok {
			t.Fatal("missing accessible $64.20 cost cell")
		}
		costCell := costNode.Bounds
		zeroRow, ok := tt.AccessByRole(ui.RoleRow, "Codex Mini")
		if !ok {
			t.Fatal("missing Codex Mini row")
		}
		unknownRow, ok := tt.AccessByRole(ui.RoleRow, "Local Llama")
		if !ok {
			t.Fatal("missing Local Llama row")
		}
		zeroCell := ui.Rect{X: costCell.X, Y: zeroRow.Bounds.Y, W: costCell.W, H: zeroRow.Bounds.H}
		unknownCell := ui.Rect{X: costCell.X, Y: unknownRow.Bounds.Y, W: costCell.W, H: unknownRow.Bounds.H}

		cMin, cMax := cellInkSpanX(t, tt, costCell)
		zMin, zMax := cellInkSpanX(t, tt, zeroCell)
		uMin, uMax := cellInkSpanX(t, tt, unknownCell)
		colW := int(costCell.W)

		if expectLeft {
			if cMin > 4 || cMax >= colW-10 {
				t.Errorf("RTL $64.20 cell painted at rel [%d..%d] (width=%d), want flush left like unknown [%d..%d] and zero [%d..%d]",
					cMin, cMax, colW, uMin, uMax, zMin, zMax)
			}
			if math.Abs(float64(cMin-zMin)) > 2 || math.Abs(float64(cMin-uMin)) > 2 {
				t.Errorf("RTL $64.20 leading edge %d drifted from zero (%d) or unknown (%d)", cMin, zMin, uMin)
			}
		} else {
			if cMin < 10 || colW-1-cMax > 4 {
				t.Errorf("LTR $64.20 cell painted at rel [%d..%d] (width=%d), want flush right like unknown [%d..%d] and zero [%d..%d]",
					cMin, cMax, colW, uMin, uMax, zMin, zMax)
			}
			if math.Abs(float64(cMax-zMax)) > 2 || math.Abs(float64(cMax-uMax)) > 2 {
				t.Errorf("LTR $64.20 trailing edge %d drifted from zero (%d) or unknown (%d)", cMax, zMax, uMax)
			}
		}
	}

	cases := []struct {
		name        string
		hasOverride bool
		dirOverride ui.Direction
		windowRTL   bool
		expectLeft  bool
	}{
		{name: "ltr", expectLeft: false},
		{name: "window-rtl", windowRTL: true, expectLeft: true},
		{name: "subtree-rtl", hasOverride: true, dirOverride: ui.RightToLeft, expectLeft: true},
		{name: "subtree-ltr-in-rtl", hasOverride: true, dirOverride: ui.LeftToRight, windowRTL: true, expectLeft: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			model := &tableexamples.ValueBarModel{
				Sort:        ui.NewSignal(ui.SortOrder{Column: "hours", Descending: true}),
				EntranceKey: ui.NewSignal("initial"),
			}
			tt := ui.NewTesterWith(func() {
				theme.AdoptAppearance(app)
				box := ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup))
				if tc.hasOverride {
					box.Direction(tc.dirOverride)
				}
				box.Children(func() {
					tableexamples.Table03(model, rows)
				})
			}, 920, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			defer func() {
				tt.Close()
				for kind, issues := range map[string][]string{
					"untracked reads": tt.Untracked(),
					"owned writes":    tt.OwnedWrites(),
					"static effects":  tt.StaticEffects(),
					"store writes":    tt.StoreWrites(),
				} {
					if len(issues) > 0 {
						t.Errorf("%s: %v", kind, issues)
					}
				}
			}()
			if tc.windowRTL {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			checkDirection(t, tt, tc.expectLeft)
		})
	}

	t.Run("dynamic-direction-switch", func(t *testing.T) {
		model := &tableexamples.ValueBarModel{
			Sort:        ui.NewSignal(ui.SortOrder{Column: "hours", Descending: true}),
			EntranceKey: ui.NewSignal("initial"),
		}
		tt := ui.NewTesterWith(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				tableexamples.Table03(model, rows)
			})
		}, 920, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		defer func() {
			tt.Close()
			for kind, issues := range map[string][]string{
				"untracked reads": tt.Untracked(),
				"owned writes":    tt.OwnedWrites(),
				"static effects":  tt.StaticEffects(),
				"store writes":    tt.StoreWrites(),
			} {
				if len(issues) > 0 {
					t.Errorf("%s: %v", kind, issues)
				}
			}
		}()
		tt.Frame()
		checkDirection(t, tt, false)

		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		checkDirection(t, tt, true)

		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		checkDirection(t, tt, false)
	})
}

func TestTable03CostCellReshapesOnLocaleAndUIFamilyChange(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	rows := []tableexamples.ModelRow{
		{ID: "claude", Name: "Claude Sonnet 4", Icon: brands.Claude(), Hours: 142.6, HoursKnown: true, TokensM: 18.4, TokensKnown: true, CostUSD: 64.20, CostKnown: true},
	}

	cellPixels := func(t *testing.T, tt *ui.Tester) (ui.Rect, []byte) {
		t.Helper()
		node, ok := tt.AccessNamed("$64.20")
		if !ok {
			t.Fatal("missing accessible $64.20 cost cell")
		}
		img := tt.Image()
		r := node.Bounds
		x0 := max(img.Bounds().Min.X, int(math.Floor(float64(r.X))))
		x1 := min(img.Bounds().Max.X, int(math.Ceil(float64(r.X+r.W))))
		y0 := max(img.Bounds().Min.Y, int(math.Floor(float64(r.Y)))+1)
		y1 := min(img.Bounds().Max.Y, int(math.Ceil(float64(r.Y+r.H)))-1)
		var out []byte
		for y := y0; y < y1; y++ {
			off0 := img.PixOffset(x0, y)
			off1 := img.PixOffset(x1, y)
			out = append(out, img.Pix[off0:off1]...)
		}
		return r, out
	}

	renderRef := func(uiFamily, locale string) (ui.Rect, []byte) {
		model := &tableexamples.ValueBarModel{
			Sort:        ui.NewSignal(ui.SortOrder{Column: "hours", Descending: true}),
			EntranceKey: ui.NewSignal("initial"),
		}
		mounted := ui.NewSignal(false)
		var ctx *ui.Context
		tt := ui.NewTesterWith(func() {
			ctx = ui.Current()
			theme.AdoptAppearance(app)
			ui.Show(mounted, func() {
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tableexamples.Table03(model, rows)
				})
			})
		}, 920, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		defer tt.Close()
		sys := ctx.TextSystem()
		sys.SetUIFamily(uiFamily)
		defer sys.SetUIFamily("")
		tt.SetLocale(locale)
		mounted.Set(true)
		tt.Frame()
		return cellPixels(t, tt)
	}

	model := &tableexamples.ValueBarModel{
		Sort:        ui.NewSignal(ui.SortOrder{Column: "hours", Descending: true}),
		EntranceKey: ui.NewSignal("initial"),
	}
	mounted := ui.NewSignal(false)
	var ctx *ui.Context
	builds := 0
	tt := ui.NewTesterWith(func() {
		ctx = ui.Current()
		theme.AdoptAppearance(app)
		ui.Show(mounted, func() {
			builds++
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				tableexamples.Table03(model, rows)
			})
		})
	}, 920, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	defer func() {
		tt.Close()
		for kind, issues := range map[string][]string{
			"untracked reads": tt.Untracked(),
			"owned writes":    tt.OwnedWrites(),
			"static effects":  tt.StaticEffects(),
			"store writes":    tt.StoreWrites(),
		} {
			if len(issues) > 0 {
				t.Errorf("%s: %v", kind, issues)
			}
		}
	}()

	sys := ctx.TextSystem()
	if sys == nil {
		t.Fatal("expected non-nil TextSystem")
	}
	sys.SetUIFamily("sans-serif")
	t.Cleanup(func() { sys.SetUIFamily("") })
	tt.SetLocale("zh-Hans")
	mounted.Set(true)
	tt.Frame()

	refSansBounds, refSansPix := renderRef("sans-serif", "en")
	refMonoBounds, refMonoPix := renderRef("monospace", "ja")
	if slices.Equal(refSansPix, refMonoPix) {
		t.Fatal("expected sans-serif and monospace references to render distinct glyphs")
	}

	// 1. Same-direction locale change alone (zh-Hans -> en) must wake Watch via c.Locale()
	// and reshape without rebuilding the view.
	buildsBefore := builds
	genBefore := sys.Generation()
	madeBefore := sys.LayoutsMade()
	tt.SetLocale("en")
	tt.Frame()
	if sys.Generation() <= genBefore {
		t.Fatalf("SetLocale did not advance TextSystem generation: %d -> %d", genBefore, sys.Generation())
	}
	if builds != buildsBefore {
		t.Fatalf("same-direction locale switch rebuilt Table03 view %d -> %d", buildsBefore, builds)
	}
	if got := sys.LayoutsMade() - madeBefore; got == 0 {
		t.Fatalf("same-direction locale switch reshaped 0 layouts")
	}
	gotSansBounds, gotSansPix := cellPixels(t, tt)
	if gotSansBounds != refSansBounds || !slices.Equal(gotSansPix, refSansPix) {
		t.Fatalf("cost cell did not match sans-serif/en reference after SetLocale (bounds=%+v want=%+v)",
			gotSansBounds, refSansBounds)
	}

	// 2. Switching UI family + same-direction locale (en -> ja) must wake Watch via c.Locale()
	// and reshape the cost cell without rebuilding the view.
	buildsBefore = builds
	sys.SetUIFamily("monospace")
	tt.SetLocale("ja")
	tt.Frame()
	if builds != buildsBefore {
		t.Fatalf("SetUIFamily+SetLocale rebuilt Table03 view %d -> %d", buildsBefore, builds)
	}
	gotMonoBounds, gotMonoPix := cellPixels(t, tt)
	if gotMonoBounds != refMonoBounds || !slices.Equal(gotMonoPix, refMonoPix) {
		t.Fatalf("cost cell did not match monospace/ja reference after SetUIFamily+SetLocale (bounds=%+v want=%+v, stillSans=%v)",
			gotMonoBounds, refMonoBounds, slices.Equal(gotMonoPix, refSansPix))
	}
}
