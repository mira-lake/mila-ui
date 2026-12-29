package filepanel_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func (w *sessionWindow) recordDrafts() *[]string {
	var events []string
	w.onDraft = func() {
		if w.draft == nil {
			events = append(events, "release")
		} else {
			events = append(events, w.draft())
		}
	}
	return &events
}

func TestRepeatedDraftText(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, base := range []string{"A", "C"} {
			t.Run(path+"/"+base, func(t *testing.T) {
				w := mountPanelDocument(t, &filepanel.Document{Path: path, Revision: "1", Content: "A", Draft: new("B")}, false, 760)
				events := w.recordDrafts()
				w.replace(base)
				want := []string{"release", "BX"}
				if base == "C" {
					w.save()
					w.expectWrites(t, 1, "1", "C")
					w.replies[0]("", nil)
					w.Frame()
					want = append([]string{"C"}, want...)
				}
				w.expectDraft(t, path, base, false)
				w.data.Set(&filepanel.Data{OpenFiles: []string{path, "other.go"}, Document: &filepanel.Document{Path: "other.go"}})
				w.Frame()
				w.draft = func() string { return "B" }
				w.selectDocument(&filepanel.Document{Path: path, Revision: "1", Content: base, Draft: new("B")})
				w.expectDraft(t, path, "B", true)
				clickEditorBody(t, w.Tester, path)
				w.Key(ui.Cmd, ui.KeyEnd)
				w.Type("X")
				w.Frame()
				w.expectDraft(t, path, "BX", true)
				if !slices.Equal(*events, want) {
					t.Fatalf("notifications %v, want %v", *events, want)
				}
			})
		}
	}
}

func TestObservedDraftAfterReceipt(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, source := range []string{"import", "conflict", "remount"} {
			for _, hidden := range []bool{false, true} {
				for _, rev := range []string{"3", ""} {
					t.Run(fmt.Sprintf("%s/%s/hidden=%t/rev=%s", path, source, hidden, rev), func(t *testing.T) {
						d := &filepanel.Document{Path: path, Revision: "1", Content: "A", Draft: new("B")}
						var w *sessionWindow
						if source == "import" {
							w = mountPanelDocument(t, d, true, 760)
						} else {
							w = mountSession(t, path, true, 760)
							if source == "conflict" {
								d.Content, d.Revision = "R", "2"
								w.selectDocument(d)
							} else {
								w.visible.Set(false)
								w.Frame()
								w.selectDocument(d)
								w.visible.Set(true)
								w.Frame()
							}
							clickEditorBody(t, w.Tester, path)
						}
						events := w.recordDrafts()
						w.replace("C")
						w.save()
						w.expectWrites(t, 1, "1", "C")
						if hidden {
							w.visible.Set(false)
							w.Frame()
						}
						w.replies[0](rev, nil)
						w.Frame()
						if !hidden {
							w.visible.Set(false)
							w.Frame()
						}
						w.visible.Set(true)
						w.Frame()
						w.Advance(time.Second)
						w.expectDraft(t, path, "C", false)
						if !slices.Equal(*events, []string{"C", "release"}) {
							t.Errorf("notifications %v", *events)
						}
						w.expectWrites(t, 1, "1", "C")
					})
				}
			}
		}
	}
}

func TestDraftWithoutListenerAfterReceipt(t *testing.T) {
	for _, rev := range []string{"1", "2"} {
		t.Run(rev, func(t *testing.T) {
			w := openFileWindow(t, false, true, &filepanel.Document{Path: "doc.go", Revision: "1", Content: "A", Draft: new("B")})
			w.replace("C")
			w.save()
			w.expectWrites(t, 1, "1", "C")
			w.replies[0]("2", nil)
			w.Frame()
			w.leaveDocument()
			d := &filepanel.Document{Path: "doc.go", Revision: rev, Content: "A", Draft: new("B")}
			if rev == "2" {
				d.Content = "C"
			}
			w.selectDocument(d)
			w.Advance(time.Second)
			if rev == "1" {
				w.expectWrites(t, 1, "1", "C")
			} else {
				w.expectWrites(t, 2, "2", "B")
			}
		})
	}
}

func TestUnversionedConfirmationAfterPreedit(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			w := openSession(t, path, true)
			w.replies[0]("", nil)
			w.Frame()
			w.Key(ui.Cmd, ui.KeyA)
			w.Compose("pin", 3)
			w.Frame()
			w.visible.Set(false)
			w.Frame()
			w.visible.Set(true)
			w.Frame()
			w.Advance(time.Second)
			w.expectDraft(t, path, "B", false)
			w.expectWrites(t, 1, "1", "B")
		})
	}
}
