package envcore

import (
	"errors"
	"strconv"
	"strings"
)

// Variable is one host-owned editable row with stable identity independent of Key.
type Variable struct{ ID, Key, Value string }

// RowDraft retains editable key/value buffers and deferred-validation state for one row.
type RowDraft struct {
	Key, Value string
	Deferred   bool
}

// Revision identifies one synchronized host snapshot without retaining past rows.
type Revision struct {
	ValidIDs bool
}

// FocusPlan records the post-adoption row focus intent after adding or removing a row.
type FocusPlan struct {
	TargetID, RemovedID string
}

type validValueEntry struct {
	value string
	valid bool
	seen  uint64
}

// ExportCache caches row diagnostics and lazily formatted canonical .env
// export text per Revision.
type ExportCache struct {
	Source      *Revision
	Text        string
	Issues      []Problem
	textReady   bool
	keyCounts   map[string]int
	validValues map[string]validValueEntry
	validEpoch  uint64
}

// Reset clears the cached export payload, diagnostics, and per-row validation cache.
func (c *ExportCache) Reset() {
	*c = ExportCache{}
}

// Validate computes and caches row diagnostics for source directly from indexed
// rows without allocating a Pair slice or building export text. It reports
// whether the cached Revision changed.
func (c *ExportCache) Validate(source *Revision, count int, at func(int) Variable) bool {
	if c.Source == source {
		return false
	}
	c.Text = ""
	c.textReady = false
	if c.keyCounts == nil {
		c.keyCounts = make(map[string]int, count)
	} else {
		clear(c.keyCounts)
	}
	for i := range count {
		c.keyCounts[at(i).Key]++
	}
	if c.validValues == nil && count > 0 {
		c.validValues = make(map[string]validValueEntry, count)
	}
	c.validEpoch++
	epoch := c.validEpoch
	clear(c.Issues)
	c.Issues = c.Issues[:0]
	checkedCount := 0
	for i := range count {
		v := at(i)
		code := ""
		switch {
		case !ValidName(v.Key):
			code = "name"
		case c.keyCounts[v.Key] > 1:
			code = "duplicate"
		default:
			entry, ok := c.validValues[v.ID]
			if !ok || entry.value != v.Value {
				entry = validValueEntry{value: v.Value, valid: ValidText(v.Value)}
			}
			entry.seen = epoch
			c.validValues[v.ID] = entry
			checkedCount++
			if !entry.valid {
				code = "text"
			}
		}
		if code != "" {
			c.Issues = append(c.Issues, Problem{Row: i + 1, Code: code, Key: v.Key})
		}
	}
	if len(c.validValues) > checkedCount {
		for id, entry := range c.validValues {
			if entry.seen != epoch {
				delete(c.validValues, id)
			}
		}
	}
	c.Source = source
	return true
}

// Format returns canonical .env export text for source, validating if needed
// and building the formatted output lazily on demand.
func (c *ExportCache) Format(source *Revision, count int, at func(int) Variable) (string, bool) {
	c.Validate(source, count, at)
	if len(c.Issues) > 0 {
		return "", false
	}
	if c.textReady {
		return c.Text, true
	}
	var size int
	for i := range count {
		v := at(i)
		size += len(v.Key) + len(v.Value) + 4
	}
	var b strings.Builder
	b.Grow(size)
	for i := range count {
		v := at(i)
		writeFormattedPair(&b, v.Key, v.Value)
	}
	c.Text = b.String()
	c.textReady = true
	return c.Text, true
}

// ImportOutcome describes how the host responded to a pending batch import proposal.
type ImportOutcome uint8

const (
	// ImportNone indicates there was no pending import proposal to reconcile.
	ImportNone ImportOutcome = iota
	// ImportAdopted indicates the host adopted the exact proposed variable list.
	ImportAdopted
	// ImportRejected indicates the host rejected or altered the proposed list.
	ImportRejected
)

// ImportStatus classifies the result of PrepareImport.
type ImportStatus uint8

const (
	// ImportOK indicates the paste draft parsed cleanly with no key conflicts.
	ImportOK ImportStatus = iota
	// ImportParseError indicates Parse returned a *Problem.
	ImportParseError
	// ImportEmpty indicates the paste text contained no assignments.
	ImportEmpty
	// ImportInvalidIDs indicates the current host rows lack valid unique IDs.
	ImportInvalidIDs
	// ImportConflict indicates a parsed key collides with an existing row key.
	ImportConflict
)

// ImportResult carries the outcome and proposed rows of PrepareImport.
type ImportResult struct {
	Status        ImportStatus
	Problem       *Problem
	ConflictIndex int
	ConflictKey   string
	Proposed      []Variable
}

// Store owns headless draft row buffers, proposal overlays, focus intent,
// unique row-ID generation, and batch .env import state. Its zero value is ready.
type Store struct {
	rows          map[string]*RowDraft
	source        []Variable
	revision      *Revision
	next          uint64
	resync        bool
	focus         FocusPlan
	addedBlankID  string
	Importing     bool
	PendingImport []Variable
}

// FormatExport returns canonical .env export text for the store's currently
// synchronized snapshot, building and caching it in cache on demand without
// re-reading unnotified host slices.
func (s *Store) FormatExport(cache *ExportCache) (string, bool) {
	if s == nil || cache == nil || s.revision == nil || !s.revision.ValidIDs {
		return "", false
	}
	return cache.Format(s.revision, len(s.source), func(i int) Variable { return s.source[i] })
}

// RowPositions indexes count rows by ID and reports whether all IDs are non-empty and unique.
func RowPositions(count int, at func(int) Variable) (map[string]int, bool) {
	positions := make(map[string]int, count)
	for i := range count {
		positions[at(i).ID] = i
	}
	_, empty := positions[""]
	return positions, len(positions) == count && !empty
}

// HasRow reports whether id is currently tracked in the synchronized row table.
func (s *Store) HasRow(id string) bool {
	return s != nil && s.rows[id] != nil
}

// MarkResync forces the next Sync to restore row draft buffers from host data.
func (s *Store) MarkResync() {
	if s != nil {
		s.resync = true
	}
}

// RevealDeferred clears deferred blank-name suppression across all rows.
func (s *Store) RevealDeferred() {
	if s == nil {
		return
	}
	for _, r := range s.rows {
		r.Deferred = false
	}
}

// Retire clears all retained drafts and import state while preserving the
// monotonic ID sequence counter.
func (s *Store) Retire() {
	if s == nil {
		return
	}
	*s = Store{next: s.next}
}

// Sync synchronizes draft row buffers against indexed host rows. When the host
// list is unchanged and no resync was requested, it returns the current
// Revision without allocating. Lifecycle callbacks run in strict order:
// onRemove for removed rows, beforeAdd once before insertions, and onAdd for
// each newly inserted row.
func (s *Store) Sync(count int, at func(int) Variable, onRemove func(id string), beforeAdd func(), onAdd func(id string, draft *RowDraft)) *Revision {
	if s.rows == nil {
		s.rows = map[string]*RowDraft{}
	}
	changed := s.revision == nil || !equalVariables(s.source, count, at)
	if !s.resync && !changed {
		return s.revision
	}
	s.resync = false
	positions, valid := RowPositions(count, at)
	for id := range s.rows {
		if _, keep := positions[id]; !keep {
			if onRemove != nil {
				onRemove(id)
			}
			delete(s.rows, id)
		}
	}
	if beforeAdd != nil {
		beforeAdd()
	}
	for i := range count {
		v := at(i)
		r := s.rows[v.ID]
		if r == nil {
			r = &RowDraft{
				Deferred: v.ID != "" && v.ID == s.addedBlankID && v.Key == "" && v.Value == "",
			}
			s.rows[v.ID] = r
			if onAdd != nil {
				onAdd(v.ID, r)
			}
		} else if v.Key != "" || v.Value != "" {
			r.Deferred = false
		}
		r.Key, r.Value = v.Key, v.Value
	}
	s.addedBlankID = ""
	if changed {
		s.source = cloneVariables(count, at)
		s.revision = &Revision{ValidIDs: valid}
	}
	return s.revision
}

func equalVariables(source []Variable, count int, at func(int) Variable) bool {
	if len(source) != count {
		return false
	}
	for i := range count {
		if source[i] != at(i) {
			return false
		}
	}
	return true
}

func cloneVariables(count int, at func(int) Variable) []Variable {
	if count == 0 {
		return nil
	}
	out := make([]Variable, count)
	for i := range count {
		out[i] = at(i)
	}
	return out
}

// AppendPairs appends pairs onto rows with fresh unique "variable-N" IDs.
func (s *Store) AppendPairs(rows []Variable, pairs []Pair) []Variable {
	used := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		used[row.ID] = struct{}{}
	}
	if need := len(rows) + len(pairs); cap(rows) < need {
		grown := make([]Variable, len(rows), need)
		copy(grown, rows)
		rows = grown
	}
	for _, pair := range pairs {
		for {
			s.next++
			id := "variable-" + strconv.FormatUint(s.next, 10)
			if _, exists := used[id]; exists {
				continue
			}
			used[id] = struct{}{}
			rows = append(rows, Variable{ID: id, Key: pair.Key, Value: pair.Value})
			break
		}
	}
	return rows
}

// ApplyProposal validates indexed host rows and invokes patch for each row
// whose buffered draft differs from the synced source, letting callers apply
// edits directly into their own single result slice without an intermediate copy.
func (s *Store) ApplyProposal(count int, at func(int) Variable, target string, patch func(i int, setKey bool, key string, setValue bool, value string)) (int, bool) {
	positions, valid := RowPositions(count, at)
	idx, found := positions[target]
	if !valid || target != "" && !found {
		return -1, false
	}
	if s.revision == nil || !s.revision.ValidIDs {
		return idx, true
	}
	for _, base := range s.source {
		i, present := positions[base.ID]
		if !present {
			continue
		}
		r := s.rows[base.ID]
		if r == nil {
			continue
		}
		setKey := r.Key != base.Key
		setValue := r.Value != base.Value
		if (setKey || setValue) && patch != nil {
			patch(i, setKey, r.Key, setValue, r.Value)
		}
	}
	return idx, true
}

func (s *Store) proposalWithExtra(count int, at func(int) Variable, target string, extra int) ([]Variable, int, bool) {
	next := make([]Variable, count, count+extra)
	for i := range count {
		next[i] = at(i)
	}
	idx, ok := s.ApplyProposal(count, at, target, func(i int, setKey bool, key string, setValue bool, value string) {
		if setKey {
			next[i].Key = key
		}
		if setValue {
			next[i].Value = value
		}
	})
	if !ok {
		return nil, -1, false
	}
	return next, idx, true
}

// Proposal overlays edited row buffers onto indexed host rows. An empty target
// denotes a list-level action; a non-empty target requires that ID to survive.
func (s *Store) Proposal(count int, at func(int) Variable, target string) ([]Variable, int, bool) {
	return s.proposalWithExtra(count, at, target, 0)
}

// ProposeAdd builds a replacement list with one newly appended blank row and
// records focus and deferred-validation state for that row.
func (s *Store) ProposeAdd(count int, at func(int) Variable) ([]Variable, string, bool) {
	next, _, ok := s.proposalWithExtra(count, at, "", 1)
	if !ok {
		return nil, "", false
	}
	next = s.AppendPairs(next, []Pair{{}})
	addedID := next[len(next)-1].ID
	s.focus = FocusPlan{TargetID: addedID}
	s.addedBlankID = addedID
	return next, addedID, true
}

// ProposeRemove builds a replacement list with row id deleted and records the
// post-removal focus target (preceding row, next row, or add button).
func (s *Store) ProposeRemove(count int, at func(int) Variable, id string) ([]Variable, bool) {
	if id == "" {
		return nil, false
	}
	next, idx, ok := s.Proposal(count, at, id)
	if !ok {
		return nil, false
	}
	copy(next[idx:], next[idx+1:])
	next[len(next)-1] = Variable{}
	next = next[:len(next)-1]
	s.focus = FocusPlan{RemovedID: id}
	if len(next) > 0 {
		s.focus.TargetID = next[max(0, idx-1)].ID
	}
	return next, true
}

// TakeFocus consumes the pending focus plan, clearing it when the editor is not
// writable, IDs are invalid, or a pending removal was not adopted.
func (s *Store) TakeFocus(writable, validIDs bool) FocusPlan {
	if s == nil {
		return FocusPlan{}
	}
	focus := s.focus
	s.focus = FocusPlan{}
	if !writable || !validIDs || s.HasRow(focus.RemovedID) {
		return FocusPlan{}
	}
	return focus
}

// ToggleImport toggles the batch import panel and clears any pending proposal
// when closing. Returns the new Importing state.
func (s *Store) ToggleImport() bool {
	s.Importing = !s.Importing
	if !s.Importing {
		s.PendingImport = nil
	}
	return s.Importing
}

// CloseImport closes the batch import panel and discards any pending proposal.
func (s *Store) CloseImport() {
	s.Importing = false
	s.PendingImport = nil
}

// ReconcilePendingImport checks whether the host adopted the pending import
// proposal verbatim. Adopted imports close the panel; rejected imports keep it
// open so the caller can surface an error.
func (s *Store) ReconcilePendingImport(count int, at func(int) Variable) ImportOutcome {
	if s == nil || s.PendingImport == nil {
		return ImportNone
	}
	adopted := equalVariables(s.PendingImport, count, at)
	s.PendingImport = nil
	if adopted {
		s.Importing = false
		return ImportAdopted
	}
	return ImportRejected
}

// PrepareImport parses text without retaining it in Store, checks emptiness
// and key conflicts against current host rows (with pending edits overlaid),
// appends new variables, and arms PendingImport for adoption verification.
func (s *Store) PrepareImport(text string, count int, at func(int) Variable) ImportResult {
	parsed, err := Parse(text)
	if err != nil {
		var p *Problem
		errors.As(err, &p)
		return ImportResult{Status: ImportParseError, Problem: p}
	}
	if len(parsed) == 0 {
		return ImportResult{Status: ImportEmpty}
	}
	next, _, ok := s.proposalWithExtra(count, at, "", len(parsed))
	if !ok {
		return ImportResult{Status: ImportInvalidIDs}
	}
	if conflictIdx, conflictKey, conflict := CheckImportConflicts(next, parsed); conflict {
		return ImportResult{
			Status:        ImportConflict,
			ConflictIndex: conflictIdx,
			ConflictKey:   conflictKey,
		}
	}
	next = s.AppendPairs(next, parsed)
	s.PendingImport = append([]Variable(nil), next...)
	return ImportResult{Status: ImportOK, Proposed: next}
}

// CheckImportConflicts reports the one-based index and key of the first parsed
// pair whose key already exists in existing.
func CheckImportConflicts(existing []Variable, parsed []Pair) (int, string, bool) {
	seen := make(map[string]bool, len(existing))
	for _, v := range existing {
		seen[v.Key] = true
	}
	for i, p := range parsed {
		if seen[p.Key] {
			return i + 1, p.Key, true
		}
	}
	return 0, "", false
}

// RowIssueCode extracts the diagnostic code for zero-based rowIdx from sorted
// row problems, suppressing the blank-name error while a newly added row's
// validation is still deferred.
func RowIssueCode(rowIdx int, key string, deferred bool, issues []Problem) (string, []Problem) {
	code := ""
	if len(issues) > 0 && issues[0].Row == rowIdx+1 {
		code = issues[0].Code
		issues = issues[1:]
	}
	if deferred && code == "name" && key == "" {
		code = ""
	}
	return code, issues
}
