package toolcall_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestToolCallHeaderMetadataReservesMeasuredWidth(t *testing.T) {
	width := ui.NewSignal[float32](16)
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420)).Children(func() {
			toolcall.ToolCall(open, toolcall.Options{
				Name: prop.Str("Permission"), Summary: prop.Str("Run command"), Icon: icons.Shield(),
				Status: prop.Str("Approval needed"), CompactStatus: prop.Str("Approve"), Elapsed: prop.Str("0.7 s"),
				// Keep the default dot's full status label out of text lookups.
				StatusIcon: func() *ui.SVG { return icons.Shield() },
				HeaderMetadata: func() {
					ui.Box().Style(s.Width(width.Get), s.Height(14))
				},
				Detail: func() { ui.Text("Details") },
			})
		})
	}, testkit.WithSize(580, 100), testkit.WithReduceMotion(true))
	tt := h.Tester
	for _, step := range []struct {
		width          float32
		status, absent string
	}{
		{16, "Approval needed", "Approve"},
		{178, "Approve", "Approval needed"},
		{16, "Approval needed", "Approve"},
	} {
		width.Set(step.width)
		tt.Frame()
		tt.Frame()
		status, hasStatus := tt.Find(step.status)
		elapsed, hasElapsed := tt.Find("0.7 s")
		if !hasStatus || status.Empty() || !hasElapsed || elapsed.Empty() || tt.HasExactText(step.absent) {
			t.Fatalf("metadata width %g: want %q and elapsed time, got %v", step.width, step.status, tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Permission Run command Approval needed 0.7 s"); !ok {
			t.Fatalf("metadata width %g: lost full disclosure label", step.width)
		}
	}
}

func TestToolCallDisclosureCompactTooltips(t *testing.T) {
	for _, tc := range []struct {
		tip, compact string
		width        float32
	}{
		{"Approval needed", "Approve", 260},
		{"Permission", "", 240},
	} {
		t.Run(tc.tip, func(t *testing.T) {
			open := ui.NewSignal(false)
			changes := 0
			h := testkit.New(t, func() {
				ui.Watch(open.Get, func(now, prev bool) {
					if now != prev {
						changes++
					}
				})
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8)).Children(func() {
					var compactProp prop.Text
					if tc.compact != "" {
						compactProp = prop.Str(tc.compact)
					}
					toolcall.ToolCall(open, toolcall.Options{
						Style: toolcall.Outlined,
						Name:  prop.Str("Permission"), NameWidth: 96, Icon: icons.Shield(),
						Summary: prop.Str("Run a 6-line command"), Status: prop.Str("Approval needed"),
						CompactStatus: compactProp, Elapsed: prop.Str("0.7 s"), Attention: prop.True,
						Detail: func() { ui.Text("Details") },
					})
				})
			}, testkit.WithSize(tc.width, 120), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()
			row, ok := tt.AccessByRole(ui.RoleDisclosure, "Permission Run a 6-line command Approval needed 0.7 s")
			elapsed, hasElapsed := tt.Find("0.7 s")
			if !ok || !hasElapsed {
				t.Fatalf("missing disclosure or elapsed time: %v", tt.Texts())
			}
			// When the name disappears, the leading icon carries its tooltip.
			pt := ui.Point{X: row.Bounds.X + 14, Y: row.Bounds.Center().Y}
			if tc.compact != "" {
				pill, ok := tt.Find(tc.compact)
				if !ok {
					t.Fatalf("missing compact pill: %v", tt.Texts())
				}
				pt = pill.Center()
			} else if tt.HasExactText("Permission") {
				t.Fatal("expected icon-only title")
			}
			tt.MoveTo(elapsed.Center())
			tt.Advance(time.Second)
			if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
				t.Fatal("tooltip extended to elapsed time")
			}
			tt.MoveTo(pt)
			tt.Advance(time.Second)
			// The built-in tooltip renders its text in a child of the tooltip layer.
			tip, shown := tt.AccessByRole(ui.RoleTooltip, "")
			label, found := tt.Find(tc.tip)
			if !shown || tip.Offscreen || !found || label.Empty() || !tip.Bounds.Contains(label.Center()) {
				t.Fatalf("missing %q tooltip at %v: %v", tc.tip, pt, tt.Texts())
			}
			tt.ClickAt(pt)
			if changes != 1 || !open.Peek() || !tt.HasExactText("Details") {
				t.Fatalf("click on tooltip target: changes=%d open=%t texts=%v", changes, open.Peek(), tt.Texts())
			}
		})
	}
}

func TestToolCallTrailingActionRemovalAndLiveSwap(t *testing.T) {
	open := ui.NewSignal(false)
	source := ui.NewSignal("first")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			toolcall.ToolCall(open, toolcall.Options{
				Name: prop.Str("Read"), Summary: prop.Str("main.go"), Status: prop.Str("Done"),
				Detail: func() { ui.Text("body") },
				TrailingAction: func() *toolcall.Action {
					text := source.Get()
					if text == "" {
						return nil
					}
					return &toolcall.Action{
						Label: "Copy", Icon: icons.Copy(),
						OnClick: func() { ui.Current().WriteClipboard(text) },
					}
				},
			})
		})
	}, testkit.WithSize(420, 100), testkit.WithReduceMotion(true))
	tt := h.Tester
	copyButton, ok := tt.AccessByRole(ui.RoleButton, "Copy")
	if !ok {
		t.Fatal("missing copy button")
	}
	pt := rectCenter(copyButton.Bounds)
	tt.SetClipboard("unchanged")

	// Removing and restoring the action mid-press remounts the slot and cancels the press.
	tt.Press(pt, 0)
	source.Set("")
	tt.Frame()
	source.Set("third")
	tt.Frame()
	tt.Release(pt)
	if got := tt.Clipboard(); got != "unchanged" || open.Peek() {
		t.Fatalf("press survived action removal: clipboard=%q open=%t", got, open.Peek())
	}

	// Updating payload in place without removing the action invokes the latest callback.
	tt.Press(pt, 0)
	source.Set("latest")
	tt.Release(pt)
	if got := tt.Clipboard(); got != "latest" || open.Peek() {
		t.Fatalf("copy after remount: clipboard=%q open=%t", got, open.Peek())
	}
}

func TestToolCallTruncatedSummary(t *testing.T) {
	const summary = "Write a very long path with a file name at the end of the summary"
	for _, kind := range []string{"static", "disclosure"} {
		t.Run(kind, func(t *testing.T) {
			text := ui.NewSignal(summary)
			h := testkit.New(t, func() {
				o := toolcall.Options{Name: prop.Str("Edit"), Summary: text.Get}
				var open *ui.Signal[bool]
				if kind == "disclosure" {
					open = ui.NewSignal(false)
					o.Detail = func() { ui.Text("Details") }
				}
				toolcall.ToolCall(open, o)
			}, testkit.WithSize(280, 160), testkit.WithReduceMotion(true))
			h.Frame()
			h.Frame()
			r, ok := h.Find(summary)
			if !ok {
				t.Fatal("missing summary")
			}
			h.MoveTo(ui.Point{X: r.X + 10, Y: r.Center().Y})
			h.Advance(time.Second)
			if tip, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Name != summary {
				t.Fatalf("hover did not reveal the full summary at %v: %v", r, h.Texts())
			}
			h.MoveTo(ui.Point{})
			text.Set("short")
			h.Frame()
			h.Frame()
			short, ok := h.Find("short")
			if !ok {
				t.Fatal("missing short summary")
			}
			h.MoveTo(short.Center())
			h.Advance(time.Second)
			if tip, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
				t.Fatalf("unexpected tooltip on short summary: %q", tip.Name)
			}
		})
	}
}

func TestToolCallHiddenSummary(t *testing.T) {
	const summary = "Write a very long path with a file name at the end of the summary"
	status := ui.NewSignal("")
	h := testkit.New(t, func() {
		toolcall.ToolCall(ui.NewSignal(false), toolcall.Options{
			Name: prop.Str("Edit"), Summary: prop.Str(summary), Elapsed: prop.Str("1.5 s"),
			Status: status.Get, Detail: func() { ui.Text("Details") },
		})
	}, testkit.WithSize(170, 160), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()
	r, ok := h.Find(summary)
	if !ok {
		t.Fatal("missing summary")
	}
	status.Set("Waiting for approval")
	h.Frame()
	h.Frame()
	if _, ok := h.Find(summary); ok {
		t.Fatal("summary still visible")
	}
	h.MoveTo(r.Center())
	h.Advance(time.Second)
	if tip, ok := h.AccessByRole(ui.RoleTooltip, ""); ok && tip.Name == summary {
		t.Fatal("hidden summary still responds to hover")
	}
}
