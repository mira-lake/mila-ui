package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var resizableIDs = []string{"resizable-horizontal", "resizable-vertical", "resizable-percent", "resizable-three", "resizable-nested", "resizable-restore"}

type resizableDemo struct {
	First, Second *ui.Signal[float32]
	Mode          *ui.Signal[string]
	code          exampleCodeCache
}

func (d *resizableDemo) mode() split.SplitMode {
	switch d.Mode.Get() {
	case "only-a":
		return split.SplitMain
	case "only-b":
		return split.SplitSide
	default:
		return split.SplitBoth
	}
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
	first, second := splitDefaults(index)
	return resizableDemo{First: ui.NewSignal(first), Second: ui.NewSignal(second), Mode: ui.NewSignal("both")}
}

func splitDefaults(index int) (first, second float32) {
	first, second = 180, 180
	switch index {
	case 1:
		first = 130
	case 2:
		first = 40
	case 4:
		second = 130
	}
	return first, second
}

func newCodeLayoutDemo() codeLayoutDemo {
	return codeLayoutDemo{
		Navigation: ui.NewSignal(float32(280)), Tool: ui.NewSignal(float32(340)),
		NavigationClosed: ui.NewSignal(false), ToolClosed: ui.NewSignal(false),
		CardsClosed: ui.NewSignal(false), CompactCards: ui.NewSignal(false),
		DragCollapse: ui.NewSignal(false), NarrowPane: ui.NewSignal(uint8(split.WorkbenchConversation)), ToolID: ui.NewSignal(0),
	}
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
func layoutRegion(label func() string) ui.Element {
	return ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip), style.Padding(16), style.Background(style.Palette.Surface)).Children(func() {
		ui.Text(label).Style(style.FontSize(13), style.FontWeight(500), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
	})
}

func splitSpecimenTheme() func() *ui.Theme {
	c := ui.Current()
	tokens := theme.TokensOf()
	return func() *ui.Theme {
		tok := tokens.Get()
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
}

func renderResizable(index int, d *resizableDemo, width func() float32) {
	// Keep each identifier readable at the native 40 DIP limit on either axis.
	region := func(label string) func() {
		return func() { layoutRegion(readers.Fixed(label)).Style(style.Padding(10)) }
	}
	a, b, third := region("A"), region("B"), region("C")

	if index == 5 {
		ui.DynamicOn(width, func(w float32) {
			split.SplitLayout(split.Options{Width: w, SideWidth: d.First, Reset: 180, Mode: d.mode}, a, b).Style(style.Height(style.Fill))
		})
		return
	}
	content := ui.Themed(splitSpecimenTheme()).Style(style.Width(style.Fill), style.Height(style.Fill))
	if index == 3 {
		// Each native pane keeps 40 DIPs, plus one DIP per divider.
		content.Style(style.Width(width), style.MinWidth(3*40+2))
	}
	content.Children(func() {
		switch index {
		case 0:
			ui.Split(d.First, a, b).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))
		case 1:
			ui.SplitVertical(d.First, a, b).Reset(130).Style(style.Width(style.Fill), style.Height(style.Fill))
		case 2:
			ui.SplitPercent(d.First, a, b).Reset(40).Style(style.Width(style.Fill), style.Height(style.Fill))
		case 3:
			ui.Split(d.First, a, func() {
				ui.Split(d.Second, b, third).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))
			}).Limits(ui.SplitLimits{SecondMin: 2*40 + 1}).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))
		case 4:
			ui.Split(d.First, a, func() {
				ui.SplitVertical(d.Second, b, third).Reset(130).Style(style.Width(style.Fill), style.Height(style.Fill))
			}).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))
		}
	})
}

func resizableCode(index int, d *resizableDemo) string {
	cacheKey := [2]int{index, int(d.mode())}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.store(cacheKey, buildResizableCode(index, d))
}

func buildResizableCode(index int, d *resizableDemo) string {
	prefix := "// Keep each dimension as a *ui.Signal[float32] on the window model.\n"
	switch index {
	case 0:
		return prefix + "ui.Split(model.FirstWidth, paneA, paneB).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))"
	case 1:
		return prefix + "ui.SplitVertical(model.FirstHeight, paneA, paneB).Reset(130).Style(style.Width(style.Fill), style.Height(style.Fill))"
	case 2:
		return prefix + "// Initialize FirstPercent to 40 (0–100).\nui.SplitPercent(model.FirstPercent, paneA, paneB).Reset(40).Style(style.Width(style.Fill), style.Height(style.Fill))"
	case 3:
		return prefix + `ui.Split(model.FirstWidth, paneA, func() {
    ui.Split(model.SecondWidth, paneB, paneC).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))
}).Limits(ui.SplitLimits{SecondMin: 2*40 + 1}).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))`
	case 4:
		return prefix + `ui.Split(model.FirstWidth, paneA, func() {
    ui.SplitVertical(model.FirstHeight, paneB, paneC).Reset(130).Style(style.Width(style.Fill), style.Height(style.Fill))
}).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))`
	default:
		mode := []string{"split.SplitBoth", "split.SplitMain", "split.SplitSide"}[d.mode()]
		return prefix + fmt.Sprintf(`// Initialize SideWidth with ui.NewSignal(float32(180)). Leave Width zero to fill the parent container.

split.SplitLayout(split.Options{
    SideWidth: model.SideWidth,
    Reset: 180, Mode: func() split.SplitMode { return %s },
}, paneA, paneB).Style(style.Height(style.Fill))`, mode)
	}
}

func (s *State) resizableSections(index int) documentDetail {
	d := &s.Layouts.Splits[index]
	module := s.Browser.ModuleStageOnly
	if module {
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
			Preview: func(width float32) {
				content := s.previewWidth(width)
				var margin, inset float32
				if !module {
					margin, inset = 1, documentExampleInset
				}
				stage := ui.Box().Style(style.Width(style.Fill), style.Margin(0, margin), style.Height(300), style.MinWidth(0), style.Overflow(style.Clip), style.Radius(6), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.5)))
				if index == 3 {
					stage.Style(style.Overflow(style.ScrollX))
				}
				stage.Children(func() {
					renderResizable(index, d, func() float32 {
						return max(0, content()-2*(inset+margin+1))
					})
				})
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
					if index == 5 {
						segmented.Segmented(d.Mode, []segmented.SegmentOption{
							{ID: "both", Label: layoutCopy(c.Locale(), "Both")},
							{ID: "only-a", Label: layoutCopy(c.Locale(), "OnlyA")},
							{ID: "only-b", Label: layoutCopy(c.Locale(), "OnlyB")},
						}, segmented.Options{
							Label: func() string { return layoutCopy(c.Locale(), "Title5") },
							Size:  button.Small,
						})
					}
					button.Button(layoutCopy(c.Locale(), "Reset"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
						first, second := splitDefaults(index)
						d.First.Set(first)
						d.Second.Set(second)
						d.Mode.Set("both")
					})
				})
			},
		}},
		BuildCode: func() string { return resizableCode(index, d) },
	}
}

func resizableCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 264 + index, ID: resizableIDs[index], Name: layoutCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: layoutCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: layoutCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "可调分栏", Category: "布局与容器", Topic: "split", Guide: "split", sourceFile: "split_layout.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.resizableSections(index) },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.resizableSections(index), d.ContentWidth)
		}}
}
