package searchresults

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

// Request identifies one explicit search in one original State. Its opaque
// identity rejects previous instances, repeated submissions and closed owners.
// Deliver host responses on the original window's update queue.
type Request struct {
	query    string
	identity *byte
}

// Query returns the submitted query, which must also be used for retrieval.
func (r Request) Query() string { return r.query }

// Batch reports the current results of a Request. Complete ends acceptance for
// that request. Partial batches replace (not append to) earlier partial rows.
// Error is a host failure message; results supplied with an error are ignored.
type Batch struct {
	// Results holds the current snapshot of hits for the active request.
	Results []Result
	// Complete reports that no further batches will arrive for this request.
	Complete bool
	// Error reports a host failure message; when nonempty, Results are ignored.
	Error string
}

type focusTarget uint8

const (
	focusNone focusTarget = iota
	focusQuery
	focusResults
)

// State retains one window's editable query, accepted batch and selection.
// Use a separate State for each panel. The zero value is ready for use.
// Hiding a panel retains its owner; call Reset to clear the active request and
// batch while keeping the state reusable.
type State struct {
	query                   *ui.Signal[string]
	revision                *ui.Signal[uint64]
	request                 Request
	searchID                *byte
	ran                     string
	results                 []Result
	keyStrs                 []string
	hitGens                 []uint64
	byKey                   map[string]int
	byID                    map[string]int
	byDocument              map[string]int
	selected                int
	loading, complete       bool
	failure                 string
	serial, batch, revealed uint64
	searchGen, hitGen       uint64
	inputEpoch              uint64 // Invalidates held submit and retry gestures, even before the first search.
	input                   ui.Element
	panel                   *panelView
	pendingFocus            focusTarget
}

func (s *State) init() {
	if s.query == nil {
		s.query = ui.NewSignal("")
		s.revision = ui.NewSignal(uint64(0))
	}
}

func (s *State) track() {
	s.init()
	s.revision.Get()
}

func (s *State) publish() {
	s.revision.Set(s.revision.Peek() + 1)
}

// Query reads the editable input, following changes in a binding.
func (s *State) Query() string {
	s.init()
	return s.query.Get()
}

// SetQuery edits without submitting. Changing the text retires a pending
// request even if the original text is restored in the same handler.
func (s *State) SetQuery(query string) {
	s.init()
	if query != s.query.Peek() {
		s.query.Set(query)
		s.edited()
	}
}

func (s *State) edited() {
	s.inputEpoch++
	if s.request.identity != nil && s.query.Peek() != s.ran {
		s.request = Request{}
		s.loading = false
		s.publish()
	}
}

// Begin starts a fresh search, even for the same query. It clears prior results,
// invalidates previous receipts and records the query separately from input.
// The host performs retrieval; this method launches no work.
func (s *State) Begin(query string) Request {
	s.init()
	s.inputEpoch++
	request := Request{query: query, identity: new(byte)}
	s.request, s.searchID, s.ran = request, request.identity, query
	s.searchGen++
	s.results, s.keyStrs, s.hitGens, s.byID, s.byKey = nil, nil, nil, nil, nil
	s.byDocument = nil
	s.selected = -1
	s.failure = ""
	s.loading = strings.TrimSpace(query) != ""
	s.complete = !s.loading
	s.serial++
	s.batch++
	s.query.Set(query)
	s.publish()
	return request
}

// Apply adopts only the active request for unchanged input. Each hit must match
// the literal query in its actual document; duplicate hit IDs, mixed versions of
// one document and invalid hits reject the whole batch without altering state.
// A completed or failed receipt cannot later be overwritten by that request.
func (s *State) Apply(request Request, batch Batch) bool {
	if request.identity == nil || request != s.request {
		return false
	}
	if s.query.Peek() != request.query {
		s.edited()
		return false
	}
	if batch.Error == "" {
		if s.complete && (!batch.Complete || len(batch.Results) != 0) {
			// Blank searches start complete and may only acknowledge completion.
			return false
		}
		if s.sameResults(batch.Results) {
			if batch.Complete {
				s.loading, s.complete = false, true
				s.request = Request{}
				s.publish()
			}
			return true
		}
	}
	var rows []Result
	var keys []string
	var gens []uint64
	var byKey map[string]int
	var ids map[string]int
	firstHit := map[string]int{}
	if batch.Error == "" {
		if len(batch.Results) > 0 && !utf8.ValidString(request.query) {
			return false
		}
		rows = make([]Result, 0, len(batch.Results))
		keys = make([]string, 0, len(batch.Results))
		gens = make([]uint64, 0, len(batch.Results))
		byKey = make(map[string]int, len(batch.Results))
		ids = make(map[string]int, len(batch.Results))
		for _, r := range batch.Results {
			_, duplicate := ids[r.id]
			if r.document == nil || r.id == "" || duplicate || !strings.EqualFold(r.document.text[r.match.Start:r.match.End], request.query) {
				return false
			}
			ids[r.id] = len(rows)
			if i, seen := firstHit[r.document.id]; seen {
				first := rows[i]
				if first.document != r.document {
					return false
				}
				r.titleRanges, r.pathRanges = first.titleRanges, first.pathRanges
			} else {
				firstHit[r.document.id] = len(rows)
				if old, ok := s.byDocument[r.document.id]; ok && s.results[old].document == r.document {
					r.titleRanges, r.pathRanges = s.results[old].titleRanges, s.results[old].pathRanges
				} else {
					r.titleRanges = Find(r.document.title, request.query)
					r.pathRanges = Find(r.document.path, request.query)
				}
			}
			rows = append(rows, r)
			var (
				key string
				gen uint64
			)
			if old, ok := s.byID[r.id]; ok {
				key = s.keyStrs[old]
				if s.results[old].hitKey(s.searchID) == r.hitKey(s.searchID) {
					gen = s.hitGens[old]
				}
			} else {
				key = r.hitKey(s.searchID).String()
			}
			if gen == 0 {
				s.hitGen++
				gen = s.hitGen
			}
			byKey[key] = len(keys)
			keys = append(keys, key)
			gens = append(gens, gen)
		}
	}
	old := s.selection()
	index := s.selected
	s.results, s.keyStrs, s.hitGens, s.byID, s.byKey = rows, keys, gens, ids, byKey
	s.byDocument = firstHit
	s.selected = -1
	if i, ok := ids[old.hit.id]; ok {
		s.selected = i
	} else if len(rows) > 0 {
		s.selected = min(max(index, 0), len(rows)-1)
	}
	s.loading = !batch.Complete && batch.Error == ""
	s.complete = batch.Complete || batch.Error != ""
	s.failure = batch.Error
	if batch.Complete || batch.Error != "" {
		s.request = Request{}
	}
	s.batch++
	if s.selection().hit != old.hit {
		s.serial++
	}
	s.publish()
	return true
}

func (s *State) sameResults(rows []Result) bool {
	if len(rows) != len(s.results) {
		return false
	}
	for i := range rows {
		old, next := &s.results[i], &rows[i]
		if old.document != next.document || old.match != next.match || old.id != next.id {
			return false
		}
	}
	return true
}

// Results returns a copy of the current batch; rendering does not search it.
func (s *State) Results() []Result {
	s.track()
	return append([]Result(nil), s.results...)
}

// RanQuery returns the query to which the displayed batch belongs.
func (s *State) RanQuery() string { s.track(); return s.ran }

// Loading reports whether the active request is awaiting completion.
func (s *State) Loading() bool { s.track(); return s.loading }

// Selected returns the current hit only when its batch still matches the input.
func (s *State) Selected() (Result, bool) {
	s.track()
	if s.Query() != s.ran || s.selected < 0 || s.selected >= len(s.results) || s.failure != "" {
		return Result{}, false
	}
	return s.results[s.selected], true
}

type hitKey struct {
	search   *byte
	id       string
	document *Document
	match    Range
}

// String identifies this result within its batch. Only key equality uses
// the batch and snapshot pointers.
func (k hitKey) String() string { return keyutil.HashKey("hit-", k.id) }

func (r Result) hitKey(search *byte) hitKey {
	return hitKey{search, r.id, r.document, r.match}
}

type selectionKey struct {
	hit    hitKey
	serial uint64
}

func (s *State) selection() selectionKey {
	if s.selected < 0 || s.selected >= len(s.results) || s.query.Peek() != s.ran {
		return selectionKey{}
	}
	return selectionKey{s.results[s.selected].hitKey(s.searchID), s.serial}
}

// Select chooses a stable hit without opening its object. An explicit choice
// increments the reveal serial even when choosing the same row again.
func (s *State) Select(id string) bool {
	if i, ok := s.byID[id]; ok && s.query.Peek() == s.ran {
		s.selectIndex(i)
		return true
	}
	return false
}

func (s *State) selectIndex(i int) {
	s.selected = i
	s.serial++
	s.publish()
}

// Reset invalidates the active search request, releases the current batch and
// selection, and advances epochs so late Apply replies are rejected while
// keeping the state reusable via Begin. Safe on a nil receiver and idempotent.
func (s *State) Reset() {
	if s == nil {
		return
	}
	s.inputEpoch++
	if s.request == (Request{}) &&
		s.searchID == nil &&
		s.results == nil && s.keyStrs == nil && s.hitGens == nil &&
		s.byID == nil && s.byKey == nil && s.byDocument == nil &&
		s.selected == -1 &&
		!s.loading && !s.complete && s.pendingFocus == focusNone &&
		s.failure == "" && s.ran == "" {
		return
	}
	s.init()
	s.request = Request{}
	s.searchID = nil
	s.results, s.keyStrs, s.hitGens, s.byID, s.byKey = nil, nil, nil, nil, nil
	s.byDocument = nil
	s.selected = -1
	s.loading, s.complete, s.pendingFocus = false, false, focusNone
	s.failure, s.ran = "", ""
	s.serial++
	s.batch++
	s.publish()
}

// FocusQuery focuses the native query field after a workspace handoff.
// Before mount, only the last FocusQuery or FocusResults request takes effect,
// once on mount. Reset cancels a pending request.
func (s *State) FocusQuery() {
	s.focus(focusQuery)
}

// FocusResults returns to the list without changing the selected hit, leaving
// the preview on narrow panels. Empty, loading and edited searches focus the
// query instead. Before mount, only the last FocusQuery or FocusResults request
// takes effect, once on mount. Reset cancels a pending request.
func (s *State) FocusResults() {
	s.focus(focusResults)
}

func (s *State) focus(target focusTarget) {
	ui.Flush()
	if s.panel == nil || s.pendingFocus != focusNone {
		s.pendingFocus = target
		return
	}
	if target == focusResults {
		s.panel.focusList(false)
	} else {
		s.input.Focus()
	}
}

func (s *State) canFocusResults(allowLoading bool) bool {
	_, ok := s.Selected()
	return ok && (allowLoading || !s.loading)
}
