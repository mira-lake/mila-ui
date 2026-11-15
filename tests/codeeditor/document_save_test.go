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

func TestFileSaveConfirmationInvalidatesPendingRead(t *testing.T) {
	for _, unknown := range []bool{false, true} {
		for _, newerDraft := range []bool{false, true} {
			t.Run(fmt.Sprintf("unknown=%t/newer=%t", unknown, newerDraft), func(t *testing.T) {
				d := fileTestDocument("old")
				defer d.Close()
				oldSnapshot := d.Disk
				read := d.BeginRead()
				d.Editor.Buffer.Set("saved")
				save, ok := d.BeginSave()
				if !ok {
					t.Fatal("save rejected")
				}
				if unknown && !d.ApplySave(save, codeeditor.FileSaveReply{State: status.SaveUnknown}) {
					t.Fatal("unknown save rejected")
				}
				want := "saved"
				if newerDraft {
					want = "newer draft"
					d.Editor.Buffer.Set(want)
				}
				if !d.ApplySave(save, codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}) {
					t.Fatal("confirmation rejected")
				}
				if d.ApplyRead(read, oldSnapshot) {
					t.Fatal("read issued before confirmation was accepted afterwards")
				}
				if d.Editor.Buffer.String() != want || d.Disk.Version != "v2" || d.Dirty() != newerDraft || !d.Editor.Buffer.CanUndo() || d.Conflict != nil {
					t.Fatal("confirmed state, later typing or undo changed")
				}
				fresh := d.Disk
				if !d.ApplyRead(d.BeginRead(), fresh) || d.Editor.Buffer.String() != want {
					t.Fatal("post-confirmation refresh was blocked or replaced the draft")
				}
			})
		}
	}
}

func TestFileUnconfirmedSavePreservesPendingRead(t *testing.T) {
	for _, outcome := range []status.SaveState{status.SaveUnknown, status.SaveFailed} {
		t.Run(fmt.Sprint(outcome), func(t *testing.T) {
			d := fileTestDocument("old")
			defer d.Close()
			read := d.BeginRead()
			d.Editor.Buffer.Set("draft")
			save, _ := d.BeginSave()
			if !d.ApplySave(save, codeeditor.FileSaveReply{State: outcome}) || !d.ApplyRead(read, d.Disk) || d.Editor.Buffer.String() != "draft" {
				t.Fatal("unconfirmed write prevented reconciliation or lost the draft")
			}
		})
	}
}
