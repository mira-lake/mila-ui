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

	keys := slices.Clone(c.ids.Sync(len(rows), func(i int) diffviewercore.IdentityInput { return identity(rows[i]) }, open))
	index := make(map[string]int, len(keys))
	for i, key := range keys {
		index[key] = i
	}
	c.last = &fileSnapshot{rows, keys, index}
	return c.last
}

type countWidths struct {
	cache  diffviewercore.CountWidthCache
	bounds diffviewercore.CountBounds
}

func (c *countWidths) resolve(files []FileChange, font diffviewercore.FontKey, measure func(string) float32) float32 {
	c.bounds.Reset(len(files))
	for _, f := range files {
		c.bounds.Observe(f.Stats.Added, f.Stats.Deleted, diffviewercore.StatsStatus(f.Stats.Status))
	}
	return c.cache.Resolve(font, c.bounds, measure)
}
