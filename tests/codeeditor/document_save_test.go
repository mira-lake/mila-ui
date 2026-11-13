package codeeditor_test

import (
	"fmt"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/status"
	"testing"
)

func TestFileSaveObservedBeforeAcknowledgement(t *testing.T) {
	for _, external := range []bool{false, true} {
		t.Run(fmt.Sprint(external), func(t *testing.T) {
			d := fileTestDocument("old")
			d.Editor.Buffer.Set("saved")
			token, ok := d.BeginSave()
			if !ok {
				t.Fatal("save rejected")
			}
			d.Editor.Buffer.Set("newer")
			observed := d.Disk
			observed.Version = "v2"
			observed.Text = token.Text
			if external {
				observed.Version = "v3"
				observed.Text = "external"
			}
			d.ApplyRead(d.BeginRead(), observed)
			if d.Conflict == nil {
				t.Fatal("expected protected observation")
			}
			if !d.ApplySave(token, codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}) {
				t.Fatal("receipt rejected")
			}
			if d.Editor.Buffer.String() != "newer" || !d.Dirty() || !d.Editor.Buffer.CanUndo() {
				t.Fatal("newer draft lost")
			}
			if external {
				if d.Conflict == nil {
					t.Fatal("external change erased")
				}
			} else {
				if d.Conflict != nil {
					t.Fatal("own confirmed write permanently blocks next save")
				}
				if _, ok := d.BeginSave(); !ok {
					t.Fatal("next draft save blocked")
				}
			}
		})
	}
}
