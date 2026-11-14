package gallery

import (
	"fmt"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"testing"
)

func TestEditableTextHostRejectsStaleObjectRevision(t *testing.T) {
	var d editableTextDemo
	d.ensure(0, "en")
	q := editabletext.Change{ID: d.Sources[0].ID, Revision: d.Sources[0].Revision, Value: "Updated name"}
	d.Sources[0].Revision++
	if d.confirm(0, "en", q) == nil || d.Sources[0].Value == q.Value {
		t.Fatal("stale revision adopted")
	}
	q.Revision = d.Sources[0].Revision
	d.Sources[0].ID = "another-thread/title"
	if d.confirm(0, "en", q) == nil {
		t.Fatal("result retargeted to current object")
	}
	q.ID = d.Sources[1].ID
	q.Revision = d.Sources[1].Revision
	if err := d.confirm(0, "en", q); err != nil || d.Sources[1].Value != q.Value {
		t.Fatal("matching field was not adopted")
	}
	q.ID = d.Sources[0].ID
	q.Revision = d.Sources[0].Revision
	q.Value = ""
	if d.confirm(0, "en", q) == nil {
		t.Fatal("blank name accepted")
	}
	if d.confirm(1, "en", q) != nil {
		t.Fatal("empty description rejected")
	}
}

func TestEditableTextCatalogUsesBothLanguages(t *testing.T) {
	for i, id := range editableTextIDs {
		entry := editableTextCatalogEntry(i)
		if entry.ID != id {
			t.Fatal("wrong form")
		}
		for _, language := range []string{"en", "zh-Hans"} {
			if got, want := catalogText(language, entry, "purpose"), editableCopy(language, fmt.Sprintf("Purpose%d", i)); got != want {
				t.Fatalf("%s purpose: %q != %q", language, got, want)
			}
		}
	}
}
