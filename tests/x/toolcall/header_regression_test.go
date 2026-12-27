package toolcall_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestGroupSummaryBoundsAndTooltip(t *testing.T) {
	for _, style := range []toolcall.GroupStyle{toolcall.GroupContained, toolcall.GroupSeparated} {
		for _, filtered := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/filters=%t", style, filtered), func(t *testing.T) {
				state := toolcall.NewGroupState()
				state.SetOpen(false)
				failure := ui.NewSignal("1 failed")
				opts := toolcall.GroupOptions{
					Style: style,
					Header: toolcall.Options{
						Name: prop.Str("Run"), Summary: prop.Str("13 calls"),
						Status: prop.Str("Failed"), Elapsed: prop.Str("1.5 s"),
					},
					FailureText: failure.Get,
					Rows:        func() { ui.Text("Row") },
				}
				if filtered {
					opts.Filters = func() []toolcall.GroupFilter { return []toolcall.GroupFilter{{ID: "read", Label: "Read", Count: 1}} }
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(360)).Children(func() { toolcall.Group(state, opts) })
				}, testkit.WithSize(600, 200), testkit.WithReduceMotion(true))
				h.Frame()
				outside := regionPixels(h.Tester, 361, 5, 380, 27)
				for _, text := range []string{"1 failed", "12 tool invocations failed during this operation"} {
					failure.Set(text)
					h.Frame()
					h.Frame()
					r := h.MustFind(text)
					if r.Empty() || r.X+r.W > h.MustFind("Failed").X || !bytes.Equal(outside, regionPixels(h.Tester, 361, 5, 380, 27)) {
						t.Errorf("failure %v overflows into status %v or outside header", r, h.MustFind("Failed"))
					}
					h.MoveTo(r.Center())
					h.Advance(time.Second)
					if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok || !h.HasExactText("13 calls · "+text) {
						t.Errorf("missing count tooltip: %v", h.Texts())
					}
					h.MoveTo(h.MustFind("1.5 s").Center())
					h.Advance(time.Second)
					if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
						t.Error("count tooltip on elapsed time")
					}
				}
				h.ClickAt(h.MustFind(failure.Peek()).Center())
				if !state.IsOpen() {
					t.Error("click on count did not open group")
				}
			})
		}
	}
}

func TestGroupCompactBoundary(t *testing.T) {
	width := ui.NewSignal[float32](459)
	state := toolcall.NewGroupState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(width.Get)).Children(func() {
			toolcall.Group(state, toolcall.GroupOptions{
				Header:  toolcall.Options{Name: prop.Str("Process")},
				Filters: func() []toolcall.GroupFilter { return []toolcall.GroupFilter{{ID: "read", Label: "Read", Count: 1}} },
				Rows:    func() { ui.Text("Row") },
			})
		})
	}, testkit.WithSize(600, 200), testkit.WithReduceMotion(true))
	var name, row float32
	for w := float32(459); w <= 462; w++ {
		width.Set(w)
		h.Frame()
		h.Frame()
		x, y := h.MustFind("Process").X, h.MustFind("Row").X
		if w > 459 && ((name != x) != (w == 460) || (row != y) != (w == 460)) {
			t.Errorf("width %.0f, header %.0f to %.0f and row %.0f to %.0f should change together at 460", w, name, x, row, y)
		}
		name, row = x, y
	}
}

func TestGroupSkipsCallOnlyReaders(t *testing.T) {
	reads := 0
	state := toolcall.NewGroupState()
	testkit.New(t, func() {
		toolcall.Group(state, toolcall.GroupOptions{Header: toolcall.Options{
			Name:           prop.Str("Run"),
			TrailingAction: func() *toolcall.Action { reads++; return nil },
			DiffStats:      func() *toolcall.DiffStats { reads++; return nil },
		}})
	}, testkit.WithReduceMotion(true))
	if reads != 0 {
		t.Errorf("group read call-only fields %d times", reads)
	}
}

func TestDisclosureStatusTooltip(t *testing.T) {
	open := ui.NewSignal(false)
	action := ui.NewSignal(true)
	var mark ui.Element
	h := testkit.New(t, func() {
		toolcall.ToolCall(open, toolcall.Options{
			Name: prop.Str("Run"), Status: prop.Str("Special status"),
			HideStatusText: prop.True, Succeeded: prop.True,
			Detail:     func() { ui.Text("Body") },
			ResultMark: func() { mark = ui.Box().Style(s.Width(12), s.Height(12)) },
			TrailingAction: func() *toolcall.Action {
				if action.Get() {
					return &toolcall.Action{Label: "Copy", Icon: icons.Copy(), OnClick: func() {}}
				}
				return nil
			},
		})
	}, testkit.WithSize(420, 200), testkit.WithReduceMotion(true))
	action.Set(false)
	h.Frame()
	h.Frame()
	pt := mark.LayoutBounds().Center()
	h.MoveTo(pt)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok || !h.HasExactText("Special status") {
		t.Errorf("missing status tooltip: %v", h.Texts())
	}
	h.ClickAt(pt)
	if !open.Peek() {
		t.Fatal("status click did not disclose")
	}
}

func TestDisclosureOutsideClip(t *testing.T) {
	open := ui.NewSignal(false)
	top := ui.NewSignal[float32](160)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(300), s.Height(100), s.Overflow(s.Clip)).Children(func() {
			ui.Column().Style(s.Position(s.Absolute), s.Width(300), s.Top(top.Get)).Children(func() {
				toolcall.ToolCall(open, toolcall.Options{Name: prop.Str("Run"), Detail: func() { ui.Text("Body") }})
			})
		})
	}, testkit.WithSize(440, 220))
	h.Advance(time.Second)
	open.Set(true)
	h.Frame()
	h.Advance(60 * time.Millisecond)
	if h.Animating() || h.FrameRequested() {
		t.Error("offscreen disclosure animating")
	}
	open.Set(false)
	top.Set(0)
	h.Frame()
	h.Advance(time.Second)
	open.Set(true)
	h.Frame()
	h.Advance(32 * time.Millisecond)
	if !h.Animating() {
		t.Error("visible disclosure did not animate")
	}
	top.Set(160)
	h.Frame()
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Error("animation continued outside clip")
	}
	top.Set(0)
	h.Frame()
	h.Frame()
	if !h.HasExactText("Body") || h.Animating() {
		t.Error("detail not settled on return")
	}
}

func TestPendingStatusTakesPrecedenceOverFailure(t *testing.T) {
	for _, kind := range []string{"attention", "soft", "busy"} {
		t.Run(kind, func(t *testing.T) {
			failed := ui.NewSignal(false)
			h := testkit.New(t, func() {
				toolcall.ToolCall(nil, toolcall.Options{
					Name: prop.Str("Run"), Status: prop.Str("Pending"),
					Icon: icons.Terminal(), StatusIcon: icons.Clock,
					Failed: failed.Get, Attention: prop.Flag(kind == "attention"),
					SoftAttention: prop.Flag(kind == "soft"), Busy: prop.Flag(kind == "busy"),
				})
			}, testkit.WithSize(440, 100), testkit.WithReduceMotion(true))
			h.Frame()
			before := bytes.Clone(h.Image().Pix)
			failed.Set(true)
			h.Frame()
			h.Frame()
			if !bytes.Equal(before, h.Image().Pix) {
				t.Fatal("failure changed pending presentation")
			}
		})
	}
}

func TestGroupRevealNotifications(t *testing.T) {
	state := toolcall.NewGroupState()
	ids := ui.NewSignalFunc([]string{"x", "y"}, nil)
	filters, rows := 0, 0
	h := testkit.New(t, func() {
		toolcall.Group(state, toolcall.GroupOptions{Header: toolcall.Options{Name: prop.Str("Run")}, RevealIDs: ids.Get,
			Filters: func() []toolcall.GroupFilter {
				filters++
				return []toolcall.GroupFilter{{ID: "read", Label: "Read", Count: 2}}
			},
			Rows: func() {
				ui.Text(func() string {
					rows++
					if state.Includes("new", "other") {
						return "Visible"
					}
					return "Hidden"
				})
			}})
	}, testkit.WithSize(600, 150), testkit.WithReduceMotion(true))
	if err := h.Click("Read 2"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	filters, rows = 0, 0
	ids.Set([]string{"y", "x"})
	h.Frame()
	if filters != 0 || rows != 0 {
		t.Errorf("reorder read Filters %d times and Includes %d times", filters, rows)
	}
	ids.Set([]string{"y", "x", "new"})
	h.Frame()
	if !h.HasExactText("Visible") {
		t.Fatal("new request was not admitted")
	}
	rows = 0
	ids.Set([]string{"x", "y"})
	h.Frame()
	if filters != 0 || rows != 0 || !state.Includes("new", "other") {
		t.Errorf("removal read Filters %d times and Includes %d times or cleared exception", filters, rows)
	}
}

func TestAnimatedIconSkipsStatusColor(t *testing.T) {
	reads := 0
	h := testkit.New(t, func() {
		toolcall.ToolCall(nil, toolcall.Options{
			Name: prop.Str("Run"), Icon: icons.Layers(), Busy: prop.True,
			StatusColor: func() s.Color { reads++; return s.Color{} },
		})
	}, testkit.WithSize(420, 100))
	h.Advance(time.Second)
	reads = 0
	for range 10 {
		h.Advance(80 * time.Millisecond)
	}
	if reads != 0 {
		t.Errorf("animation read StatusColor %d times", reads)
	}
}

func BenchmarkToolHeaderUpdates(b *testing.B) {
	for _, kind := range []string{"reorder", "elapsed", "summary", "icon", "disclosure"} {
		b.Run(kind, func(b *testing.B) {
			state := toolcall.NewGroupState()
			ids := ui.NewSignalFunc([]string{"x", "y"}, nil)
			value := ui.NewSignal("0")
			open := ui.NewSignal(false)
			reads := 0
			h := testkit.New(b, func() {
				if kind == "reorder" {
					toolcall.Group(state, toolcall.GroupOptions{Header: toolcall.Options{Name: prop.Str("Run")}, RevealIDs: ids.Get,
						Filters: func() []toolcall.GroupFilter {
							reads++
							return []toolcall.GroupFilter{{ID: "read", Label: "Read", Count: 2}}
						},
						Rows: func() {
							for range 20 {
								ui.Text(func() string { reads++; state.Includes("new", "other"); return "Row" })
							}
						}})
					return
				}
				o := toolcall.Options{Name: prop.Str("Run"), Status: prop.Str("Working"), Icon: icons.Layers()}
				switch kind {
				case "elapsed":
					o.Elapsed = value.Get
				case "summary":
					o.Summary = value.Get
				case "icon":
					o.Busy = prop.True
					o.StatusColor = func() s.Color { reads++; return s.Color{} }
				case "disclosure":
					o.Detail = func() { ui.Text("Detail") }
					ui.Column().Style(s.Position(s.Absolute), s.Width(420), s.Top(200)).Children(func() { toolcall.ToolCall(open, o) })
					return
				}
				toolcall.ToolCall(nil, o)
			}, testkit.WithSize(420, 100), testkit.WithReduceMotion(kind != "icon" && kind != "disclosure"))
			if kind == "reorder" {
				if err := h.Click("Read 2"); err != nil {
					b.Fatal(err)
				}
			}
			h.Advance(time.Second)
			reads = 0
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				switch kind {
				case "reorder":
					if i%2 == 0 {
						ids.Set([]string{"y", "x"})
					} else {
						ids.Set([]string{"x", "y"})
					}
				case "summary", "elapsed":
					value.Set(fmt.Sprint(i + 1))
				case "disclosure":
					open.Set(!open.Peek())
				}
				h.Frame()
				if kind == "disclosure" && h.Animating() {
					reads++
				}
			}
			b.ReportMetric(float64(reads)/float64(b.N), "events/op")
		})
	}
}
