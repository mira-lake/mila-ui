# Mila UI

Mila UI is an open-source visual and interaction component library for [MyGo](https://github.com/egoist/mygo), built for native desktop and WebAssembly applications with strict caller-owned state, native keyboard interaction and accessibility metadata, and calm high-density typography.

## Live Component Browser

Search the [Gallery](https://ui.withmila.dev/) by form code, compare appearances, and copy the Go code for a control. With Go 1.27.3 or later, run the same examples from the repository root with `CGO_ENABLED=0 go run ./cmd/gallery`.

Read the [code documentation](docs/README.md) for component guides, package boundaries and SDK behavior.

## Quick Start

Build a duration converter with a text field and a button. Enter `1h30m` and
press **Convert** to see `5400 s`. Try `90 minutes` to see the parser's error,
then edit the value and press **Convert** again. The example creates a Light
appearance with `theme.NewAppearance` and installs it with
`theme.AdoptAppearance`. Use `theme.TokensOf().Get()` inside a binding to
follow changes to the current appearance. See the
[appearance guide](docs/components/foundation.md) for the full appearance options.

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

Use the Go version declared in [go.mod](go.mod). Create a directory for your app,
run `go mod init example.com/duration` there, and save the code above as
`main.go`. Choose one dependency source.

- **From GitHub.** Fetch the current main revision. Go records the resolved
  version in your application's `go.mod` and `go.sum`. If you need a specific
  revision, pass its commit in place of `main`.

  ```sh
  go get github.com/mira-lake/mila-ui/ui/button@main
  ```

- **From a checkout.** If your app directory and the `mila-ui` checkout are
  siblings, run the following command. For another layout, substitute the path
  to your checkout.

  ```sh
  go mod edit -require=github.com/mira-lake/mila-ui@v0.0.0 \
    -replace=github.com/mira-lake/mila-ui=../mila-ui
  ```

Check the desktop runtime with `go tool mygo doctor` from the library checkout, then run the app in a graphical session.

```sh
go mod tidy
CGO_ENABLED=0 go run .
```

### SDK and platform support

Use the MyGo version pinned in [go.mod](go.mod). Desktop apps use native
window input. The Web build renders to a canvas. Applications that require
browser screen-reader access need an accessible host interface.

## Public Component Packages (`ui/*`)

Open a package below for its source. From a checkout, run `go doc -all ./ui/button` to read the button API, including its options and caller-owned state. The [external tests](tests) show how callers exercise each package.

| Layer | Package | Primary Capabilities |
| --- | --- | --- |
| **Foundations** | [ui/theme](ui/theme) | Light, dark and pure black (OLED) palettes, typography, spacing, control sizing, appearance scopes |
| | [ui/prop](ui/prop) | Zero-cost reactive `Options` aliases (`Text`, `Bool`, `Int`, `Float32`, `Float64`), `IntValue`, and static value helpers |
| | [ui/icons](ui/icons), [ui/icons/brands](ui/icons/brands) | 24×24 vector UI icons, animated semantic recipes, two-state morphing icons (`Morph`), and brand marks |
| | [ui/motion](ui/motion) | Finite row transitions, native text motion primitives (`BlurOutUp`, `TextShimmer`, `TextSwap`, `NumericText`), and push/overlay panel reveals (`PanelReveal`) |
| **Atomic Controls** | [ui/button](ui/button) | Primary/neutral/quiet/danger, icon, expanding icon, toggle, multi-select `ToggleGroup`, mode, menu, split, loading, copy |
| | [ui/holdbutton](ui/holdbutton) | Hold-to-confirm action buttons requiring an uninterrupted press or key hold |
| | [ui/slideconfirm](ui/slideconfirm) | Deliberate horizontal slide-to-confirm controls for irreversible and high-impact actions |
| | [ui/undobutton](ui/undobutton) | Delayed action buttons with a reversible countdown window and explicit host completion receipts |
| | [ui/pixelbutton](ui/pixelbutton) | Action buttons with quiet pixel-field faces and attachable pixel-field overlays |
| | [ui/editabletext](ui/editabletext) | Ordinary names and descriptions edited in place, with stable identity and host adoption |
| | [ui/input](ui/input) | Text, icon, prefix/affix, password, search, query, action/select/segmented groups, preference inputs |
| | [ui/floatinput](ui/floatinput) | Single-line native text inputs with animated notched or contained floating labels |
| | [ui/codeinput](ui/codeinput) | Multi-cell verification and OTP code inputs backed by native text editors |
| | [ui/numberinput](ui/numberinput) | Exact-decimal numeric inputs, rolling-digit scrubbers, and click-to-edit auto-value inputs |
| | [ui/textarea](ui/textarea) | Multi-line text input, auto-grow, character counters, validation |
| | [ui/checkbox](ui/checkbox) | Single checkbox, indeterminate select-all, vertical/horizontal groups |
| | [ui/checkboxcard](ui/checkboxcard) | Independent checkbox cards with icons, metadata and list layout |
| | [ui/radiocard](ui/radiocard) | Structured single-choice option cards with descriptions and badges |
| | [ui/toggle](ui/toggle) | Boolean switches, text/icon switches, inline preference rows |
| | [ui/segmented](ui/segmented) | Equal/intrinsic width segmented mode & view switchers |
| | [ui/slider](ui/slider) | Continuous & stepped numeric sliders, range readout, marks |
| | [ui/link](ui/link) | Inline/standalone action & external navigation links |
| | [ui/tag](ui/tag) | Semantic, removable, checkable, and icon status tags |
| | [ui/divider](ui/divider) | Single/double rules, soft strips, text alignment and native content slots |
| | [ui/badge](ui/badge) | Numeric counts, dot indicators, status badges, tinted icon and initial tiles |
| | [ui/spoiler](ui/spoiler) | Click-to-reveal grain/veil covers for text and account fields |
| | [ui/spinner](ui/spinner) | Compact arc/glow loading circles in five sizes, optional track and reduced-motion orbit |
| | [ui/progressring](ui/progressring) | Discrete segmented progress rings with centered counts and continuous fallback above 8 steps |
| | [ui/scrollprogress](ui/scrollprogress) | Minimal monochrome four-edge scroll progress hairlines (`Bar` with optional `Scrub`), compact hollow rings (`Ring`), and `Scroll` container wrapper with `HideScrollbar` |
| | [ui/skeleton](ui/skeleton) | Composable loading blocks, circles and paragraphs with static, pulse and shimmer appearances |
| | [ui/status](ui/status) | Task status indicators, monochrome task markers, and save feedback |
| | [ui/statusbar](ui/statusbar) | Discrete service status history bars (`Bar`, `Legend`), gap-snapping tooltips, and shared inspection spotlighting |
| | [ui/expandabletext](ui/expandabletext) | Measured plain-text preview with line clamping and inline expand/collapse toggle |
| | [ui/shortcut](ui/shortcut) | Tactile keycaps, normalized chords, and capture-scoped shortcut recorder |
| **Navigation & Surfaces** | [ui/picker](ui/picker) | Native/custom select, searchable combobox, multi-select, removable tags, tree single and cascading multiple select |
| | [ui/taginput](ui/taginput) | Free-text tags, local suggestions, explicit creation and keyboard removal |
| | [ui/menu](ui/menu) | Dropdown menus, nested submenus, context menus, hold-to-confirm `ActionMenu` |
| | [ui/actioncluster](ui/actioncluster) | Floating circular trigger expanding into fan, corner quadrant, or line icon clusters with liquid metaball adhesion |
| | [ui/menubar](ui/menubar) | Desktop/application menu bars with keyboard traversal and shortcuts |
| | [ui/toolbar](ui/toolbar) | Single-line adaptive action toolbars with deterministic overflow menus, switches, and badge preservation |
| | [ui/tabs](ui/tabs) | Line, card, and inset deck tab bars with horizontal drag reordering, overflow scrolling, close/add intents, and attention notices |
| | [ui/breadcrumb](ui/breadcrumb) | Hierarchical path navigation with overflow menus |
| | [ui/stepper](ui/stepper) | Linear, clickable, vertical, and validation-aware multi-step flows |
| | [ui/pagetransition](ui/pagetransition) | Direction-aware fade, slide and rise between caller-owned pages in a bounded region; no history or page-state retention |
| | [ui/backdrop](ui/backdrop) | Interactive pointy-top hexagonal honeycomb backdrop with zero idle frames, soft perimeter falloff, and trailing hover glow behind foreground content |
| | [ui/compare](ui/compare) | Horizontal before/after dual-viewport clip slider (`Compare` with surface drag or handle-only pass-through, flick-to-edge inertia, edge peek/hide) and pure-hairline curtain transition (`Wipe`) |
| | [ui/searchresults](ui/searchresults) | Persistent versioned text matches, native selection and host reader slot |
| | [ui/commandpalette](ui/commandpalette) | Grouped command search, keyboard confirmation and host-owned search handoff |
| | [ui/surface](ui/surface) | Popovers, dialogs, drawers, alert confirmations, panel headers |
| | [ui/floatingpanel](ui/floatingpanel) | Anchored contextual edit panels for session/project renaming, quick notes, and compact forms with helper actions |
| | [ui/hovercard](ui/hovercard) | Anchored read-only rich previews with corridor grace, scoped warm handoff, and preserved trigger actions |
| | [ui/helptip](ui/helptip) | Compact circular `?` / `i` contextual help bubbles with lightweight Markdown, hairline dividers, grouped shortcuts, and optional footer actions |
| | [ui/card](ui/card) | Info cards, expandable disclosure cards with interactive summary strips, and flat stacked sections |
| | [ui/notificationcenter](ui/notificationcenter) | Host-owned notification inbox with unread filtering and batch intents |
| | [ui/notification](ui/notification) | Actionable toast/inline notifications, severity banners, progress/countdown notices, window stacks with collapse, follow-up actions and same-ID updates |
| | [ui/descriptions](ui/descriptions) | Standalone statistics, responsive key-value metadata grids, compact bordered lists (`Descriptions-04`), compact icon metadata, path-tail display, and interactive metadata values (`Descriptions-08`–`09`) |
| | [ui/checklist](ui/checklist) | Finite task checklists with status markers, explicit completion summaries, and per-row actions |
| | [ui/reorderlist](ui/reorderlist) | Grip-initiated priority stacks, compact rows, finite grouped transfers and switch-driven visibility groups with spring neighbor displacement, keyboard moves, independent row actions, and bounded edge auto-scroll |
| | [ui/colorpicker](ui/colorpicker) | Anchored color well and floating HSV spectrum picker with format switching and swatches |
| | [ui/iconpicker](ui/iconpicker) | Searchable, categorized picker over Mila's embedded vector icon library |
| | [ui/settings](ui/settings) | Structured settings pages, grouped sections, rows, sub-navigation, autosave switches, and versioned preference field state |
| | [ui/appearance](ui/appearance) | Mode/preset theme pickers and full appearance settings panels (`ThemePicker`, `SettingsPanel`) |
| **Composite Widgets** | [ui/enveditor](ui/enveditor) | Plaintext key/value rows, literal .env copy and atomic paste import |
| | [ui/keybindings](ui/keybindings) | Searchable grouped keybindings settings panel, inline "When" scopes, conflict banners, custom binding creation, and JSON override export |
| | [ui/recorder](ui/recorder) | Microphone-to-strip recording with centered or adaptive anchored reveal and caller-owned audio |
| | [ui/dropzone](ui/dropzone) | File & screenshot dropzone with folding prompt, image previews, limits, and host-owned uploads |
| | [ui/imageviewer](ui/imageviewer) | Standard single-image zoom viewer with shared-bounds slot flight, cursor zoom, clamped drag panning, and generation-checked updates |
| | [ui/split](ui/split) | Horizontal resizable panes (`Layout`), cross-platform frameless window title bars (`TitleBar`), and desktop caption controls (`WindowControls`) |
| | [ui/table](ui/table) | Sortable, selectable tables with expandable details, optional content height, column visibility, sticky headers, empty/loading states and pagination plus five-page sliding `PageNav` |
| | [ui/selectionbar](ui/selectionbar) | Contextual bulk actions, rolling count and explicit clear over a host-owned selection; embedded or bounded floating |
| | [ui/treetable](ui/treetable) | Hierarchical expandable tables with sibling sort and mixed selection |
| | [ui/calendar](ui/calendar) | Month grids, date pickers, bounded date-range pickers, and cylindrical date-time and time-only reels (`DateReel`, `DateReelPicker`) |
| | [ui/meter](ui/meter) | Capacity bars, composition tracks, full-width readings, aligned and stacked rows, shared legends, usage meters, and selectable bar strips |
| | [ui/chart](ui/chart) | Compact sparklines, line, area, grouped/stacked/segmented/normalized bar, and pie/donut charts |
| | [ui/gauge](ui/gauge) | Circular damped-motion gauges and threshold arcs |
| | [ui/heatmap](ui/heatmap) | Yearly/range activity heatmaps with keyboard cell inspection and finite waves |
| | [ui/terrain](ui/terrain) | 3D isometric/perspective activity terrain with orbit and fly-to-cell camera |
| | [ui/list](ui/list) | Compact information rows, independent actions, finite windows and timelines |
| | [ui/timer](ui/timer) | Duration readouts, countdowns and caller-controlled timer actions |
| | [ui/filetree](ui/filetree) | Explorer file trees with shared file type icons, search, inline rename/create drafts, and toolbar |
| | [ui/pathpicker](ui/pathpicker) | Host-driven asynchronous directory and file picker (`Browser`, `PathPickerDialog`) plus inline `PathInput` with path completion popover |
| | [ui/tableofcontents](ui/tableofcontents) | Measured hierarchical article navigation |
| | [ui/markdown](ui/markdown) | Styled Markdown document & stream readers, code fences, raw/JSON viewers |
| | [ui/markdowneditor](ui/markdowneditor) | Hybrid rich-text and raw-source Markdown editor with byte-exact round-trip fidelity |
| | [ui/codeblock](ui/codeblock) | Syntax-highlighted read-only code blocks, line numbers, find, copy chrome |
| | [ui/codeeditor](ui/codeeditor) | Editable multi-tab/single-file code views with find/replace, go-to-line, save receipts |
| | [ui/annotation](ui/annotation) | Version-bound rich-text annotations and collected feedback |
| | [ui/textdiff](ui/textdiff) | Selectable inline prose changes with Unicode-safe word/grapheme comparison |
| | [ui/diffviewer](ui/diffviewer) | Unified & split patch viewers, isolated read-only diff previews (`ReadOnlyPreview`), hunk navigation and summary metrics |
| | [ui/filter](ui/filter) | Host-owned flat AND condition builder through a finite-choice filter toolbar |
| **Experimental Domain & Shells ([`x/*`](x/README.md))** | [x/session](x/session) | Session status dots, program tags, runtime tags, and worker/worktree badges |
| | [x/inlineedit](x/inlineedit) | Selection-anchored AI rewrite controls with host-owned requests and acceptance |
| | [x/messagenav](x/messagenav) | Turn/chapter rails, conversation search and chapter index |
| | [x/speechbubble](x/speechbubble) | Message surfaces with complete-content disclosure, aligned actions and image/file attachments |
| | [x/sendbutton](x/sendbutton) | Fixed-footprint send, submitting, and stop action button |
| | [x/shell](x/shell) | Multi-region desktop and web workbench shell layout (`Layout`, `Prefs`, `Slots`, `Pane`) with collapsible navigation/tool panes and floating cards |
| | [x/contextmeter](x/contextmeter) | Context percentage indicators, capacity triggers, usage breakdowns, and context windows |
| | [x/approval](x/approval) | [Review cards](docs/components/approval.md) for commands, file changes and non-secret questions |
| | [x/working](x/working) | Execution bars, metrics, particle orb/ring and native activity animation |
| | [x/taskmonitor](x/taskmonitor) | Background task monitoring popovers and live task status panels |
| | [x/todo](x/todo) | External three-state AI plan popovers, inline lists, and segmented status rails |
| | [x/toolcall](x/toolcall) | Tool invocation rows, chronological execution groups with priority-ranked filters, reasoning cards, and conversation recap cards |
| | [x/turnchanges](x/turnchanges) | Read-only end-of-turn file change summary cards with aggregated stats, kind badges, overflow folding, and inline read-only diff previews |
| | [x/machineview](x/machineview) | Collapsible multi-machine service status overview panels with shared legend spotlighting and collapsed worst-case rollup bars |
| | [x/taskcard](x/taskcard) | Delegated agent task cards showing execution status and raw dispatch details |
| | [x/quotapool](x/quotapool) | Multi-provider subscription quota pool rails, indicators, and detail cards |
| | [x/sidebar](x/sidebar) | Grouped, icon-rail, nested tree, accordion, and connected sidebars |
| | [x/goal](x/goal) | Goal status popover with progress, budget and host actions |
| | [x/modelpicker](x/modelpicker) | Model and provider picker, permission controls and reasoning sliders |
| | [x/composer](x/composer) | Multiline AI input with references, attachments, execution controls and queue orchestration. Complete composition in Composer-07. |
| | [x/filepanel](x/filepanel) | Workspace file browser, multi-file editor tabs, and standalone single-file view (`Panel`, `View`) |
| | [x/changespanel](x/changespanel) | Multi-file diff stream, revision-bound review tracking, inline review notes, and standalone diff view (`Panel`, `DiffView`) |
| | [x/sessioncanvas](x/sessioncanvas) | Primary session reading and virtualized canvases, inline replies, launch dissolve, floating companion panes, environment footer, and cache policy control |
| | [x/threadpanel](x/threadpanel) | Session overview, Git status/history, multi-version artifacts, and three-layer collaboration inspector panels (`Overview`, `GitPanel`, `ArtifactsPanel`, `CollaborationPanel`) |

## AI Agents: Skill & Local MCP

Point your agent at the [Mila UI Skill](.agents/skills/mila-ui/SKILL.md) and its
[generated catalog index](.agents/skills/mila-ui/references/catalog-index.md).

Run the read-only MCP server with `go run ./cmd/mila-ui-mcp` from a Mila UI
checkout. It uses only the Go standard library and reads the checkout's live
sources. For clients that use an `mcpServers` config, replace the path below
with your checkout's absolute path.

```json
{
  "mcpServers": {
    "mila-ui-mcp": {
      "command": "go",
      "args": ["-C", "/absolute/path/to/mila-ui", "run", "./cmd/mila-ui-mcp"]
    }
  }
}
```

- `search_components` finds Gallery forms by code, copied form link, name, group, or package. It can also find registered codes in pasted text.
- `get_component_guide` reads the matching English Skill guide by form code, guide slug, or package.
- `get_component_api` reads exported Go declarations and their documentation.
- `get_component_example` takes a Gallery code such as `Button-18` and returns
  that form's default Go usage, Gallery route, and source locations. Package and
  topic names also locate relevant checkout examples.
- `list_theme_tokens` returns semantic tokens, appearances, and syntax styles.

A compiled server accepts `--root /absolute/path/to/mila-ui` when launched
outside the checkout. Follow the [contributor instructions](CONTRIBUTING.md#file-placement-rules-for-new-or-refactored-components) to regenerate the Skill index, Gallery guide embeds, and MCP example snapshots.

## Running & Verifying Locally

Run the interactive desktop gallery:

```sh
CGO_ENABLED=0 go run ./cmd/gallery
```

Use `scripts/check.sh` for a quick native build during development and
`scripts/check.sh quick ./tests/button` to run one component's regression suite.
For a local Web build, run `python3 scripts/publish-web.py --build-only`.
Run the [pre-push checks](CONTRIBUTING.md#before-a-github-push) on the outgoing commit.

## Contributing and licensing

Package contracts are described by their exported Go declarations, exercised by
the [component tests](tests), and illustrated by [Gallery examples](internal/gallery).
See the [contributing guide](CONTRIBUTING.md) for implementation and verification.

Mila UI is released under the [MIT License](LICENSE). The [third-party inventory](licenses/README.md)
identifies dependencies, distributed assets and adapted source material.
