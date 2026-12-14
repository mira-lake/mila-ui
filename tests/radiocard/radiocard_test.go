package radiocard_test

import (
	"context"
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"testing/synctest"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRadioCardsNativeSelectionIdentityAndDisabled(t *testing.T) {
	selected := ui.NewSignal("b")
	changes := []string{}
	options := ui.NewSignalFunc([]radiocard.Option{
		{ID: "a", Label: "First", Description: "Long description", Icon: icons.Sun()},
		{ID: "b", Label: "Second", Meta: "Recommended"},
		{ID: "c", Label: "Blocked", DisabledReason: "Not available here"},
		{ID: "d", Label: "Last"},
	}, slices.Equal)
	disabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Button("Before")
			radiocard.RadioCards(selected, options, radiocard.Options{
				Label:    prop.Str("Plan"),
				OnChange: func(id string) { changes = append(changes, id) },
			}).Disabled(disabled)
			ui.Button("After")
		})
	}, testkit.WithSize(720, 700))

	h.MustAccessByRole(ui.RoleRadioGroup, "Plan")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Second") {
		t.Fatal("Tab did not enter selected item")
	}
	h.Key(0, ui.KeyRight)
	if selected.Peek() != "d" || !h.Focused("Last") {
		t.Fatalf("arrow did not skip disabled: %s", selected.Peek())
	}
	h.Key(0, ui.KeyHome)
	if selected.Peek() != "a" || !h.Focused("First") {
		t.Fatal("Home did not select first")
	}
	h.Key(0, ui.KeyEnd)
	if selected.Peek() != "d" {
		t.Fatal("End did not select last")
	}
	before := len(changes)
	h.MustClick("Last")
	h.Frame()
	h.Frame()
	if len(changes) != before {
		t.Fatal("same selection or rebuild emitted callback")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("group has more than one Tab stop")
	}
	h.MustClick("Blocked")
	if selected.Peek() != "d" {
		t.Fatal("blocked card selected")
	}
	if !h.HasText("Not available here") {
		t.Fatal("disabled reason hidden")
	}
	// Reordering retains native identity/focus by original ID.
	h.MustClick("Second")
	reordered := slices.Clone(options.Peek())
	reordered[0], reordered[1] = reordered[1], reordered[0]
	options.Set(reordered)
	h.Frame()
	if selected.Peek() != "b" || !h.Focused("Second") {
		t.Fatal("reorder changed original selection/focus")
	}
	// Host values stay intact through missing/disabled options and group changes.
	selected.Set("missing")
	h.Frame()
	if selected.Peek() != "missing" {
		t.Fatal("unknown ID auto-selected a replacement")
	}
	selected.Set("c")
	h.Frame()
	if selected.Peek() != "c" {
		t.Fatal("disabled current ID erased")
	}
	disabled.Set(true)
	h.Frame()
	before = len(changes)
	h.MustClick("First")
	if selected.Peek() != "c" || len(changes) != before {
		t.Fatal("disabled group accepted input")
	}
	disabled.Set(false)
	selected.Set("")
	h.Frame()
	if selected.Peek() != "" {
		t.Fatal("empty selection overwritten")
	}
}

func TestRadioCardLiveListContentKeepsNativeInputAndPreview(t *testing.T) {
	selected := ui.NewSignal("a")
	options := ui.NewSignalFunc([]radiocard.Option{
		{ID: "a", Label: "First", Meta: "Basic"},
		{ID: "b", Label: "Second"},
	}, slices.Equal)
	previews, changes := 0, 0
	h := testkit.New(t, func() {
		radiocard.RadioCards(selected, options, radiocard.Options{
			Layout: radiocard.List, Compact: true,
			Preview:  func(string) { previews++ },
			OnChange: func(string) { changes++ },
		})
	})
	h.MustFocus("First")
	options.Set([]radiocard.Option{
		{ID: "b", Label: "Second"},
		{ID: "a", Label: "Renamed", Icon: icons.Sun(), Description: "Monthly", Meta: "Plus"},
	})
	h.Frame()
	card := h.MustAccessByRole(ui.RoleRadio, "Renamed")
	if !card.Focused || !card.Checked || card.Description != "Monthly; Plus" || !h.HasText("Plus") || h.HasText("Basic") {
		t.Fatalf("renamed radio lost state or retained old content: %+v", card)
	}
	if previews != 2 || changes != 0 {
		t.Fatalf("editing labels rebuilt previews or changed selection: previews=%d changes=%d", previews, changes)
	}
	h.Key(0, ui.KeyHome)
	if !h.Focused("Second") || selected.Peek() != "b" || changes != 1 {
		t.Fatalf("Home after reorder selected %q, changes=%d", selected.Peek(), changes)
	}
}

func TestRadioCardsNilAndEmptySafety(t *testing.T) {
	var nilSel *ui.Signal[string]
	var nilOpts *ui.Signal[[]radiocard.Option]
	roSel := ui.NewSignal("a")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
			radiocard.RadioCards(nilSel, []radiocard.Option{{ID: "a", Label: "NilSel"}}, radiocard.Options{Label: prop.Str("NilSelGroup")})
			radiocard.RadioCards(roSel, []radiocard.Option{{ID: "a", Label: "ReadOnly"}}, radiocard.Options{Label: prop.Str("ROGroup")}).Disabled(true)
			radiocard.RadioCards(ui.NewSignal("a"), nilOpts, radiocard.Options{Label: prop.Str("NilOptsGroup")})
			radiocard.RadioCards(ui.NewSignal("a"), []radiocard.Option(nil), radiocard.Options{Label: prop.Str("EmptyGroup")})
		})
	}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))

	h.MustAccessByRole(ui.RoleRadioGroup, "NilSelGroup")
	h.MustAccessByRole(ui.RoleRadioGroup, "ROGroup")
	h.MustAccessByRole(ui.RoleRadioGroup, "NilOptsGroup")
	h.MustAccessByRole(ui.RoleRadioGroup, "EmptyGroup")
	nilCard := h.MustAccessByRole(ui.RoleRadio, "NilSel")
	if !nilCard.Disabled || nilCard.Focusable {
		t.Fatalf("nil signal radio card should be disabled and non-focusable: %+v", nilCard)
	}
	ro := h.MustAccessByRole(ui.RoleRadio, "ReadOnly")
	if !ro.Checked || !ro.Disabled {
		t.Fatalf("disabled selected radio did not reflect checked+disabled state: %+v", ro)
	}
}

func TestRadioCardsParentWidthLongContentAndSemantics(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []int{210, 390, 780} {
			for _, layout := range []radiocard.Layout{radiocard.Grid, radiocard.List} {
				t.Run(fmt.Sprintf("%s/%d/%d", mode, width, layout), func(t *testing.T) {
					selected := ui.NewSignal("a")
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(float32(width)), s.Padding(12)).Children(func() {
							radiocard.RadioCards(selected, []radiocard.Option{
								{ID: "a", Label: "非常长的中文选项名称需要自然换行", Description: "这是足够长的说明，用来检查实际父容器宽度与文字换行。", Meta: "附加说明可以换行"},
								{ID: "b", Label: "Other", DisabledReason: "当前区域不可用"},
							}, radiocard.Options{Label: prop.Str("Sizing"), Layout: layout})
						})
					}, testkit.WithSize(1000, 900), testkit.WithMode(mode))
					first := h.MustAccessByRole(ui.RoleRadio, "非常长的中文选项名称需要自然换行")
					second := h.MustAccessByRole(ui.RoleRadio, "Other")
					for _, b := range []ui.Rect{first.Bounds, second.Bounds} {
						if b.X < 12 || b.X+b.W > float32(width)-11 || b.W <= 0 {
							t.Fatalf("card outside actual parent: %+v width %d", b, width)
						}
					}
					if width == 210 && second.Bounds.Y <= first.Bounds.Y {
						t.Fatal("narrow grid failed to wrap")
					}
				})
			}
		}
	}
}

func TestAppearanceCardsDirectBindingAndHostAdoption(t *testing.T) {
	mode := ui.NewSignal(theme.AppearanceDark)
	calls := 0
	var h *testkit.Harness
	h = testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			radiocard.AppearanceCards(mode, radiocard.AppearanceCardsOptions{
				Label: prop.Str("Appearance"), LightLabel: prop.Str("Light"), DarkLabel: prop.Str("Dark"), BlackLabel: prop.Str("Black"),
				OnChange: func(value theme.AppearanceMode) {
					calls++
					h.SetMode(value)
				},
			})
		})
	}, testkit.WithSize(720, 400), testkit.WithMode(theme.AppearanceDark))

	if calls != 0 {
		t.Fatal("render caused adoption")
	}
	h.MustClick("Light")
	if mode.Peek() != theme.AppearanceLight || calls != 1 {
		t.Fatal("direct named-string binding or adoption failed")
	}
	h.Key(0, ui.KeyEnd)
	if mode.Peek() != theme.AppearanceBlack || calls != 2 {
		t.Fatal("black mode did not adopt")
	}
	h.Frame()
	h.Frame()
	if calls != 2 {
		t.Fatal("adoption repeated during rendering")
	}

	selFace := theme.Resolve(theme.AppearanceBlack, false).Selection.Surface
	wantSelected := color.RGBA{R: selFace.R, G: selFace.G, B: selFace.B, A: 255}
	for _, tc := range []struct {
		label string
		want  color.RGBA
	}{
		{"Black", wantSelected},
		{"Dark", color.RGBA{A: 255}},
	} {
		row := h.MustAccessByRole(ui.RoleRadio, tc.label)
		b := row.Bounds
		x, y := int(b.X+b.W/2), int(b.Y+8)
		if face := h.Image().RGBAAt(x, y); face != tc.want {
			t.Errorf("option %q interior = %v, want %v", tc.label, face, tc.want)
		}
	}
}

func TestRadioCardsRejectsNonFiniteGeometryOptions(t *testing.T) {
	measure := func(minWidth, descSize float32) (ui.Rect, ui.Rect) {
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(16)).Children(func() {
				radiocard.RadioCards(selected, []radiocard.Option{
					{ID: "a", Label: "Alpha", Description: "First description line"},
					{ID: "b", Label: "Beta", Description: "Second description line"},
				}, radiocard.Options{
					Label:           prop.Str("Choices"),
					MinCardWidth:    minWidth,
					DescriptionSize: descSize,
				})
			})
		}, testkit.WithSize(460, 260), testkit.WithReduceMotion(true))
		a := h.MustAccessByRole(ui.RoleRadio, "Alpha")
		b := h.MustAccessByRole(ui.RoleRadio, "Beta")
		return a.Bounds, b.Bounds
	}
	wantA, wantB := measure(0, 0)
	if wantA.W <= 0 || wantA.H <= 0 || wantB.W <= 0 || wantB.H <= 0 {
		t.Fatalf("degenerate default bounds: %+v %+v", wantA, wantB)
	}
	badVals := []float32{
		float32(math.NaN()),
		float32(math.Inf(1)),
		float32(math.Inf(-1)),
		0,
		-10,
	}
	for _, bad := range badVals {
		t.Run(fmt.Sprintf("MinCardWidth=%v", bad), func(t *testing.T) {
			gotA, gotB := measure(bad, 0)
			if gotA != wantA || gotB != wantB {
				t.Fatalf("MinCardWidth=%v produced (%+v, %+v), want default (%+v, %+v)", bad, gotA, gotB, wantA, wantB)
			}
		})
		t.Run(fmt.Sprintf("DescriptionSize=%v", bad), func(t *testing.T) {
			gotA, gotB := measure(0, bad)
			if gotA != wantA || gotB != wantB {
				t.Fatalf("DescriptionSize=%v produced (%+v, %+v), want default (%+v, %+v)", bad, gotA, gotB, wantA, wantB)
			}
		})
	}
}

func TestQueuedReleaseAfterGroupDisabled(t *testing.T) {
	selected := ui.NewSignal("a")
	disabled := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		radiocard.RadioCards(selected, []radiocard.Option{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, radiocard.Options{
			OnChange: func(string) { changes++ },
		}).Disabled(disabled)
	}, testkit.WithSize(500, 200))
	beta := h.MustAccessByRole(ui.RoleRadio, "Beta")
	b := beta.Bounds
	pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	h.Press(pt, 0)
	disabled.Set(true)
	h.Release(pt)
	if selected.Peek() != "a" || changes != 0 {
		t.Fatalf("disabled release selected %q, callbacks %d", selected.Peek(), changes)
	}
}

func TestQueuedReleaseAfterAncestorDisabled(t *testing.T) {
	selected := ui.NewSignal("a")
	disabled := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Disabled(disabled).Children(func() {
			radiocard.RadioCards(selected, []radiocard.Option{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
			}, radiocard.Options{OnChange: func(string) { changes++ }})
		})
	}, testkit.WithSize(500, 200))
	beta := h.MustAccessByRole(ui.RoleRadio, "Beta")
	b := beta.Bounds
	pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	h.Press(pt, 0)
	disabled.Set(true)
	h.Release(pt)
	if selected.Peek() != "a" || changes != 0 {
		t.Fatalf("disabled release selected %q, callbacks %d", selected.Peek(), changes)
	}
}

func TestRadioCardsCompactMode(t *testing.T) {
	options := []radiocard.Option{
		{ID: "moon", Label: "Moon"},
		{ID: "slate", Label: "Paper Slate"},
		{ID: "mist", Label: "Mist Slate"},
		{ID: "ink", Label: "Paper Ink"},
	}
	measure := func(compact bool) (float32, string, []string) {
		selected := ui.NewSignal("moon")
		var changes []string
		h := testkit.New(t, func() {
			radiocard.RadioCards(selected, options, radiocard.Options{
				Label:        prop.Str("Theme preset"),
				Compact:      compact,
				MinCardWidth: 140,
				Preview: func(_ string) {
					ui.Box().Style(s.Width(s.Fill), s.Height(40))
				},
				OnChange: func(id string) { changes = append(changes, id) },
			})
		}, testkit.WithSize(720, 240), testkit.WithReduceMotion(true))
		first := h.MustAccessByRole(ui.RoleRadio, "Moon")
		h.MustClick("Paper Slate")
		h.Key(0, ui.KeyRight)
		return first.Bounds.H, selected.Peek(), changes
	}
	stdH, _, _ := measure(false)
	cmpH, selected, changes := measure(true)
	if !(cmpH < stdH) {
		t.Fatalf("compact card height %.1f should be smaller than standard %.1f", cmpH, stdH)
	}
	if selected != "mist" || len(changes) != 2 || changes[0] != "slate" || changes[1] != "mist" {
		t.Fatalf("compact selection/changes = %q / %v, want mist / [slate mist]", selected, changes)
	}
}

func TestRadioCardsDynamicRovingTabStopAndArrows(t *testing.T) {
	selected := ui.NewSignal("")
	options := ui.NewSignalFunc([]radiocard.Option(nil), slices.Equal)
	var changes []string

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Button("Before")
			radiocard.RadioCards(selected, options, radiocard.Options{
				Label:    prop.Str("Dynamic"),
				OnChange: func(id string) { changes = append(changes, id) },
			})
			ui.Button("After")
		})
	}, testkit.WithSize(720, 400), testkit.WithReduceMotion(true))

	// 1. Empty -> non-empty async load keeps a single Tab stop and arrow selection.
	options.Set([]radiocard.Option{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	})
	h.Frame()

	h.Key(0, ui.KeyTab)
	if !h.Focused("Before") {
		t.Fatal("missing Before button focus")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Alpha") {
		t.Fatal("empty->non-empty group did not receive Tab focus on first option")
	}
	h.Key(0, ui.KeyRight)
	if selected.Peek() != "b" || !h.Focused("Beta") {
		t.Fatalf("arrow key in loaded group failed: selected=%q focusedBeta=%t", selected.Peek(), h.Focused("Beta"))
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("empty->non-empty group exposed more than one Tab stop")
	}

	// 2. Append a new card and externally select it: Tab must enter directly
	// on the newly selected card and still exit on the next Tab.
	options.Set([]radiocard.Option{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	})
	selected.Set("c")
	h.Frame()

	h.MustFocus("Before")
	h.Key(0, ui.KeyTab)
	if !h.Focused("Gamma") {
		t.Fatal("Tab did not enter appended externally selected card Gamma")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("appended card introduced an extra Tab stop")
	}
	h.MustFocus("Gamma")
	h.Key(0, ui.KeyLeft)
	if selected.Peek() != "b" || !h.Focused("Beta") {
		t.Fatalf("KeyLeft from appended card failed: selected=%q focusedBeta=%t", selected.Peek(), h.Focused("Beta"))
	}

	// 3. Remove the currently focused and selected card: Tab still enters
	// cleanly at the first remaining option as a single Tab stop and arrows work.
	selected.Set("c")
	h.Frame()
	h.MustFocus("Gamma")
	options.Set([]radiocard.Option{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	})
	h.Frame()

	h.MustFocus("Before")
	h.Key(0, ui.KeyTab)
	if !h.Focused("Alpha") {
		t.Fatal("after removing selected card, Tab did not enter remaining option Alpha")
	}
	h.Key(0, ui.KeyRight)
	if selected.Peek() != "b" || !h.Focused("Beta") {
		t.Fatalf("after removal, arrow key did not select Beta: selected=%q", selected.Peek())
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("after removal, group exposed more than one Tab stop")
	}
	if len(changes) < 3 {
		t.Fatalf("expected dynamic arrow changes to fire OnChange, got %v", changes)
	}
}

func TestRadioCardsNamedSelectionRemountFromDisabled(t *testing.T) {
	type plan string
	backing := ui.NewSignal(plan("a"))
	editable := ui.NewSignal(plan("b"))
	readOnly := ui.NewSignal(true)
	items := ui.NewSignalFunc([]radiocard.Option{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}, slices.Equal)
	var changes []string
	h := testkit.New(t, func() {
		ui.DynamicOn(readOnly.Get, func(locked bool) {
			selected := editable
			if locked {
				selected = backing
			}
			el := radiocard.RadioCards(selected, items.Get, radiocard.Options{
				OnChange: func(id string) { changes = append(changes, id) },
			})
			if locked {
				el.Disabled(true)
			}
		})
	})

	h.MustClick("Beta")
	h.Key(0, ui.KeyEnd)
	if !h.MustAccessByRole(ui.RoleRadio, "Alpha").Checked || len(changes) != 0 {
		t.Fatalf("read-only selection changed on input: %v", changes)
	}
	backing.Set("b")
	h.Frame()
	if !h.MustAccessByRole(ui.RoleRadio, "Beta").Checked {
		t.Fatal("read-only selection did not follow the host")
	}

	readOnly.Set(false)
	h.Frame()
	backing.Set("a")
	items.Set([]radiocard.Option{{ID: "b", Label: "Beta"}, {ID: "a", Label: "Alpha"}})
	h.Frame()
	if !h.MustAccessByRole(ui.RoleRadio, "Beta").Checked {
		t.Fatal("remounted selection still followed the old reader")
	}
	h.MustFocus("Beta")
	h.Key(0, ui.KeyEnd)
	if editable.Peek() != "a" || !h.Focused("Alpha") || !slices.Equal(changes, []string{"a"}) {
		t.Fatalf("End after remount selected %q, focused Alpha=%t, changes %v", editable.Peek(), h.Focused("Alpha"), changes)
	}

	items.Set(append(slices.Clone(items.Peek()), radiocard.Option{ID: "c", Label: "Gamma"}))
	h.Frame()
	h.MustAccessByRole(ui.RoleRadio, "Gamma")
	h.Key(0, ui.KeyEnd)
	if editable.Peek() != "c" || !h.Focused("Gamma") || !slices.Equal(changes, []string{"a", "c"}) {
		t.Fatalf("End after append selected %q, focused Gamma=%t, changes %v", editable.Peek(), h.Focused("Gamma"), changes)
	}
	items.Set(nil)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleRadio, ""); ok || editable.Peek() != "c" || len(changes) != 2 {
		t.Fatalf("clearing the list left cards or changed the host: selected %q, changes %v", editable.Peek(), changes)
	}
}

func TestRadioCardsAsyncOptions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reply := make(chan []radiocard.Option, 1)
		selected := ui.NewSignal("b")
		var changes []string
		h := testkit.New(t, func() {
			items := ui.NewAsync(nil, func(context.Context, int) ([]radiocard.Option, error) {
				return <-reply, nil
			})
			radiocard.RadioCards(selected, items, radiocard.Options{
				OnChange: func(id string) { changes = append(changes, id) },
			})
		})

		reply <- []radiocard.Option{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
		synctest.Wait()
		h.Frame()
		if !h.MustAccessByRole(ui.RoleRadio, "Beta").Checked || len(changes) != 0 {
			t.Fatalf("loading changed the initial selection: %v", changes)
		}
		h.MustClick("Alpha")
		if selected.Peek() != "a" || !slices.Equal(changes, []string{"a"}) {
			t.Fatalf("first edit selected %q, changes %v", selected.Peek(), changes)
		}
	})
}

func TestRadioCardsKeyboardUsesMountedSliceOrder(t *testing.T) {
	items := []radiocard.Option{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
	selected := ui.NewSignal("a")
	var changes []string
	h := testkit.New(t, func() {
		radiocard.RadioCards(selected, items, radiocard.Options{
			OnChange: func(id string) { changes = append(changes, id) },
		})
	})
	slices.Reverse(items)
	h.MustFocus("Alpha")
	h.Key(0, ui.KeyEnd)
	if selected.Peek() != "b" || !h.Focused("Beta") || !slices.Equal(changes, []string{"b"}) {
		t.Fatalf("End selected %q, focused Beta=%t, changes %v", selected.Peek(), h.Focused("Beta"), changes)
	}
}

func TestRadioCardsKeysFollowMountedRows(t *testing.T) {
	selected := ui.NewSignal("b")
	options := ui.NewSignalFunc([]radiocard.Option{
		{ID: "a", Label: "Blocked", Disabled: true},
		{ID: "a", Label: "Hidden"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}, slices.Equal)
	reads := 0
	var changes []string
	h := testkit.New(t, func() {
		radiocard.RadioCards(selected, func() []radiocard.Option {
			reads++
			return options.Get()
		}, radiocard.Options{OnChange: func(id string) { changes = append(changes, id) }})
	})
	h.MustFocus("Beta")
	before := reads
	h.Key(0, ui.KeyHome)
	if !h.Focused("Beta") || selected.Peek() != "b" || len(changes) != 0 || reads != before {
		t.Errorf("Home selected %q, changes %v, extra reads %d", selected.Peek(), changes, reads-before)
	}
	options.Set([]radiocard.Option{
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
		{ID: "b", Label: "Hidden"},
	})
	h.Frame()
	before = reads
	h.Key(0, ui.KeyRight)
	if !h.Focused("Gamma") || selected.Peek() != "c" || !slices.Equal(changes, []string{"c"}) || reads != before {
		t.Fatalf("Right selected %q, changes %v, extra reads %d", selected.Peek(), changes, reads-before)
	}
}

func TestRadioCardsCanceledReleaseThenKeyboard(t *testing.T) {
	selected := ui.NewSignal("a")
	changes := 0
	h := testkit.New(t, func() {
		radiocard.RadioCards(selected, []radiocard.Option{
			{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"},
		}, radiocard.Options{OnChange: func(string) { changes++ }})
	})
	h.Press(h.MustAccessByRole(ui.RoleRadio, "Beta").Bounds.Center(), 0)
	h.MustFocus("Alpha")
	h.Release(ui.Point{X: 10, Y: 550})
	if selected.Peek() != "a" || changes != 0 {
		t.Fatal("canceled press made a selection")
	}
	h.MustFocus("Beta")
	h.Key(0, ui.KeySpace)
	if selected.Peek() != "b" || changes != 1 {
		t.Fatalf("first Space selected %q, changes %d", selected.Peek(), changes)
	}
}

func TestRadioCardsDisabledContractAndLiveAppearanceLabels(t *testing.T) {
	t.Run("RadioCards", func(t *testing.T) {
		selected := ui.NewSignal("a")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return radiocard.RadioCards(selected, []radiocard.Option{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta"},
				}, radiocard.Options{
					Label:    prop.Str("Plan"),
					OnChange: func(string) { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				if selected.Peek() == "a" {
					h.MustClick("Beta")
				} else {
					h.MustClick("Alpha")
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("AppearanceCards", func(t *testing.T) {
		mode := ui.NewSignal(theme.AppearanceDark)
		light := ui.NewSignal("Light")
		dark := ui.NewSignal("Dark")
		black := ui.NewSignal("Black")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				m := ui.NewSignal(theme.AppearanceDark)
				return radiocard.AppearanceCards(m, radiocard.AppearanceCardsOptions{
					Label:      prop.Str("Appearance"),
					LightLabel: light.Get,
					DarkLabel:  dark.Get,
					BlackLabel: black.Get,
					OnChange:   func(theme.AppearanceMode) { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClick("Light")
			},
			Fires: func() int { return fires },
		})

		h := testkit.New(t, func() {
			radiocard.AppearanceCards(mode, radiocard.AppearanceCardsOptions{
				Label:      prop.Str("Appearance"),
				LightLabel: light.Get,
				DarkLabel:  dark.Get,
				BlackLabel: black.Get,
			})
		}, testkit.WithSize(600, 220))
		light.Set("浅色")
		dark.Set("深色")
		black.Set("纯黑")
		h.Frame()
		h.MustAccessByRole(ui.RoleRadio, "浅色")
		h.MustAccessByRole(ui.RoleRadio, "深色")
		h.MustAccessByRole(ui.RoleRadio, "纯黑")
	})
}
