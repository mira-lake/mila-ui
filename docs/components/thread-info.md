# Session Panels (`ui/threadpanel`)

`github.com/mira-lake/mila-ui/ui/threadpanel` provides four caller-owned desktop inspector panels grouped under **AI Agents & Sessions → Session Panels** (`ThreadInfo-01..04`):

- **`ThreadInfo-01` — `threadpanel.Overview`**: session metadata (`Parent`, `Notify`, `Project`, `Environment`, `Machine`, `Directory`, `Branch`, `Comparison base`, `Git status`, optional `Pull request`), optional `Automations`/`Forks`/`Uncommitted`, recursive collaboration tree, Git `Commits` timeline, `Files changed` tree, and `Artifacts` index with inline revision popovers.
- **`ThreadInfo-02` — `threadpanel.GitPanel`**: compact 2-line branch/base/sync status bar, changed-files bridge row, stage-aware commit zone with optional AI-generate trigger (`OnGenerateCommitMessage`) and default-collapsed `CommitFiles` file picker (auto-expanded when `ExternalPartialStaging` is true), contextual `PrimaryAction` + optional `SecondaryAction` with inline disabled reason, `menu.ActionMenu` overflow supporting monospace `Command`, disabled `Reason`, and continuous `HoldDuration` confirmation, linear commit timeline, and commit detail with file-type leading icons, `OnOpenCommitDiff`, and inline frameless diff quick-preview (`GitCommitFile.OldText`/`NewText`).
- **`ThreadInfo-03` — `threadpanel.ChangesPanel`**: continuous multi-file diff stream with sticky file headers, smart default expansion (`IsExpanded`, `SetExpanded`, `ExpandAll`, `CollapseAll`), separate collapsed noise group for generated/lock files and large-file placeholders, scope picker (`uncommitted`, `branch`, `turn`, `commit`), revision-bound `Viewed` progress (`IsViewed`, `SetViewed`, `ReviewedCount`), right-side docked/drawer file index (`Staged` / `Changes` in Tree or flat List mode), Hide-tests / Ignore-whitespace / Wrap options, dual-track zero-footprint annotations (1-click line/file `OnAttachToChat` plus inline gutter review notes via `OnAddNote` / `OnSendNoteNow` / `OnDeleteNote` / `OnSendNotes`), and quick-jump (`Ctrl/Cmd+P`).
- **`ThreadInfo-04` — `threadpanel.ArtifactsPanel`**: kind filter pills (`All`, `Docs`, `Images`, `Data`, `Pages`) + search, newest-first deduplicated deliverable list, version picker (`vN`) with older-version banner and one-click `Latest` jump, inline `markdown.MarkdownReader` / `codeblock.CodeBlock` / media summary previews, and provenance metadata with `Jump to turn` and same-turn sibling chips.

## Adaptive layout

`GitPanel` and `ArtifactsPanel` adapt from narrow inspector sidebars (`< threadpanel.WideSplitThreshold`, 520 DIP) using single-column drill-down with a 36-DIP back bar to wide side-by-side master-detail splits (`>= 520` DIP). `ChangesPanel` always renders a continuous multi-file diff stream, docks its right-side collapsible file index at `>= 620` DIP (switching to an overlay drawer below `620` DIP), and switches embedded `DiffViewer` instances automatically from Unified to Split at `>= 760` DIP (overridable via `ChangesState.SplitModeOverride`).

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
| Timestamps and actions | `timer.RelativeTime`, `button.Button`, `button.LoadingButton`, `button.IconButton`, `button.CopyButton`, `checkbox.Checkbox`, `menu.ActionMenu`, `menu.DropdownMenu` | [Relative time](relative-time.md), [Buttons](button.md), [Checkbox](checkbox.md), [Menu](menu.md) |

## Implementation

- Public package: [ui/threadpanel](../../ui/threadpanel/doc.go) (`overview.go`, `git_types.go`, `git.go`, `git_detail.go`, `changes_types.go`, `changes.go`, `changes_stream.go`, `changes_index.go`, `changes_notes.go`, `artifacts.go`)
- Black-box tests: [tests/threadpanel](../../tests/threadpanel/overview_test.go)
- Gallery examples: [internal/gallery/threadinfo.go](../../internal/gallery/threadinfo.go) and [internal/gallery/threadinfo_panels.go](../../internal/gallery/threadinfo_panels.go)
