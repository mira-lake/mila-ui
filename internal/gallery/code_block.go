package gallery

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

var codeBlockIDs = []string{"code-block-basic", "code-block-numbers", "code-block-wrap", "code-block-collapse", "code-block-languages", "code-block-toolbar", "code-block-highlight", "code-block-updates", "code-block-large"}

func codeBlockIndex(id string) int { return slices.Index(codeBlockIDs, id) }

type codeBlockFamily struct{ Forms, Previews [9]*codeBlockDemo }

type codeBlockDemo struct {
	Readers            map[string]*mila.CodeBlockState
	Language           string
	Source             string
	Unknown, Highlight bool
	Step               int
	code               exampleCodeCache[codeBlockConfig]
}

type codeBlockConfig struct {
	Index                    int
	Language                 string
	Wrap, Numbers, Collapsed bool
	Highlight                bool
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

func newCodeBlockDemo(index int) *codeBlockDemo {
	d := &codeBlockDemo{Readers: map[string]*mila.CodeBlockState{}, Language: "go", Highlight: true}
	switch index {
	case 2:
		d.Language = "typescript"
		d.Source = "// A long line keeps its original spaces and URL.\nexport const report = { title: \"中文与 English\", url: \"https://example.test/reports/a-long-original-path?format=json&include=metadata&locale=zh-CN\", columns: [\"name\", \"duration\", \"status\", \"details\"] };\n"
	case 3:
		d.Language = "json"
		d.Source = "{\r\n  \"title\": \"保留原始换行\",  \r\n  \"enabled\": true,\n  \"amount\": 9007199254740993,\r\n  \"items\": [\"code\", \"原文\"]\r\n}\r\n"
	case 7:
		d.Source = codeBlockUpdateStart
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
	r.Wrap = index == 2
	r.LineNumbers = index == 1 || index == 6 || index == 8
	return d
}

func (d *codeBlockDemo) reader(index int) *mila.CodeBlockState {
	key := "default"
	if index == 4 {
		key = d.Language
	}
	if d.Readers[key] == nil {
		d.Readers[key] = &mila.CodeBlockState{}
	}
	return d.Readers[key]
}

func codeBlockCopy(language, key string) string { return galleryText(language, "codeBlock"+key) }

func (d *codeBlockDemo) presentation(index int) (string, mila.CodeBlockOptions) {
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
	o := mila.CodeBlockOptions{Title: codeBlockFilename(d.Language), Language: language, Copy: true}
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
		o.Highlights = []mila.CodeLineRange{{First: 4, Last: 6}, {First: 10, Last: 10}}
	}
	if index == 8 {
		o.Title, o.Height, o.Controls = "large.ts", 300, true
	}
	return source, o
}

func renderCodeBlock(c *ui.Context, index int, d *codeBlockDemo) {
	source, o := d.presentation(index)
	if index == 5 {
		services := c.Services()
		filename := o.Title
		o.Actions = func(c *ui.Context) {
			mila.IconButton(c, codeBlockCopy(c.Locale(), "CopyName"), icons.FileText(), mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}).Size(24, 24).KeepFocus().OnClick(func() { services.WriteClipboard(filename) })
		}
	}
	key := "default"
	if index == 4 {
		key = d.Language
	}
	mila.CodeBlock(c.Key(key), d.reader(index), source, o)
}

func codeBlockCode(index int, d *codeBlockDemo) string {
	r := d.reader(index)
	_, o := d.presentation(index)
	key := codeBlockConfig{index, o.Language, r.Wrap, r.LineNumbers, r.Collapsed, d.Highlight}
	return d.code.get(key, func() string {
		extra := ""
		if o.Height > 0 {
			extra += fmt.Sprintf("    Height: %g,\n", o.Height)
		}
		if len(o.Highlights) > 0 {
			extra += "    Highlights: []mila.CodeLineRange{{First: 4, Last: 6}, {First: 10, Last: 10}},\n"
		}
		if index == 5 {
			extra += `    Actions: func(c *ui.Context) {
        services := c.Services()
        mila.IconButton(c, "Copy filename", icons.FileText(), mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}).
            Size(24, 24).KeepFocus().OnClick(func() { services.WriteClipboard("greet.go") })
    },
`
		}
		return fmt.Sprintf("// Retain this state per original code object and window.\nstate := mila.CodeBlockState{Wrap: %t, LineNumbers: %t, Collapsed: %t}\n\n// In View, under a stable key. source is the host's exact snapshot.\nmila.CodeBlock(c, &state, source, mila.CodeBlockOptions{\n    Title: %s, Language: %s, Copy: true,\n    Collapsible: %t, Controls: %t,\n%s})", r.Wrap, r.LineNumbers, r.Collapsed, strconv.Quote(o.Title), strconv.Quote(o.Language), o.Collapsible, o.Controls, extra)
	})
}

func (s *State) codeBlockSections(index int) []documentSection {
	d := s.CodeBlocks.form(index, false)
	return []documentSection{{ID: "usage", Title: codeBlockCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		r := d.reader(index)
		opts := documentExampleOptions{ID: "usage", Label: codeBlockCopy(c.Locale(), "Usage"), Code: codeBlockCode(index, d),
			Preview: func() { ui.Column(c).FillWidth().MaxWidth(720).Children(func() { renderCodeBlock(c, index, d) }) },
			Settings: func() {
				ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
					mila.Checkbox(c, &r.Wrap, mila.CheckboxOptions{Label: codeBlockCopy(c.Locale(), "Wrap")})
					mila.Checkbox(c, &r.LineNumbers, mila.CheckboxOptions{Label: codeBlockCopy(c.Locale(), "Numbers")})
					if index == 6 {
						mila.Checkbox(c, &d.Highlight, mila.CheckboxOptions{Label: codeBlockCopy(c.Locale(), "Highlight")})
					}
					if index == 4 {
						mila.Checkbox(c, &d.Unknown, mila.CheckboxOptions{Label: codeBlockCopy(c.Locale(), "Unknown")})
					}
				})
				if index == 4 {
					choices := []mila.SelectOption{}
					for _, language := range []string{"go", "typescript", "json", "python", "yaml", "shell", "rust", "css", "sql", "markdown", "plain"} {
						name := language
						if language == "plain" {
							name = codeBlockCopy(c.Locale(), "Plain")
						}
						choices = append(choices, mila.SelectOption{ID: language, Label: name})
					}
					mila.Select(c, &d.Language, choices, mila.SelectOptions{Label: codeBlockCopy(c.Locale(), "Language")}).Width(220).AlignSelf(ui.Start)
				}
				if index == 7 {
					ui.Row(c).Wrap().Gap(8).Children(func() {
						mila.Button(c, codeBlockCopy(c.Locale(), "Append"), mila.ButtonOptions{Style: mila.ButtonStyle{Disabled: d.Step == len(codeBlockUpdateParts)}}).OnClick(func() {
							d.Source += codeBlockUpdateParts[d.Step]
							d.Step++
						})
						mila.Button(c, codeBlockCopy(c.Locale(), "Reset"), mila.ButtonOptions{}).OnClick(func() { d.Source, d.Step = codeBlockUpdateStart, 0 })
					})
				}
				if index == 8 {
					mila.Button(c, codeBlockCopy(c.Locale(), "LastLine"), mila.ButtonOptions{}).AlignSelf(ui.Start).OnClick(func() { r.ScrollTo(10000) })
				}
			},
		}
		if index == 4 && d.Unknown {
			opts.Feedback = func() {
				ui.Text(c, codeBlockCopy(c.Locale(), "PlainFallback")).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
			}
		}
		s.documentExample(c, opts)
	}}, {ID: "contract", Title: codeBlockCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, codeBlockCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
	}}}
}

func codeBlockCatalogEntry(index int) CatalogEntry {
	id := codeBlockIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 218 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "代码展示", Category: "阅读与媒体", Doc: "docs/code-block.md", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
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
