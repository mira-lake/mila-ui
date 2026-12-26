package iconpicker

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/ui/icons"
)

// Category gives a stable category ID and its host-localized display label.
type Category struct {
	// ID is the stable machine identifier for the category.
	ID string
	// Label is the localized display heading for the category.
	Label string
}

// Entry describes a canonical embedded icon and its semantic search metadata.
// Categories contain stable IDs, never display labels. Tags are search terms.
type Entry struct {
	// Name is the canonical embedded icon name.
	Name string
	// Categories lists the stable category IDs this icon belongs to.
	Categories []string
	// Tags lists additional search keywords matched by the picker query.
	Tags []string
}

// Catalog is an immutable candidate snapshot. Construct another snapshot when
// candidates change; the picker never changes a selected value to fit it.
type Catalog struct {
	entries      []Entry
	categories   []Category
	index        map[string]int
	search       []string
	members      [][]int
	derivedOther bool
}

//go:embed catalog.json
var catalogJSON []byte

const otherCategoryID = "other"

var canonicalNames = sync.OnceValue(icons.Names)

// canonicalName returns a shared inventory string so a persistent choice or
// highlight can outlive the catalog without retaining the caller's storage.
func canonicalName(name string) string {
	names := canonicalNames()
	if i, ok := slices.BinarySearch(names, name); ok {
		return names[i]
	}
	return ""
}

var embedded = sync.OnceValue(func() *Catalog {
	var entries []Entry
	if err := json.Unmarshal(catalogJSON, &entries); err != nil {
		panic(err)
	}
	c, err := NewCatalog(entries, nil)
	if err != nil {
		panic(err)
	}
	return c
})

// DefaultCatalog returns the shared immutable Lucide 1.66.0 and custom-shape
// catalog. It performs no network I/O or SVG parsing.
func DefaultCatalog() *Catalog { return embedded() }

// NewCatalog copies and validates canonical names against the embedded inventory.
// Icon names and declared category IDs must be unique. IDs must be nonempty.
// Entry categories may repeat but cannot start with "$". Nil categories derive
// human-readable English labels; supplied categories must cover every entry ID.
// An empty entries slice deliberately creates an empty candidate set.
func NewCatalog(entries []Entry, categories []Category) (*Catalog, error) {
	c := &Catalog{index: make(map[string]int)}
	groups := map[string]bool{}
	for _, e := range entries {
		name := canonicalName(e.Name)
		if name == "" {
			return nil, fmt.Errorf("iconpicker: unknown canonical name %q", e.Name)
		}
		e.Name = name
		if _, ok := c.index[e.Name]; ok {
			return nil, fmt.Errorf("iconpicker: duplicate name %q", e.Name)
		}
		e.Categories = slices.Clone(e.Categories)
		e.Tags = slices.Clone(e.Tags)
		for _, id := range e.Categories {
			if id == "" || strings.HasPrefix(id, "$") {
				return nil, fmt.Errorf("iconpicker: invalid category %q", id)
			}
			groups[id] = true
		}
		c.index[e.Name] = len(c.entries)
		c.entries = append(c.entries, e)
		categoryText := strings.Join(e.Categories, " ")
		if len(e.Categories) == 0 {
			categoryText = otherCategoryID
		}
		c.search = append(c.search, strings.ToLower(e.Name+" "+strings.Join(e.Tags, " ")+" "+categoryText))
	}
	if categories == nil {
		for id := range groups {
			_, n := utf8.DecodeRuneInString(id)
			label := strings.ToUpper(id[:n]) + strings.ReplaceAll(id[n:], "-", " ")
			c.categories = append(c.categories, Category{id, label})
			if id == otherCategoryID {
				c.derivedOther = true
			}
		}
		sort.Slice(c.categories, func(i, j int) bool { return c.categories[i].ID < c.categories[j].ID })
	} else {
		seen := map[string]bool{}
		for _, g := range categories {
			if g.ID == "" || g.Label == "" || seen[g.ID] {
				return nil, fmt.Errorf("iconpicker: invalid category %q", g.ID)
			}
			seen[g.ID] = true
			// A rendered heading can outlive its catalog in the text cache.
			g.Label = strings.Clone(g.Label)
			c.categories = append(c.categories, g)
		}
		for id := range groups {
			if !seen[id] {
				return nil, fmt.Errorf("iconpicker: missing category %q", id)
			}
		}
	}

	// Assign each icon one browsing location, following the host's category order.
	// Other memberships remain searchable and available to Category filtering.
	groupIndex := make(map[string]int, len(c.categories))
	for i, group := range c.categories {
		groupIndex[group.ID] = i
	}
	for _, entry := range c.entries {
		if len(entry.Categories) == 0 {
			if _, ok := groupIndex[otherCategoryID]; !ok {
				groupIndex[otherCategoryID] = len(c.categories)
				c.categories = append(c.categories, Category{otherCategoryID, "Other"})
				c.derivedOther = true
			}
			break
		}
	}
	c.members = make([][]int, len(c.categories))
	for i, entry := range c.entries {
		group := len(c.categories)
		for _, id := range entry.Categories {
			group = min(group, groupIndex[id])
		}
		if group == len(c.categories) {
			group = groupIndex[otherCategoryID]
		}
		c.members[group] = append(c.members[group], i)
	}
	return c, nil
}

// Entries returns an independent copy suitable for a host-defined subset.
func (c *Catalog) Entries() []Entry {
	out := make([]Entry, len(c.entries))
	for i, e := range c.entries {
		e.Categories = slices.Clone(e.Categories)
		e.Tags = slices.Clone(e.Tags)
		out[i] = e
	}
	return out
}

// Categories returns a copy of the category vocabulary in navigation order.
func (c *Catalog) Categories() []Category { return slices.Clone(c.categories) }

// Len returns the number of canonical candidates.
func (c *Catalog) Len() int { return len(c.entries) }
