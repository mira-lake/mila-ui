package envcore

import (
	"errors"
	"fmt"
	"slices"
)

// Variable is one host-owned editable row with stable identity independent of Key.
type Variable struct{ ID, Key, Value string }

// RowDraft retains editable key/value buffers and deferred-validation flags for one row.
type RowDraft struct {
	Key, Value            string
	Deferred, SawKeyFocus bool
}

// Revision identifies one synchronized host snapshot without retaining past rows.
type Revision struct {
	ValidIDs bool
}

// FocusPlan records the post-adoption row focus intent after adding or removing a row.
type FocusPlan struct {
	TargetID, RemovedID string
}

// ExportCache caches canonical .env export text and row problems per Revision.
type ExportCache struct {
	Source *Revision
	Text   string
	Issues []Problem
}

// Reset clears the cached export payload and diagnostics.
func (c *ExportCache) Reset() {
	*c = ExportCache{}
}

// Prepare computes and caches canonical export text or diagnostics for source.
func (c *ExportCache) Prepare(source *Revision, values []Variable) {
	PrepareExportFunc(c, source, values, identityVariable)
}

// PrepareExportFunc computes and caches canonical export text or diagnostics for
// caller-typed rows without an intermediate slice copy.
func PrepareExportFunc[V any](c *ExportCache, source *Revision, values []V, read func(V) Variable) {
	if c.Source == source {
		return
	}
	pairs := make([]Pair, len(values))
	for i, raw := range values {
		v := read(raw)
		pairs[i] = Pair{Key: v.Key, Value: v.Value}
	}
	c.Text, c.Issues = FormatPairs(pairs)
	c.Source = source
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
	PasteText     string
	ImportError   string
	PendingImport []Variable
}

func identityVariable(v Variable) Variable { return v }

// RowPositions indexes values by ID and reports whether all IDs are non-empty and unique.
func RowPositions(values []Variable) (map[string]int, bool) {
	return RowPositionsFunc(values, identityVariable)
}

// RowPositionsFunc indexes caller-typed rows by ID without copying the slice.
func RowPositionsFunc[V any](values []V, read func(V) Variable) (map[string]int, bool) {
	positions := make(map[string]int, len(values))
	for i, raw := range values {
		positions[read(raw).ID] = i
	}
	_, empty := positions[""]
	return positions, len(positions) == len(values) && !empty
}

// Row returns the retained draft for id, or nil if absent.
func (s *Store) Row(id string) *RowDraft {
	if s == nil {
		return nil
	}
	return s.rows[id]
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

// Sync synchronizes draft row buffers with values.
func (s *Store) Sync(values []Variable) *Revision {
	return SyncFunc(s, values, identityVariable, nil, nil, nil)
}

// SyncFunc synchronizes draft row buffers against caller-typed rows. When the
// host list is unchanged and no resync was requested, it returns the current
// Revision without allocating. Lifecycle callbacks run in strict order:
// onRemove for removed rows, beforeAdd once before insertions, and onAdd for
// each newly inserted row.
func SyncFunc[V any](s *Store, values []V, read func(V) Variable, onRemove func(id string), beforeAdd func(), onAdd func(id string, draft *RowDraft)) *Revision {
	if s.rows == nil {
		s.rows = map[string]*RowDraft{}
	}
	changed := s.revision == nil || !equalVariables(s.source, values, read)
	if !s.resync && !changed {
		return s.revision
	}
	s.resync = false
	positions, valid := RowPositionsFunc(values, read)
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
	for _, raw := range values {
		v := read(raw)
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
		s.source = cloneVariables(values, read)
		s.revision = &Revision{ValidIDs: valid}
	}
	return s.revision
}

func equalVariables[V any](source []Variable, values []V, read func(V) Variable) bool {
	if len(source) != len(values) {
		return false
	}
	for i := range values {
		if source[i] != read(values[i]) {
			return false
		}
	}
	return true
}

func cloneVariables[V any](values []V, read func(V) Variable) []Variable {
	if values == nil {
		return nil
	}
	out := make([]Variable, len(values))
	for i := range values {
		out[i] = read(values[i])
	}
	return out
}

// AppendPairs appends pairs onto rows with fresh unique "variable-N" IDs.
func (s *Store) AppendPairs(rows []Variable, pairs []Pair) []Variable {
	used := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		used[row.ID] = struct{}{}
	}
	rows = slices.Grow(rows, len(pairs))
	for _, pair := range pairs {
		for {
			s.next++
			id := fmt.Sprintf("variable-%d", s.next)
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

// Proposal overlays edited row buffers onto current host rows. An empty target
// denotes a list-level action; a non-empty target requires that ID to survive.
func (s *Store) Proposal(values []Variable, target string) ([]Variable, int, bool) {
	return ProposalFunc(s, values, target, identityVariable)
}

// ProposalFunc overlays edited row buffers onto caller-typed host rows.
func ProposalFunc[V any](s *Store, values []V, target string, read func(V) Variable) ([]Variable, int, bool) {
	positions, valid := RowPositionsFunc(values, read)
	at, found := positions[target]
	if !valid || target != "" && !found {
		return nil, -1, false
	}
	next := cloneVariables(values, read)
	for _, base := range s.source {
		i, present := positions[base.ID]
		if !present {
			continue
		}
		r := s.rows[base.ID]
		if r == nil {
			continue
		}
		if r.Key != base.Key {
			next[i].Key = r.Key
		}
		if r.Value != base.Value {
			next[i].Value = r.Value
		}
	}
	return next, at, true
}

// ProposalMapped overlays edited row buffers directly into a single caller-typed
// slice without allocating an intermediate []Variable copy.
func ProposalMapped[V any](s *Store, values []V, target string, read func(V) Variable, write func(Variable) V) ([]V, int, bool) {
	positions, valid := RowPositionsFunc(values, read)
	at, found := positions[target]
	if !valid || target != "" && !found {
		return nil, -1, false
	}
	next := make([]V, len(values))
	copy(next, values)
	for _, base := range s.source {
		i, present := positions[base.ID]
		if !present {
			continue
		}
		r := s.rows[base.ID]
		if r == nil {
			continue
		}
		row := read(next[i])
		changed := false
		if r.Key != base.Key {
			row.Key = r.Key
			changed = true
		}
		if r.Value != base.Value {
			row.Value = r.Value
			changed = true
		}
		if changed {
			next[i] = write(row)
		}
	}
	return next, at, true
}

// ProposeAdd builds a replacement list with one newly appended blank row and
// records focus and deferred-validation state for that row.
func (s *Store) ProposeAdd(values []Variable) ([]Variable, string, bool) {
	return ProposeAddFunc(s, values, identityVariable)
}

// ProposeAddFunc is the caller-typed variant of ProposeAdd.
func ProposeAddFunc[V any](s *Store, values []V, read func(V) Variable) ([]Variable, string, bool) {
	next, _, ok := ProposalFunc(s, values, "", read)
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
func (s *Store) ProposeRemove(values []Variable, id string) ([]Variable, bool) {
	return ProposeRemoveFunc(s, values, id, identityVariable)
}

// ProposeRemoveFunc is the caller-typed variant of ProposeRemove.
func ProposeRemoveFunc[V any](s *Store, values []V, id string, read func(V) Variable) ([]Variable, bool) {
	if id == "" {
		return nil, false
	}
	next, at, ok := ProposalFunc(s, values, id, read)
	if !ok {
		return nil, false
	}
	next = slices.Delete(next, at, at+1)
	s.focus = FocusPlan{RemovedID: id}
	if len(next) > 0 {
		s.focus.TargetID = next[max(0, at-1)].ID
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

// ToggleImport toggles the batch import panel, resetting transient error text
// and clearing the paste buffer when closing. Returns the new Importing state.
func (s *Store) ToggleImport() bool {
	s.Importing = !s.Importing
	s.ImportError = ""
	if !s.Importing {
		s.PasteText = ""
	}
	return s.Importing
}

// CloseImport closes the batch import panel and discards draft text and errors.
func (s *Store) CloseImport() {
	s.Importing = false
	s.PasteText = ""
	s.ImportError = ""
	s.PendingImport = nil
}

// ReconcilePendingImport checks whether the host adopted the pending import
// proposal verbatim. Adopted imports close and clear the draft; rejected imports
// retain the draft so the host or caller can surface an error.
func (s *Store) ReconcilePendingImport(values []Variable) ImportOutcome {
	return ReconcilePendingImportFunc(s, values, identityVariable)
}

// ReconcilePendingImportFunc is the zero-allocation caller-typed variant of
// ReconcilePendingImport.
func ReconcilePendingImportFunc[V any](s *Store, values []V, read func(V) Variable) ImportOutcome {
	if s == nil || s.PendingImport == nil {
		return ImportNone
	}
	adopted := equalVariables(s.PendingImport, values, read)
	s.PendingImport = nil
	if adopted {
		s.Importing, s.PasteText, s.ImportError = false, "", ""
		return ImportAdopted
	}
	return ImportRejected
}

// PrepareImport parses PasteText, checks emptiness and key conflicts against
// current host rows (with pending edits overlaid), appends new variables, and
// arms PendingImport for adoption verification.
func (s *Store) PrepareImport(values []Variable) ImportResult {
	return PrepareImportFunc(s, values, identityVariable)
}

// PrepareImportFunc is the caller-typed variant of PrepareImport.
func PrepareImportFunc[V any](s *Store, values []V, read func(V) Variable) ImportResult {
	parsed, err := Parse(s.PasteText)
	if err != nil {
		var p *Problem
		errors.As(err, &p)
		return ImportResult{Status: ImportParseError, Problem: p}
	}
	if len(parsed) == 0 {
		return ImportResult{Status: ImportEmpty}
	}
	next, _, ok := ProposalFunc(s, values, "", read)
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
	s.PendingImport = slices.Clone(next)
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
