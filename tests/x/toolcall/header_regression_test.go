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
	"github.com/mira-lake/mila-ui/ui/theme"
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
				if !state.Open() {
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
	for _, kind := range []string{"attention", "soft", "busy", "busy-frame"} {
		t.Run(kind, func(t *testing.T) {
			failed := ui.NewSignal(false)
			h := testkit.New(t, func() {
				toolcall.ToolCall(nil, toolcall.Options{
					Name: prop.Str("Run"), Status: prop.Str("Pending"),
					Icon: icons.Terminal(), StatusIcon: icons.Clock,
					Failed: failed.Get, Attention: prop.Flag(kind == "attention"),
					SoftAttention:  prop.Flag(kind == "soft"),
					Busy:           prop.Flag(kind == "busy" || kind == "busy-frame"),
					AttentionFrame: prop.Flag(kind == "busy-frame"),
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

func TestHeaderHoverAndInsetFocusRingAcrossAppearances(t *testing.T) {
	cases := []struct {
		name     string
		initOpen bool
		build    func(open *ui.Signal[bool]) ui.Element
	}{
		{
			name: "outlined_collapsed",
			build: func(open *ui.Signal[bool]) ui.Element {
				return toolcall.ToolCall(open, toolcall.Options{
					Style:     toolcall.Outlined,
					Name:      prop.Str("Read"),
					Summary:   prop.Str("a.go"),
					Icon:      icons.FileText(),
					Succeeded: prop.True,
					Detail:    func() { ui.Text("Body") },
				})
			},
		},
		{
			name: "quiet_collapsed",
			build: func(open *ui.Signal[bool]) ui.Element {
				return toolcall.ToolCall(open, toolcall.Options{
					Style:     toolcall.Quiet,
					Name:      prop.Str("Read"),
					Summary:   prop.Str("a.go"),
					Icon:      icons.FileText(),
					Succeeded: prop.True,
					Detail:    func() { ui.Text("Body") },
				})
			},
		},
		{
			name:     "thinking_expanded",
			initOpen: true,
			build: func(open *ui.Signal[bool]) ui.Element {
				return toolcall.Thinking(open, toolcall.ThinkingOptions{
					OriginalSummary:   prop.Str("Check"),
					TranslatedSummary: prop.Str("Check"),
					Succeeded:         prop.True,
					TranslationReady:  prop.True,
					HideStatusText:    prop.True,
					Style:             toolcall.Outlined,
					Detail:            func(toolcall.TranslationView) { ui.Text("Reasoning") },
				})
			},
		},
		{
			name: "group_contained",
			build: func(_ *ui.Signal[bool]) ui.Element {
				st := toolcall.NewGroupState()
				return toolcall.Group(st, toolcall.GroupOptions{
					Header: toolcall.Options{
						Name:      prop.Str("Run"),
						Summary:   prop.Str("2 calls"),
						Icon:      icons.Layers(),
						Succeeded: prop.True,
					},
					Rows: func() { ui.Text("Row") },
				})
			},
		},
	}

	appearances := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}

	for _, tc := range cases {
		for _, ap := range appearances {
			t.Run(fmt.Sprintf("%s/%s/hc=%t", tc.name, ap.Mode, ap.HighContrast), func(t *testing.T) {
				tok := theme.NewAppearance(ap).Tokens()
				open := ui.NewSignal(tc.initOpen)
				disabled := ui.NewSignal(false)
				h := testkit.New(t, func() {
					ui.Column().Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Background(tok.Surface.Canvas),
						s.Padding(16),
					).Children(func() {
						tc.build(open).Disabled(disabled)
					})
				}, testkit.WithSize(460, 180), testkit.WithAppearanceOptions(ap), testkit.WithReduceMotion(true))
				h.Frame()

				hdr := h.MustAccessByRole(ui.RoleDisclosure, "").Bounds
				probe := ui.Point{X: hdr.X + hdr.W - 56, Y: hdr.Y + hdr.H/2}
				outside := ui.Point{X: hdr.X - 8, Y: hdr.Y - 8}

				restPx := h.Image().RGBAAt(int(probe.X), int(probe.Y))
				if ap.Mode == theme.AppearanceBlack {
					wantBlack := testkit.ColorFromStyle(tok.Surface.Canvas)
					if restPx != wantBlack {
						t.Fatalf("OLED rest header fill = %v, want %v", restPx, wantBlack)
					}
				}

				// Hover fills header with Surface.Hover without painting a focus ring.
				h.MoveTo(probe)
				h.Frame()
				wantHover := testkit.ColorFromStyle(tok.Surface.Hover)
				if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantHover {
					t.Fatalf("hovered header fill = %v, want Surface.Hover %v", got, wantHover)
				}
				if wantHover == restPx {
					t.Fatalf("Surface.Hover %v collided with rest fill %v", wantHover, restPx)
				}
				topBand := ui.Rect{X: hdr.X + hdr.W/2 - 6, Y: hdr.Y, W: 12, H: max(tok.Focus.Width, 2) + 4}
				if h.AreaHasColor(topBand, tok.Focus.Ring, 2) {
					t.Errorf("hover state unexpectedly painted Focus.Ring on top edge")
				}

				// Keyboard focus leaves header fill at rest and paints a full 4-side inset focus ring.
				h.MoveTo(outside)
				h.Key(0, ui.KeyTab)
				h.Frame()
				if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != restPx {
					t.Fatalf("focused header fill = %v, want rest fill %v", got, restPx)
				}
				h.AssertInsetFocusRing(hdr)

				// Disabled card must not paint hover fill.
				disabled.Set(true)
				h.Frame()
				h.MoveTo(probe)
				h.Frame()
				if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got == wantHover {
					t.Fatalf("disabled header painted hover fill %v", got)
				}
			})
		}
	}
}

func TestToolCallPendingAsyncInputsDoNotPanic(t *testing.T) {
	t.Run("single-call", func(t *testing.T) {
		var (
			summarySrc *ui.AsyncSource[string]
			statusSrc  *ui.AsyncSource[string]
			busySrc    *ui.AsyncSource[bool]
		)
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			summary, supplySummary := ui.NewAsyncSource[string]()
			status, supplyStatus := ui.NewAsyncSource[string]()
			busy, supplyBusy := ui.NewAsyncSource[bool]()
			summarySrc, statusSrc, busySrc = supplySummary, supplyStatus, supplyBusy
			toolcall.ToolCall(open, toolcall.Options{
				Name:          prop.Str("Read"),
				Icon:          icons.FileSearch(),
				Summary:       summary.Get,
				Status:        status.Get,
				Busy:          busy.Get,
				OnOpenSummary: func() {},
				TrailingAction: func() *toolcall.Action {
					return &toolcall.Action{
						Icon:    icons.Check(),
						Label:   "Open",
						OnClick: func() {},
					}
				},
				Detail: func() { ui.Text("Body") },
			})
		}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))

		// Frame while all async inputs are pending must not panic.
		h.Frame()

		summarySrc.Resolve("main.go")
		statusSrc.Resolve("Done")
		busySrc.Resolve(false)
		h.Frame()
		h.Frame()
		if !h.HasText("main.go") || !h.HasText("Done") {
			t.Fatalf("resolved async toolcall missing text: %v", h.Texts())
		}
	})

	t.Run("group", func(t *testing.T) {
		var (
			summarySrc *ui.AsyncSource[string]
			statusSrc  *ui.AsyncSource[string]
		)
		st := toolcall.NewGroupState()
		h := testkit.New(t, func() {
			summary, supplySummary := ui.NewAsyncSource[string]()
			status, supplyStatus := ui.NewAsyncSource[string]()
			summarySrc, statusSrc = supplySummary, supplyStatus
			toolcall.Group(st, toolcall.GroupOptions{
				Header: toolcall.Options{
					Name:    prop.Str("Batch"),
					Icon:    icons.FileSearch(),
					Summary: summary.Get,
					Status:  status.Get,
				},
				Rows: func() { ui.Text("Row") },
			})
		}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))

		h.Frame()
		summarySrc.Resolve("2 calls")
		statusSrc.Resolve("Complete")
		h.Frame()
		h.Frame()
		if !h.HasText("2 calls") || !h.HasText("Complete") {
			t.Fatalf("resolved async group missing text: %v", h.Texts())
		}
	})
}
