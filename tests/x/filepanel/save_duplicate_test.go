package filepanel_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestRepeatedSavePublication(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
			for _, name := range []string{"first-published-last-canceled", "last-published-earlier-replies", "cancel-before-replies", "older-during-third", "older-after-second", "rollback-after-second", "rollback-after-fourth"} {
				t.Run(surface+"/"+path+"/"+name, func(t *testing.T) {
					w := newDraftWindow(t, surface == "view", true, path)
					w.save()
					if name == "cancel-before-replies" {
						w.replace("C")
						w.save()
						w.replace("B")
						w.save()
						w.expectWrites(t, 1, "1", "B")
						w.replies[0]("", context.Canceled)
						w.Advance(time.Second)
						w.expectWrites(t, 1, "1", "B")
						w.save()
						w.expectWrites(t, 2, "1", "B")
						return
					}
					check := func(text string, dirty bool) {
						t.Helper()
						w.Frame()
						var value string
						source, md := &w.view.Code, &w.view.Markdown
						modified := w.view.HasUnsavedChanges()
						if surface == "panel" {
							source, md = &w.panel.Code, &w.panel.Markdown
							modified = w.panel.HasUnsavedChanges(path)
						}
						if path == "doc.go" {
							value = source.Buffer.String()
						} else {
							value = md.Markdown()
						}
						if value != text || modified != dirty {
							t.Fatalf("draft = %q, dirty=%v, want %q dirty=%v", value, modified, text, dirty)
						}
						if path != "rich.md" {
							if path == "doc.md" {
								source = md.SourceState()
							}
							if !source.Buffer.CanUndo() || source.Buffer.Modified() != dirty {
								t.Fatal("lost undo or wrong saved snapshot")
							}
						}
					}
					check("B", true)
					if name == "first-published-last-canceled" {
						w.publish("2", "B")
						check("B", true)
					}
					w.replace("C")
					w.save()
					w.expectWrites(t, 1, "1", "B")
					w.replies[0]("2", nil)
					check("C", true)
					w.expectWrites(t, 2, "2", "C")
					if name == "rollback-after-second" {
						w.publish("3", "C")
						check("C", true)
					}
					w.replies[1]("3", nil)
					check("C", false)
					w.replace("B")
					check("B", true)
					if name == "older-after-second" || name == "rollback-after-second" {
						w.publish("2", "B")
						check("B", true)
					}
					w.save()
					w.expectWrites(t, 3, "3", "B")
					switch name {
					case "first-published-last-canceled":
						w.replies[2]("", context.Canceled)
						check("B", true)
						w.Advance(time.Second)
						w.expectWrites(t, 3, "3", "B")
						w.publish("3", "C")
						check("B", true)
						w.replace("D")
						w.Advance(time.Second)
						w.expectWrites(t, 4, "3", "D")
						return
					case "older-during-third":
						w.publish("2", "B")
						check("B", true)
					case "last-published-earlier-replies":
						w.publish("4", "B")
						check("B", true)
					}
					w.replies[2]("4", nil)
					check("B", false)
					w.replies[0]("2", nil)
					w.replies[1]("3", nil)
					check("B", false)
					count := 3
					if name == "rollback-after-fourth" {
						w.replace("D")
						w.save()
						w.expectWrites(t, 4, "4", "D")
						w.publish("5", "D")
						w.Frame()
						w.replies[3]("5", nil)
						check("D", false)
						w.publish("2", "B")
						w.Frame()
						w.replies[2]("4", nil)
						check("D", false)
						count++
					}
					if path == "doc.go" {
						if surface == "view" {
							w.view.Code.Buffer.EndGroup()
						} else {
							w.panel.Code.Buffer.EndGroup()
						}
					} else if path == "doc.md" {
						if surface == "view" {
							w.view.Markdown.SourceState().Buffer.EndGroup()
						} else {
							w.panel.Markdown.SourceState().Buffer.EndGroup()
						}
					}
					w.replace("end")
					w.Advance(time.Second)
					w.expectWrites(t, count+1, strconv.Itoa(count+1), "end")
					w.Key(ui.Cmd, ui.KeyZ)
					w.Frame()
					if !w.dirtyState(surface) {
						t.Fatal("undo lost protection before the last write settled")
					}
					w.replies[count]("", context.Canceled)
					w.Frame()
					if w.dirtyState(surface) {
						t.Fatal("undo missed last confirmed snapshot")
					}
				})
			}
		}
	}
}

func TestDelayedSaveEcho(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
			for _, dirty := range []bool{true, false} {
				t.Run(surface+"/"+path+"/later-reply-before-earlier-publication/dirty="+strconv.FormatBool(dirty), func(t *testing.T) {
					w := openDraftWindow(t, surface == "view", true, path, "A")
					w.replace("B")
					w.save()
					w.expectWrites(t, 1, "1", "B")
					w.replies[0]("2", nil)
					w.Frame()
					w.replace("C")
					w.save()
					w.expectWrites(t, 2, "2", "C")
					w.replies[1]("3", nil)
					w.Frame()
					if dirty {
						w.replace("D")
					}
					for _, d := range []filepanel.Document{{Revision: "2", Content: "B"}, {Revision: "3", Content: "C"}} {
						w.publish(d.Revision, d.Content)
						w.Frame()
						want := "C"
						if dirty {
							want = "D"
						}
						var got string
						if surface == "view" {
							got = fileViewText(&w.view, path)
						} else if path == "doc.go" {
							got = w.panel.Code.Buffer.String()
						} else {
							got = w.panel.Markdown.Markdown()
						}
						if got != want || w.dirtyState(surface) != dirty {
							t.Fatalf("publication %s: text %q dirty %v", d.Revision, got, w.dirtyState(surface))
						}
					}
					if !dirty {
						w.replace("D")
					}
					w.Advance(time.Second)
					w.expectWrites(t, 3, "3", "D")
				})
			}
		}
	}
}
