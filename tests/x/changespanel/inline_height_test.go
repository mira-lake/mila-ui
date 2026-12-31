package changespanel_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestInlineNoteFitsBody(t *testing.T) {
	snapshot := func(body string) *changespanel.Data {
		return &changespanel.Data{
			Files: []changespanel.File{{Path: "a", OldText: "prior\nold line\nfollowing", NewText: "prior\nnew line\nfollowing"}},
			Notes: []changespanel.ReviewNote{{ID: "n", Path: "a", Line: 2, Body: body}},
		}
	}
	long := strings.Repeat("Please check this change before merging.\n", 5) + "Last line."
	src := ui.NewSignal(snapshot(long))
	var state changespanel.State
	state.ExpandAll(src.Peek().Files)
	prefs := &changespanel.Prefs{IndexClosed: true}
	tt := panelTester(t, func() {
		changespanel.Panel(&state, src, changespanel.Options{Prefs: prefs, OnDeleteNote: func(string) {}})
	}, 800, 1000)
	check := func() float32 {
		t.Helper()
		for range 6 {
			tt.Frame()
		}
		body, ok := tt.Find(src.Peek().Notes[0].Body)
		if !ok {
			t.Fatal("missing current note body")
		}
		before := findAccessLineContaining(t, tt, "new line")
		after := findAccessLineContaining(t, tt, "following")
		height := after.Y - before.Y - before.H
		if prefs.SplitMode == changespanel.DiffSplitSideBySide {
			var count int
			for _, line := range tt.AccessAll() {
				if strings.Contains(line.Name, "following") && line.Bounds.H > 0 {
					count++
					if line.Bounds.Y != after.Y {
						t.Fatalf("split lines misaligned: %+v and %+v", after, line.Bounds)
					}
				}
			}
			if count != 2 {
				t.Fatalf("got %d following lines in split view, want 2", count)
			}
		}
		if height < body.H || body.Y < before.Y+before.H || body.Y+body.H+theme.SpaceMicro > after.Y {
			t.Fatalf("note body %+v does not fit in %v DIP before next line %+v", body, height, after)
		}
		return height
	}
	wide := check()
	tt.Resize(260, 1000)
	if narrow := check(); narrow <= wide {
		t.Fatalf("narrow note height = %v, want more than %v", narrow, wide)
	}
	src.Set(snapshot("Short."))
	if short := check(); short >= wide {
		t.Fatalf("short note height = %v, want less than %v", short, wide)
	}
	src.Set(snapshot(long))
	if grown := check(); grown <= wide {
		t.Fatalf("edited note height = %v, want more than %v", grown, wide)
	}
	tt.Resize(800, 1000)
	if restored := check(); restored != wide {
		t.Fatalf("restored wide height = %v, want %v", restored, wide)
	}
	prefs.SplitMode = changespanel.DiffSplitSideBySide
	state.Refresh()
	check()
	state.SetExpanded("a", false)
	tt.Frame()
	state.SetExpanded("a", true)
	check()
}

func TestInlineNoteVirtualResizeAndTypography(t *testing.T) {
	body := strings.Repeat("Check the latest revision. ", 10)
	d := changespanel.Data{
		Files: []changespanel.File{{Path: "a", NewText: "first\nfollowing\n" + strings.Repeat("more\n", 600)}},
		Notes: []changespanel.ReviewNote{{ID: "n", Path: "a", Line: 1, Body: body}},
	}
	var state changespanel.State
	state.ExpandAll(d.Files)
	src := ui.NewSignal(&d)
	base := ui.NewSignal[float32](13)
	tt := panelTester(t, func() {
		tokens := ui.NewMemo(func() *theme.Tokens {
			return theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: base.Get()}}).TokensPtr()
		})
		theme.WithTokens(tokens, func() {
			changespanel.Panel(&state, src, changespanel.Options{Prefs: &changespanel.Prefs{IndexClosed: true}})
		})
	}, 800, 900)
	height := func() float32 {
		t.Helper()
		for range 5 {
			tt.Frame()
		}
		first := findAccessLineContaining(t, tt, "first")
		following := findAccessLineContaining(t, tt, "following")
		text, ok := tt.Find(body)
		if !ok || text.H <= 0 || text.Y+text.H > following.Y {
			t.Fatalf("body %+v clipped before %+v", text, following)
		}
		return following.Y - first.Y - first.H
	}
	wide := height()
	p := ui.Point{X: 160, Y: 220}
	tt.Wheel(p, 0, 1400, true, 0)
	tt.Frame()
	if tt.HasExactText(body) {
		t.Fatal("note still mounted after scrolling away")
	}
	tt.Resize(340, 900)
	tt.Frame()
	tt.Wheel(p, 0, -2000, true, 0)
	if narrow := height(); narrow <= wide {
		t.Fatalf("remounted note height = %v, want more than %v", narrow, wide)
	}
	tt.Resize(800, 900)
	base.Set(20)
	if large := height(); large <= wide {
		t.Fatalf("larger type height = %v, want more than %v", large, wide)
	}
	base.Set(13)
	tt.SetZoom(1.5)
	if zoomed := height(); zoomed <= wide {
		t.Fatalf("zoomed height = %v, want more than %v", zoomed, wide)
	}
	tt.SetZoom(1)
	if restored := height(); restored != wide {
		t.Fatalf("restored height = %v, want %v", restored, wide)
	}
}

func TestDraftActionsFitNarrowColumn(t *testing.T) {
	data := editData()
	data.Notes = nil
	var state changespanel.State
	state.ExpandAll(data.Files)
	tt, _ := reviewPanel(t, &state, &data, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{OnAddNote: func(changespanel.ReviewNote) {}, OnSendNoteNow: func(changespanel.ReviewNote) {}})
	tt.Resize(290, 700)
	settleNote(tt)
	tt.ClickAt(gutterPoint(t, tt, "first"))
	tt.Frame()
	clickCenter(t, tt, ui.RoleButton, "Add note")
	settleNote(tt)
	field, ok := tt.AccessByRole(ui.RoleTextField, "Add note")
	if !ok {
		t.Fatal("missing editor")
	}
	send, ok := tt.AccessByRole(ui.RoleButton, "Send now")
	if !ok || send.Bounds.X+send.Bounds.W > field.Bounds.X+field.Bounds.W+1 {
		t.Fatalf("send %v outside field %v", send.Bounds, field.Bounds)
	}
	tt.Resize(210, 700)
	settleNote(tt)
	field, ok = tt.AccessByRole(ui.RoleTextField, "Add note")
	next := findAccessLineContaining(t, tt, "second")
	send, visible := tt.AccessByRole(ui.RoleButton, "Send now")
	if !ok || !visible || field.Bounds.H < next.H+18 || send.Bounds.Y+send.Bounds.H > next.Y {
		t.Fatalf("draft %v or actions %v clipped before %v", field.Bounds, send.Bounds, next)
	}
}

func TestWrappedOffscreenFileFitsBeforeNextHeader(t *testing.T) {
	data := changespanel.Data{Files: []changespanel.File{
		{Path: "first.go", NewText: strings.Repeat("first\n", 42)},
		{Path: "middle.go", OldText: "old\nend", NewText: strings.Repeat("wrapped words ", 12) + "\nend"},
		{Path: "last.go", NewText: "final"},
	}}
	for mode, width := range map[changespanel.DiffSplitPreference]float32{changespanel.DiffSplitSideBySide: 800, changespanel.DiffSplitUnified: 300} {
		t.Run(string(mode), func(t *testing.T) {
			var state changespanel.State
			state.ExpandAll(data.Files)
			src := ui.NewSignal(&data)
			prefs := &changespanel.Prefs{IndexClosed: true, WrapLines: true, SplitMode: mode}
			h := testkit.New(t, func() {
				changespanel.Panel(&state, src, changespanel.Options{Prefs: prefs})
			}, testkit.WithSize(width, 600), testkit.WithAppearanceOptions(theme.AppearanceOptions{}))
			h.SetLocale("en")
			tt := h.Tester
			for _, size := range []float32{13, 16, 13} {
				h.SetAppearanceOptions(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: size}})
				settleNote(tt)
				state.Scroll.ScrollTo(0, 10000)
				settleNote(tt)
				last, ok := tt.AccessByRole(ui.RoleButton, "last.go")
				if !ok {
					t.Fatal("missing next header")
				}
				end := findAccessLineContaining(t, tt, "end")
				if gap := last.Bounds.Y - end.Y - end.H; gap < 0 || gap >= end.H {
					t.Errorf("type %v: end %v, next header %v, gap %v", size, end, last.Bounds, gap)
				}
			}
		})
	}
}
