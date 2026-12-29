package codeeditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
)

func TestFileReadDuringFocusTransfer(t *testing.T) {
	for _, action := range []string{"read", "discard", "close", "edit"} {
		t.Run(action, func(t *testing.T) {
			d := fileTestDocument("abc")
			defer d.Close()
			var input ui.Element
			var rev uint64
			tt := testkit.New(t, func() {
				input = codeeditor.CodeEditor(&d.Editor, codeeditor.Options{})
				input.OnFocus(func(focused bool) {
					if focused {
						return
					}
					switch action {
					case "close":
						d.Close()
					case "edit":
						d.Editor.Insert("!")
					default:
						next := d.Disk
						next.Text, next.Version = "new", "v3"
						d.ApplyRead(d.BeginRead(), next)
					}
					rev = d.Revision()
				})
			})
			input.Focus()
			d.Editor.Select(1, 2)
			tt.Compose("b", 1)
			if !d.Editor.Composing() {
				t.Fatal("missing composition")
			}
			old := d.Disk
			old.Version, old.Text = "v2", "old"
			if action == "discard" {
				d.Conflict = &old
				d.Discard()
			} else {
				d.ApplyRead(d.BeginRead(), old)
			}
			if rev == 0 {
				t.Fatal("focus callback did not run")
			}
			if d.Disk.Version == "v2" || d.Revision() != rev || action == "edit" && !d.Dirty() {
				t.Fatalf("adoption overwrote %s: disk=%s text=%q revision=%d want %d", action, d.Disk.Version, d.Editor.Buffer.String(), d.Revision(), rev)
			}
		})
	}
}

func TestFileSharedComposition(t *testing.T) {
	for _, action := range []string{"read", "save", "peer-read", "peer-save"} {
		t.Run(action, func(t *testing.T) {
			d := fileTestDocument("abc")
			defer d.Close()
			d.Editor.Buffer.Set("aMc")
			var input ui.Element
			st := &d.Editor
			if action == "peer-read" || action == "peer-save" {
				st = &editor.State{Buffer: d.Editor.Buffer}
			}
			tt := testkit.New(t, func() { input = codeeditor.CodeEditor(st, codeeditor.Options{}) })
			input.Focus()
			st.Select(1, 2)
			if action == "save" || action == "peer-save" {
				tt.Compose("ni", 2)
				if req, ok := d.BeginSave(); ok {
					t.Fatalf("saved preedit %q", req.Text)
				}
				return
			}
			tt.Compose("b", 1)
			if !st.Composing() || d.Dirty() {
				t.Fatal("expected preedit matching disk")
			}
			if !d.Protected() {
				t.Error("temporary text unprotected")
			}
			next := d.Disk
			next.Text, next.Version = "external", "v2"
			d.ApplyRead(d.BeginRead(), next)
			if d.Conflict == nil || d.Disk.Version != "v1" {
				t.Fatal("read replaced draft")
			}
		})
	}
}

func TestFileWriteReasonRefresh(t *testing.T) {
	d := fileTestDocument("abc")
	defer d.Close()
	d.Disk.Writable = false
	d.Refresh()
	if d.ReadOnlyText("en") == "" {
		t.Error("missing read-only reason")
	}
	d.ApplyRead(d.BeginRead(), d.Disk)
	d.Disk.Writable = true
	d.Refresh()
	if !d.Editable() || d.ReadOnlyText("en") != "" {
		t.Errorf("permission still blocked: %q", d.ReadOnlyText("en"))
	}
	d.ReadOnlyReason = "Host restriction"
	d.Disk.Writable = false
	d.Refresh()
	if d.ReadOnlyText("en") != "Host restriction" {
		t.Fatal("host override lost")
	}
}
