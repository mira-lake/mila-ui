---
packages: ["ui/searchresults"]
---

# Search Results (`ui/searchresults`)

Persistent text and code search workspace pairing a query input, grouped literal match list, adaptive split or single-pane layout, and a synchronous host-supplied preview slot.

## Use / Do Not Use

- Use `searchresults.Panel` for persistent find-in-files or workspace search results where users browse matches alongside a live code or document preview.
- Use `ui/commandpalette` ([command-palette.md](command-palette.md)) for transient modal command or quick-open pickers.
- Match against LF-normalized `Document.Text()` and use its byte offsets for every result.
- Start host searches from an event handler or `Options.OnSearch`. Keep rendering free of search work.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/searchresults`.
- Primary calls: `searchresults.Panel(&state, o)` returning `ui.Element` (panics if `state` is nil), and `searchresults.FadePreview(el, reveal)` (taking `func() uint64` for `reveal` and respecting `theme.WithReducedMotion` and system reduced motion).
- Model constructors & search helpers: `searchresults.NewDocument(id, version, title, path, text)`, `searchresults.NewResult(id, doc, match)`, `searchresults.Find(text, query)`, `searchresults.Range`.
- State & types: `searchresults.State` (`State.Query`, `State.SetQuery`, `State.Begin`, `State.Apply`, `State.Select`, `State.Selected`, `State.Results`, `State.RanQuery`, `State.Loading`, `State.FocusQuery`, `State.FocusResults`, `State.Reset`), `searchresults.Batch`, `searchresults.Request`, `searchresults.Options` (with `Width`, `Height`, `IconTint`, `OnSearch`, `SearchDisabled` as `prop.Bool`, `OnOpen`, `Preview`), `searchresults.Preview` (`Document`, `Height`, `Active`, `Reveal`, and `Preview.OnReveal`).
- Forms: `SearchResults-01` (persistent split/single-column text and code search workspace with literal snippet highlights and read-only preview).

## State, Identity & Host Ownership

- Retain one `*searchresults.State` per workspace and window. Use `.Key(...)` on the returned `ui.Element` when keying panels.
- When the user submits or retries, `searchresults.Panel` calls `State.Begin` before invoking `Options.OnSearch(request)`. Use `Request.Query()` to read the submitted text. Calling `Begin` again invalidates it, even for the same text.
- For a programmatic search, call `State.Begin(query)` once and start retrieval with the returned `Request`. This does not invoke `Options.OnSearch`.
- In both cases, pass the original request to `State.Apply(request, batch)` on the UI thread for every batch. For background work, capture `ui.Current()` before spawning and post via `Context.Post` or `Window.Update`.
- No public `Close()` method exists on `ui/searchresults`. Call `State.Reset()` to invalidate pending request tokens, release retained document/result snapshots, and clear selection while keeping the state reusable via `Begin`; cancel corresponding host workers as well.
- The host owns search execution, document caching, preview reader state (`Options.Preview` returning the element for focus and registering `Preview.OnReveal` once at mount), and source navigation (`Options.OnOpen`).

## Key Contracts & Pitfalls

- `NewDocument` normalizes CRLF and lone CR to LF; `Range` uses half-open UTF-8 byte offsets in `Document.Text()`, and `Result.Match()` must be used for document navigation (`Result.Snippet()` coordinates are local).
- Every `Result.ID` must be unique across the `Batch` (multiple hits in one file require distinct IDs); `State.Apply` rejects mismatched documents, duplicate IDs, and stale `Request` tokens.
- Editing `State.Query` without re-submitting keeps `State.RanQuery()` results visible while disabling selection and `Options.OnOpen` until the query matches the displayed batch.
- Call `State.FocusResults()` when returning from source to resume at the selected hit. Empty, loading, or edited searches focus the query field. On mount, the panel honors only the last pending `State.FocusQuery()` or `State.FocusResults()` request. `State.Reset()` cancels it.
- Supply parent content width via `Options.Width`: widths `< 700` DIP switch from a two-column split to a single-pane results/preview switcher (`Options.Height` defaults to 460 DIP); control reduced motion via `theme.WithReducedMotion`.

## Related & Next Hop

- Code and AI workspace patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Data list selection and keyboard conventions: [list.md](list.md)
