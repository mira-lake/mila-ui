package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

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
	Bold, Italic, Underline, Strikethrough bool
}

type toggleSearchState struct {
	MatchCase, WholeWord, Regex bool
}

type toggleGroupItemCacheKey struct {
	Self                *toggleGroupDemo
	Locale              string
	BlockLast, Reversed bool
}

type toggleGroupDemo struct {
	Bold, Italic, Underline, Strikethrough bool
	MatchCase, WholeWord, Regex            bool
	MediumFormat, LargeFormat              toggleFormatState
	ToolbarFormat                          toggleFormatState
	ToolbarSearch                          toggleSearchState
	Disabled, BlockLast, Reversed, Reduced bool
	code                                   exampleCodeCache[toggleGroupCodeKey]

	itemKey                         toggleGroupItemCacheKey
	formatLabel, searchLabel        string
	primaryFmt, mediumFmt, largeFmt [4]button.ToggleItem
	toolbarFmt                      [3]button.ToggleItem
	primarySearch, toolbarSearch    [3]button.ToggleItem
}

type toggleGroupFamily struct {
	Forms, Previews [3]toggleGroupDemo
}

func newToggleGroupFamily() toggleGroupFamily {
	var f toggleGroupFamily
	for i := range f.Forms {
		initToggleGroupDemo(&f.Forms[i])
		initToggleGroupDemo(&f.Previews[i])
	}
	return f
}

func initToggleGroupDemo(d *toggleGroupDemo) {
	d.Bold = true
	d.Italic = true
	d.MatchCase = true
	d.WholeWord = true
	d.MediumFormat = toggleFormatState{Bold: true, Italic: true}
	d.LargeFormat = toggleFormatState{Italic: true, Underline: true}
	d.ToolbarFormat = toggleFormatState{Bold: true}
	d.ToolbarSearch = toggleSearchState{MatchCase: true, WholeWord: true}
}

func (d *toggleGroupDemo) ensureItems(locale string) {
	key := toggleGroupItemCacheKey{Self: d, Locale: locale, BlockLast: d.BlockLast, Reversed: d.Reversed}
	if d.itemKey == key {
		return
	}
	d.itemKey = key
	d.formatLabel = toggleGroupCopy(locale, "FormatGroup")
	d.searchLabel = toggleGroupCopy(locale, "SearchGroup")

	boldLbl := toggleGroupCopy(locale, "Bold")
	italicLbl := toggleGroupCopy(locale, "Italic")
	underLbl := toggleGroupCopy(locale, "Underline")
	strikeLbl := toggleGroupCopy(locale, "Strike")
	caseLbl := toggleGroupCopy(locale, "MatchCase")
	wordLbl := toggleGroupCopy(locale, "WholeWord")
	regexLbl := toggleGroupCopy(locale, "Regex")

	buildFmt := func(b, it, u, s *bool) [4]button.ToggleItem {
		arr := [4]button.ToggleItem{
			{ID: "bold", Label: boldLbl, Icon: icons.Bold(), On: b},
			{ID: "italic", Label: italicLbl, Icon: icons.Italic(), On: it},
			{ID: "underline", Label: underLbl, Icon: icons.Underline(), On: u},
			{ID: "strike", Label: strikeLbl, Icon: icons.Strikethrough(), On: s, Disabled: d.BlockLast},
		}
		if d.Reversed {
			slices.Reverse(arr[:])
		}
		return arr
	}
	buildToolbarFmt := func(st *toggleFormatState) [3]button.ToggleItem {
		arr := [3]button.ToggleItem{
			{ID: "bold", Label: boldLbl, Icon: icons.Bold(), On: &st.Bold},
			{ID: "italic", Label: italicLbl, Icon: icons.Italic(), On: &st.Italic},
			{ID: "underline", Label: underLbl, Icon: icons.Underline(), On: &st.Underline, Disabled: d.BlockLast},
		}
		if d.Reversed {
			slices.Reverse(arr[:])
		}
		return arr
	}
	buildSearch := func(mc, ww, rx *bool) [3]button.ToggleItem {
		arr := [3]button.ToggleItem{
			{ID: "case", Label: caseLbl, Icon: icons.CaseSensitive(), On: mc},
			{ID: "word", Label: wordLbl, Icon: icons.WholeWord(), On: ww},
			{ID: "regex", Label: regexLbl, Icon: icons.Regex(), On: rx, Disabled: d.BlockLast},
		}
		if d.Reversed {
			slices.Reverse(arr[:])
		}
		return arr
	}

	d.primaryFmt = buildFmt(&d.Bold, &d.Italic, &d.Underline, &d.Strikethrough)
	d.mediumFmt = buildFmt(&d.MediumFormat.Bold, &d.MediumFormat.Italic, &d.MediumFormat.Underline, &d.MediumFormat.Strikethrough)
	d.largeFmt = buildFmt(&d.LargeFormat.Bold, &d.LargeFormat.Italic, &d.LargeFormat.Underline, &d.LargeFormat.Strikethrough)
	d.toolbarFmt = buildToolbarFmt(&d.ToolbarFormat)
	d.primarySearch = buildSearch(&d.MatchCase, &d.WholeWord, &d.Regex)
	d.toolbarSearch = buildSearch(&d.ToolbarSearch.MatchCase, &d.ToolbarSearch.WholeWord, &d.ToolbarSearch.Regex)
}

func toggleGroupFormatSummary(d *toggleGroupDemo, locale string) string {
	var active []string
	if d.Bold {
		active = append(active, toggleGroupCopy(locale, "Bold"))
	}
	if d.Italic {
		active = append(active, toggleGroupCopy(locale, "Italic"))
	}
	if d.Underline {
		active = append(active, toggleGroupCopy(locale, "Underline"))
	}
	if d.Strikethrough {
		active = append(active, toggleGroupCopy(locale, "Strike"))
	}
	if len(active) == 0 {
		return toggleGroupCopy(locale, "NoneActive")
	}
	return strings.Join(active, " · ")
}

func toggleGroupSearchSummary(d *toggleGroupDemo, locale string) string {
	var active []string
	if d.MatchCase {
		active = append(active, toggleGroupCopy(locale, "MatchCase"))
	}
	if d.WholeWord {
		active = append(active, toggleGroupCopy(locale, "WholeWord"))
	}
	if d.Regex {
		active = append(active, toggleGroupCopy(locale, "Regex"))
	}
	if len(active) == 0 {
		return toggleGroupCopy(locale, "DefaultSearch")
	}
	return strings.Join(active, " · ")
}

type toggleSearchCandidate struct {
	loc, snippet string
	matched      bool
}

func toggleGroupSearchCandidates(d *toggleGroupDemo) ([4]toggleSearchCandidate, int) {
	rows := [4]toggleSearchCandidate{
		{loc: "release.go:14", snippet: `tag := "v1.0"`, matched: true},
		{loc: "Legacy.go:29", snippet: `Tag := "V1.0"`, matched: !d.MatchCase},
		{loc: "bundle.go:53", snippet: `pkg := "app_v1.0_x64"`, matched: !d.WholeWord},
		{loc: "semver.go:08", snippet: `ver := "v120"`, matched: d.Regex},
	}
	hits := 0
	for _, row := range rows {
		if row.matched {
			hits++
		}
	}
	return rows, hits
}

func renderToggleGroup(c *ui.Context, index int, d *toggleGroupDemo) {
	locale := c.Locale()
	t := c.Theme()
	d.ensureItems(locale)
	col := ui.Column(c).MinWidth(0).MaxWidth(560).Gap(theme.SpaceControl).AlignItems(ui.Start)
	if index < 2 {
		col.FillWidth()
	}
	col.Children(func() {
		switch index {
		case 0:
			c.Key("formatting")
			button.ToggleGroup(c, d.primaryFmt[:], button.ToggleGroupOptions{
				Label:        d.formatLabel,
				IconOnly:     true,
				Disabled:     d.Disabled,
				ReduceMotion: d.Reduced,
			})
			c.Key("specimen")
			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Padding(12, 14).
				Radius(t.Radius).
				Background(t.Surface.Alpha(.55)).
				Border(1, t.Border.Alpha(.62)).
				Children(func() {
					sample := ui.Text(c, toggleGroupCopy(locale, "Specimen")).
						FontSize(theme.TokensOf(c).Typography.ReadingSize).
						LineHeight(theme.LineHeightBody).
						TextColor(t.Text)
					if d.Bold {
						sample.FontWeight(700)
					}
					if d.Italic {
						sample.Italic()
					}
					if d.Underline {
						sample.Underline()
					}
					if d.Strikethrough {
						sample.Strikethrough()
					}
					ui.Text(c, toggleGroupFormatSummary(d, locale)).
						FontSize(theme.TokensOf(c).Typography.Caption).
						TextColor(t.TextMuted)
				})
		case 1:
			c.Key("search-flags")
			button.ToggleGroup(c, d.primarySearch[:], button.ToggleGroupOptions{
				Label:        d.searchLabel,
				Disabled:     d.Disabled,
				ReduceMotion: d.Reduced,
			})
			c.Key("search-specimen")
			rows, hits := toggleGroupSearchCandidates(d)
			ui.Column(c).FillWidth().MinWidth(0).Gap(8).Padding(12, 14).
				Radius(t.Radius).
				Background(t.Surface.Alpha(.55)).
				Border(1, t.Border.Alpha(.62)).
				Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
							ui.Text(c, "v1.0").Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).
								TextColor(t.Text).Padding(2, 7).Radius(5).
								Background(t.SurfacePressed.Alpha(.7))
							ui.Text(c, toggleGroupSearchSummary(d, locale)).
								FontSize(theme.TokensOf(c).Typography.Caption).
								TextColor(t.TextMuted).
								SingleLine()
						})
						ui.Text(c, fmt.Sprintf("%d / %d", hits, len(rows))).
							Font(theme.TokensOf(c).Typography.MonoFont).
							FontSize(theme.TokensOf(c).Typography.Caption).
							TextColor(t.TextMuted).
							Shrink(0)
					})
					ui.Column(c).FillWidth().Gap(3).Children(func() {
						for idx, row := range rows {
							c.Key(idx)
							line := ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).
								Padding(4, 8).Radius(max(t.Radius-2, 4)).Gap(10)
							fg := t.TextMuted.Alpha(.62)
							locColor := t.TextMuted.Alpha(.5)
							if row.matched {
								line.Background(t.SurfacePressed.Alpha(.52))
								fg = t.Text
								locColor = t.TextMuted
							}
							line.Children(func() {
								ui.Text(c, row.snippet).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(fg).SingleLine()
								ui.Text(c, row.loc).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(locColor).Shrink(0)
							})
						}
					})
				})
		default:
			sizeGroups := []struct {
				size  button.Size
				items []button.ToggleItem
			}{
				{button.Small, d.primaryFmt[:]},
				{button.Medium, d.mediumFmt[:]},
				{button.Large, d.largeFmt[:]},
			}
			for _, sg := range sizeGroups {
				c.Key(sg.size)
				button.ToggleGroup(c, sg.items, button.ToggleGroupOptions{
					Label:        d.formatLabel,
					Size:         sg.size,
					IconOnly:     true,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
				})
			}
			c.Key("toolbar-row")
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				c.Key("style")
				button.ToggleGroup(c, d.toolbarFmt[:], button.ToggleGroupOptions{
					Label:        d.formatLabel,
					Size:         button.Small,
					IconOnly:     true,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
				})
				c.Key("flags")
				button.ToggleGroup(c, d.toolbarSearch[:], button.ToggleGroupOptions{
					Label:        d.searchLabel,
					Size:         button.Small,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
				})
			})
		}
	})
}

func writeToggleGroupItems(b *strings.Builder, indent, name, owner string, items []button.ToggleItem) {
	fields := map[string]string{"case": "MatchCase", "word": "WholeWord", "regex": "Regex", "bold": "Bold", "italic": "Italic", "underline": "Underline", "strike": "Strikethrough"}
	fmt.Fprintf(b, "%s%s := []button.ToggleItem{\n", indent, name)
	for _, item := range items {
		fmt.Fprintf(b, "%s    {ID: %q, Label: %q, Icon: %s, On: &%s.%s, Disabled: %t},\n",
			indent, item.ID, item.Label, iconSource(item.Icon), owner, fields[item.ID], item.Disabled)
	}
	fmt.Fprintf(b, "%s}\n", indent)
}

func toggleGroupCode(index int, d *toggleGroupDemo, locale string) string {
	key := toggleGroupCodeKey{index, locale, d.Disabled, d.BlockLast, d.Reversed, d.Reduced}
	return d.code.get(key, func() string {
		d.ensureItems(locale)
		var b strings.Builder
		b.WriteString("// Retain caller-owned *bool fields on the window model outside View.\n")
		switch index {
		case 1:
			writeToggleGroupItems(&b, "", "items", "model", d.primarySearch[:])
			b.WriteString("c.Key(\"search-flags\")\n")
			fmt.Fprintf(&b, "button.ToggleGroup(c, items, button.ToggleGroupOptions{\n    Label: %q,\n    Disabled: %t, ReduceMotion: %t,\n})", d.searchLabel, d.Disabled, d.Reduced)
		case 2:
			b.WriteString("for i, size := range []button.Size{button.Small, button.Medium, button.Large} {\n")
			writeToggleGroupItems(&b, "    ", "items", "model.Formats[i]", d.primaryFmt[:])
			b.WriteString("    c.Key(size)\n")
			fmt.Fprintf(&b, "    button.ToggleGroup(c, items, button.ToggleGroupOptions{\n        Label: %q, Size: size, IconOnly: true,\n        Disabled: %t, ReduceMotion: %t,\n    })\n}\n", d.formatLabel, d.Disabled, d.Reduced)
			b.WriteString("c.Key(\"toolbar-row\")\nui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {\n")
			writeToggleGroupItems(&b, "    ", "format", "model.ToolbarFormat", d.toolbarFmt[:])
			b.WriteString("    c.Key(\"style\")\n")
			fmt.Fprintf(&b, "    button.ToggleGroup(c, format, button.ToggleGroupOptions{\n        Label: %q, Size: button.Small, IconOnly: true,\n        Disabled: %t, ReduceMotion: %t,\n    })\n", d.formatLabel, d.Disabled, d.Reduced)
			writeToggleGroupItems(&b, "    ", "search", "model.ToolbarSearch", d.toolbarSearch[:])
			b.WriteString("    c.Key(\"flags\")\n")
			fmt.Fprintf(&b, "    button.ToggleGroup(c, search, button.ToggleGroupOptions{\n        Label: %q, Size: button.Small,\n        Disabled: %t, ReduceMotion: %t,\n    })\n})", d.searchLabel, d.Disabled, d.Reduced)
		default:
			writeToggleGroupItems(&b, "", "items", "model", d.primaryFmt[:])
			b.WriteString("c.Key(\"formatting\")\n")
			fmt.Fprintf(&b, "button.ToggleGroup(c, items, button.ToggleGroupOptions{\n    Label: %q, IconOnly: true,\n    Disabled: %t, ReduceMotion: %t,\n})", d.formatLabel, d.Disabled, d.Reduced)
		}
		return b.String()
	})
}

func (s *State) toggleGroupSections(index int) []documentSection {
	d := &s.ToggleGroup.Forms[index]
	return []documentSection{
		{ID: "usage", Title: toggleGroupCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{
				ID:      "usage",
				Label:   toggleGroupCopy(c.Locale(), "Usage"),
				Code:    toggleGroupCode(index, d, c.Locale()),
				Preview: func() { renderToggleGroup(c, index, d) },
				Settings: func() {
					ui.Row(c).Wrap().Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: toggleGroupCopy(c.Locale(), "Disable")})
						checkbox.Checkbox(c, &d.BlockLast, checkbox.Options{Label: toggleGroupCopy(c.Locale(), "BlockLast")})
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: toggleGroupCopy(c.Locale(), "Reduced")})
						checkbox.Checkbox(c, &d.Reversed, checkbox.Options{Label: toggleGroupCopy(c.Locale(), "Reverse")})
					})
				},
			})
		}},
		{ID: "contract", Title: toggleGroupCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, toggleGroupCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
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
		Topic:            "toggle-group",
		sourceFile:       "toggle_group.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.toggleGroupSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.toggleGroupSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
