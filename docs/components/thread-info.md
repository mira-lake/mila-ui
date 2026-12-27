# Session Panels (`x/threadpanel`)

`github.com/mira-lake/mila-ui/x/threadpanel` provides caller-owned desktop inspector panels grouped under **AI Agents & Sessions → Session Panels** (`ThreadInfo-01`, `ThreadInfo-02`, `ThreadInfo-04`, `ThreadInfo-06`), along with shared inspector header/feedback chrome (`PanelHeader`, `PanelFeedbackBar`) and the standalone `ArtifactView`. Workspace file browsing (`ThreadInfo-05`), diff review (`ThreadInfo-03`), and session canvases/companion panes live in sibling packages [File Panel](file-panel.md) (`x/filepanel`), [Changes Panel](changes-panel.md) (`x/changespanel`), and [Session Canvas](session-canvas.md) (`x/sessioncanvas`). Packages under `x/*` are experimental, are not covered by the stable `ui/*` v1 compatibility commitment, and may change as domain patterns evolve:

- **`ThreadInfo-01` — `threadpanel.Overview`**: session metadata (`Parent`, `Notify`, `Project`, `Environment`, `Machine`, `Directory`, `Branch`, `Comparison base`, `Git status`, optional `Pull request`, with `OnParentChange`, `OnNotifyChange`, and `OnBaseChange` callbacks on `OverviewOptions`), optional `Automations`/`Forks`/`Uncommitted files`, recursive collaboration tree, Git `Commits` timeline, `Committed changes` tree, and `Artifacts` index with inline revision popovers.
- **`ThreadInfo-02` — `threadpanel.GitPanel`**: branch and sync summary with a responsive `Compare` or `vs` prefix before the comparison base, changed-files bridge row, stage-aware commit zone with optional AI-generate trigger (`OnGenerateCommitMessage`) and default-collapsed `CommitFiles` file picker (initially expanded with `ExternalPartialStaging`), contextual `PrimaryAction` + optional `SecondaryAction` with inline disabled reason, `menu.ActionMenu` overflow supporting monospace `Command`, disabled `Reason`, and continuous `HoldDuration` confirmation, linear commit timeline, and commit detail with file-type leading icons, `OnOpenCommitDiff`, and inline frameless diff quick-preview (`GitCommitFile.OldText`/`NewText`).
- **`ThreadInfo-04` — `threadpanel.ArtifactsPanel`**: kind filter pills (`All`, `Docs`, `Images`, `Data`, `Pages`) + search, newest-first deduplicated deliverable list, version picker (`vN`, invoking `OnSelectVersion(artifactID, revisionID)` on selection—anonymous revisions whose position conflicts with an explicit ID report `""`) with older-version banner and one-click `Latest` jump, inline `markdown.Reader` / `codeblock.CodeBlock` / media summary previews, and provenance metadata with `Jump to turn` (`OnJumpToTurn(artifactID, turnID)`, disabled when `nil`) and same-turn sibling chips.
- **`ThreadInfo-06` — `threadpanel.CollaborationPanel`**: three-layer session lineage and subscription tree split into three clean active sections (any empty section renders 0 px): flat **Context** (`session.CollabRelationParent`, `session.CollabRelationCurrent`, `session.CollabRelationSibling`, with a subtle inline `Parent` pill right after the parent title so every Context provider icon aligns on one left axis), **Child Sessions** (Layer-2 `session.CollabRelationChildSession` rows sharing a fixed 16-DIP disclosure slot, expanding subscribed Layer-3 children aligned with the parent title column, terminated vertical/L-branch guide lines, smooth `Collapse: true` group transitions, and `(+N)` pills for deeper descendants), and flat **Subagents** (directly dispatched `session.CollabRelationSubagent` items). Setting `CollaborationOptions.FitViewport: true` mirrors `Overview`'s synchronized equal-quota viewport fitting across **Context**, **Child Sessions**, and **Subagents** so all active sections stay visible together within one screen with per-section `"Show N more"` / `"Show less"` toggles (`CollaborationState.SectionExpanded`, `CollaborationState.CollaborationAutoLimits`). Main rows stay minimal and carry zero unread concepts (`session.Unread` normalizes to `session.Idle`): `theme.IconSmall` `CollabMember.ProviderIcon` (`*ui.SVG`, with semantic fallback), single-line title + optional inline parent/worktree/`(+N)` badges, running-only tabular elapsed duration, and a fixed rightmost 28-DIP status slot (quiet `icons.CircleCheck()` for settled non-error items; `session.StatusDot` with `ReservePauseSlot: true` otherwise). Secondary metadata—role, binary `session.CollabSubscription` (`session.CollabSubscriptionSubscribed` vs `session.CollabSubscriptionUnwatched`) paired with `session.CollabDeliveryMode` (`session.CollabDeliveryImmediate` vs `session.CollabDeliveryQueued`), spawn `session.CollabOrigin` (`session.CollabOriginFresh`, `session.CollabOriginFork`, `session.CollabOriginCrossModelFork`), sanitized runtime kind, worktree branch, total execution duration (`Duration` / `FinishedAt - StartedAt`), relative time, and summary—opens in a slow left-anchored `hovercard.HoverCard` (`hovercard.StartStart`, `hovercard.SlowOpenDelay`, dismissed by `CollaborationState.Reset()`). Hover overlays use `↖` (`SquareArrowOutUpLeft`) for `OnOpenInTab`. The header folds exact section-summed item counts directly inside the `Active` / `All` segment labels and adds a tag toggle button (`CollaborationPrefs.ShowRuntimeTags`, default `false`) to reveal inline `Agent`/`CLI`/`Exec` tags on non-subagent rows (native subagents are always subscribed, expose no unsubscribe toggle, and never display `Exec` or shell runtimes). Optional `OnToggleSubscription` bell/bell-off toggles appear strictly on active `Sibling` and `ChildSession` rows. Collapsed subscribed parents bubble highest-priority monitored status, hovering the list area freezes dispatched row order, settled items fold into a default-collapsed `Completed` section with `Collapse: true` disclosure transition under `CollabFilterAll`, and per-node continuous-hold `OnStop` (`holdbutton.Button`) is restricted strictly to active subscribed dispatched members with `CanStop: true`.

## Adaptive layout

`GitPanel` and `ArtifactsPanel` adapt from narrow inspector sidebars (`< threadpanel.WideSplitThreshold`, 520 DIP) using single-column drill-down with a 36-DIP back bar to wide side-by-side master-detail splits (`>= 520` DIP).

`Overview` supports `OverviewOptions.FitViewport: true` to fold or share equal item quotas across `Commits`, `Files changed`, and `Artifacts` in sync so the entire panel fits one screen on initial load, handing full control back to the user as soon as a section header or expansion trigger is clicked. `GitPanel` similarly supports `GitOptions.FitViewport: true` (`GitState.GitAutoCommitLimit`) so the commits timeline fills the remaining viewport height before folding overflow behind `"Show N more"` / `"Show less"`. Supplying `OnOpenCollaboration`, `OnOpenGit`, `OnOpenChanges`, or `OnOpenArtifacts` renders section drill-down (`↗`) actions aligned to the shared right-edge action rail.

## Ownership and boundaries

In `Overview`, an empty committed file list can mean that comparison data is unavailable. This happens when the snapshot reports commits or an ahead count without a file list, or when it supplies neither a base revision nor base options. In that case the panel omits the count and line totals. Emptying a file group clears its selection.

Keep the same immutable `GitData.Commits` slice when updating working files, actions or status. Publish a new slice when a commit or its files change. This lets the timeline and detail view keep focus during unrelated updates. Reuse `GitData.CommitFiles` for clock updates and supply a new slice when paths or staging selections change.

When file selection is the next step, the hint under the commit button opens the picker. Users choose the files themselves. They can collapse and reopen the picker during external partial staging without changing their ordinary expansion preference.

`GitOptions.ValidateCommitMessage` receives committed text when the commit box is visible and the primary action is available. Return a reason to block the action or an empty string to allow it. Composition text stays in the editor until committed.

The host owns the panels and standalone artifact view and handles Git, filesystem and network access. Hosts supply immutable data snapshots (`OverviewData`, `GitData`, `ArtifactsData`, `CollaborationData`, `Artifact`), retain one zero-value-ready state struct per mounted instance (`OverviewState`, `GitState`, `ArtifactsState`, `CollaborationState`, `ArtifactViewState`), and execute all mutations via explicit callbacks. Use `threadpanel.PanelHeader` for 36-DIP inspector header bars whose switchable tabs keep fixed icon slots and hit targets across selection and hover (showing all labels simultaneously when space fits, and rendering fixed icon-only buttons with localized tooltips and accessible names when narrow), `threadpanel.PanelFeedbackBar` for 26-DIP dismissible panel notices, and `threadpanel.ArtifactView` for promoted single-artifact workspace tabs.
For live data, pass a caller-owned `*ui.Signal[*Data]` (such as
`*ui.Signal[*OverviewData]`, `*ui.Signal[*GitData]`, `*ui.Signal[*ArtifactsData]`,
or `*ui.Signal[*CollaborationData]`) and publish fresh snapshots while keeping
the panel's `Options` static so editors, search inputs, and scroll containers
stay mounted across data, theme, and locale updates. Call `Refresh()` on the UI
thread after direct edits to retained state fields. Use `Reset()` when clearing
or detaching `GitState`, `ArtifactsState`, `CollaborationState`, or
`ArtifactViewState`. Disable panels or controls via native `Element.Disabled`,
and control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.

**Collaboration preferences.** Supply `CollaborationOptions.Prefs` to persist
the filter and `CollaborationPrefs.ShowRuntimeTags` across mounts. Runtime tags
default to hidden. Neither `CollaborationPanel` nor `sessioncanvas.CompanionCollabCard` displays unread indicators. The hover card shows the runtime type and omits a summary that only repeats the status. The status dot retains its full tooltip.

## Public controls composed

| Responsibility | Controls | Guide |
| --- | --- | --- |
| Context fields and paths | `descriptions.Descriptions`, `descriptions.PathValue` | [Descriptions](descriptions.md) |
| Pickers (parent, base, version) | `picker.Select` (`SelectMinimal`) | [Picker](picker.md) |
| Sections and provenance disclosure | `card.ExpandableCard` (`Flat`) | [Expandable card](expandable-card.md) |
| Commit rails and artifact lists | `list.List` | [Information lists](list.md) |
| Changed file hierarchy | `filetree.FileTree` | [File tree](file-tree.md) |
| Diff viewing and counts | `diffviewer.DiffViewer`, `diffviewer.DiffStats` | [Diff viewer](diff-viewer.md), [Diff statistics](diff-statistics.md) |
| Deliverable previews | `markdown.Reader`, `codeblock.CodeBlock` | [Markdown](markdown-reader.md), [Code block](code-block.md) |
| Collaboration hierarchy and status | `sidebar.StyleNavigationRow`, `sidebar.RowAction`, `session.StatusDot`, `session.RuntimeTag`, `session.WorktreeBadge`, `hovercard.HoverCard`, `hovercard.Summary`, `segmented.Segmented` | [Sidebar](sidebar.md), [Session status](session-status.md), [Hover card](hover-card.md), [Segmented](segmented.md) |
| Timestamps and actions | `timer.RelativeTime`, `button.Button`, `button.LoadingButton`, `button.IconButton`, `holdbutton.Button`, `button.CopyButton`, `checkbox.Checkbox`, `menu.ActionMenu`, `menu.DropdownMenu` | [Relative time](relative-time.md), [Buttons](button.md), [Checkbox](checkbox.md), [Menu](menu.md) |

## Related packages

- [File Panel](file-panel.md) (`x/filepanel`): workspace file browser (`ThreadInfo-05`) and standalone `filepanel.View`
- [Changes Panel](changes-panel.md) (`x/changespanel`): multi-file diff stream (`ThreadInfo-03`) and standalone `changespanel.DiffView`
- [Session Canvas](session-canvas.md) (`x/sessioncanvas`): session reading/virtual canvases, streaming replies, launch dissolve, and companion panes

## Implementation

- Public package: [x/threadpanel](../../x/threadpanel/doc.go) (`doc.go`, `overview.go`, `overview_types.go`, `overview_sections.go`, `overview_artifacts.go`, `git.go`, `git_types.go`, `git_actions.go`, `git_detail.go`, `git_sections.go`, `artifacts.go`, `artifacts_types.go`, `artifact_view.go`, `collaboration.go`, `collaboration_types.go`, `collaboration_tree.go`, `collaboration_rows.go`, `collaboration_hover.go`, `header.go`, `feedback_bar.go`, `prefs.go`, `chrome.go`, `updates.go`, `viewport_fit.go`)
- Black-box tests: [tests/x/threadpanel](../../tests/x/threadpanel/overview_test.go)
- Gallery examples: [internal/gallery/threadinfo.go](../../internal/gallery/threadinfo.go), [internal/gallery/threadinfo_panels.go](../../internal/gallery/threadinfo_panels.go), and [internal/gallery/threadinfo_collaboration.go](../../internal/gallery/threadinfo_collaboration.go)
