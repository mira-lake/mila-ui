package searchresults

import (
	"fmt"
	"hash/fnv"
	"strings"

	"github.com/egoist/mygo/ui"
)

func searchSafeKey(prefix, raw string) string {
	clean := len(raw) > 0 && len(raw) <= 48 && !strings.ContainsAny(raw, "\x00\r\n{}")
	if clean {
		for i := range len(raw) {
			if raw[i] < 0x20 || raw[i] == 0x7f {
				clean = false
				break
			}
		}
	}
	if clean {
		return prefix + "k-" + raw
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(raw))
	return fmt.Sprintf("%sh-%016x", prefix, h.Sum64())
}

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
	Results  []Result
	Complete bool
	Error    string
}

// State retains one window's query, accepted batch, selection and native list.
// Keep it at a stable key, separate for each window. Query is the editable input;
// Begin submits it. Editing makes old results visibly stale and non-actionable.
// Close invalidates receipts on permanent removal; hiding retains this owner.
type State struct {
	Query         string
	request       Request
	searchID      *byte // Identifies the displayed search even after its final receipt.
	searchGen     uint64
	ran, observed string
	results       []Result
	selected      int
	loading       bool
	failure       string
	preview       bool
	narrow        bool
	serial        uint64
	batch         uint64
	list          ui.ListState
	input         ui.Handle
	reader        ui.Handle
	focusReader   bool
	complete      bool
	shown         string
}

// Begin starts a fresh search, even for the same query. It clears prior results,
// invalidates previous receipts and records the query separately from input.
// The host performs retrieval; this method launches no work.
func (s *State) Begin(query string) Request {
	s.Query, s.observed, s.ran = query, query, query
	s.request = Request{query: query, identity: new(byte)}
	s.searchID = s.request.identity
	s.searchGen++
	s.results = nil
	s.resetList()
	s.selected = -1
	s.failure = ""
	s.preview = false
	s.focusReader = false
	s.loading = strings.TrimSpace(query) != ""
	s.complete = !s.loading
	s.serial++
	s.batch++
	return s.request
}

// Apply adopts only the active request for unchanged input. Each hit must match
// the literal query in its actual document; duplicate hit IDs, mixed versions of
// one document and invalid hits reject the whole batch without altering state.
// A completed or failed receipt cannot later be overwritten by that request.
func (s *State) Apply(request Request, batch Batch) bool {
	// A receipt can observe an edit before the next Panel build.
	s.observeQuery()
	if request.identity == nil || request != s.request {
		return false
	}
	rows := make([]Result, 0, len(batch.Results))
	ids := map[string]bool{}
	firstHit := map[string]int{}
	if batch.Error == "" {
		for _, r := range batch.Results {
			if r.document == nil || r.id == "" || ids[r.id] || strings.TrimSpace(request.query) == "" || !strings.EqualFold(r.document.text[r.match.Start:r.match.End], request.query) {
				return false
			}
			ids[r.id] = true
			if i, seen := firstHit[r.document.id]; seen {
				first := rows[i]
				if first.document != r.document {
					return false
				}
				r.titleRanges, r.pathRanges = first.titleRanges, first.pathRanges
			} else {
				firstHit[r.document.id] = len(rows)
				r.titleRanges = Find(r.document.title, request.query)
				r.pathRanges = Find(r.document.path, request.query)
			}
			rows = append(rows, r)
		}
	}
	old, _ := s.Selected()
	index := s.selected
	s.results = rows
	s.selected = -1
	for i, r := range rows {
		if r.id == old.id {
			s.selected = i
			break
		}
	}
	if s.selected < 0 && len(rows) > 0 {
		s.selected = min(max(index, 0), len(rows)-1)
	}
	s.loading = !batch.Complete && batch.Error == ""
	s.complete = batch.Complete || batch.Error != ""
	s.failure = batch.Error
	if batch.Complete || batch.Error != "" {
		s.request = Request{}
	}
	s.batch++
	current, _ := s.Selected()
	if current.hitKey(s.searchID) != old.hitKey(s.searchID) {
		s.serial++
	}
	if current.id != old.id || s.selected != index {
		// The native list remembers its last cursor by key. Drop that cursor on
		// replacement so it cannot override the adopted selection or fallback.
		s.resetList()
	}
	return true
}

// Results returns a copy of the current batch; rendering does not search it.
func (s *State) Results() []Result { return append([]Result(nil), s.results...) }

// RanQuery returns the query to which the displayed batch belongs.
func (s *State) RanQuery() string { return s.ran }

// Loading reports whether the active request is awaiting completion.
func (s *State) Loading() bool { return s.loading }

// Selected returns the current hit only when its batch still matches the input.
func (s *State) Selected() (Result, bool) {
	if s.Query != s.ran || s.selected < 0 || s.selected >= len(s.results) || s.failure != "" {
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

func (r Result) hitKey(search *byte) hitKey {
	return hitKey{search, r.id, r.document, r.match}
}

type selectionKey struct {
	hit    hitKey
	serial uint64
}

func (s *State) selectionKey(r Result) selectionKey {
	return selectionKey{r.hitKey(s.searchID), s.serial}
}

// Select chooses a stable hit without opening its object. An explicit choice
// increments the reveal serial even when choosing the same row again.
func (s *State) Select(id string) bool {
	if i := s.resultIndex(id); i >= 0 {
		s.selectIndex(i)
		return true
	}
	return false
}

func (s *State) resultIndex(id string) int {
	if s.Query != s.ran {
		return -1
	}
	for i, r := range s.results {
		if r.id == id {
			return i
		}
	}
	return -1
}

func (s *State) selectIndex(i int) {
	s.selected = i
	s.serial++
}

// Close retires the owner and releases the batch. Begin may reuse it later;
// replies from its previous lifetime will still be rejected.
func (s *State) Close() {
	s.request = Request{}
	s.searchID = nil
	s.searchGen++
	s.results = nil
	s.input.CancelFocus()
	s.resetList()
	s.selected = -1
	s.loading = false
	s.preview = false
	s.focusReader = false
	s.serial++
}

func (s *State) resetList() {
	// Keep the native binding across searches while discarding the old cursor.
	s.list.Handle.CancelFocus()
	s.list = ui.ListState{Handle: s.list.Handle}
	s.shown = ""
}

func (s *State) observeQuery() {
	if s.observed != s.Query {
		s.request = Request{}
		s.loading = false
		s.observed = s.Query
		s.preview = false
	}
}

// FocusQuery requests focus for this instance's native search input. It can be
// used after a dismissed CommandPalette hands its query to this workspace.
func (s *State) FocusQuery(c *ui.Context) { s.input.Focus(c) }
