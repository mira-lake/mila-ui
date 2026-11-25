# Thread Info composition

`ThreadInfo-01` is an application example under **Workbench & Scenarios → Session Info Panel**. It composes public controls in `internal/gallery`; it does not add a public component package.

## Page model

The initial panel contains these information sections:

1. Context fields: parent, project, environment, machine, directory, branch, comparison base and Git status.
2. Collaboration, as a recursive parent/child tree.
3. Git, with peer Commit and Files changed sections, plus conditional forks and
   uncommitted changes.
4. Artifacts, grouped by logical output with retained revisions and original sources.

Choosing a parent adds its notification policy. Inline single-value search pickers without a clear action keep a fixed row height when focus leaves a long selection. The library settings can include forks, uncommitted files, an associated pull request and an automation. These are conditional information rows or sections, rather than four permanently fixed top-level regions.

The panel derives section counts and totals from the supplied records. Choosing a comparison ref updates its label and ahead/behind values. The host resolves Git references and performs any file or network access.

## Public controls used

| Responsibility | Controls | Guide |
| --- | --- | --- |
| Context fields and long paths | `descriptions.Descriptions`, `descriptions.PathValue` | [Descriptions](descriptions.md) |
| Parent and comparison-base choices | `picker.Select` with `SelectMinimal` | [Picker](picker.md) |
| Sections and inline counts | `card.ExpandableCard` with `Flat` | [Expandable card](expandable-card.md) |
| Artifact lists and commit rails | `list.List`, timeline presentation | [Information lists](list.md) |
| Changed files and folders | `filetree.FileTree`, compact chains and trailing slots | [File tree](file-tree.md) |
| Collaboration hierarchy | Native `ui.TreeBase`, `sidebar.RowAction`, `status.SessionStatusDot` | [Sidebar](sidebar.md), [Session status](session-status.md) |
| Change counts | `diffviewer.DiffStats` | [Diff statistics](diff-statistics.md) |
| Event times | `timer.RelativeTime` | [Relative time](relative-time.md) |
| Artifact details and revisions | Native `ui.PopoverBase`, `descriptions.Descriptions`, `picker.Select` | [Descriptions](descriptions.md), [Picker](picker.md) |
| Independent copying | `button.CopyButton` | [Buttons](button.md) |

## Interaction and state

Retain the context choices, each section's disclosure state, each list's selection and finite window, collaboration-tree state, artifact revision choices and panel scroll state with the original thread and window. The implementation has independent owners for the detail page and its module page. No component owns a backend connection.

File-record changes refresh the retained tree and its counts from the same
snapshot as the section summary, including in-place record edits. Matching
original paths retain folder disclosure and selection; removal clears a missing
cursor rather than leaving a stale selected path.

The composition supports parent and comparison-base selection, path/branch/SHA copying, independent section folding, finite commit-list expansion, exact statistics and full-date popovers. Commit history initially shows five of seven records. The seven changed files initially remain fully visible in an expanded directory tree, without a second list-expansion control. Folder arrows and native Left/Right independently fold their subtrees; closing the whole file section retains folder disclosure and original-path selection.

The collaboration tree uses stable IDs, native arrow-key navigation and shared session-status vocabulary. Rows show title, status and descendant count without agent/session type badges. A single row click or Enter/Space requests opening that original session, including parents with children. The leading arrow only folds the branch. The trailing open action is revealed on hover or keyboard focus; Tab enters it and Shift+Tab returns to its row. Moving keyboard focus never navigates. The host supplies `Current` independently of focus and handles `OpenSession`; a request does not assert successful navigation. The gallery records the request below the panel rather than adding a destination reader. Search projects matching nodes and their ancestors with separate disclosure flags; closing it restores the normal disclosure state. Descendant counts retain the original hierarchy and expose direct/total counts in their tooltips. A parent with working descendants uses the established agents-active status.

Search actions appear on header hover or keyboard focus, remain visible while
search is open, and unfold their section before focusing the query when opened.
Native Escape first clears a
nonempty query; Escape with an empty query closes search and returns focus to its
action without folding the section. Source location reveals and focuses the
producer through the surrounding panel's scroll container without opening it.

The artifact index contains useful outputs rather than every stored file. Input attachments, read files, logs and temporary build products are not automatically outputs. Each row opens details from its title or version action. Revision selection retains one logical object and copies that revision's exact path. Source navigation reveals and selects the actual producing collaborator, reopening its ancestors and section. Current-thread outputs retain that attribution. Escape dismisses the details overlay without folding the section beneath it. Closing artifact search clears its query and preserves revision choices. File readers and download destinations remain host-owned; this composition currently provides details, revision selection, path copying and local source navigation.

Copy and version controls own Enter independently of the enclosing list's
selected row. Path copies keep native Tab/Shift+Tab order without focusing a
read-only container. Escape from artifact details restores the version control;
an outside pointer dismissal leaves focus with the clicked destination.

## Layout

A warm neutral surface with 6-DIP corners contains compact 13-DIP text, 28-DIP list rows and 32-DIP fields. Section headings have a shared leading disclosure column; counts and secondary information use 12 DIP. Labels omit decorative icons, while paths and Git identifiers use monospace. Ahead/behind arrows retain a localized full description. Embedded `List` sections bleed `-6` DIP inside the section's 12-DIP gutter so leading markers, titles and trailing slots stay locked to the 12-DIP reading edge while hover and selection pills retain a 6-DIP cushion around icons and actions. Copy actions reveal on row hover or focus, retaining their layout slots and remaining visible while focused. Artifact rows present their active revision as a compact monospace badge trigger (`v1`, `v2`, `v3`) compatible with light, dark and pure black OLED appearances. Time slots reserve the widest localized value measured in the active font, including the timestamp button's padding, and align values to one trailing edge.

Git uses a quiet group label with peer, independently collapsible Commit and
Files changed headings. Timeline markers belong only to commit history. The
changed-file index uses the shared compact FileTree: open/closed folder glyphs,
independent disclosure arrows and ancestor guides explain the actual parent/child
relationships. Complete single-directory chains such as `internal / review`
share one row; branching directories such as `state`, `cache` and `tests` keep
their levels. The fixture includes direct files, siblings and a four-level
visible path so the hierarchy can be inspected. Each file retains its original
full path, available in the tooltip and native path-copy action.

Folder rows show their changed-file count in the reserved trailing slot. File
rows show aligned addition/deletion columns and retain exact-count details;
zeros stay muted. Counts remain in the native row labels as well. The section
heading retains the total file count and aggregate statistics while folded.
The file tree uses its shared 24-DIP compact density and 14-DIP names, fits its
content and omits its toolbar and outer frame. The working-tree section follows
the same presentation. Green and red convey additions and deletions. Collaboration
status follows `SessionStatus-01`; source links use the interaction accent.
Tree indentation is 16 DIP per level, with regular-weight titles and independent
count/action slots. Only the host-confirmed current session gets a quiet neutral
selection; focus uses its native outline. Full-title tooltips are limited to
truncated collaboration titles. Artifact rows retain their quiet version action;
details include an explicit close button. Both sections fit their content without
an empty fixed-height viewport or duplicated toolbar.

The example first fills one narrow information panel. Readers, the separate diff-review page, tool tabs, terminals and the surrounding workbench are outside its responsibility.

## Implementation

The retained [panel model and renderer](../../internal/gallery/threadinfo.go), [context fields](../../internal/gallery/threadinfo_metadata.go), [activity and file summaries](../../internal/gallery/threadinfo_activity.go), [changed-file tree](../../internal/gallery/threadinfo_files.go), [collaboration tree](../../internal/gallery/threadinfo_collaboration.go), [artifact index](../../internal/gallery/threadinfo_artifacts.go), [collaboration records](../../internal/gallery/threadinfo_data.go) and [artifact records](../../internal/gallery/threadinfo_artifact_data.go) are application composition source. Use the public-control guides above when adapting the example to an application-owned model.
