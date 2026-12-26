package turnchanges

import (
	"slices"

	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
)

type fileSnapshot struct {
	files []FileChange
	keys  []string
	index map[string]int
}

type snapshotCache struct {
	ids  diffviewercore.IdentityCache
	last *fileSnapshot
	// The host addresses the first duplicate by ID. The identity cache
	// needs its occurrence key when transferring disclosure across a reorder.
	aliases map[string]string
}

func identity(f FileChange) diffviewercore.IdentityInput {
	return diffviewercore.IdentityInput{ID: f.ID, Path: f.Path, PreviousPath: f.PreviousPath, Kind: diffviewercore.FileChangeKind(f.Kind)}
}

func sameIdentities(a, b []FileChange) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if identity(a[i]) != identity(b[i]) {
			return false
		}
	}
	return true
}

func (c *snapshotCache) resolve(files []FileChange, open map[string]bool) *fileSnapshot {
	prev := c.last
	if prev != nil && slices.Equal(prev.files, files) {
		return prev
	}
	rows := slices.Clone(files)
	if prev != nil && sameIdentities(prev.files, rows) {
		c.last = &fileSnapshot{rows, prev.keys, prev.index}
		return c.last
	}

	// A unique path remains the same file when only its metadata changes.
	// Preserve it only if it is still the raw path key after reconciliation.
	var paths []string
	if prev != nil {
		for k, on := range open {
			if i, ok := prev.index[k]; ok && on && prev.files[i].ID == "" && prev.files[i].Path == k {
				paths = append(paths, k)
			}
		}
	}
	for id, key := range c.aliases {
		if open[id] {
			delete(open, id)
			open[key] = true
		}
	}
	c.aliases = nil
	keys := slices.Clone(c.ids.Sync(len(rows), func(i int) diffviewercore.IdentityInput { return identity(rows[i]) }, open))
	index := make(map[string]int, len(keys))
	for i, key := range keys {
		if id := rows[i].ID; id != "" && id != key && c.aliases[id] == "" {
			if c.aliases == nil {
				c.aliases = make(map[string]string)
			}
			c.aliases[id] = key
			if open[key] {
				delete(open, key)
				open[id] = true
			}
			key = id
			keys[i] = key
		}
		index[key] = i
	}
	for _, path := range paths {
		if i, ok := index[path]; ok && rows[i].ID == "" && rows[i].Path == path {
			open[path] = true
		}
	}
	c.last = &fileSnapshot{rows, keys, index}
	return c.last
}

// Keep each block well below the shared cache's eviction threshold, so a
// long scan cannot flush the widths needed at the start of the next scan.
type countWidths struct {
	blocks []diffviewercore.CountWidthCache
}

func (c *countWidths) resolve(files []FileChange, font diffviewercore.FontKey, measure func(string) float32) float32 {
	const blockSize = 128
	n := (len(files) + blockSize - 1) / blockSize
	if n > len(c.blocks) {
		c.blocks = append(c.blocks, make([]diffviewercore.CountWidthCache, n-len(c.blocks))...)
	} else {
		clear(c.blocks[n:])
		c.blocks = c.blocks[:n]
	}
	var width float32
	for i := range c.blocks {
		var b diffviewercore.CountBounds
		for _, f := range files[i*blockSize : min(len(files), (i+1)*blockSize)] {
			b.Observe(f.Stats.Added, f.Stats.Deleted, diffviewercore.StatsStatus(f.Stats.Status))
		}
		width = max(width, c.blocks[i].Resolve(font, b, measure))
	}
	return width
}
