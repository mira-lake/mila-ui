package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var resizableIDs = []string{"resizable-horizontal", "resizable-vertical", "resizable-percent", "resizable-three", "resizable-nested", "resizable-restore"}

type resizableDemo struct {
	First, Second float32
	Mode          split.SplitMode
	code          exampleCodeCache[[2]int]
}

type layoutFamily struct {
	Splits       [6]resizableDemo
	ModuleSplits [6]*resizableDemo
	Code         codeLayoutDemo
	CodeMac      codeLayoutDemo
	CodeWeb      codeLayoutDemo
	ModuleCode   [3]*codeLayoutDemo
}

func newResizableDemo(index int) resizableDemo {
	d := resizableDemo{First: 180, Second: 180}
	switch index {
	case 1:
		d.First = 130
	case 2:
		d.First = 40
	case 4:
		d.Second = 130
	}
	return d
}

func newCodeLayoutDemo() codeLayoutDemo {
	return codeLayoutDemo{Navigation: 260, Tool: 340}
}

func newLayoutFamily() layoutFamily {
	var f layoutFamily
	for i := range f.Splits {
		f.Splits[i] = newResizableDemo(i)
	}
	f.Code = newCodeLayoutDemo()
	f.CodeMac = newCodeLayoutDemo()
	f.CodeWeb = newCodeLayoutDemo()
	return f
}

func layoutCopy(locale, key string) string { return galleryText(locale, "layout"+key) }

// Layout specimens deliberately contain only region identifiers, never business
// fixtures. Native controls below or beside them affect layout presentation.
func layoutRegion(c *ui.Context, label string) ui.Element {
	return ui.Column(c).Fill().MinWidth(0).MinHeight(0).Clip().Padding(16).
		Background(c.Theme().Surface).Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(500).TextColor(c.Theme().TextMuted).SingleLine()
	})
}

func splitSpecimenTheme(c *ui.Context) *ui.Theme {
	tok := theme.TokensOf(c)
	cp := *c.Theme()
	if tok.Mode == theme.AppearanceLight {
		cp.Border = tok.Border.Subtle
	} else {
		cp.Border = tok.Border.Hairline
	}
	if tok.Mode == theme.AppearanceBlack {
		cp.Accent = tok.Border.Strong
	} else {
		cp.Accent = tok.Action.Primary
	}
	return &cp
}

func renderResizable(c *ui.Context, index int, d *resizableDemo, width float32) {
	a := func() { layoutRegion(c, "A") }
	b := func() { layoutRegion(c, "B") }
	third := func() { layoutRegion(c, "C") }
	c.Key("split")
	if index == 5 {
		split.SplitLayout(c, split.Options{Width: width, SideWidth: &d.First, Reset: 180, Mode: d.Mode}, a, b).FillHeight()
		return
	}
	ui.Themed(c, splitSpecimenTheme(c)).Fill().Children(func() {
		switch index {
		case 0:
			ui.Split(c, &d.First, a, b).SplitReset(180).Fill()
		case 1:
			ui.SplitVertical(c, &d.First, a, b).SplitReset(130).Fill()
		case 2:
			ui.SplitPercent(c, &d.First, a, b).SplitReset(40).Fill()
		case 3:
			ui.Split(c, &d.First, a, func() {
				c.Key("inner-split")
				ui.Split(c, &d.Second, b, third).SplitReset(180).Fill()
			}).SplitReset(180).Fill()
		case 4:
			ui.Split(c, &d.First, a, func() {
				c.Key("inner-split")
				ui.SplitVertical(c, &d.Second, b, third).SplitReset(130).Fill()
			}).SplitReset(180).Fill()
		}
	})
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
		mode := []string{"split.SplitBoth", "split.SplitMain", "split.SplitSide"}[d.Mode]
		return prefix + fmt.Sprintf(`// Initialize SideWidth to 180. Use the actual local content width.
c.Key("retained-panes")
split.SplitLayout(c, split.Options{
    Width: availableWidth, SideWidth: &model.SideWidth,
    Reset: 180, Mode: %s,
}, paneA, paneB).FillHeight()`, mode)
	}
}

func (s *State) resizableSections(index int) documentDetail {
	d := &s.Layouts.Splits[index]
	if s.Browser.ModuleStageOnly {
		slot := &s.Layouts.ModuleSplits[index]
		if *slot == nil {
			value := newResizableDemo(index)
			*slot = &value
		}
		d = *slot
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: layoutCopy(s.locale, "Usage"),
			Preview: func(c *ui.Context, width float32) {
				stageWidth := width
				if !s.Browser.ModuleStageOnly {
					stageWidth -= 2*documentExampleInset + 2
				}
				stageWidth = max(100, stageWidth)
				ui.Box(c).Width(stageWidth).Height(300).MinWidth(0).Clip().Radius(6).Border(1, c.Theme().Border.Alpha(.5)).Children(func() {
					renderResizable(c, index, d, stageWidth-2)
				})
			},
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
					if index == 5 {
						modeID := []string{"both", "only-a", "only-b"}[d.Mode]
						segmented.Segmented(c.Key("mode"), &modeID, []segmented.SegmentOption{
							{ID: "both", Label: layoutCopy(c.Locale(), "Both")},
							{ID: "only-a", Label: layoutCopy(c.Locale(), "OnlyA")},
							{ID: "only-b", Label: layoutCopy(c.Locale(), "OnlyB")},
						}, segmented.Options{
							Label: layoutCopy(c.Locale(), "Title5"),
							Size:  button.Small,
							OnChange: func(id string) {
								switch id {
								case "only-a":
									d.Mode = split.SplitMain
								case "only-b":
									d.Mode = split.SplitSide
								default:
									d.Mode = split.SplitBoth
								}
							},
						})
					}
					button.Button(c, layoutCopy(c.Locale(), "Reset"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
						*d = newResizableDemo(index)
					})
				})
			},
		}},
		Code: resizableCode(index, d),
	}
}

func resizableCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 264 + index, ID: resizableIDs[index], Name: layoutCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: layoutCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: layoutCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "可调分栏", Category: "布局与容器", Topic: "split", Guide: "split", sourceFile: "split_layout.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.resizableSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.resizableSections(index), d.ContentWidth)
		}}
}
