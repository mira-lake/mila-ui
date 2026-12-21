# Component Browser (`cmd/gallery`)

The component browser presents all **550 active component forms** across **104 public packages** (92 `ui/*` packages — 91 top-level packages plus `ui/icons/brands` — and 12 `x/*` packages) in both native desktop and WebAssembly builds.

## Default Entrance & Navigation Hierarchy

Launching `cmd/gallery` opens the **catalog overview** (`Mode = "catalog"`), organized by the three-level hierarchy defined by `internal/gallery/catalog_organization.go` under three non-collapsible visual sidebar partitions (**基础界面 / Core UI**, **专业与工程 / Data & Engineering**, **AI 工作台 / AI Workbench**):

1. **Level 1 · Functional Group** (12 groups, capped at 15 modules per group):
   - **基础界面 / Core UI**: `视觉与动效` / Foundations & Motion, `操作与导航` / Actions & Navigation, `输入与编辑` / Input & Editing, `选择与日期` / Selection & Date, `内容与集合` / Content & Collections, `反馈与状态` / Feedback & Status, `布局、浮层与设置` / Layout, Overlays & Settings.
   - **专业与工程 / Data & Engineering**: `数据可视化` / Data Visualization, `阅读与开发` / Reading & Developer.
   - **AI 工作台 / AI Workbench**: `AI 对话与执行` / AI Conversation, `AI 协同与编排` / AI Agents & Sessions, `AI 观测与装配` / AI Ops & Setup.
   Clicking a group row opens its catalog directory and toggles the list of modules. Its trailing chevron toggles the same list in place.
2. **Level 2 · Component Module** (for example `按钮` / Button, `选择器` / Select, `迷你趋势图` / Sparkline): Clicking the module row opens the all-variants module page (`#components/module/<slug>`); clicking its trailing chevron folds or unfolds its forms in place.
3. **Level 3 · Discoverable Form** (for example `Button-01` .. `Button-19`, `CodeInput-01`, `NumberInput-01`): Opens the dedicated component detail page with live interactive preview, state controls, and a contextual table of contents. The footer includes a collapsible component guide (**Agent 阅读 / Agent Guide**). When the page provides a code example, the **Go** row has expand and copy controls. On pages without an example, the row shows only a source-file link.

## Domain and product placement

Modules are grouped by primary object and user intent without catch-all buckets:

- **Layout, Overlays & Settings** (`布局、浮层与设置`) holds `ShellLayout-01..03` (module slug `workbench-layout`, entry slugs `shell-layout`, `shell-layout-mac`, `shell-layout-web`), dialogs/drawers/floating panels/hover cards/help tips, collapsible/resizable containers, and settings modules (`Settings-01..02`, `AppearanceCards-01` + `Settings-03` under `appearance-settings`, `SettingSwitch-01..03`, `Keybindings-01`).
- **AI Conversation** (`AI 对话与执行`) keeps the single-session interaction suite together (`Composer`, `SendButton`, `ModelSelector`, `SpeechBubble`, `MarkdownStream`, `MessageNavigation`, `AIInlineEdit`, `Approval`, `ToolCall`, `TodoList`, `Working`, `TurnChanges`).
- **AI Agents & Sessions** (`AI 协同与编排`) unifies multi-session and collaboration controls (`ProjectNavigation`, `SessionStatus`, `SessionMenu-01`/`WorktreeMenu-01`, `ThreadInfo-01..06`, `TaskCard`, `TaskMonitor`).
- **AI Ops & Setup** (`AI 观测与装配`) gathers context windows, quota pools, and machine views (`Context`, `QuotaPool`, `MachineView`).
- **Actions & Navigation** (`操作与导航`) holds buttons, menus, navigation rails, command palette, search results, and `ReversibleAction-01`.

The complete sequence is in [Catalog order](catalog-order.md).

Navigation headings use the current language. Cards and detail headings keep
the canonical English identities available. Sidebar badges count positions
across the full module, including modules with more than one code prefix.
Filtering preserves these positions. Empty groups are hidden.

## Deep-Link Routes

`State.BrowserLocation()` and `State.RestoreBrowserLocation(...)` support stable fragments across desktop history and Web URLs:

- `#components` (or empty): Catalog overview grid (`?q=<search>` and `?group=<group>` filters supported).
- `#components/module/<module-slug>`: Level-2 stage showing every variant in the module. Lookup also accepts the canonical group/module path or exact module name.
- `#components/<Code>`: Canonical component code link (for example `#components/Button-01`, `#components/ShellLayout-01`, `#components/DesignFoundation-01`).
- `#components/<slug>` and `#components/<index>`: Entry slug and registered page index (for example `#components/button` or `#components/86`) resolved to the same canonical entry.
- `#showcase/workbench` opens the full-screen workbench. Its exit action returns to the previous Gallery location, or uses browser history when opened without a return location.

## MCP usage by form

`get_component_example` accepts a canonical form code and returns its Gallery
route, repository-relative source locations, and code from the default English
detail page. The `topic` and `source_path` fields identify the topic and tracked Gallery implementation. Source locations resolve against the current checkout. Forms
without a copy block link to their registered renderer or composition.
`asset_status` identifies a missing or unreadable snapshot or a code that
requires regenerating it.

Run `python3 scripts/generate-gallery-examples.py` when the Gallery's copied
code changes. The generator opens every registered detail in the headless
MyGo tester and records the strings passed to the same code renderer the
Gallery uses. The checked-in JSON lets MCP serve the fragments with the Go
standard library. `--check` renders again and compares the resulting JSON in
the local official SDK gate and the manual Agent Skill & MCP workflow.

## Live & Bounded Previews

Cards marked `LivePreview: true` mount real `ui/<component>` primitives inside isolated preview state so interactive hover, focus, and finite motion remain genuine while offscreen animations stop repainting automatically.

`Composer-03`, `Composer-07`, `ShellLayout-01..03`, and `QuotaPool-04` offer
**Original-size preview** above the interactive example on their detail pages.
The stage uses the current window's DIP viewport so full-width compositions
run without the detail column's narrow constraint. The detail and the stage
share live specimen state (drafts, attachments, layout widths, and settings),
mounting the active view one at a time. Return restores the detail scroll and
focuses the preview action. The stage stays on the canonical form route. Escape
goes to active input or overlay interactions first. In `Composer-07` the
conversation also shares its pending queue, WorkingBar state and transcript
with the detail example.

Desktop detail pages also provide a lazy **Command Palette** (`⌘K` / `Ctrl+K`)
built on `ui/commandpalette` for direct jumps across all forms and quick
appearance, high-contrast, and language switches. Closed palettes allocate
no items and mount no overlay nodes. On `CommandPalette-01`, the shell yields
`⌘K` / `Ctrl+K` to the specimen.

## Navigation disclosure

The catalog initially shows its first group and that group's modules, with all
third-level form lists collapsed. The same targets work in the sidebar and
drawer. Clicking a group marker, title or row space opens the group directory
and toggles its module list. Clicking a module icon, title or row space opens
its variants directory and preserves the expansion of its forms. Enter or
Space activates the focused row. Activating the current directory again keeps
its scroll position and history entry. Folding a group remembers each module's
expansion for the next time the group opens.

Trailing chevrons change only their branch's expansion, preserving the active
page, its scroll position and selection. The tree's Left and Right keys can
also collapse or expand the focused branch. Selection and expansion are
independent states on the native tree item. Group activation keeps the tree
visible so the next module can be picked immediately. In a drawer, choosing
a module or form dismisses it to show that destination. Either chevron keeps
the drawer open. In the narrow directory, the tree rows and the search field
share the drawer’s horizontal inset.

An explicit module or form link reveals its parent path, including the module
itself. Back and Forward restore the visited route with current disclosure.
Search has separate expansion state for its matches; clearing the query
restores the normal expansion choices.

## Catalog card presentation

Directory cards use one continuous, gallery-owned quiet surface independent of
real component surfaces and input borders. The preview and description
share that surface; only the outer low-contrast border defines the card. Buttons use an 88 DIP preview slot; other compact control modules retain
112 DIP, while complex previews retain 184 DIP.
The tallest preview tier in each row sets its shared preview height. Real controls
keep their native dimensions; the card changes surrounding space only. The flex
row stretches card surfaces and aligns their trailing example actions without
changing the keyed preview ancestry used for native editing state.

Localized names lead the cards at 16 DIP, with 13 DIP purpose text. Optional
`catalog_<slug>_summary` messages in the existing locale catalog own short
directory-only sentences; absent keys fall back to the full localized purpose.
Search retains the full purposes. Non-English locales show the canonical English
name as secondary text, and every locale keeps selectable stable codes.
The title and separate Open example action navigate; preview controls operate
only themselves. The catalog heading, count and purpose filter share a wrapping
toolbar. Search remains in the existing shell.

## Search relevance

Pasted form codes such as `'Context-02'` are recognized with common paired
quotes, backticks, and punctuation. Complete registered codes in prose are
promoted in first-occurrence order, with duplicates removed. A copied Gallery
form link can use a fragment, a root-relative address, or an HTTP(S) address,
including a local port or a self-hosted subdirectory. Inline Markdown links use
the destination. A form link must contain the exact `#components/<locator>`
route with a registered code, entry slug, or page number. Path and query text
carry no identity. The address is used only to resolve the form in the local
catalog. MCP `search_components` resolves against its selected checkout.

Pasting retains the original input and shows results. Enter opens a single form
when the entire query is its code or one-form link, with optional surrounding
punctuation. Bare registered slugs and page numbers also open their forms, and
explicit module locators open their module. For context or multiple references,
select a result from the list.

For ordinary keyword filtering, every word must match a form's prepared fields.
Exact Code, original slug and
numeric identity lead, followed by exact form names and exact discovery
phrases. Other matches rank by form name, module/group name, then
purpose/document text. Discovery phrases can also supply a word in a combined
query. The Gallery and MCP read a small shared table in
[`catalog.go`](../../internal/gallery/catalog.go) for common terms.
For example, `combobox` and `autocomplete` lead to the searchable selector,
while `code autocomplete` and `代码补全` lead to editor completions. Matches
retain their group and module: each group and module takes its best descendant's
rank. Ties use the original navigation order. Sidebar and overview cards share
this projection; no fourth result level is introduced. Empty or whitespace-only
queries restore normal ordering and disclosure. Name and discovery searches
remain filters. The immutable
field index and current filter projection hold no query history or widget state. Existing
keyed parents retain edited previews when excluded; viewport row measurements
are discarded when query, group, width, locale or font changes.
