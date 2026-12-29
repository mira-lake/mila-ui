package filepanel_test

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func (w *sessionWindow) expectDraft(t *testing.T, path, text string, dirty bool) {
	t.Helper()
	if got := w.panelText(path); got != text || w.panel.HasUnsavedChanges(path) != dirty {
		t.Errorf("editor %q dirty %v, want %q dirty %v", got, w.panel.HasUnsavedChanges(path), text, dirty)
	}
	if w.draft == nil {
		if dirty {
			t.Errorf("missing host draft %q", text)
		}
	} else if !dirty || w.draft() != text {
		t.Errorf("host retained %q, want %q dirty %v", w.draft(), text, dirty)
	}
}

func TestConflictAfterReattach(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, tc := range []struct {
			name, revision, text string
			resave               bool
		}{
			{"unversioned", "", "B", false},
			{"unrelated", "2", "B", false},
			{"same-version", "3", "B", false},
			{"edited", "2", "D", false},
			{"edited-unversioned", "", "D", false},
			{"requested", "2", "D", true},
			{"requested-original", "2", "B", true},
			{"echo", "3", "B", false},
		} {
			t.Run(path+"/"+tc.name, func(t *testing.T) {
				w := openSession(t, path, true)
				w.save()
				w.leaveDocument()
				doc := &filepanel.Document{Path: path, Revision: "3", Content: "R", Draft: new(w.draft())}
				// Reattaching already persisted bytes adopts the snapshot before
				// the late receipt arrives. The receipt must not revive the draft.
				if tc.name == "echo" {
					doc.Content = "B"
				}
				w.selectDocument(doc)
				clickEditorBody(t, w.Tester, path)
				if tc.text != "B" {
					w.replace(tc.text)
				}
				if tc.resave {
					w.save()
				}
				w.expectWrites(t, 1, "1", "B")
				w.replies[0](tc.revision, nil)
				w.Frame()
				w.Advance(time.Second)
				if tc.name == "echo" {
					w.expectDraft(t, path, "B", false)
					w.expectWrites(t, 1, "1", "B")
					return
				}
				w.expectDraft(t, path, tc.text, true)
				if !tc.resave {
					w.expectWrites(t, 1, "1", "B")
					w.save()
				}
				w.expectWrites(t, 2, "1", tc.text)
				w.replies[1]("4", nil)
				w.Frame()
				w.expectDraft(t, path, tc.text, false)
			})
		}
	}
}

func TestConflictWithdrawalDoesNotWrite(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := mountSession(t, path, true, 760)
			w.selectDocument(&filepanel.Document{Path: path, Revision: "2", Content: "R", Draft: new("B")})
			clickEditorBody(t, w.Tester, path)
			w.onDraft = func() {
				if w.draft == nil {
					w.onDraft = nil
					w.draft = func() string { return "B" }
					w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: path, Revision: "3", Content: "S", Draft: new("B")}})
				}
			}
			w.Key(ui.Cmd, ui.KeyZ)
			w.Frame()
			w.Advance(time.Second)
			w.expectDraft(t, path, "B", true)
			if len(w.requests) != 0 {
				t.Fatalf("unexpected writes %+v", w.requests)
			}
			clickEditorBody(t, w.Tester, path)
			w.save()
			w.expectWrites(t, 1, "1", "B")
			w.replies[0]("", context.Canceled)
			w.Frame()
			w.replace("S")
			w.expectDraft(t, path, "S", false)
			w.Type("X")
			w.Advance(time.Second)
			w.expectWrites(t, 2, "3", "SX")
		})
	}
}

func TestUndoReceiptDuringComposition(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, action := range []string{"cancel", "external", "commit", "external-commit"} {
			t.Run(path+"/"+action, func(t *testing.T) {
				w := openSession(t, path, action == "external-commit")
				w.Key(ui.Cmd, ui.KeyZ)
				w.Frame()
				w.expectDraft(t, path, "A", true)
				w.Key(0, ui.KeyRight)
				w.Compose("wen", 3)
				w.Frame()
				releases, reports := 0, 0
				w.onDraft = func() {
					if w.draft == nil {
						releases++
					} else {
						reports++
					}
				}
				if action == "external" || action == "external-commit" {
					w.selectDocument(&filepanel.Document{Path: path, Revision: "3", Content: "R", Draft: new("A")})
				}
				w.replies[0]("", context.Canceled)
				w.Frame()
				if w.draft == nil || w.draft() != "A" || releases != 0 || reports != 0 {
					t.Errorf("receipt changed draft during composition, reports %d releases %d", reports, releases)
				}
				if action == "commit" || action == "external-commit" {
					w.Type("文")
				} else {
					w.Compose("", 0)
				}
				w.Frame()
				w.Advance(time.Second)
				w.expectWrites(t, 1, "1", "B")
				if action == "commit" || action == "external-commit" {
					w.expectDraft(t, path, "A文", true)
					if action == "external-commit" {
						w.save()
						w.expectWrites(t, 2, "1", "A文")
					}
					if reports != 1 || releases != 0 {
						t.Errorf("reports %d releases %d", reports, releases)
					}
					return
				}
				want := "A"
				if action == "external" {
					want = "R"
				}
				w.expectDraft(t, path, want, false)
				if reports != 0 || releases != 1 {
					t.Errorf("reports %d releases %d", reports, releases)
				}
			})
		}
	}
}

func TestPanelConflictPeerConfirmation(t *testing.T) {
	for _, path := range []string{"doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := mountSession(t, path, true, 760)
			w.selectDocument(&filepanel.Document{Path: path, Revision: "2", Content: "R", Draft: new("B")})
			w.Advance(time.Second)
			w.expectDraft(t, path, "B", true)
			w.panel.Markdown.MarkSavedAs("B")
			w.Frame()
			w.Advance(time.Second)
			w.expectDraft(t, path, "R", false)
			if len(w.requests) != 0 {
				t.Fatalf("unexpected writes %+v", w.requests)
			}
			clickEditorBody(t, w.Tester, path)
			w.replace("C")
			w.Advance(time.Second)
			w.expectDraft(t, path, "C", true)
			w.expectWrites(t, 1, "2", "C")
		})
	}
}

func TestMatchingEditDuringWrite(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := mountSession(t, path, true, 760)
			w.selectDocument(&filepanel.Document{Path: path, Revision: "2", Content: "R", Draft: new("B")})
			clickEditorBody(t, w.Tester, path)
			w.save()
			w.expectWrites(t, 1, "1", "B")
			w.replace("R")
			w.expectDraft(t, path, "R", true)
			releases := 0
			w.onDraft = func() {
				if w.draft == nil {
					releases++
				}
			}
			w.replies[0]("", context.Canceled)
			w.Frame()
			w.expectDraft(t, path, "R", false)
			if releases != 1 {
				t.Errorf("matching edit released %d drafts", releases)
			}
			w.Type("X")
			w.Advance(time.Second)
			w.expectDraft(t, path, "RX", true)
			w.expectWrites(t, 2, "2", "RX")
		})
	}
}
