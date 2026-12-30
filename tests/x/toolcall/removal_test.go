package toolcall_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestRemovedActionReturnsToDisclosure(t *testing.T) {
	for _, label := range []string{"Open diff", "Open file"} {
		t.Run(label, func(t *testing.T) {
			act := ui.NewSignal(&toolcall.Action{Icon: icons.FileDiff(), Label: "Open diff", OnClick: func() {}})
			summary := ui.NewSignal("file.go")
			h := testkit.New(t, func() {
				toolcall.ToolCall(ui.NewSignal(false), toolcall.Options{
					Detail:           func() { ui.Text("Detail") },
					Style:            toolcall.Outlined,
					Name:             prop.Str("Edit"),
					Summary:          summary.Get,
					OpenSummaryLabel: prop.Str("Open file"),
					OnOpenSummary:    func() {},
					Icon:             icons.FilePenLine(),
					Succeeded:        prop.True,
					TrailingAction:   act.Get,
				})
			}, testkit.WithSize(640, 360), testkit.WithReduceMotion(true))
			h.MustFocus(label)
			if label == "Open diff" {
				act.Set(nil)
			} else {
				summary.Set("")
			}
			h.SettleFrames(4)
			for _, a := range h.AccessAll() {
				if a.Role == ui.RoleDisclosure && a.Focused {
					return
				}
			}
			t.Fatal("expected focus on disclosure")
		})
	}
}

func TestRemovedFilterReturnsToDisclosure(t *testing.T) {
	g := toolcall.NewGroupState()
	filters := []toolcall.GroupFilter{{ID: "r", Label: "Read", Count: 1}}
	fs := ui.NewSignalFunc(filters, nil)
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			toolcall.Group(g, toolcall.GroupOptions{
				Header:  toolcall.Options{Name: prop.Str("Tools")},
				Filters: fs.Get,
				Rows:    func() { ui.Button("Row") },
			})
			ui.Button("After")
		})
	}, testkit.WithSize(660, 520), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeySpace)
	if g.Filter() != "r" {
		t.Fatal("Space did not select filter")
	}
	fs.Set(nil)
	h.Frame()
	focused := false
	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleDisclosure && a.Focused {
			focused = true
		}
	}
	if !focused {
		t.Fatal("header lost focus")
	}
	fs.Set(filters)
	h.Frame()
	h.Key(0, ui.KeyTab)
	h.MustFocus("After")
	fs.Set(nil)
	h.Frame()
	if !h.Focused("After") {
		t.Fatal("header stole focus")
	}
}

func TestCollapsedDetailReturnsToDisclosure(t *testing.T) {
	for _, mode := range []string{"pointer", "keyboard", "elsewhere"} {
		t.Run(mode, func(t *testing.T) {
			open := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					toolcall.ToolCall(open, toolcall.Options{Name: prop.Str("Question"), Detail: func() {
						ui.Button("Answer").OnClick(func() { open.Set(false) })
					}})
					ui.Button("After")
				})
			}, testkit.WithSize(640, 360))
			h.MustFocus("Answer")
			switch mode {
			case "elsewhere":
				h.MustFocus("After")
				open.Set(false)
				h.Frame()
				if !h.Focused("After") {
					t.Fatal("collapse stole focus")
				}
				return
			case "keyboard":
				h.Key(0, ui.KeyEnter)
			case "pointer":
				h.MustClick("Answer")
			}
			if open.Peek() {
				t.Fatal("answer did not close detail")
			}
			for _, a := range h.AccessAll() {
				if a.Role == ui.RoleDisclosure && a.Focused {
					h.Key(0, ui.KeyTab)
					if !h.Focused("After") {
						t.Fatal("Tab skipped next control")
					}
					return
				}
			}
			t.Fatal("collapse lost focus")
		})
	}
}
