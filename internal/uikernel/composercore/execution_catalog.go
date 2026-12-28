package composercore

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// ExecutionProviderFavorites is the reserved provider rail ID representing the
// cross-provider Favorites view.
const ExecutionProviderFavorites = "__favorites__"

// ExecutionProviderView is a lightweight, UI-free projection of one execution
// provider entry supplied via index callbacks without copying host slices.
type ExecutionProviderView struct {
	ID       string
	Label    string
	Badge    string
	Disabled bool
}

// ExecutionModelView is a lightweight, UI-free projection of one execution
// model entry supplied via index callbacks without copying host slices.
type ExecutionModelView struct {
	ID         string
	Label      string
	ShortLabel string
	Provider   string
	ProviderID string
	Meta       string
	Favorite   bool
	Disabled   bool
}

// ExecutionScopeInput carries caller state and options used to resolve the
// active execution provider scope.
type ExecutionScopeInput struct {
	ExplicitProviderID string
	ActiveProviderID   string
	ModelID            string
	Query              string
	HasToggleFavorite  bool
}

// ExecutionScope describes the active provider channel, trimmed search query,
// and whether the cross-provider Favorites view is available.
type ExecutionScope struct {
	ProviderID    string
	Query         string
	ShowFavorites bool
}

// Favorites reports whether the active scope displays the cross-provider
// Favorites view without an active search query.
func (s ExecutionScope) Favorites() bool {
	return s.Query == "" && s.ProviderID == ExecutionProviderFavorites
}

// CrossProvider reports whether displayed rows can originate from multiple
// providers (either via global search or the Favorites view).
func (s ExecutionScope) CrossProvider() bool {
	return s.Query != "" || s.Favorites()
}

// StepProvider steps cyclically by delta across enabled providers (including
// Favorites when s.ShowFavorites is true) without allocating a temporary slice.
// It returns "" when fewer than two enabled targets exist or delta is zero.
func (s ExecutionScope) StepProvider(providerCount int, providerAt func(int) ExecutionProviderView, from string, delta int) string {
	if delta == 0 || (providerCount <= 0 && !s.ShowFavorites) {
		return ""
	}
	if providerCount > 0 && providerAt == nil {
		return ""
	}
	total := 0
	current := -1
	if s.ShowFavorites {
		if from == ExecutionProviderFavorites {
			current = 0
		}
		total = 1
	}
	for i := range providerCount {
		p := providerAt(i)
		if p.Disabled {
			continue
		}
		if current < 0 && from != "" && p.ID == from {
			current = total
		}
		total++
	}
	if total < 2 {
		return ""
	}
	if current < 0 {
		current = 0
	}
	target := cyclicIndex(current, delta, total)
	idx := 0
	if s.ShowFavorites {
		if target == 0 {
			return ExecutionProviderFavorites
		}
		idx = 1
	}
	for i := range providerCount {
		p := providerAt(i)
		if p.Disabled {
			continue
		}
		if idx == target {
			return p.ID
		}
		idx++
	}
	return ""
}

// ResolveExecutionScope resolves whether Favorites is shown, the active
// provider ID, and the trimmed query without copying host slices.
func ResolveExecutionScope(
	providerCount int,
	providerAt func(int) ExecutionProviderView,
	modelCount int,
	modelAt func(int) ExecutionModelView,
	in ExecutionScopeInput,
) ExecutionScope {
	favorites := providerCount > 0 && (in.HasToggleFavorite || AnyExecutionModelFavorite(modelCount, modelAt))
	id := ResolveActiveExecutionProvider(
		providerCount, providerAt,
		modelCount, modelAt,
		in.ExplicitProviderID, in.ActiveProviderID, in.ModelID, favorites,
	)
	return ExecutionScope{
		ProviderID:    id,
		Query:         strings.TrimSpace(in.Query),
		ShowFavorites: favorites,
	}
}

// ResolveActiveExecutionProvider selects the active provider rail ID according
// to precedence: explicitProviderID, activeProviderID, active model's provider,
// Favorites (when showFavorites), first enabled provider, then providers[0].
func ResolveActiveExecutionProvider(
	providerCount int,
	providerAt func(int) ExecutionProviderView,
	modelCount int,
	modelAt func(int) ExecutionModelView,
	explicitProviderID, activeProviderID, modelID string,
	showFavorites bool,
) string {
	if providerCount <= 0 || providerAt == nil {
		return ""
	}
	isValid := func(id string) bool {
		if id == "" {
			return false
		}
		if id == ExecutionProviderFavorites && showFavorites {
			return true
		}
		return FindExecutionProvider(providerCount, providerAt, id) >= 0
	}
	if isValid(explicitProviderID) {
		return explicitProviderID
	}
	if isValid(activeProviderID) {
		return activeProviderID
	}
	if idx := FindExecutionModel(modelCount, modelAt, modelID); idx >= 0 {
		if pid := modelAt(idx).ProviderID; isValid(pid) {
			return pid
		}
	}
	if showFavorites {
		return ExecutionProviderFavorites
	}
	for i := range providerCount {
		p := providerAt(i)
		if !p.Disabled {
			return p.ID
		}
	}
	return providerAt(0).ID
}

// FindExecutionProvider returns the index of the provider with non-empty id,
// or -1 when id is empty or no matching provider exists.
func FindExecutionProvider(count int, providerAt func(int) ExecutionProviderView, id string) int {
	if id == "" || count <= 0 || providerAt == nil {
		return -1
	}
	for i := range count {
		if providerAt(i).ID == id {
			return i
		}
	}
	return -1
}

// FindExecutionModel returns the index of the model with non-empty id, or -1
// when id is empty or no matching model exists.
func FindExecutionModel(count int, modelAt func(int) ExecutionModelView, id string) int {
	if id == "" || count <= 0 || modelAt == nil {
		return -1
	}
	for i := range count {
		if modelAt(i).ID == id {
			return i
		}
	}
	return -1
}

// AnyExecutionModelFavorite reports whether any model in [0, count) is starred.
func AnyExecutionModelFavorite(count int, modelAt func(int) ExecutionModelView) bool {
	if count <= 0 || modelAt == nil {
		return false
	}
	for i := range count {
		if modelAt(i).Favorite {
			return true
		}
	}
	return false
}

// ExecutionCatalog incrementally caches case-folded search text, filtered row
// indices, and cross-provider label disambiguation state across UI frames.
type ExecutionCatalog struct {
	search             []executionSearchEntry
	query, foldedQuery string
	rows               ExecutionRows
	providerIDs        []string
	providerIndex      map[string]int
}

// SyncProviders caches a provider ID -> first index lookup table on c,
// rebuilding only when the provider ID sequence changes.
func (c *ExecutionCatalog) SyncProviders(count int, idAt func(int) string) {
	if c == nil {
		return
	}
	if count <= 0 || idAt == nil {
		clear(c.providerIDs[:cap(c.providerIDs)])
		c.providerIDs = c.providerIDs[:0]
		clear(c.providerIndex)
		return
	}
	same := len(c.providerIDs) == count && c.providerIndex != nil
	if same {
		for i := range count {
			if c.providerIDs[i] != idAt(i) {
				same = false
				break
			}
		}
	}
	if same {
		return
	}
	clear(c.providerIDs[:cap(c.providerIDs)])
	c.providerIDs = c.providerIDs[:0]
	if c.providerIndex == nil {
		c.providerIndex = make(map[string]int, count)
	} else {
		clear(c.providerIndex)
	}
	for i := range count {
		id := idAt(i)
		c.providerIDs = append(c.providerIDs, id)
		if id != "" {
			if _, exists := c.providerIndex[id]; !exists {
				c.providerIndex[id] = i
			}
		}
	}
}

// SourceBadge resolves the provider badge or disambiguating label for model in
// O(1) with a synced index. Call SyncProviders before lookup whenever IDs or
// order change. A missing or differently sized index falls back to a scan.
// Labels and badges are read live from providerAt.
func (c *ExecutionCatalog) SourceBadge(
	model ExecutionModelView,
	providerCount int,
	providerAt func(int) ExecutionProviderView,
	disambiguateSource bool,
) string {
	var badge string
	if model.ProviderID != "" && providerCount > 0 && providerAt != nil {
		idx := -1
		if c != nil && c.providerIndex != nil && len(c.providerIDs) == providerCount {
			if found, ok := c.providerIndex[model.ProviderID]; ok && found >= 0 && found < providerCount {
				idx = found
			}
		} else {
			idx = FindExecutionProvider(providerCount, providerAt, model.ProviderID)
		}
		if idx >= 0 {
			p := providerAt(idx)
			badge = strings.TrimSpace(p.Badge)
			if badge == "" && disambiguateSource {
				badge = strings.TrimSpace(p.Label)
			}
		}
	}
	if badge == "" && disambiguateSource {
		badge = strings.TrimSpace(model.Provider)
		if badge == "" {
			badge = strings.TrimSpace(model.ProviderID)
		}
	}
	return badge
}

type executionSearchFields struct {
	label, shortLabel, provider, providerID, meta, id string
}

type executionSearchEntry struct {
	fields executionSearchFields
	text   string
	match  bool
}

func (e *executionSearchEntry) matches(m ExecutionModelView, query string, queryChanged bool) bool {
	fields := executionSearchFields{
		label: m.Label, shortLabel: m.ShortLabel, provider: m.Provider,
		providerID: m.ProviderID, meta: m.Meta, id: m.ID,
	}
	if e.fields != fields || e.text == "" {
		e.fields = fields
		e.text = strings.ToLower(m.Label + " " + m.ShortLabel + " " + m.Provider + " " + m.ProviderID + " " + m.Meta + " " + m.ID)
		queryChanged = true
	}
	if queryChanged {
		e.match = strings.Contains(e.text, query)
	}
	return e.match
}

// ExecutionRows is the projected model list view returned by ExecutionCatalog.Project.
type ExecutionRows struct {
	count   int
	indices []int
	sources []executionRowSource
}

// Count returns the number of visible rows in this projection.
func (rows ExecutionRows) Count() int {
	return rows.count
}

// ModelIndex maps a visible row position to its index in the caller's model slice.
// Without a filter, row positions already address the caller's models directly.
func (rows ExecutionRows) ModelIndex(pos int) int {
	if rows.indices == nil {
		return pos
	}
	return rows.indices[pos]
}

// Ambiguous reports whether the visible row at pos shares its normalized label
// with another visible row from a different provider in cross-provider mode.
func (rows ExecutionRows) Ambiguous(pos int) bool {
	return pos >= 0 && pos < len(rows.sources) && rows.sources[pos].ambiguous
}

type executionRowSource struct {
	label, group, provider string
	ambiguous              bool
}

// resizeSearchCache adjusts per-slot search cache storage as the host edits its
// catalog, clearing retired strings and releasing oversized backing arrays.
func resizeSearchCache(buf []executionSearchEntry, size int) []executionSearchEntry {
	if size < len(buf) {
		if size < cap(buf)/2 {
			out := make([]executionSearchEntry, size)
			copy(out, buf[:size])
			return out
		}
		clear(buf[size:])
		return buf[:size]
	}
	if cap(buf) >= size {
		return buf[:size]
	}
	out := make([]executionSearchEntry, size, max(size, cap(buf)*2))
	copy(out, buf)
	return out
}

func resizeRowSources(buf []executionRowSource, size int) []executionRowSource {
	if size < len(buf) {
		if size < cap(buf)/2 {
			out := make([]executionRowSource, size)
			copy(out, buf[:size])
			return out
		}
		clear(buf[size:])
		return buf[:size]
	}
	if cap(buf) >= size {
		return buf[:size]
	}
	out := make([]executionRowSource, size, max(size, cap(buf)*2))
	copy(out, buf)
	return out
}

// Project filters models according to scope using the index callback modelAt
// without copying the host's model slice, reusing internal cache buffers across frames.
// Use a catalog serially. The rows borrow storage until the next Project call.
func (c *ExecutionCatalog) Project(modelCount int, modelAt func(int) ExecutionModelView, scope ExecutionScope) ExecutionRows {
	if c == nil {
		return ExecutionRows{}
	}
	queryChanged := scope.Query != c.query
	if queryChanged {
		c.query = scope.Query
		c.foldedQuery = strings.ToLower(scope.Query)
	}
	if modelCount <= 0 || modelAt == nil {
		c.search = nil
		c.rows = ExecutionRows{}
		return c.rows
	}
	if scope.Query == "" {
		c.search = nil
	} else {
		c.search = resizeSearchCache(c.search, modelCount)
	}
	if scope.Query == "" && scope.ProviderID == "" {
		c.rows = ExecutionRows{count: modelCount}
		return c.rows
	}

	indices := c.rows.indices[:0]
	if cap(indices)/2 > modelCount {
		indices = nil
	}
	for i := range modelCount {
		m := modelAt(i)
		switch {
		case scope.Query != "":
			if !c.search[i].matches(m, c.foldedQuery, queryChanged) {
				continue
			}
		case scope.Favorites():
			if !m.Favorite {
				continue
			}
		case scope.ProviderID != "" && m.ProviderID != scope.ProviderID:
			continue
		}
		indices = append(indices, i)
	}
	c.rows.count = len(indices)
	c.rows.indices = indices
	c.rows.updateSources(modelAt, scope.CrossProvider())
	return c.rows
}

func (m ExecutionModelView) sourceID() string {
	if id := strings.TrimSpace(m.ProviderID); id != "" {
		return id
	}
	return strings.TrimSpace(m.Provider)
}

// AmbiguousSource checks one selected model without constructing the full
// search index or allocating a lowercased copy of each label.
func (m ExecutionModelView) AmbiguousSource(count int, modelAt func(int) ExecutionModelView) bool {
	label := strings.TrimSpace(m.Label)
	if m.ID == "" || label == "" || modelAt == nil {
		return false
	}
	source := m.sourceID()
	for i := range count {
		other := modelAt(i)
		if other.ID != m.ID && sameExecutionLabel(label, strings.TrimSpace(other.Label)) && other.sourceID() != source {
			return true
		}
	}
	return false
}

// Match the strings.ToLower keys used by updateSources, including labels
// whose lowercase and case-folded forms differ.
func sameExecutionLabel(a, b string) bool {
	for _, r := range a {
		s, size := utf8.DecodeRuneInString(b)
		if size == 0 || r != s && unicode.ToLower(r) != unicode.ToLower(s) {
			return false
		}
		b = b[size:]
	}
	return len(b) == 0
}

// updateSources marks visible rows whose normalized label appears across
// distinct providers in cross-provider mode.
func (rows *ExecutionRows) updateSources(modelAt func(int) ExecutionModelView, crossProvider bool) {
	if !crossProvider || len(rows.indices) < 2 {
		rows.sources = nil
		return
	}
	changed := len(rows.sources) != len(rows.indices)
	rows.sources = resizeRowSources(rows.sources, len(rows.indices))
	for pos, i := range rows.indices {
		m := modelAt(i)
		provider := m.sourceID()
		r := &rows.sources[pos]
		if r.label != m.Label {
			r.label = m.Label
			r.group = strings.ToLower(strings.TrimSpace(m.Label))
			changed = true
		}
		if r.provider != provider {
			r.provider = provider
			changed = true
		}
	}
	if !changed {
		return
	}

	type labelGroup struct {
		firstSource string
		multiple    bool
	}
	groups := make(map[string]labelGroup)
	for i := range rows.sources {
		r := &rows.sources[i]
		if r.group == "" {
			continue
		}
		group, seen := groups[r.group]
		if !seen {
			groups[r.group] = labelGroup{firstSource: r.provider}
		} else if group.firstSource != r.provider && !group.multiple {
			group.multiple = true
			groups[r.group] = group
		}
	}
	for i := range rows.sources {
		rows.sources[i].ambiguous = groups[rows.sources[i].group].multiple
	}
}

// Highlight resolves the active keyboard highlight model ID among enabled
// projected rows: keeping current when still valid (unless queryChanged), else
// preferring preferred, else falling back to the first enabled row.
func (rows ExecutionRows) Highlight(modelAt func(int) ExecutionModelView, current, preferred string, queryChanged bool) string {
	if rows.count <= 0 || modelAt == nil {
		return ""
	}
	if queryChanged {
		current = ""
	}
	first := -1
	for pos := range rows.count {
		i := rows.ModelIndex(pos)
		m := modelAt(i)
		if m.Disabled {
			continue
		}
		if current != "" && m.ID == current {
			return current
		}
		if current == "" && preferred != "" && m.ID == preferred {
			return preferred
		}
		if first < 0 || (preferred != "" && m.ID == preferred) {
			first = i
		}
	}
	if first >= 0 {
		return modelAt(first).ID
	}
	return ""
}

// Step moves the highlight cyclically by delta across enabled projected rows.
// It returns "", false when rows is empty, delta is zero, or every row is disabled.
func (rows ExecutionRows) Step(modelAt func(int) ExecutionModelView, from string, delta int) (string, bool) {
	if rows.count <= 0 || modelAt == nil || delta == 0 {
		return "", false
	}
	current, total := -1, 0
	for pos := range rows.count {
		m := modelAt(rows.ModelIndex(pos))
		if from != "" && m.ID == from {
			current = total
			// A disabled row sits between two enabled rows.
			if m.Disabled && delta > 0 {
				current--
			}
		}
		if !m.Disabled {
			total++
		}
	}
	if total == 0 {
		return "", false
	}
	if current < 0 {
		current = 0
		if delta > 0 {
			current = total - 1
		}
	}
	target := cyclicIndex(current, delta, total)
	for pos := range rows.count {
		m := modelAt(rows.ModelIndex(pos))
		if m.Disabled {
			continue
		}
		if target == 0 {
			return m.ID, true
		}
		target--
	}
	return "", false
}

// cyclicIndex permits current == total for a gap after the final row.
func cyclicIndex(current, delta, total int) int {
	step := delta % total
	if step < 0 {
		step += total
	}
	if current >= total-step {
		return current - (total - step)
	}
	return current + step
}

// FormatExecutionCompactMeta trims redundant " context" or " ctx" suffixes from
// a model metadata string for compact display.
func FormatExecutionCompactMeta(meta string) string {
	s := strings.TrimSpace(meta)
	for _, suffix := range []string{" context", " ctx"} {
		if i := len(s) - len(suffix); i >= 0 && strings.EqualFold(s[i:], suffix) {
			return strings.TrimSpace(s[:i])
		}
	}
	return s
}
