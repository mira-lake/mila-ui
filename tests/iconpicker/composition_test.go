package iconpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// sameFrame checks both a painted frame and a clock-only Tester step.
func sameFrame(t *testing.T, tt *ui.Tester, ctx *ui.Context) func() {
	t.Helper()
	frame, now := tt.Stats().Frames, ctx.Now()
	return func() {
		t.Helper()
		got, elapsed := tt.Stats().Frames, ctx.Now().Sub(now)
		t.Logf("input frames %d to %d, elapsed %v", frame, got, elapsed)
		if got != frame || elapsed != 0 {
			t.Fatalf("input advanced from frame %d to %d, elapsed %v", frame, got, elapsed)
		}
	}
}

func TestEscapeAfterCompositionBetweenBuildsReturnsFocus(t *testing.T) {
	var state iconpicker.State
	value, changes := ui.NewSignal("folder"), 0
	builds := 0
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		_ = ui.Untrack(ctx.KeysDown)
		builds++
		iconpicker.Picker(value, &state, iconpicker.Options{
			Label: prop.Str("Project"), OnChange: func(string) { changes++ },
		})
	}, testkit.WithSize(380, 450)).Tester
	click(t, tt, ui.RolePopUpButton, "Project")
	tt.Compose("star", 4)
	before := builds
	client := tt.TextInputState().Client
	if client == nil {
		t.Fatal("no active input client")
	}
	if _, marked := client.MarkedRange(); !marked {
		t.Fatal("composition did not start")
	}
	check := sameFrame(t, tt, ctx)
	client.SetMarkedText(nil, "", ui.TextInputRange{})
	client.UnmarkText()
	if _, marked := client.MarkedRange(); marked {
		t.Fatal("composition did not end")
	}
	// The Tester drains posts after key dispatch, before the clock or layout.
	delivered := false
	ctx.Post(func() {
		check()
		delivered = ctx.KeyDown(ui.KeyEscape)
	})
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	if !delivered {
		t.Fatal("Escape did not reach the window")
	}
	if before != builds {
		t.Fatal("unexpected build before Escape")
	}
	tt.Frame()
	if state.Open.Peek() || !tt.Focused("Project") || value.Peek() != "folder" || changes != 0 {
		t.Fatalf("Escape after composition: open=%t trigger focused=%t value=%q changes=%d", state.Open.Peek(), tt.Focused("Project"), value.Peek(), changes)
	}
}

func TestSearchPreeditKeysBetweenBuilds(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{{"Enter", ui.KeyEnter}, {"Down", ui.KeyDown}, {"Escape", ui.KeyEscape}} {
		t.Run(tc.name, func(t *testing.T) {
			cat := makeCatalog(t, iconpicker.Entry{Name: "star"}, iconpicker.Entry{Name: "folder"})
			s := iconpicker.State{Open: ui.NewSignal(true)}
			value, changes := ui.NewSignal("folder"), 0
			var ctx *ui.Context
			tt := testkit.New(t, func() {
				ctx = ui.Current()
				_ = ui.Untrack(ctx.KeysDown)
				iconpicker.Picker(value, &s, iconpicker.Options{Catalog: func() *iconpicker.Catalog { return cat }, OnChange: func(string) { changes++ }})
			}, testkit.WithSize(380, 450)).Tester
			tt.Type("s")
			client := tt.TextInputState().Client
			if client == nil {
				t.Fatal("no active input client")
			}
			check := sameFrame(t, tt, ctx)
			client.SetMarkedText(nil, "ta", ui.TextInputRange{Start: 2, End: 2})
			delivered := false
			ctx.Post(func() {
				check()
				delivered = ctx.KeyDown(tc.key)
				if _, marked := client.MarkedRange(); !marked {
					t.Fatal("key lost the active preedit")
				}
				client.SetMarkedText(nil, "", ui.TextInputRange{})
				client.UnmarkText()
			})
			tt.KeyPress(0, tc.key)
			tt.KeyRelease(0, tc.key)
			if !delivered || !s.Open.Peek() || !tt.Focused("搜索图标") || s.Query.Peek() != "s" || changes != 0 || value.Peek() != "folder" {
				t.Fatalf("candidate key delivered=%t open=%t editing=%t query=%q changes=%d value=%q",
					delivered, s.Open.Peek(), tt.Focused("搜索图标"), s.Query.Peek(), changes, value)
			}
			check = sameFrame(t, tt, ctx)
			client.ReplaceText(nil, "ta")
			ctx.Post(check)
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if s.Open.Peek() || s.Query.Peek() != "sta" || value.Peek() != "star" || changes != 1 || !tt.Focused("图标") {
				t.Fatalf("ordinary confirmation: open=%t query=%q value=%q changes=%d", s.Open.Peek(), s.Query.Peek(), value.Peek(), changes)
			}
		})
	}
}
