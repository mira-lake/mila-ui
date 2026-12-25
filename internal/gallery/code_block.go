package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var codeBlockIDs = []string{"code-block-basic", "code-block-numbers", "code-block-wrap", "code-block-collapse", "code-block-languages", "code-block-toolbar", "code-block-highlight", "code-block-updates", "code-block-large", "code-block-themes", "code-block-theme-comparison"}
var codeBlockCodes = [11]string{"CodeBlock-01", "CodeBlock-02", "CodeBlock-03", "CodeBlock-04", "CodeBlock-05", "CodeBlock-06", "CodeBlock-07", "CodeBlock-08", "CodeBlock-09", "CodeBlock-10", "CodeBlock-11"}

func codeBlockIndex(id string) int { return stringIndex(codeBlockIDs, id) }

type codeBlockFamily struct{ Forms, Previews, Modules [11]*codeBlockDemo }

type codeBlockDemo struct {
	Readers                    map[string]*codeblock.State
	Language, Style, ColorMode *ui.Signal[string]
	Source                     string
	Unknown, Highlight         *ui.Signal[bool]
	Step                       *ui.Signal[int]
}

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
	d := &codeBlockDemo{Readers: map[string]*codeblock.State{}, Unknown: ui.NewSignal(false), Highlight: ui.NewSignal(true), Step: ui.NewSignal(0), ColorMode: ui.NewSignal("auto")}
	language, palette := "go", "mila"
	switch index {
	case 2:
		language = "typescript"
		d.Source = "// A long line keeps its original spaces and URL.\nexport const report = { title: \"中文与 English\", url: \"https://example.test/reports/a-long-original-path?format=json&include=metadata&locale=zh-CN\", columns: [\"name\", \"duration\", \"status\", \"details\"] };\n"
	case 3:
		language = "json"
		d.Source = "{\r\n  \"title\": \"保留原始换行\",  \r\n  \"enabled\": true,\n  \"amount\": 9007199254740993,\r\n  \"items\": [\"code\", \"原文\"]\r\n}\r\n"
	case 7:
		d.Source = codeBlockUpdateStart
	case 9:
		palette = "classic"
	case 8:
		language = "typescript"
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
	d.Language, d.Style = ui.NewSignal(language), ui.NewSignal(palette)
	r := ui.Untrack(func() *codeblock.State { return d.reader(index) })
	r.SetWrap(index == 2 || index == 10)
	r.SetLineNumbers(index == 1 || index == 6 || index == 8)
	return d
}

func (d *codeBlockDemo) reader(index int) *codeblock.State {
	key := "default"
	if index == 4 || index >= 9 {
		key = d.Language.Get()
	}
	if d.Readers[key] == nil {
		d.Readers[key] = &codeblock.State{}
	}
	return d.Readers[key]
}

func codeBlockCopy(language, key string) string { return galleryText(language, "codeBlock"+key) }

func (d *codeBlockDemo) presentation(index int) (string, codeblock.Options) {
	language := d.Language.Get()
	if language == "plain" {
		language = ""
	}
	if d.Unknown.Get() {
		language = "unknown-language"
	}
	source := d.Source
	if index == 7 {
		for _, part := range codeBlockUpdateParts[:d.Step.Get()] {
			source += part
		}
	}
	if source == "" {
		source = codeBlockSamples[d.Language.Get()]
	}
	mode := codeblock.CodeColorMode(d.ColorMode.Get())
	if d.ColorMode.Get() == "auto" {
		mode = codeblock.CodeColorAuto
	}
	o := codeblock.Options{Style: codeblock.CodeStyle(d.Style.Get()), ColorMode: mode, Title: func() string { return codeBlockFilename(d.Language.Get()) }, Language: prop.Str(language), Copy: true}
	if index == 2 {
		o.Height = 200
	}
	if index == 3 {
		o.Title, o.Collapsible, o.Height = prop.Str("original.json"), true, 180
	}
	if index == 5 {
		o.Controls, o.Collapsible = true, true
	}
	if index == 6 && d.Highlight.Get() {
		o.Highlights = []codeblock.CodeLineRange{{First: 4, Last: 6}, {First: 10, Last: 10}}
	}
	if index >= 9 {
		o.Controls, o.Collapsible, o.Height = true, true, 240
	}
	if index == 8 {
		o.Title, o.Height, o.Controls = prop.Str("large.ts"), 300, true
	}
	return source, o
}

func renderCodeBlock(index int, d *codeBlockDemo) {
	renderCodeBlockWithStyle(index, d, codeblock.CodeStyleAuto)
}

func renderCodeBlockWithStyle(index int, d *codeBlockDemo, globalStyle codeblock.CodeStyle) {
	renderCodeBlockAtWidth(index, d, globalStyle, 0)
}

func renderCodeBlockAtWidth(index int, d *codeBlockDemo, globalStyle codeblock.CodeStyle, initialWidth float32) {
	c := ui.Current()

	type presentation struct {
		source string
		codeblock.Options
	}
	var curPres presentation
	presVer := memoVersion(func() bool {
		source, config := d.presentation(index)
		curPres = presentation{source, config}
		return true
	})
	getPres := func() presentation { presVer.Get(); return curPres }
	peekPres := func() presentation { presVer.Peek(); return curPres }
	o := peekPres().Options
	o.Language = func() string { return prop.ReadText(getPres().Language) }
	o.Title = func() string { return prop.ReadText(getPres().Title) }
	syncLive := func(st *codeblock.State, fixedStyle codeblock.CodeStyle) {
		apply := func(p presentation) {
			if fixedStyle != codeblock.CodeStyleAuto {
				st.SetStyle(fixedStyle)
			} else {
				st.SetStyle(p.Style)
			}
			st.SetColorMode(p.ColorMode)
			st.SetHighlights(p.Highlights)
		}
		apply(curPres)
		readers.WatchUint64(presVer.Get, func(_, _ uint64) { apply(curPres) })
	}
	if index == 10 {
		const (
			comparisonGap       float32 = 20
			comparisonTwoColMin float32 = 760
		)
		grid := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(comparisonGap), style.Align(style.Start))
		gridSize := grid.Size()
		panelWidth := ui.NewMemo(func() float32 {
			w := gridSize.Get().Width
			if w <= 0 {
				w = initialWidth
			}
			if w >= comparisonTwoColMin {
				return float32(int((w - comparisonGap) / 2))
			}
			return 0
		})
		grid.Children(func() {
			for _, panel := range codeBlockComparisonStyles {
				ui.Column().Key(panel.ID).Style(style.MinWidth(0), style.Gap(8), style.Dynamic(func() style.Attr {
					if w := panelWidth.Get(); w > 0 {
						return style.Width(w)
					}
					return style.Width(style.Fill)
				})).Children(func() {
					ui.Text(panel.Label).Style(paintutil.BodySize(theme.TokensOf()), style.FontWeight(500))
					local := o
					panelStyle := codeblock.CodeStyle(panel.ID)
					local.Style = panelStyle
					ui.DynamicOn(func() *codeblock.State { return d.comparisonReader(panel.ID) }, func(st *codeblock.State) {
						syncLive(st, panelStyle)
						codeblock.CodeBlock(st, func() string { return getPres().source }, local)
					})
				})
			}
		})
		return
	}
	if index == 5 {
		o.Actions = func() {
			button.IconButton(codeBlockCopy(c.Locale(), "CopyName"), icons.FileText(), button.Style{Variant: button.Quiet, Size: button.Small}).Style(style.Width(24), style.Height(24)).KeepFocus().OnClick(func() { c.WriteClipboard(prop.ReadText(peekPres().Title)) })
		}
	}
	fixed := codeblock.CodeStyleAuto
	if index < 9 && globalStyle != codeblock.CodeStyleAuto {
		fixed = globalStyle
		o.Style = globalStyle
	}
	ui.DynamicOn(func() *codeblock.State { return d.reader(index) }, func(st *codeblock.State) {
		syncLive(st, fixed)
		codeblock.CodeBlock(st, func() string { return getPres().source }, o)
	})
}

// The toolbar and the settings row edit the same reader preference.
func codePreference(label string, read func() bool, write func(bool)) {
	value := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(on, _ bool) { value.Set(on) })
	checkbox.Checkbox(value, checkbox.Options{Label: prop.Str(label)}).OnChange(func() { write(value.Peek()) })
}

func codeLabeledField(key string, label func() string, width float32, control func()) {
	ui.Column().Key(key).Style(style.Width(width), style.Gap(theme.SpaceMicro)).Children(func() {
		ui.Text(label).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
		control()
	})
}

const (
	codeBlockCollapseStageMinHeight float32 = 218
	// Reserve the toolbar and all nine lines at the largest interface size.
	codeBlockUpdateStageMinHeight float32 = 256
)

// Match the standard CodeBlock frame and automatic viewport limits. Reserve
// the opening sample's logical lines only. Wrapped rows scroll inside the card.
func codeBlockLanguageStageHeight(lineHeight float32) style.Attr {
	const (
		headerHeight    = 36
		viewportPadding = 12
		minViewport     = 84
		maxViewport     = 320
	)
	lines := float32(strings.Count(codeBlockSamples["go"], "\n") + 1)
	return theme.Style(func(t *theme.Tokens) style.Attr {
		body := lines*t.Typography.Label*lineHeight + viewportPadding
		return style.MinHeight(headerHeight + 2*theme.BorderWidthBase + min(max(body, minViewport), maxViewport))
	})
}

func (s *State) codeBlockSections(index int) documentDetail {
	var d *codeBlockDemo
	if s.Browser.ModuleStageOnly {
		d = s.CodeBlocks.module(index)
	} else {
		d = s.CodeBlocks.form(index, false)
	}
	reader := func() *codeblock.State { return d.reader(index) }
	var feedback func()
	if index == 4 {
		feedback = func() {
			c := ui.Current()
			ui.Show(d.Unknown, func() {
				ui.Text(codeBlockCopy(c.Locale(), "PlainFallback")).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
			})
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: codeBlockCopy(s.locale, "Usage"),
			Preview: func(width float32) {
				stageWidth := width
				if !s.Browser.ModuleStageOnly {
					stageWidth = max(0, width-2*documentExampleInset)
				}
				wrap := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
				if index != 10 {
					wrap.Style(style.MaxWidth(720))
				}
				wrap.Children(func() { renderCodeBlockAtWidth(index, d, s.mountedCodeStyle(d.Style, index < 9), stageWidth) })
				if !s.Browser.ModuleStageOnly {
					switch index {
					case 3:
						wrap.Style(style.MinHeight(codeBlockCollapseStageMinHeight), style.Justify(style.Start))
					case 4:
						lineHeight := ui.Untrack(reader).Editor().LineHeight
						wrap.Style(style.Justify(style.Start), codeBlockLanguageStageHeight(lineHeight))
					case 7:
						wrap.Style(style.MinHeight(codeBlockUpdateStageMinHeight), style.Justify(style.Start))
					}
				}
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					if index != 10 {
						codePreference(codeBlockCopy(c.Locale(), "Wrap"), func() bool { return reader().Wrap() }, func(on bool) { d.reader(index).SetWrap(on) })
						codePreference(codeBlockCopy(c.Locale(), "Numbers"), func() bool { return reader().LineNumbers() }, func(on bool) { d.reader(index).SetLineNumbers(on) })
					}
					if index == 6 {
						checkbox.Checkbox(d.Highlight, checkbox.Options{Label: func() string { return codeBlockCopy(c.Locale(), "Highlight") }})
					}
				})
				if index == 4 || index >= 9 {
					choices := func() []picker.SelectOption {
						locale := c.Locale()
						out := make([]picker.SelectOption, 0, 11)
						for _, language := range []string{"go", "typescript", "json", "python", "yaml", "shell", "rust", "css", "sql", "markdown", "plain"} {
							name := language
							if language == "plain" {
								name = codeBlockCopy(locale, "Plain")
							}
							out = append(out, picker.SelectOption{ID: language, Label: name})
						}
						return out
					}
					if index == 4 {
						langLabel := func() string { return codeBlockCopy(c.Locale(), "Language") }
						ui.Row().Key("language-controls").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.End)).Children(func() {
							codeLabeledField("language", langLabel, 220, func() {
								picker.Select(d.Language, choices, picker.SelectOptions{Label: langLabel}).Disabled(d.Unknown.Get).Style(style.Width(style.Fill))
							})
							ui.Row().Key("unknown-toggle").Style(style.MinHeight(button.Medium.Height()), style.Align(style.Center)).Children(func() {
								checkbox.Checkbox(d.Unknown, checkbox.Options{Label: func() string { return codeBlockCopy(c.Locale(), "Unknown") }})
							})
						})
					} else if index == 9 {
						langLabel := func() string { return codeBlockCopy(c.Locale(), "Language") }
						themeLabel := func() string { return codeBlockCopy(c.Locale(), "Theme") }
						modeLabel := func() string { return codeBlockCopy(c.Locale(), "ColorMode") }
						modes := func() []picker.SelectOption {
							locale := c.Locale()
							return []picker.SelectOption{
								{ID: "auto", Label: codeBlockCopy(locale, "ModeAuto")},
								{ID: "light", Label: codeBlockCopy(locale, "ModeLight")},
								{ID: "dark", Label: codeBlockCopy(locale, "ModeDark")},
							}
						}
						ui.Row().Key("theme-settings").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
							codeLabeledField("language", langLabel, 220, func() {
								picker.Select(d.Language, choices, picker.SelectOptions{Label: langLabel}).Style(style.Width(style.Fill))
							})
							codeLabeledField("style", themeLabel, 220, func() {
								picker.Select(d.Style, codeBlockStyles, picker.SelectOptions{Label: themeLabel}).Style(style.Width(style.Fill))
							})
							codeLabeledField("color-mode", modeLabel, 220, func() {
								picker.Select(d.ColorMode, modes, picker.SelectOptions{Label: modeLabel}).Style(style.Width(style.Fill))
							})
						})
					} else {
						picker.Select(d.Language, choices, picker.SelectOptions{Label: prop.Str(codeBlockCopy(c.Locale(), "Language"))}).Style(style.Width(220), style.AlignSelf(style.Start))
					}
				}
				if index == 10 {
					modes := []picker.SelectOption{{ID: "auto", Label: codeBlockCopy(c.Locale(), "ModeAuto")}, {ID: "light", Label: codeBlockCopy(c.Locale(), "ModeLight")}, {ID: "dark", Label: codeBlockCopy(c.Locale(), "ModeDark")}}
					picker.Select(d.ColorMode, modes, picker.SelectOptions{Label: prop.Str(codeBlockCopy(c.Locale(), "ColorMode"))}).Style(style.Width(220), style.AlignSelf(style.Start))
				}
				if index == 7 {
					ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
						button.Button(codeBlockCopy(c.Locale(), "Append"), button.Options{Style: button.Style{}}).Disabled(func() bool { return d.Step.Get() >= len(codeBlockUpdateParts) }).OnClick(func() {
							if n := d.Step.Peek(); n < len(codeBlockUpdateParts) {
								d.Step.Set(n + 1)
							}
						})
						button.Button(codeBlockCopy(c.Locale(), "Reset"), button.Options{}).OnClick(func() { d.Step.Set(0) })
					})
				}
				if index == 8 {
					ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
						button.Button(codeBlockCopy(c.Locale(), "MidLine"), button.Options{}).OnClick(func() { d.reader(index).ScrollTo(5000) })
						button.Button(codeBlockCopy(c.Locale(), "LastLine"), button.Options{}).OnClick(func() { d.reader(index).ScrollTo(10000) })
					})
				}
			},
			Feedback: feedback,
		}},
		Code: compiledExample(codeBlockCodes[index]),
	}
}

func codeBlockCatalogEntry(index int) CatalogEntry {
	id := codeBlockIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 316 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "代码展示", Category: "阅读与媒体", Topic: "code-block", Guide: "code-block", sourceFile: "code_block.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.codeBlockSections(index) }}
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

var codeBlockStyles = append(append([]picker.SelectOption(nil), codeBlockComparisonStyles[:]...),
	picker.SelectOption{ID: string(codeblock.CodeStyleGitHub), Label: "GitHub"},
	picker.SelectOption{ID: string(codeblock.CodeStyleTokyoNight), Label: "Tokyo Night"},
	picker.SelectOption{ID: string(codeblock.CodeStyleDracula), Label: "Dracula"},
)

func (d *codeBlockDemo) comparisonReader(style string) *codeblock.State {
	key := style + ":" + d.Language.Get()
	if d.Readers[key] == nil {
		d.Readers[key] = &codeblock.State{}
		d.Readers[key].SetLineNumbers(true)
		d.Readers[key].SetWrap(true)
	}
	return d.Readers[key]
}
