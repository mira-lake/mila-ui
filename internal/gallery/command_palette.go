package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type commandPaletteDemo struct {
	Palette                               commandpalette.State
	Loading, Failed, NoSearch, ShowScopes *ui.Signal[bool]
	Receipt                               *ui.Signal[string]
	Width                                 *ui.Signal[float32]
	code                                  exampleCodeCache
}

func (d *commandPaletteDemo) init() {
	if d.Width != nil {
		return
	}
	d.Palette = *commandpalette.NewState()
	d.Width = ui.NewSignal(float32(0))
	d.Loading, d.Failed = ui.NewSignal(false), ui.NewSignal(false)
	d.NoSearch, d.ShowScopes = ui.NewSignal(false), ui.NewSignal(false)
	d.Receipt = ui.NewSignal("")
}

func (d *commandPaletteDemo) isOpen() bool {
	return d.Palette.Open != nil && d.Palette.Open.Peek()
}

func (d *commandPaletteDemo) open() {
	d.Palette.Query.Set("")
	d.Palette.Open.Set(true)
}

// The gallery's window shortcut still applies outside this specimen.

func (d *commandPaletteDemo) shortcuts(scope ui.Element) {
	scope.OnShortcut(ui.Cmd, ui.KeyK, d.open)
	if ui.Ctrl != ui.Cmd {
		scope.OnShortcut(ui.Ctrl, ui.KeyK, d.open)
	}
}

type commandPaletteCodeKey struct {
	Language                              string
	Width                                 float32
	Loading, Failed, NoSearch, ShowScopes bool
}

type commandPaletteFamily struct{ Form, Module, Preview commandPaletteDemo }

func paletteCopy(language, key string) string { return galleryText(language, "palette"+key) }

var paletteItemIDs = []string{"new-note", "new-folder", "search", "switch", "theme", "outline", "review", "release", "home", "inbox", "notes", "projects", "calendar", "timeline", "people"}

func paletteItems(language string) []commandpalette.Item {
	glyphs := []*ui.SVG{icons.Plus(), icons.FolderPlus(), icons.Search(), icons.ArrowLeftRight(), icons.Sun(), icons.CircleDot(), icons.Circle(), icons.CircleDot(), icons.House(), icons.Inbox(), icons.FileText(), icons.Folder(), icons.Calendar(), icons.List(), icons.Users()}
	result := make([]commandpalette.Item, len(paletteItemIDs))
	for i, id := range paletteItemIDs {
		group, scope := "Suggestions", "suggestions"
		if i >= 5 {
			group, scope = "Recent", "recent"
		}
		if i >= 8 {
			group, scope = "Navigation", "navigation"
		}
		result[i] = commandpalette.Item{ID: id, Label: paletteCopy(language, fmt.Sprintf("Item%d", i)), Group: paletteCopy(language, group), Scope: scope, Icon: glyphs[i]}
	}
	result[0].Shortcut = []string{"N"}
	result[1].Shortcut = []string{"P"}
	result[2].Shortcut = []string{"/"}
	result[4].Shortcut = []string{"Ctrl", "⇧", "L"}
	result[5].IconColor = &style.Palette.Success
	result[7].IconColor = &style.Palette.Warning
	result[5].Meta = "DOC-109"
	result[6].Meta = "DOC-118"
	result[7].Meta = "REL-103"
	for i, key := range []string{"H", "I", "N", "P", "C"} {
		result[8+i].Shortcut = []string{"G", key}
	}
	return result
}

func renderCommandPalette(d *commandPaletteDemo, compact bool) {
	d.init()
	c := ui.Current()
	var curItems []commandpalette.Item
	itemsVer := memoVersion(func() bool {
		curItems = paletteItems(c.Locale())
		return true
	})
	getItems := func() []commandpalette.Item { itemsVer.Get(); return curItems }
	peekItems := func() []commandpalette.Item { itemsVer.Peek(); return curItems }
	scope := ui.Column().Style(style.MinWidth(0), style.MaxWidth(520), style.Align(style.Center), style.Gap(12))
	d.shortcuts(scope)
	scope.Children(func() {
		if !compact {
			ui.Text(func() string { return paletteCopy(c.Locale(), "Hint") }).Style(paintutil.BodySize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.55))
		}
		ui.Row().Children(func() {
			button.Button(func() string { return paletteCopy(c.Locale(), "Open") }, button.Options{Style: button.Style{Variant: button.Neutral}}).OnClick(d.open)
		})
		if !compact {
			ui.Show(textDiffers(d.Receipt, ""), func() {
				ui.Text(d.Receipt).Role(ui.RoleStatus).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
			})
		}
	})
	scopes := func() []commandpalette.Scope {
		if !d.ShowScopes.Get() {
			return nil
		}
		language := c.Locale()
		return []commandpalette.Scope{
			{ID: "", Label: paletteCopy(language, "ScopeAll")},
			{ID: "suggestions", Label: paletteCopy(language, "Suggestions")},
			{ID: "recent", Label: paletteCopy(language, "Recent")},
			{ID: "navigation", Label: paletteCopy(language, "Navigation")},
		}
	}
	// A nil search handler gives Tab back to native focus traversal.
	paletteKey := func() uint64 {
		k := uint64(math.Float32bits(d.Width.Get())) << 1
		if d.NoSearch.Get() {
			k |= 1
		}
		return k
	}
	ui.DynamicOn(paletteKey, func(_ uint64) {
		o := commandpalette.Options{
			Width: d.Width.Peek(), Loading: d.Loading.Get,
			Error: func() string {
				if d.Failed.Get() {
					return paletteCopy(c.Locale(), "Error")
				}
				return ""
			},
			Scopes: scopes,
			OnChoose: func(id string) {
				for _, item := range peekItems() {
					if item.ID == id {
						d.Receipt.Set(paletteCopy(c.Locale(), "Chosen") + item.Label)
						return
					}
				}
			},
		}
		if !d.NoSearch.Peek() {
			o.OnSearch = func(query string) { d.Receipt.Set(paletteCopy(c.Locale(), "SearchRequested") + query) }
		}
		commandpalette.Palette(&d.Palette, getItems, o)
	})
}

func (s *State) commandPaletteSections() documentDetail {
	d := &s.CommandPalettes.Form
	if s.Browser.ModuleStageOnly {
		d = &s.CommandPalettes.Module
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: paletteCopy(s.locale, "Title"),
			Preview: func(_ float32) {
				renderCommandPalette(d, false)
			},
			Settings: func() {
				c := ui.Current()
				label := func(key string) func() string { return func() string { return paletteCopy(c.Locale(), key) } }
				scope := ui.Column().Style(style.Gap(12))
				d.shortcuts(scope)
				scope.Children(func() {
					checkbox.Checkbox(d.Loading, checkbox.Options{Label: label("Loading")})
					checkbox.Checkbox(d.Failed, checkbox.Options{Label: label("Failed")})
					checkbox.Checkbox(d.NoSearch, checkbox.Options{Label: label("NoSearch")})
					checkbox.Checkbox(d.ShowScopes, checkbox.Options{Label: label("ShowScopes")})
					ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
						ui.Text(func() string { return galleryText(c.Locale(), "dialogWidth") }).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
						for _, width := range []float32{400, 640} {
							width := width
							active := func() bool { w := d.Width.Get(); return w == width || (w == 0 && width == 640) }
							variant := func() button.Variant {
								if active() {
									return button.Neutral
								}
								return button.Quiet
							}
							ui.DynamicOn(variant, func(v button.Variant) {
								button.Button(fmt.Sprintf("%.0f px", width), button.Options{Style: button.Style{Size: button.Small, Variant: v}}).Checked(active).OnClick(func() { d.Width.Set(width) })
							})
						}
					})
				})
			},
		}},
		BuildCode: func() string { return d.source(s.locale) },
	}
}

func commandPaletteCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 450, ID: "command-palette", Name: paletteCopy("zh-Hans", "Title"), ShortName: paletteCopy("zh-Hans", "Title"), Purpose: paletteCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "命令面板", Category: "布局与容器", Topic: "command-palette", Guide: "command-palette", sourceFile: "command_palette.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.commandPaletteSections() },
	}
}

func (d *commandPaletteDemo) source(language string) string {
	d.init()
	cacheKey := commandPaletteCodeKey{language, d.Width.Get(), d.Loading.Get(), d.Failed.Get(), d.NoSearch.Get(), d.ShowScopes.Get()}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.store(cacheKey, d.buildSource(language))
}

func (d *commandPaletteDemo) buildSource(language string) string {
	var entries strings.Builder
	for i, item := range paletteItems(language) {
		fmt.Fprintf(&entries, "        {ID: %q, Label: %q, Group: %q", item.ID, item.Label, item.Group)
		if d.ShowScopes.Get() && item.Scope != "" {
			fmt.Fprintf(&entries, ", Scope: %q", item.Scope)
		}
		fmt.Fprintf(&entries, ", Icon: %s", iconSource(item.Icon))
		if i == 5 {
			fmt.Fprint(&entries, ", IconColor: &style.Palette.Success")
		}
		if i == 7 {
			fmt.Fprint(&entries, ", IconColor: &style.Palette.Warning")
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
	if !d.NoSearch.Get() {
		search = fmt.Sprintf("\n    options.OnSearch = func(query string) { m.Receipt.Set(%q + query) }", paletteCopy(language, "SearchRequested"))
	}
	scopes := ""
	if d.ShowScopes.Get() {
		scopes = fmt.Sprintf(`
    options.Scopes = func() []commandpalette.Scope {
        return []commandpalette.Scope{
            {ID: "", Label: %q},
            {ID: "suggestions", Label: %q},
            {ID: "recent", Label: %q},
            {ID: "navigation", Label: %q},
        }
    }`, paletteCopy(language, "ScopeAll"), paletteCopy(language, "Suggestions"), paletteCopy(language, "Recent"), paletteCopy(language, "Navigation"))
	}
	errorText := ""
	if d.Failed.Get() {
		errorText = paletteCopy(language, "Error")
	}
	loadingExpr := "prop.False"
	if d.Loading.Get() {
		loadingExpr = "prop.True"
	}
	return fmt.Sprintf(`import (
    "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/button"
    "github.com/mira-lake/mila-ui/ui/commandpalette"
    "github.com/mira-lake/mila-ui/ui/icons"
    "github.com/mira-lake/mila-ui/ui/prop"
)

type CommandPaletteExample struct {
    Palette commandpalette.State
    Receipt *ui.Signal[string]
}

func (m *CommandPaletteExample) View() {
    if m.Receipt == nil { m.Receipt = ui.NewSignal("") }
    items := []commandpalette.Item{
%s    }
    open := func() { m.Palette.Query.Set(""); m.Palette.Open.Set(true) }
    ui.Column().Style(style.Gap(12)).Children(func() {
        button.Button(%q, button.Options{Style: button.Style{Variant: button.Neutral}}).OnClick(open)
        ui.Show(func() bool { return m.Receipt.Get() != "" }, func() {
            ui.Text(m.Receipt).Role(ui.RoleStatus)
        })
    })
    ui.Shortcut(ui.Cmd, ui.KeyK, open)
    if ui.Ctrl != ui.Cmd { ui.Shortcut(ui.Ctrl, ui.KeyK, open) }
    options := commandpalette.Options{Width: %.0f, Loading: %s, Error: prop.Str(%q),
        OnChoose: func(id string) {
            // Replace this receipt with the host's command dispatch.
            for _, item := range items { if item.ID == id { m.Receipt.Set(%q + item.Label); return } }
        },
    }%s%s
    commandpalette.Palette(&m.Palette, items, options)
}
`, entries.String(), paletteCopy(language, "Open"), d.Width.Get(), loadingExpr, errorText, paletteCopy(language, "Chosen"), search, scopes)
}
