package filepanel_test

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestDocumentTransitionRichComposition(t *testing.T) {
	var st filepanel.State
	var saved []string
	data := filepanel.Data{Document: &filepanel.Document{Path: "a.md", Content: "a"}}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{Prefs: &filepanel.Prefs{TreeClosed: true, AutoSave: true}, OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
		saved = append(saved, req.Content)
		complete("", nil)
	}}, theme.AppearanceLight, 760, 560, "en")
	clickEditorBody(t, tt, "a.md")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("B")
	tt.Frame()
	tt.Compose("ni", 2)
	tt.Frame()
	if !st.Markdown.Composing() {
		t.Fatal("composition did not start")
	}
	tt.Advance(time.Second)
	tt.Frame()
	if len(saved) > 0 {
		t.Errorf("save while composing %q", saved)
	}
	tt.Type("你")
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if len(saved) != 1 || saved[0] != "B你" {
		t.Errorf("committed saves %q", saved)
	}
	data.Document = &filepanel.Document{Path: "other.go"}
	st.Refresh()
	tt.Frame()
	if st.Markdown.Markdown() != "" {
		t.Error("retained previous editor")
	}
}

func TestDocumentTransitionSourceComposition(t *testing.T) {
	var st filepanel.ViewState
	var saved []string
	prefs := &filepanel.Prefs{AutoSave: true, DisablePreview: true}
	doc := ui.NewSignal(&filepanel.Document{Path: "a.svg", Content: "a", Image: icons.Image()})
	tt := panelTester(t, func() {
		filepanel.View(&st, doc, filepanel.ViewOptions{Prefs: prefs, OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
			saved = append(saved, req.Content)
			complete("", nil)
		}})
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, "a.svg")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Compose("ni", 2)
	tt.Frame()
	prefs.DisablePreview = false
	st.Refresh()
	tt.Frame()
	prefs.DisablePreview = true
	st.Refresh()
	tt.Frame()
	clickEditorBody(t, tt, "a.svg")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("B")
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if len(saved) != 1 || saved[0] != "B" {
		t.Errorf("save after composition %q", saved)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if st.Code.Buffer.String() != "a" {
		t.Errorf("undo after composition %q", st.Code.Buffer.String())
	}
}

func TestDocumentTransitionDisabled(t *testing.T) {
	var st filepanel.ViewState
	var saves int
	disabled := ui.NewSignal(false)
	doc := ui.NewSignal(&filepanel.Document{Path: "a.go", Content: "a"})
	tt := panelTester(t, func() {
		ui.Column().Disabled(disabled.Get).Children(func() {
			filepanel.View(&st, doc, filepanel.ViewOptions{Prefs: &filepanel.Prefs{AutoSave: true}, OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
				saves++
				complete("", nil)
			}})
		})
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, "a.go")
	tt.Type("B")
	tt.Frame()
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if saves != 0 {
		t.Error("saved while disabled")
	}
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if saves != 1 {
		t.Errorf("resumed saves %d", saves)
	}
}

func TestDocumentTransitionHighlight(t *testing.T) {
	var st filepanel.State
	data := filepanel.Data{Document: &filepanel.Document{Path: "a.go", Content: "a", Reveal: &filepanel.Location{Line: 1}}}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{}, theme.AppearanceLight, 760, 560, "en")
	if len(st.Code.LineBackgrounds) != 1 {
		t.Fatal("no highlight")
	}
	st.Code.LineBackgrounds = append([]editor.LineBackground{{First: 2, Last: 2}}, st.Code.LineBackgrounds...)
	tt.Advance(2 * time.Second)
	tt.Frame()
	if len(st.Code.LineBackgrounds) != 1 || st.Code.LineBackgrounds[0].First != 2 {
		t.Errorf("after expiry %v", st.Code.LineBackgrounds)
	}
}

func TestDocumentTransitionNotice(t *testing.T) {
	for _, height := range []int{560, 150} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			var st filepanel.State
			data := filepanel.Data{Document: &filepanel.Document{Path: "a.svg", Content: "a"}}
			tt := newFilesTester(t, &st, &data, &filepanel.Options{Prefs: &filepanel.Prefs{TreeClosed: true}}, theme.AppearanceLight, 900, height, "en")
			if a, ok := tt.AccessByRole(ui.RoleButton, "View source"); height == 560 && (!ok || a.Bounds.Y < 280) {
				t.Errorf("short notice not centered %v", a.Bounds)
			}
			for i := 0; i < 15; i++ {
				tt.Key(0, ui.KeyTab)
				tt.Frame()
				if tt.Focused("View source") {
					break
				}
			}
			if height == 560 {
				tt.Resize(900, 150)
			}
			tt.Frame()
			tt.Frame()
			if a, ok := tt.AccessByRole(ui.RoleButton, "View source"); !ok || !a.Focused || a.Bounds.H < 28 {
				t.Errorf("notice action missing or clipped on focus: visible=%v focused=%v bounds=%v", ok, a.Focused, a.Bounds)
			}
		})
	}
}

func TestDocumentTransitionNoticeWrappedActions(t *testing.T) {
	var st filepanel.State
	data := filepanel.Data{Document: &filepanel.Document{Path: "a.html", Content: "a"}}
	opts := filepanel.Options{Width: 260, Prefs: &filepanel.Prefs{TreeClosed: true}, OnOpenInTab: func(string) {}}
	tt := newFilesTester(t, &st, &data, &opts, theme.AppearanceLight, 260, 150, "en")
	for i := 0; i < 15; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if tt.Focused("Open in main tab") {
			break
		}
	}
	for _, height := range []int{150, 110} {
		if height != 150 {
			tt.Resize(260, float32(height))
		}
		tt.Frame()
		tt.Frame()
		if a, ok := tt.AccessByRole(ui.RoleButton, "Open in main tab"); !ok || !a.Focused || a.Bounds.H < 28 {
			t.Errorf("height %d: focused action missing or clipped: visible=%v focused=%v bounds=%v", height, ok, a.Focused, a.Bounds)
		}
	}
}

func TestDocumentTransitionPreviewTitle(t *testing.T) {
	w := openFileInput(t, false, "main.go", "a", true)
	w.Type("B")
	w.Frame()
	w.Frame()
	a := w.Image()
	w.panel.Refresh()
	w.Frame()
	if n := diffCountInRect(a, w.Image(), image.Rect(29, 44, 85, 60)); n != 0 {
		t.Errorf("late title redraw %d", n)
	}
}

func TestDocumentTransitionEmptyTree(t *testing.T) {
	var st filepanel.State
	data := filepanel.Data{}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{Width: 330}, theme.AppearanceLight, 330, 560, "en")
	clickNamed(t, tt, "Show or hide file tree")
	data.Document = &filepanel.Document{Path: "a.go", Content: "a"}
	st.Refresh()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "a.go"); !ok {
		t.Fatal("empty tree toggle hid next document")
	}
}

func TestDocumentTransitionOverflow(t *testing.T) {
	var st filepanel.State
	path := strings.Repeat("long", 40) + ".go"
	data := filepanel.Data{Document: &filepanel.Document{Path: path}, OpenFiles: []string{path, "another.go", "last.go"}}
	tt := newFilesTester(t, &st, &data, &filepanel.Options{OnCloseFile: func(string) {}}, theme.AppearanceLight, 224, 560, "en")
	clickNamed(t, tt, "All open files")
	tt.Frame()
	var pick, closeButton ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role != ui.RoleButton || a.Bounds.Y < 34 {
			continue
		}
		if a.Name == path && a.Bounds.X > pick.X {
			pick = a.Bounds
		}
		if strings.HasSuffix(a.Name, ": "+path) {
			closeButton = a.Bounds
		}
	}
	if pick.W == 0 || closeButton.W == 0 || pick.X+pick.W > closeButton.X || closeButton.X+closeButton.W > 224 {
		t.Fatalf("overflow pick %v, close %v", pick, closeButton)
	}
}

func BenchmarkRetainedDocumentPaint(b *testing.B) {
	for _, source := range []bool{true, false} {
		b.Run(map[bool]string{true: "source", false: "rich"}[source], func(b *testing.B) {
			var st filepanel.ViewState
			if source {
				st.Markdown.SetMode(markdowneditor.ModeSource)
			}
			doc := ui.NewSignal(&filepanel.Document{Path: "a.md", Content: strings.Repeat("paragraph\n\n", 150)})
			var root ui.Element
			tt := panelTester(b, func() { root = filepanel.View(&st, doc, filepanel.ViewOptions{RetainOnUnmount: true}) }, 760, 560)
			tt.Frame()
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				root.Repaint()
				tt.Frame()
			}
		})
	}
}
