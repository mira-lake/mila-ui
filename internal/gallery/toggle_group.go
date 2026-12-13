package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var toggleGroupIDs = []string{"toggle-group-formatting", "toggle-group-labels", "toggle-group-sizes"}

func toggleGroupIndex(id string) int            { return slices.Index(toggleGroupIDs, id) }
func toggleGroupCopy(locale, key string) string { return galleryText(locale, "toggleGroup"+key) }

type toggleGroupCodeKey struct {
	Index                                  int
	Locale                                 string
	Disabled, BlockLast, Reversed, Reduced bool
}

type toggleFormatState struct {
	Bold, Italic, Underline, Strikethrough *ui.Signal[bool]
}

type toggleSearchState struct {
	MatchCase, WholeWord, Regex *ui.Signal[bool]
}

type toggleGroupDemo struct {
	toggleFormatState
	toggleSearchState
	MediumFormat, LargeFormat, ToolbarFormat toggleFormatState
	ToolbarSearch                            toggleSearchState
	Disabled, BlockLast, Reversed, Reduced   *ui.Signal[bool]
	code                                     exampleCodeCache
}

type toggleGroupFamily struct {
	Forms, Modules, Previews [3]toggleGroupDemo
}

func newToggleGroupFamily() toggleGroupFamily {
	var f toggleGroupFamily
	for i := range f.Forms {
		initToggleGroupDemo(&f.Forms[i])
		initToggleGroupDemo(&f.Modules[i])
		initToggleGroupDemo(&f.Previews[i])
	}
	return f
}

func initToggleGroupDemo(d *toggleGroupDemo) {
	format := func(bold, italic, underline bool) toggleFormatState {
		return toggleFormatState{ui.NewSignal(bold), ui.NewSignal(italic), ui.NewSignal(underline), ui.NewSignal(false)}
	}
	search := func() toggleSearchState {
		return toggleSearchState{ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)}
	}
	d.toggleFormatState = format(true, true, false)
	d.MediumFormat = format(true, true, false)
	d.LargeFormat = format(false, true, true)
	d.ToolbarFormat = format(true, false, false)
	d.toggleSearchState, d.ToolbarSearch = search(), search()
	d.Disabled, d.BlockLast, d.Reversed, d.Reduced = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
}

// Apply availability by original ID before changing the display order.
func (d *toggleGroupDemo) ordered(items []button.ToggleItem) []button.ToggleItem {
	items[len(items)-1].Disabled = d.BlockLast.Get()
	if d.Reversed.Get() {
		slices.Reverse(items)
	}
	return items
}

func (d *toggleGroupDemo) formatItems(locale string, f toggleFormatState, toolbar bool) []button.ToggleItem {
	items := []button.ToggleItem{
		{ID: "bold", Label: toggleGroupCopy(locale, "Bold"), Icon: icons.Bold(), On: f.Bold},
		{ID: "italic", Label: toggleGroupCopy(locale, "Italic"), Icon: icons.Italic(), On: f.Italic},
		{ID: "underline", Label: toggleGroupCopy(locale, "Underline"), Icon: icons.Underline(), On: f.Underline},
		{ID: "strike", Label: toggleGroupCopy(locale, "Strike"), Icon: icons.Strikethrough(), On: f.Strikethrough},
	}
	if toolbar {
		items = items[:3]
	}
	return d.ordered(items)
}

func (d *toggleGroupDemo) searchItems(locale string, f toggleSearchState) []button.ToggleItem {
	return d.ordered([]button.ToggleItem{
		{ID: "case", Label: toggleGroupCopy(locale, "MatchCase"), Icon: icons.CaseSensitive(), On: f.MatchCase},
		{ID: "word", Label: toggleGroupCopy(locale, "WholeWord"), Icon: icons.WholeWord(), On: f.WholeWord},
		{ID: "regex", Label: toggleGroupCopy(locale, "Regex"), Icon: icons.Regex(), On: f.Regex},
	})
}

func toggleGroupFormatSummary(d *toggleGroupDemo, locale string) string {
	var active []string
	if d.Bold.Get() {
		active = append(active, toggleGroupCopy(locale, "Bold"))
	}
	if d.Italic.Get() {
		active = append(active, toggleGroupCopy(locale, "Italic"))
	}
	if d.Underline.Get() {
		active = append(active, toggleGroupCopy(locale, "Underline"))
	}
	if d.Strikethrough.Get() {
		active = append(active, toggleGroupCopy(locale, "Strike"))
	}
	if len(active) == 0 {
		return toggleGroupCopy(locale, "NoneActive")
	}
	return strings.Join(active, " · ")
}

func toggleGroupSearchSummary(d *toggleGroupDemo, locale string) string {
	var active []string
	if d.MatchCase.Get() {
		active = append(active, toggleGroupCopy(locale, "MatchCase"))
	}
	if d.WholeWord.Get() {
		active = append(active, toggleGroupCopy(locale, "WholeWord"))
	}
	if d.Regex.Get() {
		active = append(active, toggleGroupCopy(locale, "Regex"))
	}
	if len(active) == 0 {
		return toggleGroupCopy(locale, "DefaultSearch")
	}
	return strings.Join(active, " · ")
}

func renderToggleGroup(index int, d *toggleGroupDemo) {
	c := ui.Current()
	format := func(f toggleFormatState, size button.Size, toolbar bool) {
		button.ToggleGroup(func() []button.ToggleItem { return d.formatItems(c.Locale(), f, toolbar) }, button.ToggleGroupOptions{
			Label: browserLabel("toggleGroupFormatGroup"), Size: size, IconOnly: true,
		}).Disabled(d.Disabled.Get)
	}
	search := func(f toggleSearchState, size button.Size) {
		button.ToggleGroup(func() []button.ToggleItem { return d.searchItems(c.Locale(), f) }, button.ToggleGroupOptions{
			Label: browserLabel("toggleGroupSearchGroup"), Size: size,
		}).Disabled(d.Disabled.Get)
	}
	col := ui.Column().Style(style.MinWidth(0), style.MaxWidth(560), style.Gap(theme.SpaceControl), style.Align(style.Start))
	if index < 2 {
		col.Style(style.Width(style.Fill))
	}
	col.Children(func() {
		if index == 2 {
			format(d.toggleFormatState, button.Small, false)
			format(d.MediumFormat, button.Medium, false)
			format(d.LargeFormat, button.Large, false)
			ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				format(d.ToolbarFormat, button.Small, true)
				search(d.ToolbarSearch, button.Small)
			})
			return
		}
		specimen := style.Of(style.Width(style.Fill), style.MinWidth(0), style.Padding(12, 14),
			style.Radius(func() float32 { return c.Theme().Radius }), style.Background(style.Palette.Surface.Alpha(.55)),
			style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.62)))
		caption := paintutil.CaptionSize(theme.TokensOf())
		if index == 0 {
			format(d.toggleFormatState, button.Medium, false)
			ui.Column().Style(specimen, style.Gap(6)).Children(func() {
				ui.Text(browserLabel("toggleGroupSpecimen")).Style(
					theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.ReadingSize) }),
					style.LineHeight(theme.LineHeightBody), style.TextColor(style.Palette.Text),
					style.When(d.Bold, style.FontWeight(700)), style.Italic(d.Italic), style.Underline(d.Underline), style.Strikethrough(d.Strikethrough))
				ui.Text(func() string { return toggleGroupFormatSummary(d, c.Locale()) }).Style(caption, style.TextColor(style.Palette.TextMuted))
			})
		} else {
			search(d.toggleSearchState, button.Medium)
			ui.Column().Style(specimen, style.Gap(8)).Children(func() { renderToggleMatches(d, caption) })
		}
	})
}

func renderToggleMatches(d *toggleGroupDemo, caption style.Attr) {
	c := ui.Current()
	rows := []struct {
		loc, snippet string
		matched      func() bool
	}{
		{"release.go:14", `tag := "v1.0"`, func() bool { return true }},
		{"Legacy.go:29", `Tag := "V1.0"`, inverted(d.MatchCase)},
		{"bundle.go:53", `pkg := "app_v1.0_x64"`, inverted(d.WholeWord)},
		{"semver.go:08", `ver := "v120"`, d.Regex.Get},
	}
	mono := theme.Style(func(t *theme.Tokens) style.Attr { return style.Font(t.Typography.MonoFont) })
	between := style.Of(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween))
	ui.Row().Style(between, style.Gap(8)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
			ui.Text("v1.0").Style(mono, caption, style.FontWeight(600), style.TextColor(style.Palette.Text), style.Padding(2, 7), style.Radius(5), style.Background(style.Palette.SurfacePressed.Alpha(.7)))
			ui.Text(func() string { return toggleGroupSearchSummary(d, c.Locale()) }).Style(caption, style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		})
		ui.Text(func() string {
			hits := 0
			for _, row := range rows {
				if row.matched() {
					hits++
				}
			}
			return fmt.Sprintf("%d / %d", hits, len(rows))
		}).Style(mono, caption, style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
	})
	ui.Column().Style(style.Width(style.Fill), style.Gap(3)).Children(func() {
		for _, row := range rows {
			ui.Row().Style(between, style.Padding(4, 8), style.Radius(func() float32 { return max(c.Theme().Radius-2, 4) }), style.Gap(10),
				style.When(row.matched, style.Background(style.Palette.SurfacePressed.Alpha(.52)))).Children(func() {
				ui.Text(row.snippet).Style(mono, caption, style.SingleLine(true), style.TextColor(style.Palette.TextMuted.Alpha(.62)),
					style.When(row.matched, style.TextColor(style.Palette.Text)))
				ui.Text(row.loc).Style(mono, paintutil.MicroSize(theme.TokensOf()), style.NoShrink(true),
					style.TextColor(style.Palette.TextMuted.Alpha(.5)), style.When(row.matched, style.TextColor(style.Palette.TextMuted)))
			})
		}
	})
}

func writeToggleGroupItems(b *strings.Builder, indent, name, owner string, items []button.ToggleItem) {
	fields := map[string]string{"case": "MatchCase", "word": "WholeWord", "regex": "Regex", "bold": "Bold", "italic": "Italic", "underline": "Underline", "strike": "Strikethrough"}
	fmt.Fprintf(b, "%s%s := []button.ToggleItem{\n", indent, name)
	for _, item := range items {
		fmt.Fprintf(b, "%s    {ID: %q, Label: %q, Icon: %s, On: %s.%s, Disabled: %t},\n",
			indent, item.ID, item.Label, iconSource(item.Icon), owner, fields[item.ID], item.Disabled)
	}
	fmt.Fprintf(b, "%s}\n", indent)
}

func toggleGroupCode(index int, d *toggleGroupDemo, locale string) string {
	key := toggleGroupCodeKey{index, locale, d.Disabled.Get(), d.BlockLast.Get(), d.Reversed.Get(), d.Reduced.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		formatLabel, searchLabel := toggleGroupCopy(locale, "FormatGroup"), toggleGroupCopy(locale, "SearchGroup")
		var b strings.Builder
		b.WriteString("// Initialize each *ui.Signal[bool] field on the window model with ui.NewSignal.\n")
		switch index {
		case 1:
			writeToggleGroupItems(&b, "", "items", "model", d.searchItems(locale, d.toggleSearchState))
			fmt.Fprintf(&b, "theme.WithReducedMotion(ui.NewSignal(%t), func() {\n    button.ToggleGroup(items, button.ToggleGroupOptions{\n        Label: prop.Str(%q),\n    }).Disabled(%t)\n})", d.Reduced.Get(), searchLabel, d.Disabled.Get())
		case 2:
			fmt.Fprintf(&b, "theme.WithReducedMotion(ui.NewSignal(%t), func() {\n", d.Reduced.Get())
			b.WriteString("    for i, size := range []button.Size{button.Small, button.Medium, button.Large} {\n")
			writeToggleGroupItems(&b, "        ", "items", "model.Formats[i]", d.formatItems(locale, d.toggleFormatState, false))
			fmt.Fprintf(&b, "        button.ToggleGroup(items, button.ToggleGroupOptions{\n            Label: prop.Str(%q), Size: size, IconOnly: true,\n        }).Disabled(%t)\n    }\n", formatLabel, d.Disabled.Get())

			b.WriteString("    ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {\n")
			writeToggleGroupItems(&b, "        ", "format", "model.ToolbarFormat", d.formatItems(locale, d.ToolbarFormat, true))
			fmt.Fprintf(&b, "        button.ToggleGroup(format, button.ToggleGroupOptions{\n            Label: prop.Str(%q), Size: button.Small, IconOnly: true,\n        }).Disabled(%t)\n", formatLabel, d.Disabled.Get())
			writeToggleGroupItems(&b, "        ", "search", "model.ToolbarSearch", d.searchItems(locale, d.ToolbarSearch))
			fmt.Fprintf(&b, "        button.ToggleGroup(search, button.ToggleGroupOptions{\n            Label: prop.Str(%q), Size: button.Small,\n        }).Disabled(%t)\n    })\n})", searchLabel, d.Disabled.Get())
		default:
			writeToggleGroupItems(&b, "", "items", "model", d.formatItems(locale, d.toggleFormatState, false))
			fmt.Fprintf(&b, "theme.WithReducedMotion(ui.NewSignal(%t), func() {\n    button.ToggleGroup(items, button.ToggleGroupOptions{\n        Label: prop.Str(%q), IconOnly: true,\n    }).Disabled(%t)\n})", d.Reduced.Get(), formatLabel, d.Disabled.Get())
		}
		return b.String()
	})
}

func (s *State) toggleGroupSections(index int) documentDetail {
	d := &s.ToggleGroup.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.ToggleGroup.Modules[index]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: toggleGroupCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderToggleGroup(index, d)
			},
			Settings: func() {
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: browserLabel("toggleGroupDisable")})
					checkbox.Checkbox(d.BlockLast, checkbox.Options{LabelFunc: browserLabel("toggleGroupBlockLast")})
					checkbox.Checkbox(d.Reduced, checkbox.Options{LabelFunc: browserLabel("toggleGroupReduced")})
					checkbox.Checkbox(d.Reversed, checkbox.Options{LabelFunc: browserLabel("toggleGroupReverse")})
				})
			},
		}},
		BuildCode: func() string { return toggleGroupCode(index, d, s.locale) },
	}
}

func toggleGroupCatalogEntry(index int) CatalogEntry {
	name := toggleGroupCopy("zh-Hans", fmt.Sprintf("Title%d", index))
	return CatalogEntry{
		Index:            615 + index,
		ID:               toggleGroupIDs[index],
		Name:             name,
		ShortName:        name,
		Purpose:          toggleGroupCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)),
		NavigationGroup:  "基础控件",
		NavigationModule: "切换按钮组",
		Category:         "输入与选择",
		Topic:            "toggle-group", Guide: "toggle-group",
		sourceFile:  "toggle_group.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.toggleGroupSections(index) },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.toggleGroupSections(index), d.ContentWidth)
		},
	}
}
