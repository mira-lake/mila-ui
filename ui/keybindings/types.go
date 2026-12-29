package keybindings

import (
	"strings"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/keybindingscore"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/prop"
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

var swapCtrlSuper = shortcut.PrimaryModifier(shortcut.PlatformMac) == ui.Ctrl

func toCoreKey(key ui.Key) shortcutcore.Key {
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		return shortcutcore.KeyA + shortcutcore.Key(key-ui.KeyA)
	case key >= ui.Key0 && key <= ui.Key9:
		return shortcutcore.Key0 + shortcutcore.Key(key-ui.Key0)
	case key >= ui.KeyF1 && key <= ui.KeyF12:
		return shortcutcore.KeyF1 + shortcutcore.Key(key-ui.KeyF1)
	}
	switch key {
	case ui.KeyEnter:
		return shortcutcore.KeyEnter
	case ui.KeyEscape:
		return shortcutcore.KeyEscape
	case ui.KeyBackspace:
		return shortcutcore.KeyBackspace
	case ui.KeyTab:
		return shortcutcore.KeyTab
	case ui.KeySpace:
		return shortcutcore.KeySpace
	case ui.KeyDelete:
		return shortcutcore.KeyDelete
	case ui.KeyInsert:
		return shortcutcore.KeyInsert
	case ui.KeyHome:
		return shortcutcore.KeyHome
	case ui.KeyEnd:
		return shortcutcore.KeyEnd
	case ui.KeyPageUp:
		return shortcutcore.KeyPageUp
	case ui.KeyPageDown:
		return shortcutcore.KeyPageDown
	case ui.KeyLeft:
		return shortcutcore.KeyLeft
	case ui.KeyRight:
		return shortcutcore.KeyRight
	case ui.KeyUp:
		return shortcutcore.KeyUp
	case ui.KeyDown:
		return shortcutcore.KeyDown
	case ui.KeyMinus:
		return shortcutcore.KeyMinus
	case ui.KeyEqual:
		return shortcutcore.KeyEqual
	case ui.KeyComma:
		return shortcutcore.KeyComma
	case ui.KeyPeriod:
		return shortcutcore.KeyPeriod
	case ui.KeySlash:
		return shortcutcore.KeySlash
	case ui.KeySemicolon:
		return shortcutcore.KeySemicolon
	case ui.KeyQuote:
		return shortcutcore.KeyQuote
	case ui.KeyBracketLeft:
		return shortcutcore.KeyBracketLeft
	case ui.KeyBracketRight:
		return shortcutcore.KeyBracketRight
	case ui.KeyBackslash:
		return shortcutcore.KeyBackslash
	case ui.KeyBackquote:
		return shortcutcore.KeyBackquote
	case ui.KeyContextMenu:
		return shortcutcore.KeyContextMenu
	case ui.KeyBack:
		return shortcutcore.KeyBack
	case ui.KeyForward:
		return shortcutcore.KeyForward
	default:
		return shortcutcore.KeyUnknown
	}
}

func toCoreChord(c shortcut.Chord) shortcutcore.Chord {
	key := toCoreKey(c.Key)
	if key == shortcutcore.KeyUnknown {
		return shortcutcore.Chord{}
	}
	var mods shortcutcore.Modifiers
	if c.Modifiers&ui.Shift != 0 {
		mods |= shortcutcore.ModShift
	}
	if c.Modifiers&ui.Ctrl != 0 {
		if swapCtrlSuper {
			mods |= shortcutcore.ModSuper
		} else {
			mods |= shortcutcore.ModCtrl
		}
	}
	if c.Modifiers&ui.Alt != 0 {
		mods |= shortcutcore.ModAlt
	}
	if c.Modifiers&ui.Super != 0 {
		if swapCtrlSuper {
			mods |= shortcutcore.ModCtrl
		} else {
			mods |= shortcutcore.ModSuper
		}
	}
	return shortcutcore.NewChord(mods, key)
}

// IsModified reports whether the binding is custom or differs from its default chord or scope.
func (it Item) IsModified() bool {
	return it.Custom || !it.Chord.Equal(it.Default) || it.Scope != it.DefaultScope
}

// Data supplies the caller-owned groups, scope choices, and binding rows rendered by Panel.
type Data struct {
	// Groups lists the ordered sections used to group binding rows.
	Groups []Group
	// Scopes lists selectable "When" context expressions; when empty, rows display a static scope badge.
	Scopes []ScopeOption
	// Items lists the caller-owned keybinding rows displayed in the panel.
	Items []Item
}

// AddRequest carries validated draft fields submitted from the Add keybinding dialog.
type AddRequest struct {
	// Title is the trimmed non-empty command title entered by the user.
	Title string
	// Group is the target Group.ID; explicit values are preserved even when Data.Groups is empty, while an empty draft falls back to Data.Groups[0].ID (or empty).
	Group string
	// Scope is the selected expression, including an explicitly selected empty
	// scope. An unselected draft uses the first available scope.
	Scope string
	// Chord is the recorded shortcut chord, or the zero Chord when left unassigned.
	Chord shortcut.Chord
	// ConfirmedConflict is true when the user explicitly accepted the conflict
	// for the submitted (Scope, Chord) pair and every current conflict was covered.
	ConfirmedConflict bool
}

// JSONEntry represents a single override or unbind record in exported keybindings JSON.
type JSONEntry struct {
	// Command is the binding identifier (Item.ID).
	Command string `json:"command"`
	// Key is the formatted shortcut string, prefixed with "-" for an explicit unbind.
	Key string `json:"key"`
	// When is the optional scope expression; omitted in JSON when empty.
	When string `json:"when,omitempty"`
}

// Options configures Panel presentation, conflict policy, and host callbacks.
// Its zero value renders a standard desktop-adaptive panel using built-in
// localized strings and default conflict checks.
//
// Chain .Disabled(...) on the returned ui.Element (or an ancestor) to disable
// the panel; reduced motion follows theme.WithReducedMotion or system settings.
type Options struct {
	// Heading overrides the localized page heading ("Keybindings").
	Heading prop.Text
	// Platform controls keycap formatting and spoken announcements.
	Platform shortcut.Platform
	// MaxListHeight caps the scrollable group list height in DIP.
	// Zero defaults to 520; negative values disable the height cap.
	MaxListHeight float32
	// NarrowWidth overrides the effective width used for the narrow (< 560 DIP)
	// two-row layout threshold when positive. When zero, Panel uses its own
	// measured width or the window width.
	NarrowWidth float32
	// ReplaceOnConflict labels confirmed conflicts as transfers. The host
	// must clear overlapping entries on confirmation. Otherwise the panel
	// describes the shortcut as shared.
	ReplaceOnConflict bool
	// HideAddButton hides the "+ Add keybinding" toolbar button even when OnAdd is set.
	HideAddButton bool
	// HideJSONButton hides the "{}" JSON overrides toolbar button.
	HideJSONButton bool
	// FormatJSON customizes the JSON text shown in the overrides modal.
	// Defaults to FormatOverridesJSON when nil.
	FormatJSON func([]Item) string
	// ScopesOverlap reports whether two "When" scope expressions can both be active
	// simultaneously. Defaults to shortcut.ScopesCollide when nil.
	ScopesOverlap func(a, b string) bool
	// OnChordChange runs when a row chord is recorded, confirmed over a conflict,
	// cleared, or reset. When nil, recorders, clear actions and row resets are
	// read-only. On reset, detail.Scope is the target scope. A confirmed
	// conflict that still applies triggers ChangeUseAnyway even when the
	// chord is already the default.
	// The panel displays edits until the next Data snapshot. Republish
	// current data on rejection to restore the previous chord and scope.
	OnChordChange func(id string, detail shortcut.ChangeDetail)
	// OnScopeChange runs for scope edits that introduce no new overlap.
	// Republish current data on rejection to restore the previous scope.
	// A row reset sends a changed scope first and rechecks conflicts after
	// the callback. A new conflict requires confirmation. OnChordChange runs
	// if the chord changes or a confirmed conflict still applies. The old
	// chord may briefly overlap another binding. Resolve conflicts only in
	// OnChordChange, never by clearing bindings here. Both edits may be
	// published together. When nil, a reset restores only the chord in the
	// current scope and row scope selectors are disabled.
	OnScopeChange func(id, scope string)
	// OnConflict runs when a scope edit is rejected due to overlap.
	OnConflict func(itemID string, conflict Item)
	// OnAdd runs when the user submits a valid custom binding from the Add dialog.
	// Returning a non-nil error displays err.Error() inline and keeps the dialog open.
	// When nil, the toolbar Add button is hidden, dialog Save is disabled, and SubmitAdd returns false.
	OnAdd func(req AddRequest) error
	// OnResetAll runs when the user clicks "Reset modified" in the header or JSON dialog.
	OnResetAll func()
}

type rowSlotKey = keybindingscore.RowSlotKey

type rowRecorder struct {
	state    shortcut.RecorderState
	chordSig *ui.Signal[shortcut.Chord]
}

// State retains transient search, scroll, dialog, and per-row shortcut recorder state
// for one keybindings Panel in one window. Keep it at a stable address; its zero value
// is ready to use and safe outside an active window. Call Reset to cancel active
// recorders and discard dialog drafts and transient caches.
type State struct {
	// AddRecorder holds transient capture and conflict state for the Add dialog recorder.
	AddRecorder shortcut.RecorderState

	query              *ui.Signal[string]
	addOpen            *ui.Signal[bool]
	addGeneration      uint64
	submittingAdd      bool
	addTitle           *ui.Signal[string]
	addGroup           *ui.Signal[string]
	addScope           *ui.Signal[string]
	implicitScope      bool
	errorKey           string
	errorTarget        string
	errorText          string
	addChord           *ui.Signal[shortcut.Chord]
	addError           *ui.Signal[string]
	addConflictBlocked *ui.Signal[bool]
	jsonOpen           *ui.Signal[bool]

	scroll     *ui.ScrollState
	addScroll  *ui.ScrollState
	jsonScroll *ui.ScrollState

	recorders       map[rowSlotKey]*rowRecorder
	searchEl        ui.Element
	jsonCloseEl     ui.Element
	boundCtx        weak.Pointer[ui.Context]
	mountGen        uint64
	releaseOnDetach bool
	addConfirmation keybindingscore.AddConfirmation
	grouped         keybindingscore.GroupIndex
}

// NewState allocates an initialized keybindings State ready to share across views.
func NewState() *State {
	st := &State{}
	st.ensureSignals()
	return st
}

func (s *State) ensureSignals() {
	if s.query == nil {
		s.query = ui.NewSignal("")
	}
	if s.addOpen == nil {
		s.addOpen = ui.NewSignal(false)
	}
	if s.addTitle == nil {
		s.addTitle = ui.NewSignal("")
	}
	if s.addGroup == nil {
		s.addGroup = ui.NewSignal("")
	}
	if s.addScope == nil {
		// An explicit write of "" selects global even when the raw default
		// is already empty. Include that distinction in signal equality.
		s.implicitScope = true
		s.addScope = ui.NewSignalFunc("", func(a, b string) bool {
			if a == "" && s.implicitScope {
				s.implicitScope = false
				return false
			}
			return a == b
		})
	}
	if s.addChord == nil {
		s.addChord = ui.NewSignal(shortcut.Chord{})
	}
	if s.addError == nil {
		s.addError = ui.NewSignal("")
	}
	if s.addConflictBlocked == nil {
		s.addConflictBlocked = ui.NewSignal(false)
	}
	if s.jsonOpen == nil {
		s.jsonOpen = ui.NewSignal(false)
	}
}

// QuerySignal returns the reactive search query signal, initializing it lazily.
func (s *State) QuerySignal() *ui.Signal[string] {
	if s == nil {
		return nil
	}
	s.ensureSignals()
	return s.query
}

// Query returns the current search query reactively.
func (s *State) Query() string {
	if s == nil {
		return ""
	}
	return s.QuerySignal().Get()
}

// SetQuery updates the current search query.
func (s *State) SetQuery(q string) {
	if s == nil {
		return
	}
	s.QuerySignal().Set(q)
}

// AddOpenSignal returns the reactive signal controlling Add dialog visibility.
func (s *State) AddOpenSignal() *ui.Signal[bool] {
	if s == nil {
		return nil
	}
	s.ensureSignals()
	return s.addOpen
}

// AddOpen reports whether the Add keybinding dialog is currently open.
func (s *State) AddOpen() bool {
	if s == nil {
		return false
	}
	return s.AddOpenSignal().Get()
}

// SetAddOpen sets whether the Add keybinding dialog is open.
func (s *State) SetAddOpen(open bool) {
	if s == nil {
		return
	}
	s.AddOpenSignal().Set(open)
}

// AddTitleSignal returns the reactive Add dialog command title signal.
func (s *State) AddTitleSignal() *ui.Signal[string] {
	if s == nil {
		return nil
	}
	s.ensureSignals()
	return s.addTitle
}

// AddTitle returns the current Add dialog command title reactively.
func (s *State) AddTitle() string {
	if s == nil {
		return ""
	}
	return s.AddTitleSignal().Get()
}

// SetAddTitle updates the Add dialog command title.
func (s *State) SetAddTitle(title string) {
	if s == nil {
		return
	}
	s.AddTitleSignal().Set(title)
}

// AddGroupSignal returns the reactive Add dialog group ID signal.
func (s *State) AddGroupSignal() *ui.Signal[string] {
	if s == nil {
		return nil
	}
	s.ensureSignals()
	return s.addGroup
}

// AddGroup returns the current Add dialog group ID reactively.
func (s *State) AddGroup() string {
	if s == nil {
		return ""
	}
	return s.AddGroupSignal().Get()
}

// SetAddGroup updates the Add dialog group ID.
func (s *State) SetAddGroup(group string) {
	if s == nil {
		return
	}
	s.AddGroupSignal().Set(group)
}

// AddScopeSignal returns the reactive Add dialog scope ID signal.
// Writing "" explicitly selects global scope and ends the default fallback.
func (s *State) AddScopeSignal() *ui.Signal[string] {
	if s == nil {
		return nil
	}
	s.ensureSignals()
	return s.addScope
}

// AddScope returns the current Add dialog scope ID reactively.
func (s *State) AddScope() string {
	if s == nil {
		return ""
	}
	return s.AddScopeSignal().Get()
}

// SetAddScope selects an expression, including the empty global scope.
func (s *State) SetAddScope(scope string) {
	if s == nil {
		return
	}
	s.AddScopeSignal().Set(scope)
}

// AddChordSignal returns the reactive Add dialog shortcut chord signal.
func (s *State) AddChordSignal() *ui.Signal[shortcut.Chord] {
	if s == nil {
		return nil
	}
	s.ensureSignals()
	return s.addChord
}

// AddChord returns the current Add dialog shortcut chord reactively.
func (s *State) AddChord() shortcut.Chord {
	if s == nil {
		return shortcut.Chord{}
	}
	return s.AddChordSignal().Get()
}

// SetAddChord updates the Add dialog shortcut chord.
func (s *State) SetAddChord(chord shortcut.Chord) {
	if s == nil {
		return
	}
	s.AddChordSignal().Set(chord)
}

// AddErrorSignal returns the reactive Add dialog inline validation error signal.
func (s *State) AddErrorSignal() *ui.Signal[string] {
	if s == nil {
		return nil
	}
	s.ensureSignals()
	return s.addError
}

// AddError returns the current Add dialog validation error text reactively.
func (s *State) AddError() string {
	if s == nil {
		return ""
	}
	return s.AddErrorSignal().Get()
}

// SetAddError sets the Add dialog validation error text.
func (s *State) SetAddError(msg string) {
	if s == nil {
		return
	}
	s.errorKey, s.errorTarget, s.errorText = "", "", ""
	s.AddErrorSignal().Set(msg)
}

func (s *State) setValidation(locale, key, target string) {
	s.errorKey, s.errorTarget = key, target
	s.localizeValidation(locale)
}

func (s *State) localizeValidation(locale string) {
	if s.errorKey == "" {
		return
	}
	s.errorText = i18n.TextFor(locale, s.errorKey, map[string]any{"target": s.errorTarget})
	s.addError.Set(s.errorText)
}

func (s *State) addConflictBlockedSignal() *ui.Signal[bool] {
	s.ensureSignals()
	return s.addConflictBlocked
}

// JSONOpenSignal returns the reactive signal controlling JSON overrides dialog visibility.
func (s *State) JSONOpenSignal() *ui.Signal[bool] {
	if s == nil {
		return nil
	}
	s.ensureSignals()
	return s.jsonOpen
}

// JSONOpen reports whether the JSON overrides dialog is currently open.
func (s *State) JSONOpen() bool {
	if s == nil {
		return false
	}
	return s.JSONOpenSignal().Get()
}

// SetJSONOpen sets whether the JSON overrides dialog is open.
func (s *State) SetJSONOpen(open bool) {
	if s == nil {
		return
	}
	s.JSONOpenSignal().Set(open)
}

// Scroll returns the main keybindings list ScrollState, creating it lazily.
func (s *State) Scroll() *ui.ScrollState {
	if s == nil {
		return nil
	}
	if s.scroll == nil {
		s.scroll = ui.NewScrollState()
	}
	return s.scroll
}

// AddScroll returns the Add keybinding dialog ScrollState, creating it lazily.
func (s *State) AddScroll() *ui.ScrollState {
	if s == nil {
		return nil
	}
	if s.addScroll == nil {
		s.addScroll = ui.NewScrollState()
	}
	return s.addScroll
}

// JSONScroll returns the JSON overrides dialog ScrollState, creating it lazily.
func (s *State) JSONScroll() *ui.ScrollState {
	if s == nil {
		return nil
	}
	if s.jsonScroll == nil {
		s.jsonScroll = ui.NewScrollState()
	}
	return s.jsonScroll
}

func (s *State) rowRecorder(key rowSlotKey) *rowRecorder {
	if s.recorders == nil {
		s.recorders = make(map[rowSlotKey]*rowRecorder)
	}
	rec := s.recorders[key]
	if rec == nil {
		rec = &rowRecorder{
			chordSig: ui.NewSignal(shortcut.Chord{}),
		}
		s.recorders[key] = rec
	}
	return rec
}

func resolveRowSlots(items []Item) ([]rowSlotKey, []bool) {
	return keybindingscore.ResolveRowSlots(len(items), func(i int) string { return items[i].ID })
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
			rec.state.Reset()
			delete(s.recorders, k)
		}
	}
}

func (s *State) clearAddConfirmation() {
	s.addConfirmation.Clear()
}

func effectiveAddGroup(raw string, groups []Group) string {
	first := ""
	if len(groups) > 0 {
		first = groups[0].ID
	}
	return keybindingscore.EffectiveDefault(raw, first)
}

func effectiveAddScope(raw string, scopes []ScopeOption) string {
	first := ""
	if len(scopes) > 0 {
		first = scopes[0].ID
	}
	return keybindingscore.EffectiveDefault(raw, first)
}

func (s *State) initAddScope(scope string) {
	if scope == "" {
		if s.implicitScope {
			return
		}
		// Publish the fallback together with the raw reset. An unchanged
		// empty ID only needs a notification when leaving explicit global.
		s.implicitScope = true
		if s.addScope.Peek() == "" {
			s.addScope.Notify()
			return
		}
	}
	s.addScope.Set(scope)
}

func (s *State) draftScope(scopes []ScopeOption) string {
	raw := s.AddScope()
	if !s.implicitScope {
		return raw
	}
	return effectiveAddScope(raw, scopes)
}

func conflictIdentities(items []Item) []keybindingscore.ConflictIdentity {
	if len(items) == 0 {
		return nil
	}
	out := make([]keybindingscore.ConflictIdentity, len(items))
	for i, it := range items {
		out[i] = keybindingscore.ConflictIdentity{ID: it.ID, Scope: it.Scope}
	}
	return out
}

// Recorder returns the retained shortcut.RecorderState for the binding id,
// allocating it on first access. Returns nil if s is nil or id is empty.
func (s *State) Recorder(id string) *shortcut.RecorderState {
	if s == nil || id == "" {
		return nil
	}
	return &s.rowRecorder(rowSlotKey{ID: id, FallbackIdx: -1}).state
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

// Reset cancels capture, closes dialogs and clears the add draft and caches.
// Mounted rows keep their recorder identities until detached. Search and
// scroll positions are retained. Reset is safe on a nil receiver.
func (s *State) Reset() {
	if s == nil {
		return
	}
	s.addGeneration++
	s.CancelAll()
	s.clearAddConfirmation()
	s.grouped.Clear()
	if s.addOpen != nil {
		s.addOpen.Set(false)
		s.jsonOpen.Set(false)
		s.addTitle.Set("")
		s.addGroup.Set("")
		s.initAddScope("")
		s.addChord.Set(shortcut.Chord{})
		s.addConflictBlocked.Set(false)
		s.SetAddError("")
	}
	if s.boundCtx.Value() != nil {
		// The caller's cleanup can run before the panel's own cleanup.
		// Keep mounted recorders connected until this mount retires.
		s.releaseOnDetach = true
		return
	}
	s.releaseRecorders()
	s.searchEl = ui.Element{}
	s.jsonCloseEl = ui.Element{}
}

func (s *State) releaseRecorders() {
	s.releaseOnDetach = false
	s.AddRecorder.Reset()
	for _, rec := range s.recorders {
		rec.state.Reset()
	}
	s.recorders = nil
}

// OpenAddDialog resets the custom keybinding draft and opens the Add keybinding dialog.
// An empty defaultScope leaves the scope unset, falling back to the first
// Data.Scopes entry until SetAddScope or AddScopeSignal sets a scope.
func (s *State) OpenAddDialog(defaultGroup, defaultScope string) {
	if s == nil {
		return
	}
	s.ensureSignals()
	s.addGeneration++
	s.AddRecorder.Cancel()
	s.AddRecorder.DismissNotice()
	s.addTitle.Set("")
	s.addGroup.Set(defaultGroup)
	s.initAddScope(defaultScope)
	s.addChord.Set(shortcut.Chord{})
	s.clearAddConfirmation()
	s.addConflictBlocked.Set(false)
	s.SetAddError("")
	s.AddScroll().ScrollTo(0, 0)
	s.addOpen.Set(true)
}

// OpenJSONDialog resets the JSON dialog scroll position and opens the JSON overrides dialog.
func (s *State) OpenJSONDialog() {
	if s == nil {
		return
	}
	s.ensureSignals()
	s.JSONScroll().ScrollTo(0, 0)
	s.jsonOpen.Set(true)
}

type addDraft struct {
	generation          uint64
	open                bool
	title, group, scope string
	chord               shortcut.Chord
}

func (s *State) draft(data Data) addDraft {
	return addDraft{
		generation: s.addGeneration,
		open:       s.addOpen.Peek(),
		title:      s.addTitle.Peek(),
		group:      effectiveAddGroup(s.addGroup.Peek(), data.Groups),
		scope:      s.draftScope(data.Scopes),
		chord:      s.addChord.Peek(),
	}
}

// SubmitAdd validates the Add keybinding dialog draft and invokes o.OnAdd on success.
// It returns true if OnAdd accepted the binding. The dialog closes unless OnAdd
// replaced or edited the draft. A nil state, nil callback or reentrant submission
// returns false. Safe to call outside an active window.
func (s *State) SubmitAdd(data Data, o Options) bool {
	if s == nil {
		return false
	}
	return s.submitAddIn(s.boundCtx.Value(), data, o)
}

func (s *State) submitAddIn(c *ui.Context, data Data, o Options) bool {
	if s == nil || o.OnAdd == nil || s.submittingAdd {
		return false
	}
	s.ensureSignals()
	locale := i18n.ResolveLocaleIn(c)
	draft := s.draft(data)
	title := strings.TrimSpace(draft.title)
	if title == "" {
		s.setValidation(locale, "keybindingsAddErrorTitleRequired", "")
		return false
	}
	if s.AddRecorder.HasConflict() {
		s.addConflictBlocked.Set(true)
		return false
	}
	scope, chord := draft.scope, draft.chord
	currentConflicts := FindConflicts(data.Items, "", scope, chord, o.ScopesOverlap)
	confirmed := false
	if len(currentConflicts) > 0 {
		covered, uncoveredIdx := s.addConfirmation.Covers(scope, toCoreChord(chord), conflictIdentities(currentConflicts))
		if !covered {
			s.clearAddConfirmation()
			s.setValidation(locale, "keybindingsConflictRejected", currentConflicts[uncoveredIdx].Title)
			return false
		}
		confirmed = true
	}
	s.submittingAdd = true
	defer func() { s.submittingAdd = false }()
	err := o.OnAdd(AddRequest{
		Title:             title,
		Group:             draft.group,
		Scope:             scope,
		Chord:             chord,
		ConfirmedConflict: confirmed,
	})
	// The host may already have opened a new draft in the callback.
	if s.draft(data) != draft {
		return err == nil
	}
	if err != nil {
		s.SetAddError(err.Error())
		return false
	}
	s.AddRecorder.Cancel()
	s.AddRecorder.DismissNotice()
	s.clearAddConfirmation()
	s.addConflictBlocked.Set(false)
	s.addOpen.Set(false)
	s.SetAddError("")
	s.query.Set("")
	return true
}

func (s *State) changeAddScopeIn(c *ui.Context, data Data, o Options, scope string) bool {
	s.ensureSignals()
	locale := i18n.ResolveLocaleIn(c)

	if conflicts := FindConflicts(data.Items, "", scope, s.addChord.Peek(), o.ScopesOverlap); len(conflicts) > 0 {
		s.setValidation(locale, "keybindingsConflictRejected", conflicts[0].Title)
		return false
	}
	s.AddRecorder.Cancel()
	s.SetAddScope(scope)
	s.clearAddConfirmation()
	s.SetAddError("")
	return true
}

// ModifiedCount returns the number of custom or modified bindings in items.
func ModifiedCount(items []Item) int {
	return keybindingscore.ModifiedCountFunc(len(items), func(i int) bool { return items[i].IsModified() })
}

func matchesChordQuery(chord shortcut.Chord, platform shortcut.Platform, q, compactQ string) bool {
	if chord.IsZero() {
		return false
	}
	if keybindingscore.MatchesCandidate(chord.String(), q, compactQ) ||

		keybindingscore.MatchesCandidate(chord.Format(shortcut.PlatformStandard), q, compactQ) ||
		keybindingscore.MatchesCandidate(chord.Format(shortcut.PlatformMac), q, compactQ) ||
		keybindingscore.MatchesCandidate(chord.Spoken(platform), q, compactQ) {
		return true
	}
	return false
}

func matchesQueryNormalized(item Item, groupTitle string, groupSearchTerms []string, platform shortcut.Platform, q, compactQ string) bool {
	if q == "" {
		return true
	}
	if keybindingscore.MatchesQueryNormalized(
		item.ID, item.Scope, item.Title, groupTitle,
		item.SearchTerms, groupSearchTerms,
		nil,
		q, compactQ,
	) {
		return true
	}
	return matchesChordQuery(item.Chord, platform, q, compactQ)
}

// MatchesQuery reports whether item matches query across its ID, scope, title,
// group title, extra search terms, and formatted or spoken shortcut chords.
func MatchesQuery(item Item, groupTitle string, groupSearchTerms []string, platform shortcut.Platform, query string) bool {
	q, compactQ := keybindingscore.NormalizeQuery(query)
	return matchesQueryNormalized(item, groupTitle, groupSearchTerms, platform, q, compactQ)
}

// FindConflicts returns every item in items whose ID differs from excludeID
// (or every item when excludeID is empty), whose non-zero Chord equals chord,
// and whose Scope overlaps scope under scopesOverlap (defaulting to
// shortcut.ScopesCollide when nil).
func FindConflicts(items []Item, excludeID, scope string, chord shortcut.Chord, scopesOverlap func(a, b string) bool) []Item {
	indices := keybindingscore.FindConflictIndices(len(items), excludeID, scope, toCoreChord(chord), scopesOverlap, func(i int) (string, string, shortcutcore.Chord) {
		it := items[i]
		return it.ID, it.Scope, toCoreChord(it.Chord)
	})
	if len(indices) == 0 {
		return nil
	}
	out := make([]Item, len(indices))
	for i, idx := range indices {
		out[i] = items[idx]
	}
	return out
}

// FormatOverridesJSON formats modified and custom items as an indented JSON array
// of JSONEntry unbind and bind records.
func FormatOverridesJSON(items []Item) string {
	return keybindingscore.FormatOverridesJSONFunc(len(items), func(i int) (string, bool, shortcutcore.Chord, shortcutcore.Chord, string, string) {
		it := items[i]
		return it.ID, it.Custom, toCoreChord(it.Default), toCoreChord(it.Chord), it.DefaultScope, it.Scope
	})
}
