# Tabs

`Tabs` switches local content using native MyGo `TabsBase`. The host owns stable,
nonempty page IDs, labels, slice order, drafts and the selected ID. This is not
browser Back history, segmented settings, window detachment, or an application
route switch.

Example imports for this page:

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/icons"
    "github.com/mira-lake/mila-ui/ui/input"
    "github.com/mira-lake/mila-ui/ui/tabs"
)
```

```go
// Keep selectedID and page drafts with the original window/model.
items := []tabs.TabItem{
    {ID: "overview", Label: "Overview", Content: func(c *ui.Context) {
        ui.Text(c, "Project overview")
    }},
    {ID: "plan", Label: "Plan", Icon: icons.ListChecks(), Content: func(c *ui.Context) {
        input.Input(c, &model.PlanNotes, input.Options{Label: "Plan notes"})
    }},
}
c.Key("content-pages")
tabs.Tabs(c, &model.SelectedID, items, tabs.Options{Label: "Project pages"})
```

Click or native arrows select a page. Home/End select the first/last enabled
page; RTL follows native direction. The tab list is one Tab stop. Disabled pages
remain readable and are skipped. `Disabled` disables the entire component,
including content, reordering, and add/close controls. The last known position
supplies an enabled neighbor when an empty, removed or disabled selected ID is
normalized: try that position, then right, then left. No enabled pages clears the
ID and shows no panel. A host's valid explicit selection takes priority.
Reordering or renaming pages does not change their original IDs or drafts.

## Shared appearance and overflow

Default `TabsLine` uses a quiet bottom rule and an inset, rounded selection
marker. Its 38 DIP targets center icons, labels and optional close controls;
selected labels use neutral theme ink unless a custom accent is supplied.
`TabsCard` keeps the individual top/card outline with a subtle elevated selected
face and the same inset marker, rather than a fully accent-colored outline. `TabsDeck` frames tabs inside an inset deck rail with subtle inactive dividers and a floating
elevated active card. `TabsPlucked` keeps tabs transparent without hover fill blocks over the
quiet bottom rule: inactive tabs remain clean at rest and reveal a secondary string-like underline
from the pointer entry position on hover, press, or keyboard focus, bending along the entry
direction and settling with width-tuned damped oscillation (shorter labels settle briskly; wider
labels bend slightly further and ring longer) while the active tab keeps a persistent full-width
selection string that also responds lightly when swept. Horizontal scrolling beneath a stationary
pointer does not trigger false motion; `ReduceMotion` switches the indicator to an immediate flat
underline with zero animation frames, and all active rings stop scheduling frames once settled.
`Accent` optionally changes selected text and selection marker
together (and the selected card/deck edge, or softened hover string in `TabsPlucked`); a transparent value uses the current theme (brighter focus emphasis in
dark appearances). Supply contrasting custom colors for both appearances. A
leading `Icon` is decorative and keeps the text label meaningful. Native focus
rings remain independent of selection color.

The strip scrolls horizontally by default (`Overflow: tabs.TabOverflowScroll`); add stays beside it. `TabsLine`, `TabsCard`, and `TabsPlucked`
hide the native scrollbar. Only overflowing strips show a pair of quiet paging
arrows; both keep their places, with the unavailable direction disabled at an
edge. A 24 DIP edge fade hints at clipped labels. Paging moves by roughly 70%
of the visible strip without selecting a page. These buttons add no Tab stops;
keyboard users retain native tab-list arrows/Home/End. A resize reveals the
selected tab again; ordinary manual scrolling keeps its position. `TabsDeck`
retains its existing rail, scrollbar and drag presentation. The scrollable gallery
example supplies 20 named pages so its bounded strip overflows in wide windows
as well as narrow ones (with an interactive toggle to compare `TabOverflowCompress`
and the leading tab search popover). Shift+wheel or horizontal touchpad input scrolls it.
Native keyboard focus and selection changes reveal the selected tab. An
unchanged selection does not continually reset manual scrolling. Long labels
ellipsize with a full accessible name and tooltip. Fully visible labels without
`Subtitle` or `Attention` omit the title tooltip. `MaxTabWidth` defaults to 260
DIP (200 DIP compact / 220 DIP standard under `TabOverflowCompress`). Set `Compact: true` to render a 36 DIP desktop strip with a flush bottom
hairline border, zero vertical gap before the panel body, `Compact`-sized tabs
and close/add controls, and `Caption` typography. Set `FillContent: true` so the
root column and panel region fill their host pane horizontally and vertically.
Supply `Trailing` to mount non-shrinking, vertically centered host controls at
the trailing edge of the strip row (paging overflow, compression budgets, and `MaxTabWidth` caps
account for the trailing slot automatically). Line, Card, and Plucked additionally cap labels to the host rail, reserving room for
paging controls in multipage strips and for add when present. The cap remains
stable when paging controls appear/disappear, avoiding fit/overflow oscillation.
For Deck, pass a smaller value when the host's strip is narrower, leaving room
for any adjacent add button. This is a finite tab strip, not a virtualized
document directory.

### Uniform width compression and tab search

Set `Options.Overflow` (`TabOverflowMode`) to `TabOverflowCompress` to distribute
the available rail width uniformly across all tabs down to a 32 DIP minimum
without horizontal scrollbars or paging arrow buttons. The add button (`+`) hugs
the last tab and a flexible spacer separates it from `Options.Trailing`. As tabs
narrow, secondary chrome sheds progressively: below 110 DIP only the active tab
retains its close (`×`) button; below 56 DIP text labels collapse to the tab's
icon (or first visible rune) while preserving full accessible labels and tooltips;
below 48 DIP the active close button also hides.

Set `Options.Search` (`*TabSearchOptions`) to mount a leading chevron button that
opens an anchored search popover listing open tabs and optional
`RecentlyClosed` entries (`[]TabSearchEntry`, each carrying `ID`, `Label`,
`Subtitle`, and `Icon`) with `OnRestoreClosed(id)`. `EnableShortcut: true` binds
`Ctrl+Shift+A` / `Cmd+Shift+A` (displayed via optional `ShortcutHint`). Supply
`TabItem.Subtitle` for secondary disambiguating metadata (such as owning session
or file path): it matches case-insensitive search queries and appears in the
popover row and tab tooltip without affecting horizontal tab strip width.

Supply optional `Options.OnSelect(id)` when the host needs explicit user
activation events (pointer click, tab-strip arrow/Home/End navigation, or
choosing an open tab in the search popover—including re-clicking the
already-selected tab). `OnSelect` does not fire on normal re-renders,
programmatic `*selectedID` changes, drag-reorder releases, or fallback
reconciliation after a tab is removed or disabled.

## Same-strip drag and keyboard reordering

Supply `OnReorder` when the host allows reordering within the same horizontal
tab strip (`TabsDeck`, `TabsCard`, `TabsLine`, or `TabsPlucked`):

```go
package docsexample

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

type pageDoc struct {
	ID, Label, Draft string
	Icon             *ui.SVG
}

type workspaceModel struct {
	SelectedID string
	Pages      []pageDoc
}

func (m *workspaceModel) MovePage(id string, toIndex int) {
	from := slices.IndexFunc(m.Pages, func(p pageDoc) bool { return p.ID == id })
	if from < 0 || toIndex < 0 || toIndex >= len(m.Pages) || from == toIndex {
		return
	}
	moved := m.Pages[from]
	m.Pages = slices.Delete(m.Pages, from, from+1)
	m.Pages = slices.Insert(m.Pages, toIndex, moved)
}

func renderWorkspaceTabs(c *ui.Context, model *workspaceModel) {
	items := make([]tabs.TabItem, len(model.Pages))
	for i := range model.Pages {
		page := &model.Pages[i]
		glyph := page.Icon
		if glyph == nil {
			glyph = icons.FileText()
		}
		items[i] = tabs.TabItem{
			ID:       page.ID,
			Label:    page.Label,
			Icon:     glyph,
			Closable: true,
			Content: func(c *ui.Context) {
				c.Key("draft")
				input.Input(c, &page.Draft, input.Options{Label: "Notes"}).FillWidth()
			},
		}
	}
	c.Key("tabs")
	tabs.Tabs(c, &model.SelectedID, items, tabs.Options{
		Label:     "Workspace documents",
		Variant:   tabs.TabsDeck,
		OnReorder: model.MovePage,
	})
}
```

- **Click versus drag**: pointer releases within the 5 DIP drag threshold behave
  as ordinary clicks to select a page. Crossing the horizontal threshold lifts
  the tab card inside the strip (`CursorGrabbing`), glides crossed neighbors
  aside in paint-only frames (`AnimatePose`), and paints a recessed landing
  socket at the destination slot while keeping unrelated inactive dividers steady.
- **Drop, cancel, and host ownership**: releasing at a new slot emits
  `OnReorder(id, toIndex)` in the deferred native action phase. The component
  never mutates caller slice order itself; if the host declines `OnReorder`, or
  if the user presses `Escape` or loses pointer capture (`PressCanceled`)
  mid-drag, neighbors and the dragged tab settle back to their home slots
  without switching `selectedID`. Dragging an inactive tab reorders it without
  stealing `selectedID`.
- **Overflow auto-scroll, close/add isolation, RTL, Disabled, ReduceMotion**:
  holding a dragged tab near either horizontal viewport edge smoothly scrolls
  the strip until reaching scroll bounds or release. Pressing close (`×`) or add
  (`+`) never initiates a drag. Keyboard `Alt+Shift+Left` and `Alt+Shift+Right`
  on a focused enabled tab emit one-step reorder intents along visual direction
  (including `RightToLeft`) without conflicting with bare arrow selection or
  text editing inside panels. `tabs.Options.ReduceMotion` and system
  `Preferences().ReduceMotion` switch displacement and drop settling to immediate
  updates with zero lingering frame requests.
- **Scope boundary**: `OnReorder` covers horizontal reordering within one tab
  strip only. Multi-pane splitting and workbench layouts belong to `ui/split`
  (`SplitLayout`, `WorkbenchLayout`, `ShellLayout`).

## Close and add are host intents

```go
options := tabs.Options{
    Variant: tabs.TabsCard,
    OnClose: func(id string) { model.RequestClose(id) },
    OnAdd:   func() { model.AddPage() },
}
// Mark appropriate host pages Closable: true.
tabs.Tabs(c, &model.SelectedID, items, options)
```

The component sends the original ID and does not delete a page, save a file,
discard drafts, confirm a dialog or invent an operation outcome. The host may
remove the approved page, request saving or decline. Changes run on its original
UI thread. When removing an inactive page, retain the selected ID. When removing
the active page, the component's neighbor fallback applies unless the host
supplies a valid explicit selection. It returns focus to the surviving selected
tab; after the last close, an available add button becomes the focus target.

Close buttons use native buttons with meaningful localized labels. They do not
add a Tab stop inside the native tab group; Delete on a focused closable tab
provides the keyboard action. Delete within a page editor remains editing.
Mouse and keyboard close requests use the same deferred native action phase,
so rendering cannot overwrite the host's close decision or explicit selection.
A missing `OnClose` disables close buttons; a missing `OnAdd` omits add. New IDs
and page creation belong to the host; use fresh IDs for new page instances.

## Native panel lifetime

By default, every page builds under its own keyed native `Hidden` container, including
inactive pages. Switching, locale changes, reordering and renaming therefore
retain native editing state and undo with the original page. Set
`MountActiveOnly: true` when hosting heavy workspace or editor views so only the
currently selected tab builds its `Content` callback (wiring `Controls` only for
the active panel and leaving inactive tabs unmounted until selected; retain any
draft buffers in caller-owned state when enabling `MountActiveOnly`). Permanent removal
unmounts that page. The host must dispose any independently owned resources;
removing UI alone cannot close its external model. The supplied `Content`
callback must be build-only and must not initiate work because an inactive page
was built. Hidden construction is a finite-state preservation cost, not lazy
construction or a performance claim.

The native tab list and tab roles/checked states remain upstream-owned. Each
content region is labelled by its tab and associated through Controls while
visible. Pinned MyGo has no public TabPanel role, so this wrapper uses Region.

## Host control and Agent integration

`TabItem.Attention` supplies a notice independently of selection. A static dot
and native description expose it. The tooltip pairs the notice with the page title. Marking a page does not select
it, move focus,
clear its notice or claim a task completed. The host owns acknowledgement.
Setting `model.SelectedID = "plan"` on the UI thread reveals that existing page;
it does not explicitly focus an editor or tab. If background work requests a
change, adopt it through the original `Window.Update` with current identity and
availability checks, as for other host state updates.

An Agent tool can be a host adapter for these same inputs. Authorization, scope,
when to reveal a generated plan, and whether changing pages would interrupt an
edit belong to that application. The library adds no MCP server, tools, Agent
binding, network service or automatic page creation. The gallery's host-control
buttons are local demonstrations, not evidence of a connected Agent.

## Examples and verification

| Code | Form | Entry slug | Page index |
| --- | --- | --- | --- |
| Tabs-01 | Basic | tabs-basic | 168 |
| Tabs-02 | Icons | tabs-icons | 169 |
| Tabs-03 | Custom accent | tabs-accent | 170 |
| Tabs-04 | Closable cards | tabs-closable | 171 |
| Tabs-05 | Horizontal overflow | tabs-scrollable | 172 |
| Tabs-06 | Host control and attention | tabs-controlled | 173 |
| Tabs-07 | Draggable deck tabs | tabs-draggable | 452 |
| Tabs-08 | Plucked underline tabs | tabs-plucked | 817 |

The [public tab tests](../../tests/tabs) cover close requests, selection, keyboard and pointer reordering, and focus after the last tab closes.

Programmatic selection reveals the chosen tab within its horizontal strip only.
It does not scroll an enclosing page to a newly mounted or offscreen tab group.

[Implementation](../../ui/tabs)
