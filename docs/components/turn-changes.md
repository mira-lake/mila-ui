# Turn Changes

`turnchanges.Card` (`x/turnchanges`) renders a read-only turn-end file changes
summary card (`TurnChanges-01`) composed from `diffviewer.DiffStats`, optional
embedded `diffviewer.ReadOnlyPreview` previews, and `ui/theme` panel surfaces
across Moon Light, Moon Dark, and OLED Pure Black appearances.

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/x/turnchanges"
)

func TurnSummary(summary *turnchanges.State, comparison *editor.DiffState) ui.Element {
	files := []turnchanges.FileChange{
		{
			ID:    "card.go",
			Path:  "x/turnchanges/card.go",
			Kind:  turnchanges.FileAdded,
			Stats: diffviewer.DiffCounts{Added: 42, Deleted: 0, Status: diffviewer.StatsComplete},
			Diff:  comparison,
		},
	}
	return turnchanges.Card(summary, files, turnchanges.Options{
		VisibleLimit: 5,
		OnOpenDiff:   func(turnchanges.FileChange) {},
		OnOpenFile:   func(turnchanges.FileChange) {},
	})
}
```

Retain one `turnchanges.State` per turn and window. Pass a reactive list
(`*ui.Signal[[]turnchanges.FileChange]` or `func() []turnchanges.FileChange`)
as the second argument for replacement snapshots and use stable file IDs to
preserve disclosure across reordering. Advance `Revision` (`func() uint64`)
after replacing a preview's buffers or changing its presentation. With
`OnStateChange`, assign the accepted proposal to the shared state and call
`Refresh()` on the shared state.

## Behavior and layout

- **Default collapsed state**: zero-value `turnchanges.State` starts collapsed
  as a single-line summary bar showing the file count and aggregated `+N −M`
  statistics. A `nil` state renders all files open without card-level collapse
  or overflow toggles (so entries are never hidden without a toggle).
- **Honest aggregate statistics**: when `Total` is `nil`, line counts sum with
  uint64 saturation across `diffviewer.StatsComplete` and
  `diffviewer.StatsPartial` entries. When at least one countable entry is
  present, any `diffviewer.StatsPartial`, `diffviewer.StatsPending`,
  `diffviewer.StatsUncountable`, or `diffviewer.StatsUnknown` entry (or uint64
  saturation) renders the combined header as `diffviewer.StatsPartial` (`≥`)
  rather than claiming complete coverage; when no entry has counts yet, the
  header preserves the non-countable status (`Counting`, `Binary`,
  `Uncountable`, or `Unknown`).
- **Caller order and folding**: files render in caller order (hosts may place
  the most recently updated files first). When `state` is non-nil,
  `VisibleLimit > 0` folds additional rows behind an inline show-more/show-less
  toggle.
- **Row layout, icons, and tint concentration**: each row shows a disclosure
  chevron slot, an optional file-type icon (`HideFileIcons` hides it;
  `IconTint: theme.TintPercent(0)` mutes it), bold filename, narrow-safe muted
  directory path, right-aligned tabular `diffviewer.DiffStats`, a fixed 18-DIP
  borderless single-letter status column (`A` for `turnchanges.FileAdded`, `D`
  for `turnchanges.FileDeleted`, `R` for `turnchanges.FileRenamed`, with hover
  tooltips carrying full localized semantics and previous path for renames;
  `turnchanges.FileModified` leaves the cell blank, and the column collapses to
  zero width when all visible rows are `turnchanges.FileModified` or
  `HideKindBadges` is set; `BadgeTint` scales semantic color concentration via
  `theme.Tint` defaulting to `40%`), and view-only trailing icon actions behind
  a subtle hairline divider.
- **Read-only inline preview and layered Escape**: clicking a row toggles its
  inline compact `diffviewer.ReadOnlyPreview` (or custom `RenderPreview`) when
  supplied, with bottom view actions to open the source file or full diff. The
  built-in inline diff mirrors `FileChange.Diff.Old`/`New` and read-only display
  options into an isolated read-only state without mutating the caller's
  `DiffState` (suppressing editing, hunk actions, bindings, line selection, and
  gutter callbacks); callers providing a custom `RenderPreview` are responsible
  for keeping it read-only. When no inline preview is supplied, clicking the row
  falls back to `OnOpenDiff` (or `OnOpenFile`). Pressing `Escape` inside an open
  inline preview closes that preview and restores focus to its row; pressing
  `Escape` inside the list collapses the card and restores focus to the card
  header; externally removing or folding a focused row recovers focus to the
  overflow toggle or card header without stealing external focus.

## Discoverable form and related guides

`TurnChanges-01` demonstrates the read-only turn changes summary card paired
with a round metrics footer. For full interactive comparisons and standalone
read-only diff previews, see [Diff viewer](diff-viewer.md). For line-count
readouts without mounting a diff, see [Change statistics](diff-statistics.md).

[Implementation](../../x/turnchanges)
