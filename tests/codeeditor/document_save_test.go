package codeeditor_test

import (
	"fmt"
	"testing"

	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/status"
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

func TestFailedRefreshPreservesDraftAndUndo(t *testing.T) {
	d := fileTestDocument("old")
	t.Cleanup(d.Close)
	read := d.BeginRead()
	d.Editor.Buffer.Set("draft")
	if !d.ApplyRead(read, codeeditor.FileSnapshot{Ref: d.Ref, State: codeeditor.FileReadFailed, Detail: "timeout"}) {
		t.Fatal("refresh result was rejected")
	}
	if got := d.Editor.Buffer.String(); got != "draft" || !d.Dirty() || d.Disk.Text != "old" || d.ReadError != "timeout" {
		t.Fatalf("draft=%q dirty=%v disk=%q error=%q", got, d.Dirty(), d.Disk.Text, d.ReadError)
	}
	if !d.Editor.Buffer.Undo() || d.Editor.Buffer.String() != "old" || d.Dirty() {
		t.Fatal("undo did not restore saved text")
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

func TestFileReceiptsStayWithOriginalInstance(t *testing.T) {
	original := fileTestDocument("old")
	originalRead := original.BeginRead()
	original.Editor.Buffer.Set("draft")
	originalSave, ok := original.BeginSave()
	if !ok {
		t.Fatal("original save rejected")
	}
	if !original.ApplySave(originalSave, codeeditor.FileSaveReply{State: status.SaveUnknown}) {
		t.Fatal("unknown save rejected")
	}
	original.Close()

	reopened := fileTestDocument("old")
	snapshot := reopened.Disk
	read := reopened.BeginRead()
	reopened.Editor.Buffer.Set("draft")
	save, ok := reopened.BeginSave()
	if !ok {
		t.Fatal("reopened save rejected")
	}
	if reopened.ApplyRead(originalRead, snapshot) {
		t.Error("reopened document accepted an old read")
	}
	reply := codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}
	if reopened.ApplySave(originalSave, reply) {
		t.Error("reopened document accepted an old save")
	}
	if !reopened.ApplyRead(read, snapshot) || !reopened.ApplySave(save, reply) {
		t.Error("reopened document lost its own receipts")
	}
	if _, pending := original.PendingSave(); pending {
		t.Error("closed document still exposes an unknown request")
	}
	if original.BeginRead() != (codeeditor.FileRead{}) || original.Discard() {
		t.Error("closed document still accepts read or discard actions")
	}
}

func TestFileReadRequiresActiveRequest(t *testing.T) {
	d := codeeditor.NewFileDocument(filetree.FileRef{})
	snapshot := codeeditor.FileSnapshot{State: codeeditor.FileMissing}
	if d.ApplyRead(codeeditor.FileRead{}, snapshot) {
		t.Error("zero token accepted with no read in flight")
	}
	read := d.BeginRead()
	d.CancelRead()
	if d.ApplyRead(read, snapshot) || d.ApplyRead(codeeditor.FileRead{}, snapshot) {
		t.Error("read cancellation left a usable token")
	}
}

func TestFileSaveKeepsCRLFAcrossSingleLineConfirmation(t *testing.T) {
	d := fileTestDocument("old\r\n")
	d.Editor.Buffer.Set("one")
	save, ok := d.BeginSave()
	if !ok || save.Text != "one" {
		t.Fatalf("first save = %+v, %v", save, ok)
	}
	if !d.ApplySave(save, codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}) {
		t.Fatal("authoritative confirmation rejected")
	}
	if !d.ApplyRead(d.BeginRead(), d.Disk) {
		t.Fatal("refresh of confirmed bytes rejected")
	}
	d.Editor.Buffer.Set("one\ntwo\n")
	next, ok := d.BeginSave()
	if !ok || next.Text != "one\r\ntwo\r\n" {
		t.Fatalf("expected CRLF after single-line save, got %q, %v", next.Text, ok)
	}
}

func TestFileSaveConfirmationRequiresNewVersion(t *testing.T) {
	d := fileTestDocument("old")
	d.Editor.Buffer.Set("draft")
	save, ok := d.BeginSave()
	if !ok {
		t.Fatal("save rejected")
	}
	if d.ApplySave(save, codeeditor.FileSaveReply{State: status.Confirmed, Version: save.Version}) {
		t.Fatal("confirmation accepted the expected pre-write version")
	}
	if d.Feedback != status.Saving || !d.Dirty() ||
		!d.ApplySave(save, codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"}) {
		t.Fatal("invalid confirmation prevented the authoritative receipt")
	}
}

func TestFileReadClearsConflictWhenDiskReturnsToBaseline(t *testing.T) {
	d := fileTestDocument("disk text")
	d.Editor.Buffer.Set("local draft")
	baseline := d.Disk
	diverged := baseline
	diverged.Version, diverged.Text = "v2", "another writer"
	if !d.ApplyRead(d.BeginRead(), diverged) || d.Conflict == nil {
		t.Fatal("external version did not raise a conflict")
	}
	if !d.ApplyRead(d.BeginRead(), baseline) || d.Conflict != nil {
		t.Fatalf("fresh matching disk observation left a stale conflict: %+v", d.Conflict)
	}
	if save, ok := d.BeginSave(); !ok || save.Text != "local draft" {
		t.Fatalf("stale conflict blocked saving the retained draft: %+v", save)
	}
}

func TestFileWritePolicyRefresh(t *testing.T) {
	d := fileTestDocument("abc")
	defer d.Close()
	d.Editor.Insert("!")
	d.Disk.Writable = false
	d.Refresh()
	if _, ok := d.BeginSave(); ok || d.Editable() {
		t.Fatal("saved after write permission was removed")
	}
}
