package keybindings

import (
	"encoding/json"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

// Group defines a section header for organizing related keybinding items.
type Group struct {
	// ID uniquely identifies the group and matches Item.Group.
	ID string
	// Title is the localized group heading displayed above the section card.
	Title string
	// SearchTerms lists optional alias or alternate-locale terms matched by search.
	SearchTerms []string
}

// ScopeOption describes one selectable "When" context expression.
type ScopeOption struct {
	// ID is the expression value stored in Item.Scope.
	ID string
	// Label is the display text shown in scope selectors; defaults to ID when empty.
	Label string
	// Description provides optional secondary help text inside the scope picker menu.
	Description string
}

// Item describes a caller-owned keyboard shortcut binding row.
type Item struct {
	// ID is the stable binding identifier used for keying and per-row recorder state.
	// ID must be non-empty and unique across Data.Items; empty or duplicate-occurrence
	// rows are rendered read-only so callbacks and conflict checks remain unambiguous.
	ID string
	// Group matches Group.ID to place the item into its section.
	Group string
	// Title is the human-readable command label rendered in the row.
	Title string
	// DefaultScope is the built-in "When" scope used for modification checks and JSON unbinds.
	DefaultScope string
	// Scope is the active "When" context expression.
	Scope string
	// Default is the built-in default shortcut chord.
	Default shortcut.Chord
	// Chord is the currently assigned shortcut chord.
	Chord shortcut.Chord
	// Custom marks a user-created binding rather than a built-in command.
	Custom bool
	// SearchTerms lists optional extra keywords or alternate-locale titles matched by search.
	SearchTerms []string
}

// IsModified reports whether the binding is custom or differs from its default chord or scope.
func (it Item) IsModified() bool {
	return it.Custom || !it.Chord.Equal(it.Default) || it.Scope != it.DefaultScope
}

// Data supplies the caller-owned groups, scope choices, and binding rows rendered by Panel.
type Data struct {
	Groups []Group
	Scopes []ScopeOption
	Items  []Item
}

// AddRequest carries validated draft fields submitted from the Add keybinding dialog.
type AddRequest struct {
	Title string
	Group string
	Scope string
	Chord shortcut.Chord
	// ConfirmedConflict is true when the user explicitly confirmed "Use anyway"
	// for the submitted (Scope, Chord) pair and every current conflict was covered.
	ConfirmedConflict bool
}

// JSONEntry represents a single override or unbind record in exported keybindings JSON.
type JSONEntry struct {
	Command string `json:"command"`
	Key     string `json:"key"`
	When    string `json:"when,omitempty"`
}

// Options configures Panel presentation, conflict policy, and host callbacks.
// Its zero value renders a standard desktop-adaptive panel using built-in
// localized strings and default conflict checks.
type Options struct {
	// Heading overrides the localized page heading ("Keybindings").
	Heading string
	// Platform controls keycap formatting and spoken announcements.
	Platform shortcut.Platform
	// MaxListHeight caps the scrollable group list height in DIP.
	// Zero defaults to 520; negative values disable the height cap.
	MaxListHeight float32
	// NarrowWidth overrides the effective width used for the narrow (< 560 DIP)
	// two-row layout threshold when positive. When zero, Panel uses its own
	// measured width or the window width.
	NarrowWidth float32
	// ReplaceOnConflict allows reset actions to proceed when a conflicting binding
	// exists, leaving the host callback to clear overlapping entries.
	ReplaceOnConflict bool
	// HideAddButton hides the "+ Add keybinding" toolbar button even when OnAdd is set.
	HideAddButton bool
	// HideJSONButton hides the "{}" JSON overrides toolbar button.
	HideJSONButton bool
	// ReduceMotion disables animated transitions on nested controls.
	ReduceMotion bool
	// FormatJSON customizes the JSON text shown in the overrides modal.
	// Defaults to FormatOverridesJSON when nil.
	FormatJSON func([]Item) string
	// ScopesOverlap reports whether two "When" scope expressions can both be active
	// simultaneously. Defaults to shortcut.ScopesCollide when nil.
	ScopesOverlap func(a, b string) bool
	// OnChordChange runs when a row chord is recorded, confirmed over a conflict,
	// cleared, or reset. When nil, row shortcut recorders and touch clear/reset
	// actions are rendered read-only.
	OnChordChange func(id string, detail shortcut.ChangeDetail)
	// OnScopeChange runs when a row "When" scope changes without creating a new overlap.
	// When nil, row scope selectors are disabled.
	OnScopeChange func(id, scope string)
	// OnConflict runs when a scope edit or non-replacing reset is rejected due to overlap.
	OnConflict func(itemID string, conflict Item)
	// OnAdd runs when the user submits a valid custom binding from the Add dialog.
	// Returning a non-nil error displays err.Error() inline and keeps the dialog open.
	// When nil, the toolbar Add button is hidden, dialog Save is disabled, and SubmitAdd returns false.
	OnAdd func(req AddRequest) error
	// OnResetAll runs when the user clicks "Reset modified" in the header or JSON dialog.
	OnResetAll func()
}

type rowSlotKey struct {
	id          string
	fallbackIdx int
}

type conflictIdentity struct {
	id    string
	scope string
}

type rowRecorder struct {
	state shortcut.RecorderState
	chord shortcut.Chord
}

// State retains transient search, scroll, dialog, and per-row shortcut recorder state
// for one keybindings Panel in one window. Keep it at a stable address; its zero value
// is ready to use. Call Close when retiring the panel.
type State struct {
	Query       string
	Scroll      ui.ScrollState
	AddOpen     bool
	AddTitle    string
	AddGroup    string
	AddScope    string
	AddChord    shortcut.Chord
	AddRecorder shortcut.RecorderState
	AddError    string
	AddScroll   ui.ScrollState
	JSONOpen    bool
	JSONScroll  ui.ScrollState

	recorders             map[rowSlotKey]*rowRecorder
	searchFocus           ui.Handle
	jsonClose             ui.Handle
	addConfirmedChord     shortcut.Chord
	addConfirmedScope     string
	addConfirmedConflicts map[conflictIdentity]struct{}
	addConflictBlocked    bool
	grouped               map[string][]int
}

func (s *State) rowRecorder(key rowSlotKey) *rowRecorder {
	if s.recorders == nil {
		s.recorders = make(map[rowSlotKey]*rowRecorder)
	}
	rec := s.recorders[key]
	if rec == nil {
		rec = &rowRecorder{}
		s.recorders[key] = rec
	}
	return rec
}

func resolveRowSlots(items []Item) ([]rowSlotKey, []bool) {
	slotKeys := make([]rowSlotKey, len(items))
	invalidRow := make([]bool, len(items))
	seen := make(map[string]struct{}, len(items))
	for i := range items {
		id := items[i].ID
		if id == "" {
			slotKeys[i] = rowSlotKey{fallbackIdx: i}
			invalidRow[i] = true
			continue
		}
		if _, dup := seen[id]; dup {
			slotKeys[i] = rowSlotKey{fallbackIdx: i}
			invalidRow[i] = true
			continue
		}
		seen[id] = struct{}{}
		slotKeys[i] = rowSlotKey{id: id, fallbackIdx: -1}
	}
	return slotKeys, invalidRow
}

func (s *State) pruneRecorders(slotKeys []rowSlotKey) {
	if len(s.recorders) == 0 {
		return
	}
	active := make(map[rowSlotKey]struct{}, len(slotKeys))
	for _, k := range slotKeys {
		active[k] = struct{}{}
	}
	for k, rec := range s.recorders {
		if _, keep := active[k]; !keep {
			rec.state.Close()
			delete(s.recorders, k)
		}
	}
}

func (s *State) clearAddConfirmation() {
	s.addConfirmedChord = shortcut.Chord{}
	s.addConfirmedScope = ""
	clear(s.addConfirmedConflicts)
	s.addConfirmedConflicts = nil
}

func effectiveAddGroup(raw string, groups []Group) string {
	if raw != "" {
		return raw
	}
	if len(groups) > 0 {
		return groups[0].ID
	}
	return ""
}

func effectiveAddScope(raw string, scopes []ScopeOption) string {
	if raw != "" {
		return raw
	}
	if len(scopes) > 0 {
		return scopes[0].ID
	}
	return ""
}

// Recorder returns the retained shortcut.RecorderState for the binding id,
// allocating it on first access. Returns nil if s is nil or id is empty.
func (s *State) Recorder(id string) *shortcut.RecorderState {
	if s == nil || id == "" {
		return nil
	}
	return &s.rowRecorder(rowSlotKey{id: id, fallbackIdx: -1}).state
}

// CancelAll ends active capture and dismisses transient notices on AddRecorder
// and every retained row recorder.
func (s *State) CancelAll() {
	if s == nil {
		return
	}
	s.AddRecorder.Cancel()
	s.AddRecorder.DismissNotice()
	for _, rec := range s.recorders {
		rec.state.Cancel()
		rec.state.DismissNotice()
	}
}

// Close ends active capture and releases native recorder mount registrations
// for AddRecorder and every retained row recorder. Call it on the UI thread
// when retiring the panel.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.AddRecorder.Close()
	for _, rec := range s.recorders {
		rec.state.Close()
	}
	clear(s.recorders)
	s.recorders = nil
	s.clearAddConfirmation()
	s.addConflictBlocked = false
	clear(s.grouped)
	s.grouped = nil
}

// OpenAddDialog resets the custom keybinding draft and opens the Add keybinding dialog.
func (s *State) OpenAddDialog(defaultGroup, defaultScope string) {
	if s == nil {
		return
	}
	s.AddRecorder.Cancel()
	s.AddRecorder.DismissNotice()
	s.AddTitle = ""
	s.AddGroup = defaultGroup
	s.AddScope = defaultScope
	s.AddChord = shortcut.Chord{}
	s.clearAddConfirmation()
	s.addConflictBlocked = false
	s.AddError = ""
	s.AddScroll = ui.ScrollState{}
	s.AddOpen = true
}

// OpenJSONDialog resets the JSON dialog scroll position and opens the JSON overrides dialog.
func (s *State) OpenJSONDialog() {
	if s == nil {
		return
	}
	s.JSONScroll = ui.ScrollState{}
	s.JSONOpen = true
}

// SubmitAdd validates the Add keybinding dialog draft and invokes o.OnAdd on success.
// It returns false immediately when s is nil or o.OnAdd is nil, and returns true when
// the custom binding was accepted and the dialog closed.
func (s *State) SubmitAdd(c *ui.Context, data Data, o Options) bool {
	if s == nil || o.OnAdd == nil {
		return false
	}
	title := strings.TrimSpace(s.AddTitle)
	if title == "" {
		s.AddError = i18n.Text(c, "keybindingsAddErrorTitleRequired", nil)
		return false
	}
	if s.AddRecorder.HasConflict() {
		s.addConflictBlocked = true
		return false
	}
	group := effectiveAddGroup(s.AddGroup, data.Groups)
	scope := effectiveAddScope(s.AddScope, data.Scopes)
	currentConflicts := FindConflicts(data.Items, "", scope, s.AddChord, o.ScopesOverlap)
	confirmed := false
	if len(currentConflicts) > 0 {
		allCovered := s.addConfirmedScope == scope &&
			!s.addConfirmedChord.IsZero() &&
			s.addConfirmedChord.Equal(s.AddChord) &&
			len(s.addConfirmedConflicts) > 0
		var uncovered Item
		if allCovered {
			for _, cf := range currentConflicts {
				if _, ok := s.addConfirmedConflicts[conflictIdentity{id: cf.ID, scope: cf.Scope}]; !ok {
					allCovered = false
					uncovered = cf
					break
				}
			}
		} else {
			uncovered = currentConflicts[0]
		}
		if !allCovered {
			s.clearAddConfirmation()
			s.AddError = conflictRejectedText(c, uncovered.Title)
			return false
		}
		confirmed = true
	}
	if err := o.OnAdd(AddRequest{
		Title:             title,
		Group:             group,
		Scope:             scope,
		Chord:             s.AddChord,
		ConfirmedConflict: confirmed,
	}); err != nil {
		s.AddError = err.Error()
		return false
	}
	s.AddRecorder.Cancel()
	s.AddRecorder.DismissNotice()
	s.clearAddConfirmation()
	s.addConflictBlocked = false
	s.AddOpen = false
	s.AddError = ""
	s.Query = ""
	return true
}

func (s *State) changeAddScope(c *ui.Context, data Data, o Options, scope string) {
	scope = effectiveAddScope(scope, data.Scopes)
	if conflicts := FindConflicts(data.Items, "", scope, s.AddChord, o.ScopesOverlap); len(conflicts) > 0 {
		s.AddError = conflictRejectedText(c, conflicts[0].Title)
		return
	}
	s.AddRecorder.Cancel()
	s.AddScope = scope
	s.clearAddConfirmation()
	s.AddError = ""
}

func conflictRejectedText(c *ui.Context, target string) string {
	return i18n.Text(c, "keybindingsConflictRejected", map[string]any{"target": target})
}

// ModifiedCount returns the number of custom or modified bindings in items.
func ModifiedCount(items []Item) int {
	n := 0
	for i := range items {
		if items[i].IsModified() {
			n++
		}
	}
	return n
}

var compactQueryReplacer = strings.NewReplacer(" ", "", "+", "")

func normalizeQuery(query string) (string, string) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return "", ""
	}
	return q, compactQueryReplacer.Replace(q)
}

func matchesCandidate(candidate, q, compactQ string) bool {
	if candidate == "" {
		return false
	}
	low := strings.ToLower(candidate)
	if strings.Contains(low, q) {
		return true
	}
	return compactQ != "" && strings.Contains(compactQueryReplacer.Replace(low), compactQ)
}

func matchesQueryNormalized(item Item, groupTitle string, groupSearchTerms []string, platform shortcut.Platform, q, compactQ string) bool {
	if q == "" {
		return true
	}
	if matchesCandidate(item.ID, q, compactQ) ||
		matchesCandidate(item.Scope, q, compactQ) ||
		matchesCandidate(item.Title, q, compactQ) ||
		matchesCandidate(groupTitle, q, compactQ) {
		return true
	}
	for _, term := range item.SearchTerms {
		if matchesCandidate(term, q, compactQ) {
			return true
		}
	}
	for _, term := range groupSearchTerms {
		if matchesCandidate(term, q, compactQ) {
			return true
		}
	}
	if !item.Chord.IsZero() {
		if matchesCandidate(item.Chord.String(), q, compactQ) ||
			matchesCandidate(item.Chord.Format(platform), q, compactQ) ||
			matchesCandidate(item.Chord.Format(shortcut.PlatformStandard), q, compactQ) ||
			matchesCandidate(item.Chord.Format(shortcut.PlatformMac), q, compactQ) ||
			matchesCandidate(item.Chord.Spoken(platform), q, compactQ) {
			return true
		}
	}
	return false
}

// MatchesQuery reports whether item matches query across its ID, scope, title,
// group title, extra search terms, and formatted or spoken shortcut chords.
func MatchesQuery(item Item, groupTitle string, groupSearchTerms []string, platform shortcut.Platform, query string) bool {
	q, compactQ := normalizeQuery(query)
	return matchesQueryNormalized(item, groupTitle, groupSearchTerms, platform, q, compactQ)
}

// FindConflicts returns every item in items whose ID differs from excludeID
// (or every item when excludeID is empty), whose non-zero Chord equals chord,
// and whose Scope overlaps scope under scopesOverlap (defaulting to
// shortcut.ScopesCollide when nil).
func FindConflicts(items []Item, excludeID, scope string, chord shortcut.Chord, scopesOverlap func(a, b string) bool) []Item {
	if chord.IsZero() {
		return nil
	}
	if scopesOverlap == nil {
		scopesOverlap = shortcut.ScopesCollide
	}
	var out []Item
	for i := range items {
		it := items[i]
		if (excludeID == "" || it.ID != excludeID) && !it.Chord.IsZero() && it.Chord.Equal(chord) && scopesOverlap(scope, it.Scope) {
			out = append(out, it)
		}
	}
	return out
}

func normalizeWhenJSON(scope string) string {
	s := strings.TrimSpace(scope)
	if s == "" || s == "*" || strings.EqualFold(s, "Always") || strings.EqualFold(s, "global") {
		return ""
	}
	return s
}

// FormatOverridesJSON formats modified and custom items as an indented JSON array
// of JSONEntry unbind and bind records.
func FormatOverridesJSON(items []Item) string {
	entries := make([]JSONEntry, 0, 8)
	for i := range items {
		it := items[i]
		if !it.IsModified() {
			continue
		}
		if !it.Custom && !it.Default.IsZero() {
			entries = append(entries, JSONEntry{
				Command: it.ID,
				Key:     "-" + strings.ToLower(it.Default.String()),
				When:    normalizeWhenJSON(it.DefaultScope),
			})
		}
		if !it.Chord.IsZero() {
			entries = append(entries, JSONEntry{
				Command: it.ID,
				Key:     strings.ToLower(it.Chord.String()),
				When:    normalizeWhenJSON(it.Scope),
			})
		}
	}
	buf, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return "[]"
	}
	return string(buf)
}
