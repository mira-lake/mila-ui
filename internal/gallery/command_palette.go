package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type commandPaletteDemo struct {
	Palette                   commandpalette.State
	Loading, Failed, NoSearch bool
	Receipt                   string
	Width                     float32
	code                      exampleCodeCache[commandPaletteCodeKey]
}
type commandPaletteCodeKey struct {
	Language                  string
	Width                     float32
	Loading, Failed, NoSearch bool
}

type commandPaletteFamily struct{ Form, Module, Preview commandPaletteDemo }

func paletteCopy(language, key string) string { return galleryText(language, "palette"+key) }

var paletteItemIDs = []string{"new-note", "new-folder", "search", "switch", "theme", "outline", "review", "release", "home", "inbox", "notes", "projects", "calendar", "timeline", "people"}

func paletteItems(language string) []commandpalette.Item {
	glyphs := []*ui.SVG{icons.Plus(), icons.FolderPlus(), icons.Search(), icons.ArrowLeftRight(), icons.Sun(), icons.CircleDot(), icons.Circle(), icons.CircleDot(), icons.House(), icons.Inbox(), icons.FileText(), icons.Folder(), icons.Calendar(), icons.List(), icons.Users()}
	result := make([]commandpalette.Item, len(paletteItemIDs))
	for i, id := range paletteItemIDs {
		group := "Suggestions"
		if i >= 5 {
			group = "Recent"
		}
		if i >= 8 {
			group = "Navigation"
		}
		result[i] = commandpalette.Item{ID: id, Label: paletteCopy(language, fmt.Sprintf("Item%d", i)), Group: paletteCopy(language, group), Icon: glyphs[i]}
	}
	result[0].Shortcut = []string{"N"}
	result[1].Shortcut = []string{"P"}
	result[2].Shortcut = []string{"/"}
	result[4].Shortcut = []string{"Ctrl", "⇧", "L"}
	result[5].Meta = "DOC-109"
	result[6].Meta = "DOC-118"
	result[7].Meta = "REL-103"
	for i, key := range []string{"H", "I", "N", "P", "C"} {
		result[8+i].Shortcut = []string{"G", key}
	}
	return result
}
func renderCommandPalette(c *ui.Context, d *commandPaletteDemo, compact bool) {
	language := c.Locale()
	items := paletteItems(language)
	items[5].IconColor = &c.Theme().Success
	items[7].IconColor = &c.Theme().Warning
	open := func() { d.Palette.Query = ""; d.Palette.Open = true }
	ui.Column(c).MinWidth(0).MaxWidth(520).AlignItems(ui.Center).Gap(12).Children(func() {
		if !compact {
			ui.Text(c, paletteCopy(language, "Hint")).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.55)
		}
		ui.Row(c).Children(func() {
			button.StyleButton(c, ui.Button(c, paletteCopy(language, "Open")), button.Style{Variant: button.Neutral}).OnClick(open)
		})
		if !compact && d.Receipt != "" {
			ui.Text(c, d.Receipt).Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		}
	})
	// The shortcut belongs to this visible demonstration's scope.
	c.OnShortcut(ui.Ctrl, ui.KeyK, open)
	c.OnShortcut(ui.Cmd, ui.KeyK, open)
	o := commandpalette.Options{Width: d.Width, Loading: d.Loading, OnChoose: func(id string) {
		for _, item := range items {
			if item.ID == id {
				d.Receipt = paletteCopy(language, "Chosen") + item.Label
				return
			}
		}
	}}
	if d.Failed {
		o.Error = paletteCopy(language, "Error")
	}
	if !d.NoSearch {
		o.OnSearch = func(query string) { d.Receipt = paletteCopy(language, "SearchRequested") + query }
	}
	c.Key(d)
	commandpalette.Palette(c, &d.Palette, items, o)
}
func (s *State) commandPaletteSections() []documentSection {
	d := &s.CommandPalettes.Form
	if s.Browser.ModuleStageOnly {
		d = &s.CommandPalettes.Module
	}
	return []documentSection{
		{ID: "usage", Title: paletteCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source(c.Locale())
			}
			s.documentExample(c, documentExampleOptions{ID: "command-palette", Label: paletteCopy(c.Locale(), "Title"), Code: code, Preview: func() { renderCommandPalette(c, d, false) }, Settings: func() {
				ui.Column(c).Gap(12).Children(func() {
					checkbox.Checkbox(c, &d.Loading, checkbox.Options{Label: paletteCopy(c.Locale(), "Loading")})
					checkbox.Checkbox(c, &d.Failed, checkbox.Options{Label: paletteCopy(c.Locale(), "Failed")})
					checkbox.Checkbox(c, &d.NoSearch, checkbox.Options{Label: paletteCopy(c.Locale(), "NoSearch")})
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, galleryText(c.Locale(), "dialogWidth")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						for _, width := range []float32{400, 640} {
							c.Key(width)
							active := d.Width == width || (d.Width == 0 && width == 640)
							variant := button.Quiet
							if active {
								variant = button.Neutral
							}
							button.StyleButton(c, ui.Button(c, fmt.Sprintf("%.0f px", width)), button.Style{Size: button.Small, Variant: variant}).Checked(active).OnClick(func() { d.Width = width })
						}
					})
				})
			}})
		}},
		{ID: "contract", Title: paletteCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, paletteCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}
func commandPaletteCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 450, ID: "command-palette", Name: paletteCopy("zh-Hans", "Title"), ShortName: paletteCopy("zh-Hans", "Title"), Purpose: paletteCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "命令面板", Category: "布局与容器", Topic: "command-palette", sourceFile: "command_palette.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.commandPaletteSections() },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.commandPaletteSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
	}
}

func (d *commandPaletteDemo) source(language string) string {
	return d.code.get(commandPaletteCodeKey{language, d.Width, d.Loading, d.Failed, d.NoSearch}, func() string { return d.buildSource(language) })
}

func (d *commandPaletteDemo) buildSource(language string) string {
	var entries strings.Builder
	for i, item := range paletteItems(language) {
		fmt.Fprintf(&entries, "        {ID: %q, Label: %q, Group: %q, Icon: %s", item.ID, item.Label, item.Group, iconSource(item.Icon))
		if i == 5 {
			fmt.Fprint(&entries, ", IconColor: &c.Theme().Success")
		}
		if i == 7 {
			fmt.Fprint(&entries, ", IconColor: &c.Theme().Warning")
		}
		if item.Meta != "" {
			fmt.Fprintf(&entries, ", Meta: %q", item.Meta)
		}
		if len(item.Shortcut) > 0 {
			fmt.Fprint(&entries, ", Shortcut: []string{")
			for _, key := range item.Shortcut {
				fmt.Fprintf(&entries, "%q,", key)
			}
			fmt.Fprint(&entries, "}")
		}
		fmt.Fprintln(&entries, "},")
	}
	search := ""
	if !d.NoSearch {
		search = fmt.Sprintf("\n    options.OnSearch = func(query string) { m.Receipt = %q + query }", paletteCopy(language, "SearchRequested"))
	}
	errorText := ""
	if d.Failed {
		errorText = paletteCopy(language, "Error")
	}
	return fmt.Sprintf(`import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/button"
    "github.com/mira-lake/mila-ui/ui/commandpalette"
    "github.com/mira-lake/mila-ui/ui/icons"
)

type CommandPaletteExample struct {
    Palette commandpalette.State
    Receipt string
}

func (m *CommandPaletteExample) View(c *ui.Context) {
    items := []commandpalette.Item{
%s    }
    open := func() { m.Palette.Query = ""; m.Palette.Open = true }
    ui.Column(c).Gap(12).Children(func() {
        button.StyleButton(c, ui.Button(c, %q), button.Style{Variant: button.Neutral}).OnClick(open)
        if m.Receipt != "" { ui.Text(c, m.Receipt).Role(ui.RoleStatus) }
    })
    c.OnShortcut(ui.Ctrl, ui.KeyK, open)
    c.OnShortcut(ui.Cmd, ui.KeyK, open)
    options := commandpalette.Options{Width: %.0f, Loading: %t, Error: %q,
        OnChoose: func(id string) {
            // Replace this receipt with the host's command dispatch.
            for _, item := range items { if item.ID == id { m.Receipt = %q + item.Label; return } }
        },
    }%s
    c.Key("palette")
    commandpalette.Palette(c, &m.Palette, items, options)
}
`, entries.String(), paletteCopy(language, "Open"), d.Width, d.Loading, errorText, paletteCopy(language, "Chosen"), search)
}
