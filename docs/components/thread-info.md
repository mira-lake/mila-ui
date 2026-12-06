# Session Panels (`ui/threadpanel`)

`github.com/mira-lake/mila-ui/ui/threadpanel` provides four caller-owned desktop inspector panels grouped under **AI Agents & Sessions → Session Panels** (`ThreadInfo-01..04`):

- **`ThreadInfo-01` — `threadpanel.Overview`**: session metadata (`Parent`, `Notify`, `Project`, `Environment`, `Machine`, `Directory`, `Branch`, `Comparison base`, `Git status`, optional `Pull request`), optional `Automations`/`Forks`/`Uncommitted`, recursive collaboration tree, Git `Commits` timeline, `Files changed` tree, and `Artifacts` index with inline revision popovers.
- **`ThreadInfo-02` — `threadpanel.GitPanel`**: calm branch/base/sync summary, optional commit message box, single contextual primary CTA with inline disabled reason and deduplicated overflow menu, changed-files bridge row, linear commit timeline, and commit detail inspection.
- **`ThreadInfo-03` — `threadpanel.ChangesPanel`**: scope picker (`uncommitted`, `branch`, `turn`, `commit`), revision-bound `Viewed` progress (`IsViewed`, `SetViewed`, `ReviewedCount`), collapsible `Staged` / `Changes` groups in Tree or List mode, Hide-tests & Ignore-whitespace toggles, comment navigation (`Comments i/N`), collapsible review notes shelf, and live `diffviewer.DiffViewer`.
- **`ThreadInfo-04` — `threadpanel.ArtifactsPanel`**: kind filter pills (`All`, `Docs`, `Images`, `Data`, `Pages`) + search, newest-first deduplicated deliverable list, version picker (`vN`) with older-version banner and one-click `Latest` jump, inline `markdown.MarkdownReader` / `codeblock.CodeBlock` / media summary previews, and provenance metadata with `Jump to turn` and same-turn sibling chips.

## Adaptive layout

`GitPanel`, `ChangesPanel`, and `ArtifactsPanel` adapt continuously from narrow inspector sidebars (`< threadpanel.WideSplitThreshold`, 520 DIP) using single-column drill-down with a 36-DIP back bar to wide side-by-side master-detail splits (`>= 520` DIP). `ChangesPanel` also exposes a collapsible left file list in wide mode and switches `DiffViewer` automatically from Unified to Split at `>= 760` DIP (overridable via `ChangesState.SplitModeOverride`).

`Overview` supports `OverviewOptions.FitViewport: true` to fold or share equal item quotas across `Commits`, `Files changed`, and `Artifacts` in sync so the entire panel fits one screen on initial load, handing full control back to the user as soon as a section header or expansion trigger is clicked. Supplying `OnOpenCollaboration`, `OnOpenGit`, `OnOpenChanges`, or `OnOpenArtifacts` renders section drill-down (`↗`) actions aligned to the shared right-edge action rail.

## Ownership and boundaries

All four panels are strictly caller-owned and perform zero Git, filesystem, clock, or network I/O. Hosts supply immutable per-frame snapshots (`OverviewData`, `GitData`, `ChangesData`, `ArtifactsData`), retain one zero-value-ready state struct per mounted panel (`OverviewState`, `GitState`, `ChangesState`, `ArtifactsState`), and execute all mutations via explicit callbacks.

## Public controls composed

| Responsibility | Controls | Guide |
| --- | --- | --- |
| Context fields and paths | `descriptions.Descriptions`, `descriptions.PathValue` | [Descriptions](descriptions.md) |
| Pickers (parent, base, scope, version) | `picker.Select` (`SelectMinimal`) | [Picker](picker.md) |
| Sections and provenance disclosure | `card.ExpandableCard` (`Flat`) | [Expandable card](expandable-card.md) |
| Commit rails and artifact lists | `list.List` | [Information lists](list.md) |
| Changed file hierarchy | `filetree.FileTree` | [File tree](file-tree.md) |
| Diff viewing and counts | `diffviewer.DiffViewer`, `diffviewer.DiffStats` | [Diff viewer](diff-viewer.md), [Diff statistics](diff-statistics.md) |
| Document and data previews | `markdown.MarkdownReader`, `codeblock.CodeBlock` | [Markdown](markdown-reader.md), [Code block](code-block.md) |
| Collaboration hierarchy and status | `sidebar.StyleNavigationRow`, `sidebar.RowAction`, `status.SessionStatusDot` | [Sidebar](sidebar.md), [Session status](session-status.md) |
| Timestamps and actions | `timer.RelativeTime`, `button.Button`, `button.IconButton`, `button.CopyButton`, `menu.StyleMenuPanel`, `menu.StyleMenuItem` | [Relative time](relative-time.md), [Buttons](button.md), [Menu](menu.md) |

## Implementation

- Public package: [ui/threadpanel](../../ui/threadpanel/doc.go) (`overview.go`, `git.go`, `changes.go`, `artifacts.go`)
- Black-box tests: [tests/threadpanel](../../tests/threadpanel/overview_test.go)
- Gallery examples: [internal/gallery/threadinfo.go](../../internal/gallery/threadinfo.go) and [internal/gallery/threadinfo_panels.go](../../internal/gallery/threadinfo_panels.go)
