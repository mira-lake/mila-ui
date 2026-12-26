package pathpicker

import (
	"fmt"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

func TestListingKeysResolveToOriginalEntries(t *testing.T) {
	entries := []Entry{
		{Name: "Alpha", Path: `C:\work\Alpha`, IsDir: true},
		{Name: "alpha", Path: `C:\work\alpha`, IsDir: true},
		{Name: "other", IsDir: true},
		{Name: "beta", Path: `C:\work\beta`, IsDir: true},
	}
	for _, style := range []pathcore.Style{pathcore.StylePOSIX, pathcore.StyleWindows} {
		var cache pathcore.FilterCache
		read := func(i int) pathcore.EntryDescriptor { return describeEntry(entries[i]) }
		cache.SetEntries(len(entries), style, read)
		rows, _ := cache.Filter(`C:\work`, pathcore.FilterOptions{}, pathcore.StyleWindows, 0, nil, read)
		l := newListing(entries, rows, cache.Rows())
		if len(l.rowKeys) != len(entries) {
			t.Fatalf("missing rows: %v", l.rowKeys)
		}
		for i, key := range l.rowKeys {
			item, idx, ok := l.itemByKey(key)
			if !ok || idx != i || item.Entry.Name != entries[rows[i].Index].Name {
				t.Fatalf("key %q resolved to %q at %d instead of %d", key, item.Entry.Name, idx, i)
			}
		}
	}
}

func BenchmarkListingKeys(b *testing.B) {
	entries := make([]Entry, 100000)
	for i := range entries {
		name := fmt.Sprintf("dir-%06d", i)
		entries[i] = Entry{Name: name, Path: "/work/" + name, IsDir: true}
	}
	var cache pathcore.FilterCache
	read := func(i int) pathcore.EntryDescriptor { return describeEntry(entries[i]) }
	cache.SetEntries(len(entries), pathcore.StylePOSIX, read)
	rows, _ := cache.Filter("/work", pathcore.FilterOptions{}, pathcore.StylePOSIX, 0, nil, read)
	index := cache.Rows()
	b.ReportAllocs()
	for b.Loop() {
		newListing(entries, rows, index)
	}
}
