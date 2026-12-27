package diffviewercore

import (
	"strconv"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// IdentityInput holds the fields that determine a turn-changes row's stable
// disambiguated key.
type IdentityInput struct {
	ID           string
	Path         string
	PreviousPath string
	Kind         FileChangeKind
}

const maxRetainedIdentityEntries = 256

// IdentityCache assigns and caches unified, collision-free row keys for both
// UI element identity and turn-changes ExpandedFile storage, reusing
// internal slices and maps across updates while bounding peak retained memory.
// It belongs to one UI owner and must not be copied after first use.
type IdentityCache struct {
	sigs                                 []IdentityInput
	keys                                 []string
	peakEntries                          int
	explicitIDCount, pathOnlyCount, seen map[string]int
	// A first occurrence owns the raw ID, but only a unique ID can
	// keep its disclosure through a rename or an empty snapshot.
	duplicates map[string]bool
	// Only open explicit IDs can survive a temporary empty snapshot.
	absent map[string]bool
}

func resizeRows[T any](rows []T, n int) []T {
	if cap(rows) > maxRetainedIdentityEntries && n <= cap(rows)/4 {
		rows = nil
	}
	if n > cap(rows) {
		return make([]T, n, max(n, cap(rows)+cap(rows)/2))
	}
	if n < len(rows) {
		clear(rows[n:])
	}
	return rows[:n]
}

// Lengths separate arbitrary caller strings, including embedded NULs.
// Reserve raw IDs and paths before assigning any generated occurrence.
func (c *IdentityCache) rowKey(f IdentityInput) string {
	if f.ID != "" && !c.duplicates[f.ID] {
		if c.explicitIDCount[f.ID] > 1 {
			if c.duplicates == nil {
				c.duplicates = make(map[string]bool)
			}
			c.duplicates[f.ID] = true
		}
		return f.ID
	}
	if f.ID == "" && f.Path != "" && c.explicitIDCount[f.Path] == 0 && c.pathOnlyCount[f.Path] == 1 {
		return f.Path
	}
	base := "\x00" + strconv.Itoa(len(f.ID)) + ":" + f.ID + strconv.Itoa(len(f.Path)) + ":" + f.Path + strconv.Itoa(len(f.PreviousPath)) + ":" + f.PreviousPath + strconv.Itoa(int(f.Kind)) + ":"
	if c.seen == nil {
		c.seen = make(map[string]int)
	}
	for i := c.seen[base]; ; i++ {
		key := base + strconv.Itoa(i)
		if c.explicitIDCount[key] == 0 && c.pathOnlyCount[key] == 0 {
			c.seen[base] = i + 1
			return key
		}
	}
}

// takeOpen separates disclosure ownership from this batch's key assignment.
// A unique ID survives a rename. A change to or from a disambiguated key
// needs an exact signature occurring once in both batches.
func (c *IdentityCache) takeOpen(expanded map[string]bool, n int) map[IdentityInput]int {
	if len(expanded) == 0 {
		c.absent = nil
		return nil
	}
	for id := range c.absent {
		if !expanded[id] || n > 0 {
			if c.explicitIDCount[id] != 1 {
				delete(expanded, id)
			}
			delete(c.absent, id)
		}
	}
	var open map[IdentityInput]int
	for i, key := range c.keys {
		if !expanded[key] {
			continue
		}
		f := c.sigs[i]
		if f.ID == "" && f.Path == key && c.explicitIDCount[key] == 0 && c.pathOnlyCount[key] == 1 {
			continue
		}
		if f.ID == key && !c.duplicates[key] {
			if c.explicitIDCount[key] == 1 {
				continue
			}
			if n == 0 {
				if c.absent == nil {
					c.absent = make(map[string]bool)
				}
				c.absent[key] = true
				continue
			}
		}
		delete(expanded, key)
		if n > 0 && (f.ID != "" || f.Path != "") {
			if open == nil {
				open = make(map[IdentityInput]int)
			}
			open[f] = 0
		}
	}
	if open == nil {
		return nil
	}
	for _, f := range c.sigs {
		if _, ok := open[f]; ok {
			open[f]++
		}
	}
	return open
}

// Sync returns read-only keys borrowed until the next Sync. The callback
// must supply a stable snapshot across multiple passes. If supplied, the
// disclosure map is rekeyed in place before the new rows become visible.
func (c *IdentityCache) Sync(n int, at func(int) IdentityInput, disclosures ...map[string]bool) []string {
	if n < 0 || at == nil {
		n = 0
	}
	if n == len(c.sigs) {
		same := true
		for i := range n {
			if c.sigs[i] != at(i) {
				same = false
				break
			}
		}
		if same {
			if n == 0 {
				return nil
			}
			return c.keys
		}
	}
	if c.peakEntries > maxRetainedIdentityEntries && n <= c.peakEntries/4 {
		c.explicitIDCount, c.pathOnlyCount, c.seen = nil, nil, nil
		c.peakEntries = 0
	}
	for i := range n {
		f := at(i)
		if f.ID != "" {
			if c.explicitIDCount == nil {
				c.explicitIDCount = make(map[string]int, n)
			}
			c.explicitIDCount[f.ID]++
		} else if f.Path != "" {
			if c.pathOnlyCount == nil {
				c.pathOnlyCount = make(map[string]int)
			}
			c.pathOnlyCount[f.Path]++
		}
	}
	var expanded map[string]bool
	if len(disclosures) > 0 {
		expanded = disclosures[0]
	}
	open := c.takeOpen(expanded, n)
	if c.peakEntries == 0 {
		c.duplicates = nil
	} else {
		clear(c.duplicates)
	}
	c.sigs = resizeRows(c.sigs, n)
	if n == 0 {
		c.keys = kernelbase.ResetStringSlice(c.keys, maxRetainedIdentityEntries)
	} else {
		c.keys = resizeRows(c.keys, n)
	}
	for i := range n {
		f := at(i)
		c.sigs[i] = f
		c.keys[i] = c.rowKey(f)
		if open == nil {
			continue
		}
		// Positive counts describe old occurrences. A negative value encodes
		// the sole new match. A second match makes ownership ambiguous.
		if count, ok := open[f]; ok {
			if count == 1 {
				open[f] = -i - 1
			} else {
				open[f] = 0
			}
		}
	}
	for _, index := range open {
		if index < 0 {
			expanded[c.keys[-index-1]] = true
		}
	}
	c.peakEntries = max(c.peakEntries, n)
	clear(c.explicitIDCount)
	clear(c.pathOnlyCount)
	clear(c.seen)
	if n == 0 {
		return nil
	}
	return c.keys
}
