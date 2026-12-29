package codeeditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestFileReadDuringFocusTransfer(t *testing.T) {
	for _, action := range []string{"read", "discard", "close", "edit", "same", "failed", "cancel", "discard-failed", "save-failed"} {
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
					case "same":
						d.ApplyRead(d.BeginRead(), d.Disk)
					case "failed", "discard-failed":
						d.ApplyRead(d.BeginRead(), codeeditor.FileSnapshot{Ref: d.Ref, State: codeeditor.FileReadFailed, Detail: "read failed"})
					case "save-failed":
						d.Editor.Insert("!")
						req, ok := d.BeginSave()
						if !ok || !d.ApplySave(req, codeeditor.FileSaveReply{State: status.SaveFailed, Detail: "save error"}) {
							t.Fatal("save failed to start")
						}
						d.Editor.Run(editor.Undo)
					case "cancel":
						d.BeginRead()
						d.CancelRead()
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
			if action == "discard" || action == "discard-failed" {
				d.Conflict = &old
				d.Discard()
			} else {
				d.ApplyRead(d.BeginRead(), old)
			}
			if rev == 0 {
				t.Fatal("focus callback did not run")
			}
			if (action == "failed" || action == "discard-failed") && d.ReadError != "read failed" {
				t.Error("lost newer read failure")
			}
			if action == "save-failed" && (d.Feedback != status.SaveFailed || d.Detail != "save error") {
				t.Error("lost newer save failure")
			}
			if action == "edit" {
				if d.Conflict == nil || d.Conflict.Version != "v2" || !d.Dirty() {
					t.Fatal("local edit did not retain the external conflict")
				}
				rev++
			}
			if d.Disk.Version == "v2" || d.Revision() != rev {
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

func TestPeerCompositionDiscard(t *testing.T) {
	for _, action := range []string{"discard", "read", "close"} {
		t.Run(action, func(t *testing.T) {
			d := fileTestDocument("abc")
			defer d.Close()
			peer := editor.State{Buffer: d.Editor.Buffer}
			var input ui.Element
			tt := testkit.New(t, func() {
				input = codeeditor.CodeEditor(&peer, codeeditor.Options{})
				if action == "close" {
					input.OnFocus(func(focused bool) {
						if !focused {
							d.Close()
						}
					})
				}
			})
			input.Focus()
			peer.Select(1, 2)
			if action == "read" {
				tt.Compose("b", 1)
				if d.Protected() {
					t.Error("same-text composition protected an unchanged file")
				}
				next := d.Disk
				next.Version, next.Text = "v2", "external"
				if !d.ApplyRead(d.BeginRead(), next) || d.Disk.Version != "v2" {
					t.Fatal("clean refresh rejected")
				}
			} else {
				tt.Compose("ni", 2)
				if !peer.Composing() {
					t.Fatal("missing composition")
				}
				accepted := d.Discard()
				if action == "close" {
					if accepted || d.Editable() {
						t.Fatal("peer blur did not cancel discard on close")
					}
					return
				}
				if !accepted {
					t.Fatal("discard failed")
				}
			}
			tt.Frame()
			if peer.Composing() || d.Protected() || d.Editor.Buffer.String() != d.Disk.Text {
				t.Fatalf("composing=%v protected=%v text=%q", peer.Composing(), d.Protected(), d.Editor.Buffer.String())
			}
		})
	}
}

func TestPeerCompositionMount(t *testing.T) {
	for _, mode := range []string{"attach", "detach"} {
		t.Run(mode, func(t *testing.T) {
			d := fileTestDocument("abc")
			defer d.Close()
			d.Editor.Insert("!")
			peer := editor.State{Buffer: d.Editor.Buffer}
			var input ui.Element
			visible := ui.NewSignal(mode == "detach")
			tt := testkit.New(t, func() {
				ui.Column().Children(func() {
					codeeditor.CodeEditor(&d.Editor, codeeditor.Options{Height: 130, OnSave: func() {}})
					ui.Show(visible.Get, func() { input = codeeditor.CodeEditor(&peer, codeeditor.Options{Height: 130}) })
				})
			}, testkit.WithSize(760, 520))
			tt.SetLocale("en")
			tt.Frame()
			assertButtonDisabled(t, tt, "Save edited text", false)
			visible.Set(true)
			tt.Frame()
			input.Focus()
			peer.Select(0, 1)
			if mode == "attach" {
				tt.Compose(d.Editor.Buffer.String()[:1], 1)
			} else {
				tt.Compose("x", 1)
			}
			tt.Frame()
			if !peer.Composing() {
				t.Fatal("missing composition")
			}
			if mode == "attach" {
				assertButtonDisabled(t, tt, "Save edited text", true)
				return
			}
			visible.Set(false)
			tt.Frame()
			assertButtonDisabled(t, tt, "Save edited text", false)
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

func TestFileCustomReasonMatchesPermissionMessage(t *testing.T) {
	d := fileTestDocument("abc")
	defer d.Close()
	rw := d.Disk
	ro := rw
	ro.Writable = false
	d.ApplyRead(d.BeginRead(), ro)
	reason := d.ReadOnlyReason
	d.ApplyRead(d.BeginRead(), rw)
	if reason == "" {
		t.Fatal("expected native reason")
	}

	d.Editor.Insert("!")
	d.ReadOnlyReason = reason
	d.Refresh()
	if d.Editable() {
		t.Fatal("host lock failed")
	}

	d.Disk.Writable = false
	d.Refresh()
	d.Disk.Writable = true
	d.Refresh()
	_, ok := d.BeginSave()
	if d.Editable() || d.ReadOnlyReason != reason || ok {
		t.Fatalf("reason=%q want=%q editable=%t save=%t",
			d.ReadOnlyReason, reason, d.Editable(), ok)
	}
}

func TestFileReadAcrossDisplayRefresh(t *testing.T) {
	for _, discard := range []bool{false, true} {
		d := fileTestDocument("abc")
		defer d.Close()
		var input ui.Element
		blurs := 0
		h := testkit.New(t, func() {
			input = codeeditor.CodeEditor(&d.Editor, codeeditor.Options{Revision: d.Revision})
			input.OnFocus(func(in bool) {
				if !in {
					blurs++
					d.Mode = "Preview"
					d.Refresh()
				}
			})
		})
		input.Focus()
		d.Editor.Select(1, 2)
		h.Compose("b", 1)
		if !d.Editor.Composing() || d.Protected() {
			t.Fatal("need clean preedit")
		}

		s := d.Disk
		s.Version, s.Text = "v2", "external"
		var ok bool
		if discard {
			d.Conflict = &s
			d.Refresh()
			ok = d.Discard()
		} else {
			ok = d.ApplyRead(d.BeginRead(), s)
		}

		if !ok || blurs != 1 || d.Disk.Version != "v2" ||
			d.Editor.Buffer.String() != s.Text {
			t.Errorf("discard=%t blurs=%d ok=%t disk=%s text=%q",
				discard, blurs, ok,
				d.Disk.Version, d.Editor.Buffer.String())
		}
	}
}

func TestFileReadAfterBatchedBufferSwap(t *testing.T) {
	for _, refocus := range []bool{false, true} {
		d := fileTestDocument("abc")
		defer d.Close()
		var input ui.Element
		var c *ui.Context
		h := testkit.New(t, func() {
			c = ui.Current()
			input = codeeditor.CodeEditor(&d.Editor, codeeditor.Options{Revision: d.Revision})
		})
		input.Focus()
		d.Editor.Select(1, 2)
		h.Compose("b", 1)
		if !d.Editor.Composing() {
			t.Fatal("no preedit")
		}

		var ok bool
		s := d.Disk
		s.Version, s.Text = "v2", "next"
		read := d.BeginRead()
		c.Post(func() {
			d.Editor.Buffer = editor.NewBuffer("abc")
			d.Refresh()
			ok = d.ApplyRead(read, s)
			if input.Focused() {
				t.Error("old input retained focus")
			}
			if refocus {
				input.Focus()
				if !d.Discard() || !input.Focused() {
					t.Error("stale composition blurred a new input session")
				}
			}
		})
		h.Frame()
		if !refocus {
			h.Type("北")
		}
		if !ok || input.Focused() != refocus || d.Editor.Buffer.String() != "next" {
			t.Fatalf("ok=%t focused=%t text=%q",
				ok, input.Focused(), d.Editor.Buffer.String())
		}
	}
}

func TestFileUnchangedReadKeepsPeerComposition(t *testing.T) {
	d := fileTestDocument("abc")
	defer d.Close()
	peer := editor.State{Buffer: d.Editor.Buffer}
	var input ui.Element
	blurs := 0
	h := testkit.New(t, func() {
		input = codeeditor.CodeEditor(&peer, codeeditor.Options{Revision: d.Revision})
		input.OnFocus(func(in bool) {
			if !in {
				blurs++
			}
		})
	})
	input.Focus()
	peer.Select(1, 2)
	h.Compose("b", 1)
	if !peer.Composing() || d.Protected() {
		t.Fatal("need clean preedit")
	}

	if !d.ApplyRead(d.BeginRead(), d.Disk) {
		t.Fatal("read rejected")
	}
	h.Frame()
	composing := peer.Composing()
	h.Type("北")
	if blurs != 0 || !composing ||
		d.Editor.Buffer.String() != "a北c" {
		t.Fatalf("blurs=%d composing=%t text=%q",
			blurs, composing, d.Editor.Buffer.String())
	}
}
