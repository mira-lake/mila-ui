package gallery

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var codeBlockIDs = []string{"code-block-basic", "code-block-numbers", "code-block-wrap", "code-block-collapse", "code-block-languages", "code-block-toolbar", "code-block-highlight", "code-block-updates", "code-block-large", "code-block-themes", "code-block-theme-comparison"}

func codeBlockIndex(id string) int { return slices.Index(codeBlockIDs, id) }

type codeBlockFamily struct{ Forms, Previews, Modules [11]*codeBlockDemo }

type codeBlockDemo struct {
	Readers            map[string]*codeblock.State
	Language           string
	Source             string
	Unknown, Highlight bool
	Step               int
	Style              string
	ColorMode          string
	code               exampleCodeCache[codeBlockConfig]
}

type codeBlockConfig struct {
	Index                    int
	Language                 string
	Wrap, Numbers, Collapsed bool
	Highlight                bool
	Style                    codeblock.CodeStyle
	ColorMode                codeblock.CodeColorMode
	Comparison               [len(codeBlockComparisonStyles)]codeBlockReaderConfig
}

type codeBlockReaderConfig struct{ Wrap, Numbers, Collapsed bool }

func (f *codeBlockFamily) form(index int, preview bool) *codeBlockDemo {
	forms := &f.Forms
	if preview {
		forms = &f.Previews
	}
	if forms[index] == nil {
		forms[index] = newCodeBlockDemo(index)
	}
	return forms[index]
}

func (f *codeBlockFamily) module(index int) *codeBlockDemo {
	if f.Modules[index] == nil {
		f.Modules[index] = newCodeBlockDemo(index)
	}
	return f.Modules[index]
}

func newCodeBlockDemo(index int) *codeBlockDemo {
	d := &codeBlockDemo{Readers: map[string]*codeblock.State{}, Language: "go", Highlight: true, Style: "mila", ColorMode: "auto"}
	switch index {
	case 2:
		d.Language = "typescript"
		d.Source = "// A long line keeps its original spaces and URL.\nexport const report = { title: \"中文与 English\", url: \"https://example.test/reports/a-long-original-path?format=json&include=metadata&locale=zh-CN\", columns: [\"name\", \"duration\", \"status\", \"details\"] };\n"
	case 3:
		d.Language = "json"
		d.Source = "{\r\n  \"title\": \"保留原始换行\",  \r\n  \"enabled\": true,\n  \"amount\": 9007199254740993,\r\n  \"items\": [\"code\", \"原文\"]\r\n}\r\n"
	case 7:
		d.Source = codeBlockUpdateStart
	case 9:
		d.Style = "classic"
	case 8:
		d.Language = "typescript"
		var b strings.Builder
		b.Grow(440000)
		for i := 1; i <= 10000; i++ {
			fmt.Fprintf(&b, "export const item%05d = \"value%05d\";", i, i)
			if i != 10000 {
				b.WriteByte('\n')
			}
		}
		d.Source = b.String()
	}
	r := d.reader(index)
	r.Wrap = index == 2 || index == 10
	r.LineNumbers = index == 1 || index == 6 || index == 8
	return d
}

func (d *codeBlockDemo) reader(index int) *codeblock.State {
	key := "default"
	if index == 4 || index >= 9 {
		key = d.Language
	}
	if d.Readers[key] == nil {
		d.Readers[key] = &codeblock.State{}
	}
	return d.Readers[key]
}

func codeBlockCopy(language, key string) string { return galleryText(language, "codeBlock"+key) }

func (d *codeBlockDemo) presentation(index int) (string, codeblock.Options) {
	language := d.Language
	if language == "plain" {
		language = ""
	}
	if d.Unknown {
		language = "unknown-language"
	}
	source := d.Source
	if source == "" {
		source = codeBlockSamples[d.Language]
	}
	mode := codeblock.CodeColorMode(d.ColorMode)
	if d.ColorMode == "auto" {
		mode = codeblock.CodeColorAuto
	}
	o := codeblock.Options{Style: codeblock.CodeStyle(d.Style), ColorMode: mode, Title: codeBlockFilename(d.Language), Language: language, Copy: true}
	if index == 2 {
		o.Height = 200
	}
	if index == 3 {
		o.Title, o.Collapsible, o.Height = "original.json", true, 180
	}
	if index == 5 {
		o.Controls, o.Collapsible = true, true
	}
	if index == 6 && d.Highlight {
		o.Highlights = []codeblock.CodeLineRange{{First: 4, Last: 6}, {First: 10, Last: 10}}
	}
	if index >= 9 {
		o.Controls, o.Collapsible, o.Height = true, true, 240
	}
	if index == 8 {
		o.Title, o.Height, o.Controls = "large.ts", 300, true
	}
	return source, o
}

func renderCodeBlock(c *ui.Context, index int, d *codeBlockDemo) {
	renderCodeBlockWithStyle(c, index, d, codeblock.CodeStyleAuto)
}

func renderCodeBlockWithStyle(c *ui.Context, index int, d *codeBlockDemo, globalStyle codeblock.CodeStyle) {
	source, o := d.presentation(index)
	if index < 9 && globalStyle != codeblock.CodeStyleAuto {
		o.Style = globalStyle
	}
	if index == 10 {
		ui.Column(c).FillWidth().Gap(24).Children(func() {
			for _, style := range codeBlockComparisonStyles {
				ui.Column(c.Key(style.ID)).FillWidth().Gap(8).Children(func() {
					ui.Text(c, style.Label).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500)
					o.Style = codeblock.CodeStyle(style.ID)
					codeblock.CodeBlock(c.Key("reader"), d.comparisonReader(style.ID), codeBlockSamples[d.Language], o)
				})
			}
		})
		return
	}
	if index == 5 {
		services := c.Services()
		filename := o.Title
		o.Actions = func(c *ui.Context) {
			button.IconButton(c, codeBlockCopy(c.Locale(), "CopyName"), icons.FileText(), button.Style{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().OnClick(func() { services.WriteClipboard(filename) })
		}
	}
	key := "default"
	if index == 4 || index >= 9 {
		key = d.Language
	}
	codeblock.CodeBlock(c.Key(key), d.reader(index), source, o)
}

func codeBlockCode(index int, d *codeBlockDemo) string {
	r := d.reader(index)
	_, o := d.presentation(index)
	key := codeBlockConfig{Index: index, Language: o.Language, Wrap: r.Wrap, Numbers: r.LineNumbers, Collapsed: r.Collapsed, Highlight: d.Highlight, Style: o.Style, ColorMode: o.ColorMode}
	if index == 10 {
		for i, style := range codeBlockComparisonStyles {
			r := d.comparisonReader(style.ID)
			key.Comparison[i] = codeBlockReaderConfig{r.Wrap, r.LineNumbers, r.Collapsed}
		}
	}
	return d.code.get(key, func() string {
		extra := ""
		if index >= 9 {
			extra += fmt.Sprintf("    Style: %s, ColorMode: %s,\n", codeStyleConstant(o.Style), codeColorConstant(o.ColorMode))
		}
		if o.Height > 0 {
			extra += fmt.Sprintf("    Height: %g,\n", o.Height)
		}
		if len(o.Highlights) > 0 {
			extra += "    Highlights: []codeblock.CodeLineRange{{First: 4, Last: 6}, {First: 10, Last: 10}},\n"
		}
		if index == 5 {
			extra += `    Actions: func(c *ui.Context) {
        services := c.Services()
        button.IconButton(c, "Copy filename", icons.FileText(), button.Style{Variant: button.Quiet, Size: button.Small}).
            Size(24, 24).KeepFocus().OnClick(func() { services.WriteClipboard("greet.go") })
    },
`
		}
		if index == 10 {
			return fmt.Sprintf(`// Retain one reader for each comparison panel and original object.
readers := [3]codeblock.State{
    {Wrap: %t, LineNumbers: %t, Collapsed: %t},
    {Wrap: %t, LineNumbers: %t, Collapsed: %t},
    {Wrap: %t, LineNumbers: %t, Collapsed: %t},
}
styles := []codeblock.CodeStyle{codeblock.CodeStyleMila, codeblock.CodeStyleClassic, codeblock.CodeStyleCatppuccin}
// In View; the host supplies the same exact source to all panels.
ui.Column(c).FillWidth().Gap(24).Children(func() {
    for i, style := range styles {
        codeblock.CodeBlock(c.Key(string(style)), &readers[i], source, codeblock.Options{
            Title: %s, Language: %s, Style: style, ColorMode: %s,
            Copy: true, Controls: true, Collapsible: true, Height: 240,
        })
    }
})`, key.Comparison[0].Wrap, key.Comparison[0].Numbers, key.Comparison[0].Collapsed,
				key.Comparison[1].Wrap, key.Comparison[1].Numbers, key.Comparison[1].Collapsed,
				key.Comparison[2].Wrap, key.Comparison[2].Numbers, key.Comparison[2].Collapsed,
				strconv.Quote(o.Title), strconv.Quote(o.Language), codeColorConstant(o.ColorMode))
		}
		return fmt.Sprintf("// Retain this state per original code object and window.\nstate := codeblock.State{Wrap: %t, LineNumbers: %t, Collapsed: %t}\n\n// In View, under a stable key. source is the host's exact snapshot.\ncodeblock.CodeBlock(c, &state, source, codeblock.Options{\n    Title: %s, Language: %s, Copy: true,\n    Collapsible: %t, Controls: %t,\n%s})", r.Wrap, r.LineNumbers, r.Collapsed, strconv.Quote(o.Title), strconv.Quote(o.Language), o.Collapsible, o.Controls, extra)
	})
}

func (s *State) codeBlockSections(index int) []documentSection {
	var d *codeBlockDemo
	if s.Browser.ModuleStageOnly {
		d = s.CodeBlocks.module(index)
	} else {
		d = s.CodeBlocks.form(index, false)
	}
	return []documentSection{{ID: "usage", Title: codeBlockCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		r := d.reader(index)
		opts := documentExampleOptions{ID: "usage", Label: codeBlockCopy(c.Locale(), "Usage"), Code: codeBlockCode(index, d),
			Preview: func() {
				ui.Column(c).FillWidth().MaxWidth(720).Children(func() { renderCodeBlockWithStyle(c, index, d, s.codeStyle) })
			},
			Settings: func() {
				ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
					if index != 10 {
						checkbox.Checkbox(c, &r.Wrap, checkbox.Options{Label: codeBlockCopy(c.Locale(), "Wrap")})
						checkbox.Checkbox(c, &r.LineNumbers, checkbox.Options{Label: codeBlockCopy(c.Locale(), "Numbers")})
					}
					if index == 6 {
						checkbox.Checkbox(c, &d.Highlight, checkbox.Options{Label: codeBlockCopy(c.Locale(), "Highlight")})
					}
					if index == 4 {
						checkbox.Checkbox(c, &d.Unknown, checkbox.Options{Label: codeBlockCopy(c.Locale(), "Unknown")})
					}
				})
				if index == 4 || index >= 9 {
					choices := []picker.SelectOption{}
					for _, language := range []string{"go", "typescript", "json", "python", "yaml", "shell", "rust", "css", "sql", "markdown", "plain"} {
						name := language
						if language == "plain" {
							name = codeBlockCopy(c.Locale(), "Plain")
						}
						choices = append(choices, picker.SelectOption{ID: language, Label: name})
					}
					picker.Select(c, &d.Language, choices, picker.SelectOptions{Label: codeBlockCopy(c.Locale(), "Language")}).Width(220).AlignSelf(ui.Start)
				}
				if index >= 9 {
					if index == 9 {
						picker.Select(c, &d.Style, codeBlockStyles, picker.SelectOptions{Label: codeBlockCopy(c.Locale(), "Theme")}).Width(220).AlignSelf(ui.Start)
					}
					modes := []picker.SelectOption{{ID: "auto", Label: codeBlockCopy(c.Locale(), "ModeAuto")}, {ID: "light", Label: codeBlockCopy(c.Locale(), "ModeLight")}, {ID: "dark", Label: codeBlockCopy(c.Locale(), "ModeDark")}}
					picker.Select(c, &d.ColorMode, modes, picker.SelectOptions{Label: codeBlockCopy(c.Locale(), "ColorMode")}).Width(220).AlignSelf(ui.Start)
				}
				if index == 7 {
					ui.Row(c).Wrap().Gap(8).Children(func() {
						button.Button(c, codeBlockCopy(c.Locale(), "Append"), button.Options{Style: button.Style{Disabled: d.Step == len(codeBlockUpdateParts)}}).OnClick(func() {
							d.Source += codeBlockUpdateParts[d.Step]
							d.Step++
						})
						button.Button(c, codeBlockCopy(c.Locale(), "Reset"), button.Options{}).OnClick(func() { d.Source, d.Step = codeBlockUpdateStart, 0 })
					})
				}
				if index == 8 {
					ui.Row(c).Wrap().Gap(8).Children(func() {
						button.Button(c, codeBlockCopy(c.Locale(), "MidLine"), button.Options{}).OnClick(func() { r.ScrollTo(5000) })
						button.Button(c, codeBlockCopy(c.Locale(), "LastLine"), button.Options{}).OnClick(func() { r.ScrollTo(10000) })
					})
				}
			},
		}
		if index == 4 && d.Unknown {
			opts.Feedback = func() {
				ui.Text(c, codeBlockCopy(c.Locale(), "PlainFallback")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
			}
		}
		s.documentExample(c, opts)
	}}, {ID: "contract", Title: codeBlockCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, codeBlockCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}}}
}

func codeBlockCatalogEntry(index int) CatalogEntry {
	id := codeBlockIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 316 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "代码展示", Category: "阅读与媒体", Topic: "code-block", sourceFile: "code_block.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.codeBlockSections(index) {
				section.Body(c, d.ContentWidth)
			}
		}, sections: func(s *State) []documentSection { return s.codeBlockSections(index) }}
}

func codeBlockFilename(language string) string {
	return codeBlockFilenames[language]
}

var codeBlockFilenames = map[string]string{"go": "greet.go", "typescript": "report.tsx", "json": "config.json", "python": "greet.py", "yaml": "config.yaml", "shell": "run.sh", "rust": "main.rs", "css": "theme.css", "sql": "query.sql", "markdown": "README.md", "plain": "notes.txt"}

const codeBlockUpdateStart = "package sample\n\n// A snapshot can arrive in several parts.\nfunc answer() int {\n"

var codeBlockUpdateParts = []string{"\tvalue := 40\n", "\tvalue += 2\n", "\treturn value\n}\n"}

var codeBlockSamples = map[string]string{
	"go": `package sample

// Greet keeps the original Unicode text.
func Greet(name string) string {
	if name == "" {
		return "你好，世界"
	}

	message := "Hello, " + name
	return message
}
`,
	"typescript": `type Report = { title: string; count: number };

export function summarize(report: Report): string {
  // Keep whitespace and the original Unicode text.
  return report.title + ": " + report.count;
}

const current: Report = { title: "本轮结果", count: 42 };
`,
	"json":     "{\n  \"name\": \"代码展示\",\n  \"enabled\": true,\n  \"count\": 42,\n  \"tags\": [\"原文\", \"code\"]\n}\n",
	"python":   "from pathlib import Path\n\ndef greet(name: str) -> str:\n    # 原始 Unicode 文本\n    return f\"Hello, {name}\"\n\nprint(greet(\"世界\"))\n",
	"yaml":     "name: code-display\nenabled: true\n# Original names stay unchanged.\nitems:\n  - name: 原文\n    count: 42\n",
	"shell":    "#!/usr/bin/env bash\nset -euo pipefail\n\nname=\"世界\"\nprintf 'Hello, %s\\n' \"$name\"\n",
	"rust":     "fn greet(name: &str) -> String {\n    // 保留原始文本\n    format!(\"Hello, {}\", name)\n}\n\nfn main() {\n    println!(\"{}\", greet(\"世界\"));\n}\n",
	"css":      ":root {\n  --accent: #4b87c7;\n}\n\n.code {\n  color: var(--accent);\n  font-family: monospace;\n}\n",
	"sql":      "-- Read a declared snapshot.\nSELECT name, COUNT(*) AS total\nFROM example_items\nWHERE status = 'ready'\nGROUP BY name\nORDER BY total DESC;\n",
	"markdown": "# Code display\n\nRead **original text** with a shared theme.\n\n- language\n- selection\n- copy\n\n[Reference](https://example.test)\n",
	"plain":    "原始文本 · Plain text\n\n  Keep leading spaces.\nKeep trailing spaces.  \n\\n is a literal escape here.\n",
}

var codeBlockComparisonStyles = [...]picker.SelectOption{
	{ID: string(codeblock.CodeStyleMila), Label: "Mila"},
	{ID: string(codeblock.CodeStyleClassic), Label: "VS Code Classic"},
	{ID: string(codeblock.CodeStyleCatppuccin), Label: "Catppuccin"},
}

var codeBlockStyles = slices.Concat(codeBlockComparisonStyles[:], []picker.SelectOption{
	{ID: string(codeblock.CodeStyleGitHub), Label: "GitHub"},
	{ID: string(codeblock.CodeStyleTokyoNight), Label: "Tokyo Night"},
	{ID: string(codeblock.CodeStyleDracula), Label: "Dracula"},
})

func codeStyleConstant(style codeblock.CodeStyle) string {
	switch style {
	case codeblock.CodeStyleClassic:
		return "codeblock.CodeStyleClassic"
	case codeblock.CodeStyleCatppuccin:
		return "codeblock.CodeStyleCatppuccin"
	case codeblock.CodeStyleGitHub:
		return "codeblock.CodeStyleGitHub"
	case codeblock.CodeStyleTokyoNight:
		return "codeblock.CodeStyleTokyoNight"
	case codeblock.CodeStyleDracula:
		return "codeblock.CodeStyleDracula"
	default:
		return "codeblock.CodeStyleMila"
	}
}
func codeColorConstant(mode codeblock.CodeColorMode) string {
	switch mode {
	case codeblock.CodeColorLight:
		return "codeblock.CodeColorLight"
	case codeblock.CodeColorDark:
		return "codeblock.CodeColorDark"
	default:
		return "codeblock.CodeColorAuto"
	}
}

func (d *codeBlockDemo) comparisonReader(style string) *codeblock.State {
	key := style + ":" + d.Language
	if d.Readers[key] == nil {
		d.Readers[key] = &codeblock.State{LineNumbers: true, Wrap: true}
	}
	return d.Readers[key]
}
