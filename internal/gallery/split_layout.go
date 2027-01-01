package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/shell"
)

var resizableIDs = []string{"resizable-horizontal", "resizable-vertical", "resizable-percent", "resizable-three", "resizable-nested", "resizable-restore"}

type resizableDemo struct {
	First, Second *ui.Signal[float32]
	Mode          *ui.Signal[string]
}

func (d *resizableDemo) mode() split.SplitMode {
	switch d.Mode.Get() {
	case "only-a":
		return split.Main
	case "only-b":
		return split.Side
	default:
		return split.Both
	}
}

type layoutFamily struct {
	initialized  bool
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
		DragCollapse: ui.NewSignal(false), Maximized: ui.NewSignal(false),
		NarrowPane: ui.NewSignal(uint8(shell.PaneConversation)), ToolID: ui.NewSignal(0),
	}
}

func (f *layoutFamily) ensure() *layoutFamily {
	if f.initialized {
		return f
	}
	for i := range f.Splits {
		f.Splits[i] = newResizableDemo(i)
	}
	f.Code = newCodeLayoutDemo()
	f.CodeMac = newCodeLayoutDemo()
	f.CodeWeb = newCodeLayoutDemo()
	f.initialized = true
	return f
}

func layoutCopy(locale, key string) string { return galleryText(locale, "layout"+key) }

// Layout regions present concise public role labels without host business logic.
// Native controls below or beside them affect layout presentation.
func layoutRegion(label func() string) ui.Element {
	tokens := theme.TokensOf()
	return ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip), style.Padding(theme.SpaceGroup), style.Background(style.Palette.Surface)).Children(func() {
		ui.Text(label).Style(paintutil.LabelSize(tokens), style.FontWeight(500), paintutil.MutedText(tokens), style.SingleLine(true))
	})
}

// Keep the readings outside the draggable panes so both remain legible
// when a pane reaches its minimum width.
func splitReadings(first, second func() string) {
	tok := theme.TokensOf()
	label := func(name string, reading func() string) {
		ui.Text(name).Style(paintutil.LabelSize(tok), style.FontWeight(500), paintutil.MutedText(tok))
		if reading != nil {
			ui.Text(reading).Style(paintutil.MutedCaption(tok), style.FontFeatures("tnum"), style.SingleLine(true))
		}
	}
	ui.Row().Style(style.Width(style.Fill), style.NoShrink(true), style.Gap(theme.SpaceTight), style.Align(style.Center), style.Padding(theme.SpaceTight, theme.SpaceControl)).Children(func() {
		label("A", first)
		ui.Spacer()
		label("B", second)
	})
}

func splitShownWidth(saved, total float32) float32 {
	v := saved
	if total > 0 {
		v = min(v, total-1-40)
	}
	return max(v, 40)
}

func splitShownPercent(saved, total float32) int {
	pct := min(max(saved, 0), 100)
	if total > 1 {
		room := total - 1
		shown := max(min(pct/100*room, room-40), 40)
		pct = min(max(shown*100/room, 0), 100)
	}
	return int(math.Round(float64(pct)))
}

type restoreListItemKey struct {
	title, status string
}

var restoreListItems = [3]restoreListItemKey{
	{title: "Checklist", status: "Ready"},
	{title: "Guidelines", status: "Draft"},
	{title: "ReleaseNotes", status: "Updated"},
}

func renderRestoreListPane() {
	c := ui.Current()
	tokens := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip), style.Padding(theme.SpaceControl), style.Gap(theme.SpaceTight), style.Background(style.Palette.Surface)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
			ui.Text("A").Style(paintutil.LabelSize(tokens), style.FontWeight(500), paintutil.MutedText(tokens), style.SingleLine(true), style.NoShrink(true))
			ui.Text(func() string { return flatCardCopy(c.Locale(), "Documents") }).Style(paintutil.MutedCaption(tokens), style.SingleLine(true), style.MinWidth(0))
		})
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(0)).Children(func() {
			for i, item := range restoreListItems {
				row := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceInline, 0), style.Gap(theme.SpaceInline), style.Align(style.Center))
				if i < len(restoreListItems)-1 {
					row.Style(paintutil.HeaderDivider(tokens))
				}
				row.Children(func() {
					ui.Icon(icons.FileText()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true), paintutil.MutedText(tokens))
					ui.Text(func() string { return flatCardCopy(c.Locale(), item.title) }).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), paintutil.PrimaryLabel(tokens))
					ui.Text(func() string { return flatCardCopy(c.Locale(), item.status) }).Style(style.NoShrink(true), style.SingleLine(true), paintutil.MutedCaption(tokens))
				})
			}
		})
	})
}

func renderRestoreDetailPane() {
	c := ui.Current()
	tokens := theme.TokensOf()
	// Size both gutters with the pane, leaving at least three quarters for text.
	gutter := style.PercentTrack(12.5).Max(theme.SpaceControl)
	ui.Box().Style(
		style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0),
		style.Columns(style.Tracks(gutter, style.Fr(1), gutter)), style.Rows(style.Tracks(style.Fr(1))),
		style.PaddingY(theme.SpaceControl), style.Overflow(style.Clip), style.Background(style.Palette.Surface),
	).Children(func() {
		ui.Column().Style(style.ColumnStart(2), style.MinWidth(0), style.MinHeight(0), style.Gap(theme.SpaceTight)).Children(func() {
			ui.Text("B").Style(paintutil.LabelSize(tokens), style.FontWeight(500), paintutil.MutedText(tokens), style.SingleLine(true))
			ui.Text(func() string { return galleryText(c.Locale(), "drawerSection") }).Style(paintutil.PrimaryLabel(tokens), style.FontWeight(500), style.MaxLines(2), style.MinWidth(0)).TooltipTruncated()
			ui.Text(func() string { return galleryText(c.Locale(), "drawerParagraph") }).Style(style.Width(style.Fill), style.MinWidth(0), paintutil.SecondaryLabel(tokens), style.LineHeight(theme.LineHeightBody))
		})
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
	// Panes stay transparent over content's shared Surface fill so the second
	// pane does not paint over the splitter's keyboard focus ring.
	region := func(label string) func() {
		return func() {
			layoutRegion(readers.Fixed(label)).Style(style.Padding(10), style.Background(style.Transparent))
		}
	}
	a, b, third := region("A"), region("B"), region("C")

	if index == 5 {
		ui.DynamicOn(width, func(w float32) {
			split.Layout(
				split.Options{Width: w, SideWidth: d.First, Reset: 180, Mode: d.mode},
				renderRestoreListPane,
				renderRestoreDetailPane,
			).Style(style.Height(style.Fill))
		})
		return
	}
	content := ui.Themed(splitSpecimenTheme()).Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Surface))
	if index == 3 {
		// Each native pane keeps 40 DIPs, plus one DIP per divider.
		content.Style(style.Width(width), style.MinWidth(3*40+2))
	}
	contentSize := content.Size()
	resolvedWidth := func() float32 {
		if w := contentSize.Get().Width; w > 0 {
			return w
		}
		return width()
	}
	plain := func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill))
	}
	content.Children(func() {
		switch index {
		case 0:
			splitReadings(func() string { return fmt.Sprintf("%.0f DIP", splitShownWidth(d.First.Get(), resolvedWidth())) }, nil)
			ui.Split(d.First, plain, plain).Handle(9).Reset(180).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
		case 1:
			ui.SplitVertical(d.First, a, b).Handle(9).Reset(130).Style(style.Width(style.Fill), style.Height(style.Fill))
		case 2:
			pct := ui.NewMemo(func() int { return splitShownPercent(d.First.Get(), resolvedWidth()) })
			splitReadings(func() string { return fmt.Sprintf("%d%%", pct.Get()) }, func() string { return fmt.Sprintf("%d%%", 100-pct.Get()) })
			ui.SplitPercent(d.First, plain, plain).Handle(9).Reset(40).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
		case 3:
			ui.Split(d.First, a, func() {
				ui.Split(d.Second, b, third).Handle(9).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))
			}).Limits(ui.SplitLimits{SecondMin: 2*40 + 1}).Handle(9).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))
		case 4:
			ui.Split(d.First, a, func() {
				ui.SplitVertical(d.Second, b, third).Handle(9).Reset(130).Style(style.Width(style.Fill), style.Height(style.Fill))
			}).Handle(9).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))
		}
	})
}

func (s *State) resizableSections(index int) documentDetail {
	s.Layouts.ensure()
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
				// Module pages inset each example independently. The preview
				// receives the inner width until the stage reports its own size.
				if module {
					size := stage.Size()
					content = func() float32 {
						if w := size.Get().Width; w > 0 {
							return w
						}
						return width
					}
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
						segmented.Segmented(d.Mode, func() []segmented.SegmentOption {
							locale := c.Locale()
							return []segmented.SegmentOption{
								{ID: "both", Label: layoutCopy(locale, "Both")},
								{ID: "only-a", Label: layoutCopy(locale, "OnlyA")},
								{ID: "only-b", Label: layoutCopy(locale, "OnlyB")},
							}
						}, segmented.Options{
							Label: func() string { return layoutCopy(c.Locale(), "Title5") },
							Size:  button.Small,
						})
					}
					button.Button(liveText(layoutCopy, "Reset"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
						first, second := splitDefaults(index)
						d.First.Set(first)
						d.Second.Set(second)
						d.Mode.Set("both")
					})
				})
			},
		}},
		Code: compiledExample(fmt.Sprintf("Split-%02d", index+1)),
	}
}

func resizableCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{key: resizableIDs[index], Name: layoutCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: layoutCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: layoutCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "可调分栏", Category: "布局与容器", Topic: "split", Guide: "split", sourceFile: "split_layout.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.resizableSections(index) },
	}
}
