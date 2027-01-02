<p>
  <a href="https://withmila.dev/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.webp">
      <source media="(prefers-color-scheme: light)" srcset=".github/assets/banner-light.webp">
      <img alt="Mila UI — It’s the little things." src=".github/assets/banner-light.webp">
    </picture>
  </a>
</p>

# Mila UI

UI components for desktop apps and AI workbenches, built with Go and [MyGo](https://github.com/egoist/mygo).

MyGo is a toolkit for building desktop apps in Go. It handles the windows, layout and native GPU drawing; Mila UI adds ready-made components on top, from buttons and tables to AI composers.

Browse the live component gallery in your browser with nothing to install: [https://ui.withmila.dev/](https://ui.withmila.dev/)

**[Website](https://withmila.dev/)** · **[简体中文](README.zh-CN.md)** · [Documentation](docs/README.md) · [Changelog](CHANGELOG.md) · [For AI agents](#ai-agents-skill--local-mcp)

https://github.com/user-attachments/assets/e2b3da4d-00ea-47e9-b17b-86b450f3ac78

## Quick Start

### Try the workbench example

On Linux, native desktop windows require **GTK 4.14 or later** (`libgtk-4-1` on Debian/Ubuntu, `gtk4` on Fedora/Arch Linux). WebKitGTK is not needed for native UI.

The first build downloads Go dependencies. Once started, the workbench runs scripted replies and tool calls offline without API keys.

```sh
git clone https://github.com/mira-lake/mila-ui.git
cd mila-ui
CGO_ENABLED=0 go run ./examples/apps/workbench
```

### Install in your project

Add the library with Go 1.27.3 or later:

```sh
go get github.com/mira-lake/mila-ui@latest
```

Optionally run `doctor` from your project directory to check your setup.

```sh
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.17 doctor
```

Native Linux apps need only `go` and `gtk`. Ignore `webkit` unless you use web views. `doctor` may miss GTK outside system paths. If the workbench window opens, GTK works.

### Minimal example

A duration converter with a text field and a button. Enter `1h30m` and click **Convert** to see `5400 s`. It creates a Light appearance with `theme.NewAppearance` and installs it with `theme.AdoptAppearance` (see the [appearance guide](docs/components/foundation.md)).

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DurationState owns every value the view edits or reports.
type DurationState struct {
	Text, Result *ui.Signal[string]
	Appearance   *theme.Appearance
}

func (s *DurationState) View() {
	theme.AdoptAppearance(s.Appearance)
	ui.Column().Style(style.Gap(12), style.Padding(24)).Children(func() {
		input.Input(s.Text, input.Options{
			Label:       prop.Str("Duration"),
			Placeholder: prop.Str("e.g. 1h30m"),
		})
		button.Button("Convert", button.Options{
			Style: button.Style{Variant: button.Primary},
		}).OnClick(func() {
			value := s.Text.Peek()
			parsed, err := time.ParseDuration(value)
			if err != nil {
				s.Result.Set(err.Error())
				return
			}
			s.Result.Set(fmt.Sprintf("%s = %g s", value, parsed.Seconds()))
		})
		ui.Show(func() bool { return s.Result.Get() != "" }, func() {
			ui.Text(s.Result.Get)
		})
	})
}

func main() {
	mygo.App.SetName("Duration Converter")
	state := &DurationState{
		Text:       ui.NewSignal(""),
		Result:     ui.NewSignal(""),
		Appearance: theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}),
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "Duration Converter",
			Width:     420,
			Height:    240,
			MinWidth:  360,
			MinHeight: 200,
			Content:   ui.View(state.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

### Run the example

Save the code above as `main.go` in a new directory, then fetch Mila UI and run it in a graphical session:

```sh
go mod init example.com/duration
go get github.com/mira-lake/mila-ui@latest
go mod tidy
CGO_ENABLED=0 go run .
```

To run against a sibling `mila-ui` checkout instead of a published release:

```sh
go mod edit -require=github.com/mira-lake/mila-ui@v0.0.0 \
  -replace=github.com/mira-lake/mila-ui=../mila-ui
go mod tidy
CGO_ENABLED=0 go run .
```

## Who It's For

**Good fit**

- Go developers building desktop tools, developer apps, or AI workbenches with MyGo.
- Apps that keep state in their own Go types and want keyboard navigation and accessibility metadata built in.
- Projects that need both everyday controls (`ui/*`) and AI workbench widgets (`x/*`).

**Not a good fit (yet)**

- Projects that need a frozen API today: Mila UI is pre-1.0, `ui/*` APIs can still change, and `x/*` packages are experimental ([`x/README.md`](x/README.md)).
- Browser apps that require screen-reader access: the Web build renders to a `<canvas>`, so browser screen-reader support is limited ([Web accessibility support](docs/architecture/publish-web.md#web-accessibility-support)).
- Apps not built with Go and MyGo.

Mila UI grows alongside Mila Code, the coding workspace we are building with it.

| Mila UI | MyGo | Go |
| --- | --- | --- |
| `v0.2.1` | `v1.0.0-beta.17` | `1.27.3+` |

## AI Agents: Skill & Local MCP

### Install the Skill in your project

After running `go get github.com/mira-lake/mila-ui@latest`, copy the [Mila UI Skill](.agents/skills/mila-ui/SKILL.md) and its [catalog index](.agents/skills/mila-ui/references/catalog-index.md) from the Go module cache into your project's `.agents/skills/` folder (or whichever skill folder your agent reads):

```sh
mkdir -p .agents/skills
cp -R "$(go list -m -f '{{.Dir}}' github.com/mira-lake/mila-ui)/.agents/skills/mila-ui" .agents/skills/mila-ui
chmod -R u+w .agents/skills/mila-ui
```

### Run the local MCP server

Run the read-only MCP server directly from any Go project that depends on `github.com/mira-lake/mila-ui` — no repository clone required. It uses only the Go standard library and reads docs, APIs, and Gallery examples over stdio from your project's pinned module (honoring `replace`, `go.work`, and `-modfile` in `GOFLAGS`):

```json
{
  "mcpServers": {
    "mila-ui-mcp": {
      "command": "go",
      "args": ["run", "github.com/mira-lake/mila-ui/cmd/mila-ui-mcp"]
    }
  }
}
```

Outside a Go project (or in a global MCP config without a local `go.mod`), run the standalone `@latest` binary directly (the Go module proxy download is ~9.0 MiB with no third-party dependencies) — it resolves its own downloaded module from `GOMODCACHE` while still honoring any project `go.mod` pin when launched inside a consumer repo:

```json
{
  "mcpServers": {
    "mila-ui-mcp": {
      "command": "go",
      "args": ["run", "github.com/mira-lake/mila-ui/cmd/mila-ui-mcp@latest"]
    }
  }
}
```

Available read-only tools:

- `search_components` (`query`, optional `group`, `limit`) — find Gallery forms by code, copied form link, name, group, or package.
- `get_component_guide` (`target`) — read the matching English Skill guide by form code, guide slug, or package.
- `get_component_api` (`pkg`) — read exported Go declarations and GoDoc comments (for example `ui/button` or `x/composer`).
- `get_component_example` (`target`) — return a Gallery form's Go usage, route, and source locations by form code (for example `PixelButton-01`, falling back to package-level examples when a form has no inline snippet), or aggregated examples and source locations by package (for example `ui/table`).
- `list_theme_tokens` (optional `section`: `appearances`, `syntax`, `tokens`, or `all`) — return semantic tokens, appearances, and syntax styles; pass a specific `section` to avoid pulling the full `all` payload (~112 KiB).

To run against a local checkout instead, pass `-C /absolute/path/to/mila-ui run ./cmd/mila-ui-mcp`, or pass `--root /absolute/path/to/mila-ui` to a compiled binary.

## Data Boundaries

Components render UI and emit callbacks. They make no network requests, write no files, run no shell commands, and do not capture audio or call model APIs. Markdown images are never loaded automatically; they load only when the app provides a `LoadImage` callback.

A few controls touch local OS features directly on user action:

- **Dropped or pasted files**: `ui/dropzone` (and `x/composer` when attachments are enabled) reads file metadata and bounded image bytes to decode local thumbnails.
- **Clipboard**: copy buttons and editor copy actions write text via MyGo's clipboard API; `ui/dropzone`, `ui/taginput`, and `x/composer` read clipboard text, file lists, or PNG images when the user pastes.
- **Links**: link controls (`ui/link`, `ui/breadcrumb`, `ui/tag`, `ui/helptip`) and rendered Markdown (`ui/markdown`, `ui/markdowneditor`, and components built on them) open URLs through MyGo's URL opener. For Markdown, pass `OnLink` to handle links yourself.

Everything else — uploads, file saves, filesystem browsing (`ui/filetree`, `ui/pathpicker`), audio recording (`ui/recorder`), persistence, and AI calls — belongs to your application.

The local MCP server (`cmd/mila-ui-mcp`) only reads files inside the resolved Mila UI module or repository root over stdio; it makes no network requests and writes nothing.

## Public Component Packages (`ui/*`)

Open a layer below to browse its packages. From a checkout, run `go doc -all ./ui/button` to read a package's API, including its options and caller-owned state. The [external tests](tests) show how callers exercise each package.

<details>
<summary><strong>Foundations</strong> (5 packages)</summary>

| Package | Primary Capabilities |
| --- | --- |
| [ui/theme](ui/theme) | Light, dark and pure black (OLED) palettes, typography, spacing, control sizing, appearance scopes |
| [ui/prop](ui/prop) | Zero-cost reactive `Options` aliases (`Text`, `Bool`, `Int`, `Float32`, `Float64`), `IntValue`, and static value helpers |
| [ui/icons](ui/icons), [ui/icons/brands](ui/icons/brands) | 24×24 vector UI icons, animated semantic recipes, two-state morphing icons (`Morph`), and brand marks |
| [ui/motion](ui/motion) | Finite row transitions, native text motion primitives (`BlurOutUp`, `TextShimmer`, `TextSwap`, `NumericText`), and push/overlay panel reveals (`PanelReveal`) |

</details>

<details>
<summary><strong>Atomic Controls</strong> (30 packages)</summary>

| Package | Primary Capabilities |
| --- | --- |
| [ui/button](ui/button) | Primary/neutral/quiet/danger, icon, expanding icon, toggle, multi-select `ToggleGroup`, mode, menu, split, loading, copy |
| [ui/holdbutton](ui/holdbutton) | Hold-to-confirm action buttons requiring an uninterrupted press or key hold |
| [ui/slideconfirm](ui/slideconfirm) | Deliberate horizontal slide-to-confirm controls for irreversible and high-impact actions |
| [ui/undobutton](ui/undobutton) | Delayed action buttons with a reversible countdown window and explicit host completion receipts |
| [ui/pixelbutton](ui/pixelbutton) | Action buttons with quiet pixel-field faces and attachable pixel-field overlays |
| [ui/editabletext](ui/editabletext) | Ordinary names and descriptions edited in place, with stable identity and host adoption |
| [ui/input](ui/input) | Text, icon, prefix/affix, password, search, query, action/select/segmented groups, preference inputs |
| [ui/floatinput](ui/floatinput) | Single-line native text inputs with animated notched or contained floating labels |
| [ui/codeinput](ui/codeinput) | Multi-cell verification and OTP code inputs backed by native text editors |
| [ui/numberinput](ui/numberinput) | Exact-decimal numeric inputs, rolling-digit scrubbers, and click-to-edit auto-value inputs |
| [ui/textarea](ui/textarea) | Multi-line text input, auto-grow, character counters, validation |
| [ui/checkbox](ui/checkbox) | Single checkbox, indeterminate select-all, vertical/horizontal groups |
| [ui/checkboxcard](ui/checkboxcard) | Independent checkbox cards with icons, metadata and list layout |
| [ui/radiocard](ui/radiocard) | Structured single-choice option cards with descriptions and badges |
| [ui/toggle](ui/toggle) | Boolean switches, text/icon switches, inline preference rows |
| [ui/segmented](ui/segmented) | Equal/intrinsic width segmented mode & view switchers |
| [ui/slider](ui/slider) | Continuous & stepped numeric sliders, range readout, marks |
| [ui/link](ui/link) | Inline/standalone action & external navigation links |
| [ui/tag](ui/tag) | Semantic, removable, checkable, and icon status tags |
| [ui/divider](ui/divider) | Single/double rules, soft strips, text alignment and native content slots |
| [ui/badge](ui/badge) | Numeric counts, dot indicators, status badges, tinted icon and initial tiles |
| [ui/spoiler](ui/spoiler) | Click-to-reveal grain/veil covers for text and account fields |
| [ui/spinner](ui/spinner) | Compact arc/glow loading circles in five sizes, optional track and reduced-motion orbit |
| [ui/progressring](ui/progressring) | Discrete segmented progress rings with centered counts and continuous fallback above 8 steps |
| [ui/scrollprogress](ui/scrollprogress) | Minimal monochrome four-edge scroll progress hairlines (`Bar` with optional `Scrub`), compact hollow rings (`Ring`), and `Scroll` container wrapper with `HideScrollbar` |
| [ui/skeleton](ui/skeleton) | Composable loading blocks, circles and paragraphs with static, pulse and shimmer appearances |
| [ui/status](ui/status) | Task status indicators, monochrome task markers, and save feedback |
| [ui/statusbar](ui/statusbar) | Discrete service status history bars (`Bar`, `Legend`), gap-snapping tooltips, and shared inspection spotlighting |
| [ui/expandabletext](ui/expandabletext) | Measured plain-text preview with line clamping and inline expand/collapse toggle |
| [ui/shortcut](ui/shortcut) | Tactile keycaps, normalized chords, and capture-scoped shortcut recorder |

</details>

<details>
<summary><strong>Navigation &amp; Surfaces</strong> (28 packages)</summary>

| Package | Primary Capabilities |
| --- | --- |
| [ui/picker](ui/picker) | Native/custom select, searchable combobox, multi-select, removable tags, tree single and cascading multiple select |
| [ui/taginput](ui/taginput) | Free-text tags, local suggestions, explicit creation and keyboard removal |
| [ui/menu](ui/menu) | Dropdown menus, nested submenus, context menus, hold-to-confirm `ActionMenu` |
| [ui/actioncluster](ui/actioncluster) | Floating circular trigger expanding into fan, corner quadrant, or line icon clusters with liquid metaball adhesion |
| [ui/menubar](ui/menubar) | Desktop/application menu bars with keyboard traversal and shortcuts |
| [ui/toolbar](ui/toolbar) | Single-line adaptive action toolbars with deterministic overflow menus, switches, and badge preservation |
| [ui/tabs](ui/tabs) | Line, card, and inset deck tab bars with horizontal drag reordering, overflow scrolling, close/add intents, and attention notices |
| [ui/breadcrumb](ui/breadcrumb) | Hierarchical path navigation with overflow menus |
| [ui/stepper](ui/stepper) | Linear, clickable, vertical, and validation-aware multi-step flows |
| [ui/pagetransition](ui/pagetransition) | Direction-aware fade, slide and rise between caller-owned pages in a bounded region; no history or page-state retention |
| [ui/backdrop](ui/backdrop) | Interactive pointy-top hexagonal honeycomb backdrop with zero idle frames, soft perimeter falloff, and trailing hover glow behind foreground content |
| [ui/compare](ui/compare) | Horizontal before/after dual-viewport clip slider (`Compare` with surface drag or handle-only pass-through, flick-to-edge inertia, edge peek/hide) and pure-hairline curtain transition (`Wipe`) |
| [ui/searchresults](ui/searchresults) | Persistent versioned text matches, native selection and host reader slot |
| [ui/commandpalette](ui/commandpalette) | Grouped command search, keyboard confirmation and host-owned search handoff |
| [ui/surface](ui/surface) | Popovers, dialogs, drawers, alert confirmations, panel headers |
| [ui/floatingpanel](ui/floatingpanel) | Anchored contextual edit panels for session/project renaming, quick notes, and compact forms with helper actions |
| [ui/hovercard](ui/hovercard) | Anchored read-only rich previews with corridor grace, scoped warm handoff, and preserved trigger actions |
| [ui/helptip](ui/helptip) | Compact circular `?` / `i` contextual help bubbles with lightweight Markdown, hairline dividers, grouped shortcuts, and optional footer actions |
| [ui/card](ui/card) | Info cards, expandable disclosure cards with interactive summary strips, and flat stacked sections |
| [ui/notificationcenter](ui/notificationcenter) | Host-owned notification inbox with unread filtering and batch intents |
| [ui/notification](ui/notification) | Actionable toast/inline notifications, severity banners, progress/countdown notices, window stacks with collapse, follow-up actions and same-ID updates |
| [ui/descriptions](ui/descriptions) | Standalone statistics, responsive key-value metadata grids, compact bordered lists (`Descriptions-04`), compact icon metadata, path-tail display, and interactive metadata values (`Descriptions-08`–`09`) |
| [ui/checklist](ui/checklist) | [Read-only task status](docs/components/task-checklist.md) with summaries and row actions. Use [Checkbox](docs/components/checkbox.md) for editable tasks. |
| [ui/reorderlist](ui/reorderlist) | Grip-initiated priority stacks, compact rows, finite grouped transfers and switch-driven visibility groups with spring neighbor displacement, keyboard moves, independent row actions, and bounded edge auto-scroll |
| [ui/colorpicker](ui/colorpicker) | Anchored color well and floating HSV spectrum picker with format switching and swatches |
| [ui/iconpicker](ui/iconpicker) | Searchable, categorized picker over Mila's embedded vector icon library |
| [ui/settings](ui/settings) | Structured settings pages, grouped sections, rows, sub-navigation, autosave switches, and versioned preference field state |
| [ui/appearance](ui/appearance) | Mode/preset theme pickers and full appearance settings panels (`ThemePicker`, `SettingsPanel`) |

</details>

<details>
<summary><strong>Composite Widgets</strong> (28 packages)</summary>

| Package | Primary Capabilities |
| --- | --- |
| [ui/enveditor](ui/enveditor) | Plaintext key/value rows, literal .env copy and atomic paste import |
| [ui/keybindings](ui/keybindings) | Searchable grouped keybindings settings panel, inline "When" scopes, conflict banners, custom binding creation, and JSON override export |
| [ui/recorder](ui/recorder) | Microphone-to-strip recording with centered or adaptive anchored reveal and caller-owned audio |
| [ui/dropzone](ui/dropzone) | File & screenshot dropzone with folding prompt, image previews, limits, and host-owned uploads |
| [ui/imageviewer](ui/imageviewer) | Standard single-image zoom viewer with shared-bounds slot flight, cursor zoom, clamped drag panning, and generation-checked updates |
| [ui/split](ui/split) | Horizontal resizable panes (`Layout`), cross-platform frameless window title bars (`TitleBar`), and desktop caption controls (`WindowControls`) |
| [ui/table](ui/table) | Sortable, selectable tables with expandable details, optional content height, column visibility, sticky headers, empty/loading states and pagination plus five-page sliding `PageNav` |
| [ui/selectionbar](ui/selectionbar) | Contextual bulk actions, rolling count and explicit clear over a host-owned selection; embedded or bounded floating |
| [ui/treetable](ui/treetable) | Hierarchical expandable tables with sibling sort and mixed selection |
| [ui/calendar](ui/calendar) | Month grids, date pickers, bounded date-range pickers, and cylindrical date-time and time-only reels (`DateReel`, `DateReelPicker`) |
| [ui/meter](ui/meter) | Capacity bars, composition tracks, full-width readings, aligned and stacked rows, shared legends, usage meters, and selectable bar strips |
| [ui/chart](ui/chart) | Compact sparklines, line, area, grouped/stacked/segmented/normalized bar, and pie/donut charts |
| [ui/gauge](ui/gauge) | Circular damped-motion gauges and threshold arcs |
| [ui/heatmap](ui/heatmap) | Yearly/range activity heatmaps with keyboard cell inspection and finite waves |
| [ui/terrain](ui/terrain) | 3D isometric/perspective activity terrain with orbit and fly-to-cell camera |
| [ui/list](ui/list) | Compact information rows, independent actions, finite windows and timelines |
| [ui/timer](ui/timer) | Duration readouts, countdowns and caller-controlled timer actions |
| [ui/filetree](ui/filetree) | Explorer file trees with shared file type icons, search, inline rename/create drafts, and toolbar |
| [ui/pathpicker](ui/pathpicker) | Host-driven asynchronous directory and file picker (`Browser`, `PathPickerDialog`) plus inline `PathInput` with path completion popover |
| [ui/tableofcontents](ui/tableofcontents) | Measured hierarchical article navigation |
| [ui/markdown](ui/markdown) | Styled Markdown document & stream readers, code fences, raw/JSON viewers |
| [ui/markdowneditor](ui/markdowneditor) | Hybrid rich-text and raw-source Markdown editor with byte-exact round-trip fidelity |
| [ui/codeblock](ui/codeblock) | Syntax-highlighted read-only code blocks, line numbers, find, copy chrome |
| [ui/codeeditor](ui/codeeditor) | Editable multi-tab/single-file code views with find/replace, go-to-line, save receipts |
| [ui/annotation](ui/annotation) | Version-bound rich-text annotations and collected feedback |
| [ui/textdiff](ui/textdiff) | Selectable inline prose changes with Unicode-safe word/grapheme comparison |
| [ui/diffviewer](ui/diffviewer) | Unified & split patch viewers, isolated read-only diff previews (`ReadOnlyPreview`), hunk navigation and summary metrics |
| [ui/filter](ui/filter) | Host-owned flat AND condition builder through a finite-choice filter toolbar |

</details>

<details>
<summary><strong>Experimental Domain &amp; Shells (<code>x/*</code>)</strong> (25 packages)</summary>

See [x/README.md](x/README.md) for experimental package scope and stability.

| Package | Primary Capabilities |
| --- | --- |
| [x/session](x/session) | Session status dots, program tags, runtime tags, and worker/worktree badges |
| [x/inlineedit](x/inlineedit) | Selection-anchored AI rewrite controls with host-owned requests and acceptance |
| [x/messagenav](x/messagenav) | Turn/chapter rails, conversation search and chapter index |
| [x/speechbubble](x/speechbubble) | Message surfaces with complete-content disclosure, aligned actions and image/file attachments |
| [x/sendbutton](x/sendbutton) | Fixed-footprint send, submitting, and stop action button |
| [x/shell](x/shell) | Multi-region desktop and web workbench shell layout (`Layout`, `Prefs`, `Slots`, `Pane`) with collapsible navigation/tool panes and floating cards |
| [x/contextmeter](x/contextmeter) | Context percentage indicators, capacity triggers, usage breakdowns, and context windows |
| [x/approval](x/approval) | [Review cards](docs/components/approval.md) for commands, file changes and non-secret questions |
| [x/working](x/working) | Execution bars, metrics, particle orb/ring and native activity animation |
| [x/taskmonitor](x/taskmonitor) | Background task monitoring popovers and live task status panels |
| [x/todo](x/todo) | External three-state AI plan popovers, inline lists, and segmented status rails |
| [x/planreview](x/planreview) | [Markdown plan reviews](docs/components/plan-review.md) with editing, quoted comments and version-bound decisions |
| [x/toolcall](x/toolcall) | Tool invocation rows, chronological execution groups with priority-ranked filters, reasoning cards, and conversation recap cards |
| [x/turnchanges](x/turnchanges) | Read-only end-of-turn file change summary cards with aggregated stats, kind badges, overflow folding, and inline read-only diff previews |
| [x/machineview](x/machineview) | Collapsible multi-machine service status overview panels with shared legend spotlighting and collapsed worst-case rollup bars |
| [x/taskcard](x/taskcard) | Delegated agent task cards showing execution status and raw dispatch details |
| [x/quotapool](x/quotapool) | Multi-provider subscription quota pool rails, indicators, and detail cards |
| [x/sidebar](x/sidebar) | Grouped, icon-rail, nested tree, accordion, and connected sidebars |
| [x/goal](x/goal) | Goal status popover with progress, budget and host actions |
| [x/modelpicker](x/modelpicker) | Model and provider picker, permission controls and reasoning sliders |
| [x/composer](x/composer) | Multiline AI input with references, attachments, execution controls and queue orchestration. Complete composition in Composer-07. |
| [x/filepanel](x/filepanel) | Workspace file browser, multi-file editor tabs, and standalone single-file view (`Panel`, `View`) |
| [x/changespanel](x/changespanel) | Multi-file diff stream, revision-bound review tracking, inline review notes, and standalone diff view (`Panel`, `DiffView`) |
| [x/sessioncanvas](x/sessioncanvas) | Primary session reading and virtualized canvases, inline replies, launch dissolve, floating companion panes, environment footer, and cache policy control |
| [x/threadpanel](x/threadpanel) | Session overview, Git status/history, multi-version artifacts, and three-layer collaboration inspector panels (`Overview`, `GitPanel`, `ArtifactsPanel`, `CollaborationPanel`) |

</details>

<!-- overview:start -->
## Size and Scale

<!-- Generated by scripts/generate-overview.py. Do not edit between overview markers manually. -->

Snapshot: 2027-01-01 (linux/amd64). See [docs/overview.md](docs/overview.md) for methodology, quality gates, benchmarks, and limitations.

- **Scale**: 91 `ui/*` packages, 25 experimental `x/*` packages, 557 Gallery forms, ~440k lines of library Go, ~16k tests.
- **Footprint**: Go links only what you import (root module zip: ~8.7 MiB).

| Tier | Wasm (gzip-6) | Native (linux/amd64) |
| --- | ---: | ---: |
| Empty MyGo app | 3.31 MiB | 8.29 MiB |
| Everyday app | 5.60 MiB | 14.48 MiB |
| Workbench app | 9.38 MiB | 24.05 MiB |
| Component Gallery (demo only) | 24.52 MiB | 82.96 MiB |
<!-- overview:end -->

## Running & Verifying Locally

Run the full interactive desktop gallery from a checkout:

```sh
CGO_ENABLED=0 go run ./cmd/gallery
```

Use `scripts/check.sh` for a quick native build during development,
`scripts/check.sh quick ./tests/button` to run one package's suite, and
`python3 scripts/publish-web.py --build-only` for a local Web build.
Run the [pre-push checks](CONTRIBUTING.md#before-a-github-push) before pushing.

## Contributing and licensing

Package contracts are described by their exported Go declarations, exercised by
the [component tests](tests), and illustrated by [Gallery examples](internal/gallery).
See the [contributing guide](CONTRIBUTING.md) for implementation and verification.

Mila UI is released under the [MIT License](LICENSE). The [third-party inventory](licenses/README.md)
identifies dependencies, distributed assets and adapted source material.

---

Built with [MyGo](https://github.com/egoist/mygo) — thank you to the MyGo project for the native Go desktop foundation.
