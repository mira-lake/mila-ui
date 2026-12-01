---
packages: ["ui/card", "ui/list"]
---

# Thread Info (`ui/card`, `ui/list`)

Session/thread inspector composition (`ThreadInfo-01`) combining collapsible `card.ExpandableCard` sections with `list.List` object/timeline rows, file trees, descriptions, and pickers.

## Use / Do Not Use

- Use `card.ExpandableCard` (with `ExpandableCardOptions.Flat: true`) and `list.List` together when building a multi-section thread or resource inspector panel (context metadata, collaboration tree, Git commits/files, artifacts).
- Use `ui/taskcard` for individual conversation dispatch envelopes rather than a whole-session info panel.
- Do not expect `card.ExpandableCard` or `list.List` to resolve Git references, load artifacts, or execute navigation; `list.Options.OnSelect` and `OnActivate` emit IDs only.
- Do not retain `*ui.Context` or `ui.Element` values inside `ExpandableCardOptions` or `list.Item` slot closures (`Actions`, `Trailing`, `Overview`, `Footer`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/card` and `github.com/mira-lake/mila-ui/ui/list`.
- Card sections: `card.ExpandableCard(c, expanded, o, content)` with `*bool`, `card.ExpandableCardOptions` (`Flat`, `LeadingDisclosure`, `RevealActions`, `OverviewStyle`), `card.OverviewInline`.
- Lists & rows: `list.List(c, state, items, o)` and `list.Row(c, item, o)` with `*list.State` (`State.Focus(c)`, `State.Reveal(id)`), `list.Item`, `list.Options`, `list.RowOptions`.
- Forms: `ThreadInfo-01` (session info panel composing `card.ExpandableCard`, `list.List`, `descriptions.Descriptions`, `picker.Select`, `filetree.FileTree`, `diffviewer.DiffStats`, `timer.RelativeTime`, and `button.CopyButton`).

## State, Identity & Host Ownership

- Key every `card.ExpandableCard` and `list.List` with `c.Key(...)`, and assign every `list.Item.ID` a nonempty unique identifier that stays unchanged when labels or order change.
- Caller owns section `*bool` disclosure pointers, `*list.State` instances (zero value is ready; one per list and window), `Options.SelectedID`, `Options.Expanded`, and panel `ui.ScrollState`.
- No public `Close()` method exists on `card.ExpandableCardOptions` or `list.State`; section and list states clean up automatically on unmount.
- The host owns context/branch resolution, artifact revision loading, session switching, and clearing missing cursors when snapshots update.

## Key Contracts & Pitfalls

- `list.Options` separates selection (`OnSelect` on row click/arrow move) from activation (`OnActivate` on title click, `Enter`, or double-click); focusing a row never activates it, and absent `SelectedID` renders unselected without mutating caller data.
- `list.Options.Limit > 0` shows a finite preview window while `Expanded` is false (counting only supplied items); it is not pagination or virtualization.
- Set `ExpandableCardOptions.RevealActions: false` while a header action popover or search box is active so hover-reveal does not collapse an open control; similarly, `list.Options.RevealActions` keeps focused trailing actions visible.
- `ExpandableCardOptions.Flat: true` uses `Width` and ignores `ExpandedWidth`, keeping continuous stacked section spacing.

## Related & Next Hop

- Task and tool card composition in `ui/card`: [tool-call.md](tool-call.md)
- Data and collection patterns: [patterns-data.md](../patterns-data.md)
- Relative timestamps and copy buttons: [timer.md](timer.md), [button.md](button.md)
