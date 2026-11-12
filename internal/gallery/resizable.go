package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

var resizableIDs = []string{"resizable-horizontal", "resizable-vertical", "resizable-percent", "resizable-three", "resizable-nested", "resizable-restore"}

type resizableDemo struct {
	First, Second float32
	Mode          mila.SplitMode
	code          exampleCodeCache[[2]int]
}

type layoutFamily struct {
	Splits [6]resizableDemo
	Code   codeLayoutDemo
}

func newLayoutFamily() layoutFamily {
	var f layoutFamily
	for i := range f.Splits {
		f.Splits[i] = resizableDemo{First: 180, Second: 180}
	}
	f.Splits[1].First, f.Splits[2].First, f.Splits[4].Second = 130, 40, 130
	f.Code.Navigation, f.Code.Tool = 220, 320
	return f
}

func layoutCopy(locale, key string) string { return galleryText(locale, "layout"+key) }

// Layout specimens deliberately contain only region identifiers, never business
// fixtures. Native controls below or beside them affect layout presentation.
func layoutRegion(c *ui.Context, label string) ui.Element {
	return ui.Column(c).Fill().MinWidth(0).MinHeight(0).Clip().Padding(16).
		Background(c.Theme().Surface).Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(500).TextColor(c.Theme().TextMuted)
	})
}

func renderResizable(c *ui.Context, index int, d *resizableDemo, width float32) {
	a := func() { layoutRegion(c, "A") }
	b := func() { layoutRegion(c, "B") }
	third := func() { layoutRegion(c, "C") }
	c.Key("split")
	switch index {
	case 0:
		ui.Split(c, &d.First, a, b).SplitReset(180).Fill()
	case 1:
		ui.SplitVertical(c, &d.First, a, b).SplitReset(130).Fill()
	case 2:
		ui.SplitPercent(c, &d.First, a, b).SplitReset(40).Fill()
	case 3:
		ui.Split(c, &d.First, a, func() {
			ui.Split(c, &d.Second, b, third).SplitReset(180).Fill()
		}).SplitReset(180).Fill()
	case 4:
		ui.Split(c, &d.First, a, func() {
			ui.SplitVertical(c, &d.Second, b, third).SplitReset(130).Fill()
		}).SplitReset(180).Fill()
	case 5:
		mila.SplitLayout(c, mila.SplitOptions{Width: width, SideWidth: &d.First, Reset: 180, Mode: d.Mode}, a, b).FillHeight()
	}
}

func resizableCode(index int, d *resizableDemo) string {
	return d.code.get([2]int{index, int(d.Mode)}, func() string { return buildResizableCode(index, d) })
}

func buildResizableCode(index int, d *resizableDemo) string {
	prefix := "// Keep dimensions on the original window model; callbacks build your content.\n"
	switch index {
	case 0:
		return prefix + "ui.Split(c, &model.FirstWidth, paneA, paneB).SplitReset(180).Fill()"
	case 1:
		return prefix + "ui.SplitVertical(c, &model.FirstHeight, paneA, paneB).SplitReset(130).Fill()"
	case 2:
		return prefix + "// Initialize FirstPercent to 40 (0–100).\nui.SplitPercent(c, &model.FirstPercent, paneA, paneB).SplitReset(40).Fill()"
	case 3:
		return prefix + `ui.Split(c, &model.FirstWidth, paneA, func() {
    ui.Split(c, &model.SecondWidth, paneB, paneC).SplitReset(180).Fill()
}).SplitReset(180).Fill()`
	case 4:
		return prefix + `ui.Split(c, &model.FirstWidth, paneA, func() {
    ui.SplitVertical(c, &model.FirstHeight, paneB, paneC).SplitReset(130).Fill()
}).SplitReset(180).Fill()`
	default:
		mode := []string{"SplitBoth", "SplitMain", "SplitSide"}[d.Mode]
		return prefix + fmt.Sprintf(`// Initialize SideWidth to 180. Use the actual local content width.
c.Key("retained-panes")
mila.SplitLayout(c, mila.SplitOptions{
    Width: availableWidth, SideWidth: &model.SideWidth,
    Reset: 180, Mode: mila.%s,
}, paneA, paneB).FillHeight()`, mode)
	}
}

func (s *State) resizableSections(index int) []documentSection {
	d := &s.Layouts.Splits[index]
	return []documentSection{
		{ID: "usage", Title: layoutCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: "usage", Label: layoutCopy(c.Locale(), "Usage"), Code: resizableCode(index, d), Preview: func() {
				stageWidth := width
				if !s.Browser.ModuleStageOnly {
					stageWidth -= 2*documentExampleInset + 2
				}
				stageWidth = max(100, stageWidth)
				ui.Box(c).Width(stageWidth).Height(300).MinWidth(0).Clip().Radius(6).Border(1, c.Theme().Border.Alpha(.5)).Children(func() {
					renderResizable(c, index, d, stageWidth-2)
				})
			}, Settings: func() {
				mila.ActionGroup(c).Gap(8).Children(func() {
					if index == 5 {
						for mode, key := range []string{"Both", "OnlyA", "OnlyB"} {
							mode := mila.SplitMode(mode)
							c.Key(key)
							mila.Button(c, layoutCopy(c.Locale(), key), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small}}).OnClick(func() { d.Mode = mode })
						}
					}
					mila.Button(c, layoutCopy(c.Locale(), "Reset"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small}}).OnClick(func() {
						*d = newLayoutFamily().Splits[index]
					})
				})
			}})
		}},
		{ID: "contract", Title: layoutCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, layoutCopy(c.Locale(), "SplitContract")).FontSize(mila.FontBody).LineHeight(1.7)
		}},
	}
}

func resizableCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 216 + index, ID: resizableIDs[index], Name: layoutCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: layoutCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: layoutCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "可调分栏", Category: "布局与容器", Doc: "docs/resizable.md", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.resizableSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.resizableSections(index) {
				section.Body(c, d.ContentWidth)
			}
		}}
}
