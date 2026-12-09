package iconpicker_test

import (
	"slices"
	"sync"
	"testing"

	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestConcurrentDefaultAndCustomCatalogs(t *testing.T) {
	const workers = 32
	type result struct {
		shared *iconpicker.Catalog
		custom *iconpicker.Catalog
		err    error
	}
	start := make(chan struct{})
	results := make(chan result, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func() {
			defer wg.Done()
			<-start
			newCatalog := func() (*iconpicker.Catalog, error) {
				return iconpicker.NewCatalog([]iconpicker.Entry{
					{Name: "check", Categories: []string{"actions"}, Tags: []string{"confirm"}},
					{Name: "heart"},
				}, nil)
			}
			var shared, custom *iconpicker.Catalog
			var err error
			if i%2 == 0 {
				shared = iconpicker.DefaultCatalog()
				custom, err = newCatalog()
			} else {
				custom, err = newCatalog()
				shared = iconpicker.DefaultCatalog()
			}
			results <- result{shared: shared, custom: custom, err: err}
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	var shared *iconpicker.Catalog
	for result := range results {
		if result.err != nil {
			t.Fatal(result.err)
		}
		if shared == nil {
			shared = result.shared
		} else if result.shared != shared {
			t.Fatalf("DefaultCatalog returned %p, want shared pointer %p", result.shared, shared)
		}
		if result.custom == nil || result.custom.Len() != 2 {
			t.Fatalf("custom catalog = %v, want two entries", result.custom)
		}
		entries := result.custom.Entries()
		if len(entries) != 2 || entries[0].Name != "check" || entries[1].Name != "heart" {
			t.Fatalf("custom entries = %+v", entries)
		}
	}
	if shared == nil {
		t.Fatal("nil default catalog")
	}
	if shared.Len() != len(icons.Names()) {
		t.Fatalf("default catalog length = %d, want %d", shared.Len(), len(icons.Names()))
	}
	entries := shared.Entries()
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name
	}
	slices.Sort(names)
	if !slices.Equal(names, icons.Names()) {
		t.Fatal("concurrent default catalog and canonical icon names differ")
	}
}

func BenchmarkDefaultCatalogNew(b *testing.B) {
	entries := []iconpicker.Entry{{Name: "check", Categories: []string{"actions"}, Tags: []string{"confirm"}}}
	b.Run("Default", func(b *testing.B) {
		for b.Loop() {
			if iconpicker.DefaultCatalog() == nil {
				b.Fatal("nil default catalog")
			}
		}
	})
	b.Run("New", func(b *testing.B) {
		for b.Loop() {
			if _, err := iconpicker.NewCatalog(entries, nil); err != nil {
				b.Fatal(err)
			}
		}
	})
}
