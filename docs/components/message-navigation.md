# Conversation navigation

`x/messagenav` provides two forms under **AI Conversation → Turns & Chapters**:
`MessageNavigation-01` (ordinary turns) and `02` (turns plus independent chapters).
Both use `Navigator`: a compact rail with a directory button at the top. Opening
it reveals one anchored, searchable source panel; it does not resize the reader.

The rail is a quiet column of user-turn ticks. Nearby ticks expand smoothly
under the pointer via velocity-preserving springs without changing their hit
boxes or the document layout, animating length, stroke weight and luminance
together along a sculpted Gaussian crest (a 190ms responsive follow spring and
a 260ms critically damped settle spring).
The inspected source is the single wave peak, including beside longer chapter
marks. Keyboard inspection takes preview precedence over a resting pointer.
Chapters have longer theme-emphasis marks and their own source identities.
Hover or keyboard inspection opens a preview beside the inspected tick.
When the host supplies a positive `TotalTurns`, the preview pairs the
inspected turn number with that total, including for chapters in the same
turn. Reverted entries and missing or out-of-range numbers omit the pair.
If a prompt supplies identical title and detail text, the preview displays
the first line as its title and the remaining lines as detail.
If neither side has 80 DIP of usable space, the card opens below the tick,
aligned to its leading edge. A critically damped spring moves and resizes the
card together as inspection moves between ticks. Changing state, hiding or
disabling an ancestor, or opening the directory clears the preview immediately.
Touch-only pointers activate sources by tapping. Keyboard inspection can still
open a preview on those devices.
Escape dismisses the preview without reopening a resting pointer's card; moving
to another source or leaving the rail enables pointer previews again. Preview
metadata is one line, titles are at most three and details at most six, with
native ellipsis. Reading the full source remains a host navigation action.
The system reduced-motion preference and `theme.WithReducedMotion` disable wave
movement and preview motion. Idle views do not request animation frames. The
fine-pointer gutter is 36 DIPs wide with 12 DIP row spacing and a start-aligned
28×28 DIP trigger whose glyph mirrors in RTL so its stem aligns directly above
the ticks' fixed outer baseline in both reading directions. Every tick anchors to the outer (start) edge—left in LTR, right in
RTL—and expands inward toward the conversation content. At rest, ticks form a quiet staircase
around the active reading position: distant ordinary ticks sit at 4×1 DIP with
accessible ≥3:1 neutral ink, ±2 and ±1 neighbors step up to 7 and 11 DIPs, and the
current reading tick stands at 16×1.5 DIP in primary foreground ink (chapters
step 8 / 10 / 13 / 17 DIPs in theme emphasis ink so they remain recognizable
without overpowering the active mark); the neighboring hover wave is bounded to
25–28 DIPs. The rail and native list are transparent over the host surface.
Current reading is expressed by the tick staircase itself, without a second
colored dot. Quiet neutral and chapter emphasis inks adapt cleanly to light,
dark, pure-black OLED and high-contrast themes while staying quieter at rest
than at the active crest. Coarse pointers retain 44×44 DIP hit targets.

## Ownership and source identity

`Options.Height` caps the tick area at 320 DIPs by default. For a resizable
reader, bind `Options.AvailableHeight` to the space available for ticks below
the directory button. The rail fits whole rows up to both limits and short
histories keep their natural height. The workbench measures the transcript
above the composer, allows up to 360 DIPs and tracks the most recent message
or chapter to cross the reading line near the top of the viewport. An explicit
jump keeps its highlight until the reader moves.

Supply conversation-order `Entry` values with unique, stable IDs. A chapter is
an independent anchor: a turn can contain several chapters, and a chapter can
span several turns. Titles and displayed turn numbers are not identities.
Do not migrate a chapter to a neighboring source when history is compacted.
Retrieval, full-text indexing, paging, source availability, persistence and actual
scrolling belong to the host. `OnNavigate` reports intent once per activation;
the host reports reading with `ActiveID` and locating with `PendingID`.
An absent active ID is not silently remapped to another source.

Keep total turns independently from the currently read turn. The gallery's
eight-turn conversation demonstrates two chapters within turn four, actual
source scrolling, wheel interruption and a return-to-latest action. The host
uses native measured anchors and `ScrollState.ScrollTo` with `ui.Smooth`.

## Using the integrated navigator

Control reduced motion with `theme.WithReducedMotion`. In this view, `currentAnchor`
is a string signal and `totalTurns` and `savedTurns` are integer signals. The host supplies
`locateOriginalAnchor` (`func(string)`), `refreshIndex` and `returnToLatest`
(both `func()`).

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/messagenav"
)
```

```go
// Retain one NavigatorState per conversation/window.
var navigation messagenav.NavigatorState
prefs := ui.NewSignal(messagenav.NavigatorPrefs{})
anchors := ui.NewSignalFunc([]messagenav.Entry{
	{ID: "turn-a", Round: 1, Label: "Choose a layout", Meta: "Turn 1"},
	{ID: "chapter-a", Round: 1, Kind: messagenav.Chapter,
		Label: "Typography", Detail: "Set the reading rhythm", Meta: "Chapter · Turn 1"},
	{ID: "chapter-b", Round: 1, Kind: messagenav.Chapter,
		Label: "Paper", Meta: "Chapter · Turn 1"},
}, nil)
messagenav.Navigator(&navigation, anchors, messagenav.NavigatorOptions{
	Options: messagenav.Options{
		Label:      prop.Str("Turns & chapters"),
		Height:     320,
		ActiveID:   currentAnchor.Get,
		OnNavigate: locateOriginalAnchor,
	},
	Prefs:      prefs,
	TotalTurns: totalTurns.Get,
	SavedTurns: savedTurns.Get,
	OnRefresh:  refreshIndex,
	OnLatest:   returnToLatest,
})
```

Publish a new entry slice with `anchors.Set` when the index changes.
`TotalTurns` and `SavedTurns` are independent host facts, with negative values
meaning unknown. The indexed count includes supplied current turn entries,
not chapters or reverted entries; neither the query nor reading position changes
that count. `Incomplete`, `Refreshing` and `Error` report source/index availability.
A nil refresh callback hides its action; a nil latest callback disables its action.

The query searches supplied original text and chapter notes. Entering a positive
turn number, optionally prefixed with `#`, filters by `Entry.Round` exactly.
Enter/Down explicitly locates the first matching original anchor; typing does
not scroll. Missing numbers have an empty result rather than locating a neighbor.

Numbered rows show the original turn number on one line beside the source text.
They omit repeated turn/author captions. Full metadata remains in the accessible
description and local search. Short sources use one compact line, and longer
sources wrap to at most two lines. Chapters share the same reading line with a
small accent mark.
Coarse-pointer targets retain a minimum height of 44 DIPs.
Dark chapter text uses the shared focus/emphasis ink for readability, while its
small chapter mark retains the accent. The inline mark indents chapters beneath
their owning turn. Opt-in reverted sources carry a quiet explicit history label.

An unpinned selection closes the panel and returns focus to the trigger unless
`OnNavigate` or `OnLatest` moves focus elsewhere. Pinning
keeps it open across navigation and reader interaction. Close or Escape dismisses
it even when pinned. Outside presses dismiss only unpinned panels and continue to
the underlying reader. Query text survives closing and pin changes. The original
window owns all retained native editor and list state.
An active query shows its local match count alongside the unchanged host index
facts. An empty result offers Clear search, which returns focus to the editor
without navigating. The latest-source action is a left-aligned footer row with
a trailing direction arrow.

The history checkbox updates `NavigatorPrefs.IncludeReverted` in the
`Prefs` signal. The same signal holds `Pinned`. Omit it to keep preferences
local to `NavigatorState`. `OnPrefsChange` reports user changes to either
preference. The host can request additional history when inclusion changes.
Supplied `Entry.Reverted` rows retain their original IDs. Showing history
does not fetch or restore a turn.

`Width`/`PanelHeight` bound the popup; narrow windows align it inside their edges.
The source viewport fills the space left by the header and footer, with a clipped
boundary and a clear gap above the footer separator. Partly visible rows cannot
paint or receive presses in the footer area. A row-sized native fade softens
clipped text and fills only at edges where more content remains to scroll;
filtering to a short result removes that fade.
The 220ms origin-aware spring entrance and 110ms exit respect both system and
explicit reduced motion. Numbered rows use a single rounded surface with a
leading active-position pill, right-aligned monospace turn indices aligned to
the first reading line, and subtle reverted badges. The trigger, source list,
input, checkbox and actions use native semantics.

## Lower-level composition

The rail hover preview has an 80ms pointer-leave grace period.

`Rail` and `Directory` remain available for hosts that already own their panel.
`State.Query()` (or `navigation.Directory.Query()`) reads the search text.
Use `SetQuery` to change it or `QuerySignal()` for two-way binding. Search is literal,
case-insensitive filtering over supplied labels, details and metadata, with
Unicode-safe highlights. Typing does not jump. Set `Incomplete` if entries cover
only loaded history; the status then names that scope. A zero-result view keeps
the query available. This is navigation over supplied entries, not the
[persistent search workspace](search-results.md) or a server search engine.

For custom hosts, `ChaptersOnly` projects the same entries into a chapter overview. Both surfaces
use native virtual lists. Their arrows/Home/End navigate, Enter repeats the
chosen location, and Escape in search results returns focus to the query.
Current reading, keyboard inspection and pending navigation remain separate.
Native accessibility metadata is provided; the Web backend's current bridge
limitations are described in [Web publication](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../x/messagenav)
