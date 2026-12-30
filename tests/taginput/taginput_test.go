package taginput_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestConfirmationDuplicateFocusAndRemoval(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"release", "web"}, slices.Equal)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280)).Children(func() {
			taginput.Input(&state, values, taginput.Options{
				Label: prop.Str("Tags"),
				Comma: true,
				OnChange: func(next []string) {
					calls++
					next[0] = "isolated"
				},
			})
		})
	}, testkit.WithSize(350, 300))
	h.SetLocale("en")

	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	h.Type("  中文  ")
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"release", "web", "中文"}) || state.Draft.Peek() != "" || calls != 1 {
		t.Fatalf("confirm: %v %q %d", values.Peek(), state.Draft.Peek(), calls)
	}
	h.Type("RELEASE")
	h.Key(0, ui.KeyEnter)
	if len(values.Peek()) != 3 || calls != 1 || !h.HasText("release is already added.") {
		t.Fatalf("duplicate not rejected with feedback: vals=%v calls=%d texts=%v", values.Peek(), calls, h.Texts())
	}
	state.Draft.Set("")
	h.Frame()
	h.Type("release,")
	if state.Draft.Peek() != "release" || len(values.Peek()) != 3 || !h.HasText("release is already added.") {
		t.Fatalf("duplicate comma must remove only delimiter: draft=%q vals=%v texts=%v", state.Draft.Peek(), values.Peek(), h.Texts())
	}
	state.Draft.Set("")
	h.Frame()
	h.Key(0, ui.KeyBackspace)
	if len(values.Peek()) != 3 || !h.Focused("Remove 中文") {
		t.Fatal("first Backspace must select last tag")
	}
	h.Key(0, ui.KeyLeft)
	if !h.Focused("Remove web") {
		t.Fatal("Left did not navigate")
	}
	h.Key(0, ui.KeyDelete)
	if !slices.Equal(values.Peek(), []string{"release", "中文"}) || !h.Focused("Tags") || calls != 2 {
		t.Fatal("delete/focus contract")
	}
	if err := h.Click("Remove release"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(values.Peek(), []string{"中文"}) || !h.Focused("Tags") {
		t.Fatal("mouse removal")
	}
	h.Type("design,")
	if !slices.Equal(values.Peek(), []string{"中文", "design"}) || state.Draft.Peek() != "" {
		t.Fatalf("comma: %v %q", values.Peek(), state.Draft.Peek())
	}
	h.Type("   ")
	h.Key(0, ui.KeyEnter)
	if len(values.Peek()) != 2 || state.Draft.Peek() != "" || calls != 4 {
		t.Fatal("blank confirmation")
	}
}

type tagHost struct {
	values *ui.Signal[[]string]
}

func newTagHost(initial []string) *tagHost {
	return &tagHost{values: ui.NewSignalFunc(slices.Clone(initial), nil)}
}

func (th *tagHost) harness(t *testing.T, o taginput.Options) *testkit.Harness {
	t.Helper()
	var state taginput.State
	o.Label = prop.Str("Tags")
	h := testkit.New(t, func() {
		taginput.Input(&state, th.values, o)
	}, testkit.WithSize(420, 180), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	return h
}

func focusBeta(t *testing.T, h *testkit.Harness) {
	t.Helper()
	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyLeft)
	if !h.Focused("Remove beta") {
		t.Fatal("expected focus on beta before the host update")
	}
}

func TestRemovalUsesCurrentTagIdentity(t *testing.T) {
	reordered := []string{"beta", "alpha", "gamma"}
	remaining := []string{"alpha", "gamma"}
	renamed := []string{"alpha", "Beta", "gamma"}
	for _, action := range []struct {
		name        string
		key         ui.Key
		suggestions []string
	}{
		{name: "click"},
		{name: "backspace", key: ui.KeyBackspace},
		{name: "delete-with-suggestions", key: ui.KeyDelete, suggestions: []string{"delta"}},
	} {
		for _, tc := range []struct {
			name   string
			update []string
			calls  int
			want   []string
		}{
			{"unchanged", nil, 1, remaining},
			{"reordered", reordered, 1, remaining},
			{"removed", remaining, 0, remaining},
			{"renamed", renamed, 0, renamed},
			{"new-neighbors", []string{"gamma", "delta", "beta", "alpha"}, 1, []string{"gamma", "delta", "alpha"}},
		} {
			t.Run(action.name+"/"+tc.name, func(t *testing.T) {
				host := newTagHost([]string{"alpha", "beta", "gamma"})
				var changes [][]string
				var sugFn func() []string
				if action.suggestions != nil {
					list := slices.Clone(action.suggestions)
					sugFn = func() []string { return list }
				}
				h := host.harness(t, taginput.Options{
					Suggestions: sugFn,
					OnChange: func(next []string) {
						changes = append(changes, next)
					},
				})
				var pt ui.Point
				if action.key == ui.KeyUnknown {
					chip, ok := h.AccessByRole(ui.RoleButton, "Remove beta")
					if !ok {
						t.Fatal("missing Remove beta button")
					}
					pt = ui.Point{X: chip.Bounds.X + chip.Bounds.W/2, Y: chip.Bounds.Y + chip.Bounds.H/2}
					h.Press(pt, 0)
				} else {
					focusBeta(t, h)
				}
				if tc.update != nil {
					host.values.Set(slices.Clone(tc.update))
					if action.key != ui.KeyUnknown {
						h.Frame()
					}
				}
				if action.key == ui.KeyUnknown {
					h.Release(pt)
				} else {
					h.Key(0, action.key)
				}
				if !slices.Equal(host.values.Peek(), tc.want) || len(changes) != tc.calls {
					t.Fatalf("values=%q changes=%q want=%q calls=%d", host.values.Peek(), changes, tc.want, tc.calls)
				}
				if tc.calls == 1 {
					if !h.Focused("Tags") {
						t.Fatal("expected focus back on editor after removal")
					}
					if !slices.Equal(changes[0], tc.want) {
						t.Fatalf("OnChange received %q, want %q", changes[0], tc.want)
					}
					changes[0][0] = "changed snapshot"
					if !slices.Equal(host.values.Peek(), tc.want) {
						t.Fatalf("snapshot edit changed host values to %q", host.values.Peek())
					}
				}
			})
		}
	}
}

func TestArrowFocusUsesCurrentTagOrder(t *testing.T) {
	for _, tc := range []struct {
		name   string
		update []string
		key    ui.Key
		focus  string
	}{
		{"left", []string{"gamma", "alpha", "beta"}, ui.KeyLeft, "Remove alpha"},
		{"right", []string{"beta", "alpha", "gamma"}, ui.KeyRight, "Remove alpha"},
		{"first", []string{"beta", "gamma"}, ui.KeyLeft, "Remove beta"},
		{"last", []string{"alpha", "gamma", "beta"}, ui.KeyRight, "Tags"},
		{"inserted-neighbor", []string{"alpha", "beta", "delta"}, ui.KeyRight, "Remove delta"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := newTagHost([]string{"alpha", "beta", "gamma"})
			h := host.harness(t, taginput.Options{})
			focusBeta(t, h)
			host.values.Set(slices.Clone(tc.update))
			h.Frame()
			h.Key(0, tc.key)
			if !h.Focused(tc.focus) {
				t.Fatalf("expected focus on %q after host update to %q", tc.focus, host.values.Peek())
			}
		})
	}
}

func TestEmptyEditorFocusesNewLastTag(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyBackspace} {
		host := newTagHost([]string{"alpha"})
		h := host.harness(t, taginput.Options{})
		if err := h.Click("Tags"); err != nil {
			t.Fatal(err)
		}
		host.values.Set(append(slices.Clone(host.values.Peek()), "beta"))
		h.Key(0, key)
		if !h.Focused("Remove beta") || !slices.Equal(host.values.Peek(), []string{"alpha", "beta"}) {
			t.Errorf("key=%v values=%q, expected focus on the new last tag", key, host.values.Peek())
		}
	}
}

func TestIMEExternalUpdatesAndInstanceIsolation(t *testing.T) {
	var a, b taginput.State
	av := ui.NewSignalFunc([]string{}, slices.Equal)
	bv := ui.NewSignalFunc([]string{"other"}, slices.Equal)
	disabled := ui.NewSignal(false)
	readonly := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(260)).Children(func() {
			taginput.Input(&a, av, taginput.Options{
				Label:    prop.Str("First"),
				Comma:    true,
				ReadOnly: readonly.Get,
				OnChange: func([]string) { calls++ },
			}).Disabled(disabled)
			taginput.Input(&b, bv, taginput.Options{Label: prop.Str("Second")})
		})
	}, testkit.WithSize(350, 350))
	h.SetLocale("en")

	_ = h.Click("First")
	h.Compose("zhong,", 6)
	h.Key(0, ui.KeyEnter)
	if len(av.Peek()) != 0 {
		t.Fatal("composition submitted")
	}
	h.Compose("", 0)
	a.Draft.Set("")
	h.Frame()
	h.Compose("zhong", 5)
	h.Type("中文")
	h.Compose("", 0)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(av.Peek(), []string{"中文"}) {
		t.Fatalf("IME commit: %v draft %q", av.Peek(), a.Draft.Peek())
	}
	h.Type("unfinished")
	_ = h.Click("Second")
	if a.Draft.Peek() != "unfinished" || b.Draft.Peek() != "" || len(av.Peek()) != 1 {
		t.Fatal("blur or second instance changed current draft")
	}
	av.Set([]string{"external"})
	a.Draft.Set("replacement")
	h.Frame()
	if calls != 1 || a.Draft.Peek() != "replacement" {
		t.Fatal("external update callback or draft")
	}
	disabled.Set(true)
	h.Frame()
	_ = h.Click("First")
	h.Type("x")
	_ = h.Click("Remove external")
	if len(av.Peek()) != 1 || a.Draft.Peek() != "replacement" {
		t.Fatal("disabled edited")
	}
	disabled.Set(false)
	readonly.Set(true)
	h.Frame()
	_ = h.Click("First")
	h.Type("x")
	h.Key(0, ui.KeyEnter)
	if a.Draft.Peek() != "replacement" || len(av.Peek()) != 1 {
		t.Fatal("readonly edited")
	}
	av.Set(nil)
	a.Draft.Set("")
	readonly.Set(false)
	h.Frame()
	_ = h.Click("First")
	h.Type("fresh")
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(av.Peek(), []string{"fresh"}) || !slices.Equal(bv.Peek(), []string{"other"}) {
		t.Fatal("clear/isolation")
	}
}

func TestWrappingLongTagsAndStableEditor(t *testing.T) {
	state := taginput.State{Draft: ui.NewSignal("unfinished")}
	values := ui.NewSignalFunc([]string{"release", "web", "A very long label that must stay within the available field width", "中文标签"}, slices.Equal)
	width := ui.NewSignal(float32(220))
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(func() s.Length { return s.Px(width.Get()) })).Children(func() {
			taginput.Input(&state, values, taginput.Options{Label: prop.Str("Tags")})
		})
	}, testkit.WithSize(520, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	editor, ok := h.AccessByRole(ui.RoleTextField, "Tags")
	if !ok {
		t.Fatal("missing editor")
	}
	for _, v := range values.Peek() {
		a, ok := h.AccessByRole(ui.RoleButton, "Remove "+v)
		if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > width.Peek()+1 {
			t.Fatalf("overflow: %q %+v", v, a.Bounds)
		}
	}
	if editor.Bounds.Y < 50 {
		t.Fatal("rows did not grow")
	}
	_ = h.Click("Tags")
	h.Key(0, ui.KeyEnd)
	h.Type(" text")
	width.Set(460)
	h.Frame()
	if state.Draft.Peek() != "unfinished text" || !h.Focused("Tags") {
		t.Fatal("width change lost editing identity")
	}
	h.Command("undo")
	if state.Draft.Peek() == "unfinished text" {
		t.Fatal("width change lost undo")
	}
	values.Set([]string{"new"})
	h.Frame()
	h.Command("selectAll")
	h.Type("resume")
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"new", "resume"}) {
		t.Fatalf("external update replaced editor: %v", values.Peek())
	}
}

func TestDuplicateFeedbackEndsWithoutChangingDraft(t *testing.T) {
	for _, change := range []string{"blur", "readonly", "disabled", "external"} {
		t.Run(change, func(t *testing.T) {
			var state taginput.State
			values := ui.NewSignalFunc([]string{"web"}, slices.Equal)
			readonly := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			calls := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(260)).Children(func() {
					taginput.Input(&state, values, taginput.Options{
						Label:       prop.Str("Tags"),
						ReadOnly:    readonly.Get,
						Description: prop.Str("Add project tags"),
						OnChange:    func([]string) { calls++ },
					}).Disabled(disabled)
					ui.Button("Outside")
				})
			}, testkit.WithSize(320, 220))

			if err := h.Click("Tags"); err != nil {
				t.Fatal(err)
			}
			h.Type("WEB")
			h.Key(0, ui.KeyEnter)
			if !h.HasText("「web」已在标签中。") {
				t.Fatalf("missing unambiguous duplicate message; texts=%v", h.Texts())
			}
			switch change {
			case "blur":
				if err := h.Click("Outside"); err != nil {
					t.Fatal(err)
				}
			case "readonly":
				readonly.Set(true)
			case "disabled":
				disabled.Set(true)
			case "external":
				values.Set([]string{"host"})
			}
			h.Frame()
			if h.HasText("「web」已在标签中。") || !h.HasText("Add project tags") || state.Draft.Peek() != "WEB" || calls != 0 {
				t.Fatalf("ending feedback changed draft/called host/retained status: texts=%v draft=%q calls=%d", h.Texts(), state.Draft.Peek(), calls)
			}
		})
	}
}

func TestOnlyTruncatedTagsHaveHoverAndKeyboardTooltips(t *testing.T) {
	var state taginput.State
	long := "customer-facing-accessibility-review"
	values := ui.NewSignalFunc([]string{"web", long}, slices.Equal)
	width := ui.NewSignal(float32(170))
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(func() s.Length { return s.Px(width.Get()) })).Children(func() {
			taginput.Input(&state, values, taginput.Options{Label: prop.Str("Tags")})
		})
	}, testkit.WithSize(600, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	short, ok := h.AccessByRole(ui.RoleButton, "Remove web")
	if !ok {
		t.Fatal("missing short tag")
	}
	h.MoveTo(ui.Point{X: short.Bounds.X + short.Bounds.W/2, Y: short.Bounds.Y + short.Bounds.H/2})
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("complete short tag shows redundant tooltip")
	}

	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Shift, ui.KeyTab)
	h.Advance(time.Second)
	if !h.Focused("Remove " + long) {
		t.Fatal("keyboard pick lost tag identity")
	}
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatalf("keyboard-focused clipped tag has no full-value tooltip; texts=%q", h.Texts())
	}

	width.Set(560)
	h.Frame()
	h.Frame()
	if !h.Focused("Remove " + long) {
		t.Fatal("resize lost focus")
	}
	// Refocusing the now-unclipped tag must not show a tooltip.
	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Shift, ui.KeyTab)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("tooltip remains after value fits")
	}
}

func TestSuggestionsSelectionCreationAndHostChanges(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"free value"}, slices.Equal)
	directory := ui.NewSignalFunc([]string{"设计系统", "设计评审", "Release", " release "}, nil)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(240)).Children(func() {
			taginput.Input(&state, values, taginput.Options{
				Label:       prop.Str("Tags"),
				Suggestions: directory.Get,
				Comma:       true,
				OnChange:    func([]string) { calls++ },
			})
			ui.Button("Outside")
		})
	}, testkit.WithSize(450, 500))
	h.SetLocale("en")

	_ = h.Click("Tags")
	h.Type("设")
	if !h.HasText("设计系统") || !h.HasText("设计评审") || !h.HasText("Create “设”") {
		t.Fatalf("filter: %v", h.Texts())
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"free value", "设计系统"}) || state.Draft.Peek() != "" || calls != 1 || !h.Focused("Tags") {
		t.Fatalf("choose: %v %q %d", values.Peek(), state.Draft.Peek(), calls)
	}
	h.Type("新标签")
	h.Key(0, ui.KeyEnter)
	if !slices.Contains(values.Peek(), "新标签") || calls != 2 {
		t.Fatalf("create: %v", values.Peek())
	}
	h.Type("release")
	if h.HasText("Create “release”") {
		t.Fatal("exact match offered creation")
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Contains(values.Peek(), "Release") || slices.Contains(values.Peek(), "release") {
		t.Fatalf("canonical exact: %v", values.Peek())
	}
	h.Type("draft")
	h.Key(0, ui.KeyEscape)
	if state.Draft.Peek() != "draft" || h.HasText("Create “draft”") {
		t.Fatal("Escape erased draft or retained popup")
	}
	_ = h.Click("Outside")
	if state.Draft.Peek() != "draft" || calls != 3 {
		t.Fatal("blur committed")
	}
	values.Set([]string{"host", "unknown free value"})
	state.Draft.Set("")
	directory.Set([]string{"updated"})
	h.Frame()
	_ = h.Click("Tags")
	h.Type("up")
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"host", "unknown free value", "updated"}) || calls != 4 {
		t.Fatalf("host updates: %v %d", values.Peek(), calls)
	}
	values.Set(nil)
	state.Draft.Set("")
	directory.Set([]string{})
	h.Frame()
	h.Type("fresh,")
	if len(values.Peek()) != 0 {
		t.Fatal("comma bypassed explicit creation")
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"fresh,"}) {
		t.Fatalf("empty directory: %v", values.Peek())
	}
}

func TestSuggestionCompositionAndDirectoryChange(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string(nil), slices.Equal)
	directory := ui.NewSignalFunc([]string{"中文", "Chinese"}, nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(240)).Children(func() {
			taginput.Input(&state, values, taginput.Options{
				Label:       prop.Str("Tags"),
				Suggestions: directory.Get,
			})
		})
	}, testkit.WithSize(400, 400))

	_ = h.Click("Tags")
	h.Compose("zhong", 5)
	h.Key(0, ui.KeyEnter)
	if len(values.Peek()) != 0 {
		t.Fatal("composition committed")
	}
	h.Compose("", 0)
	h.Frame()
	state.Draft.Set("中")
	h.Frame()
	h.Type("文")
	directory.Set([]string{"中文新目录"})
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if slices.Contains(values.Peek(), "中文") {
		t.Fatal("removed directory value committed from stale row")
	}
}

func TestExplicitCreationBesideMatchesAndDuplicate(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string(nil), slices.Equal)
	disabled := ui.NewSignal(false)
	readonly := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(240)).Children(func() {
			taginput.Input(&state, values, taginput.Options{
				Label:       prop.Str("Tags"),
				Suggestions: func() []string { return []string{"设计系统", "设计评审"} },
				ReadOnly:    readonly.Get,
			}).Disabled(disabled)
		})
	}, testkit.WithSize(400, 400))
	h.SetLocale("en")

	_ = h.Click("Tags")
	h.Type("设")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"设"}) {
		t.Fatalf("explicit create beside matches: %v", values.Peek())
	}
	h.Type("设")
	h.Key(0, ui.KeyEnter)
	if len(values.Peek()) != 1 || !h.HasText("设 is already added.") {
		t.Fatalf("selected duplicate: %v %v", values.Peek(), h.Texts())
	}
	state.Draft.Set("设计")
	h.Frame()
	h.Type("系")
	disabled.Set(true)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if len(values.Peek()) != 1 {
		t.Fatal("disabled candidate committed")
	}
	disabled.Set(false)
	readonly.Set(true)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if len(values.Peek()) != 1 {
		t.Fatal("read-only candidate committed")
	}
}

func TestSuggestionsPopupFitsWindowAndField(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%v/highContrast=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			for _, width := range []float32{120, 200, 520} {
				var state taginput.State
				values := ui.NewSignalFunc([]string(nil), slices.Equal)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(460)).Children(func() {
						taginput.Input(&state, values, taginput.Options{
							Label:       prop.Str("Tags"),
							Suggestions: func() []string { return []string{"Alpha", "Beta"} },
						})
					})
				}, testkit.WithSize(width, 300), testkit.WithAppearanceOptions(options))
				_ = h.Click("Tags")
				h.Type("A")
				panel, ok := h.AccessByRole(ui.RoleList, "")
				if !ok || panel.Bounds.X < 0 || panel.Bounds.X+panel.Bounds.W > width || panel.Bounds.W > 460 {
					t.Fatalf("window %v popup: %+v exists=%v", width, panel.Bounds, ok)
				}
				if width == 520 && panel.Bounds.W != 460 {
					t.Fatalf("popup no longer matches field: %+v", panel.Bounds)
				}
			}
		})
	}
}

func TestSuggestionPointerDoesNotTurnRemovedOptionIntoCreation(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string(nil), slices.Equal)
	directory := ui.NewSignalFunc([]string{"release"}, nil)
	h := testkit.New(t, func() {
		taginput.Input(&state, values, taginput.Options{
			Label:       prop.Str("Tags"),
			Suggestions: directory.Get,
		})
	}, testkit.WithSize(360, 260))
	h.SetLocale("en")

	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	h.Type("release")
	row, ok := h.AccessByRole(ui.RoleListItem, "release")
	if !ok {
		t.Fatal("missing exact directory option")
	}
	pt := ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}
	h.Press(pt, 0)
	directory.Set([]string{})
	h.Frame()
	h.Release(pt)
	if len(values.Peek()) != 0 || state.Draft.Peek() != "release" {
		t.Fatalf("removed option activated Create: values=%q draft=%q", values.Peek(), state.Draft.Peek())
	}
	if err := h.Click("Create “release”"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(values.Peek(), []string{"release"}) || !h.Focused("Tags") {
		t.Fatalf("explicit Create: values=%q draft=%q", values.Peek(), state.Draft.Peek())
	}
}

func TestSuggestionsUseConsistentUnicodeFold(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string(nil), slices.Equal)
	h := testkit.New(t, func() {
		taginput.Input(&state, values, taginput.Options{
			Label:       prop.Str("Tags"),
			Suggestions: func() []string { return []string{"finalς", "FINALΣ", "finalσ"} },
		})
	}, testkit.WithSize(360, 260))
	h.SetLocale("en")

	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	h.Type("σ")
	if !h.HasText("finalς") || h.HasText("FINALΣ") || h.HasText("finalσ") {
		t.Fatalf("fold must find and deduplicate all forms, keeping first spelling: %q", h.Texts())
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"finalς"}) {
		t.Fatalf("selected spelling: %q", values.Peek())
	}
}

func TestSuggestionsNativeEditingAndPopupLifetime(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"existing"}, slices.Equal)
	directory := []string{"existing", "release"}
	readOnly := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			taginput.Input(&state, values, taginput.Options{
				Label:       prop.Str("Tags"),
				Suggestions: func() []string { return directory },
				ReadOnly:    readOnly.Get,
			}).Disabled(disabled)
			ui.Button("Outside")
		})
	}, testkit.WithSize(360, 340))
	h.SetLocale("en")

	checkPopup := func(want bool) {
		t.Helper()
		if _, ok := h.AccessByRole(ui.RoleList, ""); ok != want {
			t.Fatalf("popup visible=%t, want %t; texts=%q", ok, want, h.Texts())
		}
	}
	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	h.Type("release")
	h.Key(0, ui.KeyLeft)
	if !h.Focused("Tags") || state.Draft.Peek() != "release" {
		t.Fatal("Left on a nonempty draft must move the caret")
	}
	h.Key(ui.Shift, ui.KeyLeft)
	h.Command("copy")
	if got := h.Clipboard(); got != "s" {
		t.Fatalf("native selection copied %q, want s", got)
	}
	h.SetClipboard("z")
	h.Command("paste")
	if state.Draft.Peek() != "releaze" {
		t.Fatalf("clipboard replacement gave %q", state.Draft.Peek())
	}
	h.Command("undo")
	if state.Draft.Peek() != "release" {
		t.Fatalf("undo gave %q", state.Draft.Peek())
	}
	checkPopup(true)
	h.Compose("zhong", 5)
	checkPopup(false)
	h.Key(0, ui.KeyDown)
	checkPopup(false)
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"existing"}) {
		t.Fatalf("composition chose a row: %q", values.Peek())
	}
	h.Compose("", 0)
	draft := state.Draft.Peek()
	h.Key(0, ui.KeyDown)
	checkPopup(true)
	readOnly.Set(true)
	h.Frame()
	checkPopup(false)
	h.Key(0, ui.KeyDown)
	checkPopup(false)
	readOnly.Set(false)
	h.Frame()
	h.Key(0, ui.KeyDown)
	checkPopup(true)
	disabled.Set(true)
	h.Frame()
	checkPopup(false)
	disabled.Set(false)
	h.Frame()
	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyDown)
	checkPopup(true)
	h.Key(0, ui.KeyTab)
	checkPopup(false)
	if !h.Focused("Outside") || state.Draft.Peek() != draft || !slices.Equal(values.Peek(), []string{"existing"}) {
		t.Fatalf("focus and drafts after Tab: focused=%t values=%q draft=%q", h.Focused("Outside"), values.Peek(), state.Draft.Peek())
	}
}

func TestRowTurnoverKeepsNodesBounded(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"Initial row"}, slices.Equal)
	h := testkit.New(t, func() {
		taginput.Input(&state, values, taginput.Options{})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	h.Frame()
	wantNodes := len(h.AccessAll())
	for i := range 10 {
		id := fmt.Sprintf("Replacement %d", i)
		values.Set([]string{id})
		h.Frame()
		if !h.HasText(id) {
			t.Fatalf("replacement %q did not render", id)
		}
		if got := len(h.AccessAll()); got != wantNodes {
			t.Fatalf("replacement %d access nodes=%d, want %d", i, got, wantNodes)
		}
	}
}

func TestDisabledTagInputWithoutStateKeepsNodesBounded(t *testing.T) {
	values := ui.NewSignalFunc([]string{"Existing tag"}, slices.Equal)
	h := testkit.New(t, func() {
		taginput.Input(nil, values, taginput.Options{})
	}, testkit.WithSize(400, 250), testkit.WithReduceMotion(true))
	wantNodes := len(h.AccessAll())
	for range 10 {
		h.Frame()
		if got := len(h.AccessAll()); got != wantNodes {
			t.Fatalf("disabled input access nodes=%d, want %d", got, wantNodes)
		}
	}
	if !h.HasText(values.Peek()[0]) {
		t.Fatal("disabled input hid the host's tag")
	}
}

func TestTagInputSuggestionsPopupRetiresOnUnavailableOwner(t *testing.T) {
	for _, mode := range []string{"ancestor-disabled", "ancestor-disabled-click", "late-ancestor-disabled", "route-hidden", "window-hidden"} {
		t.Run(mode, func(t *testing.T) {
			var state taginput.State
			values := ui.NewSignalFunc([]string{"existing"}, slices.Equal)
			directory := []string{"release", "design"}
			unavailable := ui.NewSignal(false)
			changes := 0
			h := testkit.New(t, func() {
				route := ui.Column().Style(s.Width(280)).
					Hidden(func() bool { return unavailable.Get() && mode == "route-hidden" }).
					Disabled(func() bool {
						return unavailable.Get() && (mode == "ancestor-disabled" || mode == "ancestor-disabled-click")
					})
				route.Children(func() {
					taginput.Input(&state, values, taginput.Options{
						Label:       prop.Str("Tags"),
						Suggestions: func() []string { return directory },
						OnChange:    func([]string) { changes++ },
					})
				})
				if mode == "late-ancestor-disabled" {
					route.Disabled(unavailable)
				}
			}, testkit.WithSize(360, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			if err := h.Click("Tags"); err != nil {
				t.Fatal(err)
			}
			h.Type("rel")
			opt, ok := h.AccessByRole(ui.RoleListItem, "release")
			if !ok {
				t.Fatal("suggestion option did not open")
			}
			if _, ok := h.AccessByRole(ui.RoleList, ""); !ok {
				t.Fatal("suggestion listbox not mounted")
			}

			unavailable.Set(true)
			switch mode {
			case "window-hidden":
				h.SetWindowHidden(true)
				h.Frame()
			case "ancestor-disabled-click":
				h.ClickAt(testkit.AccessCenter(opt))
				h.Frame()
			default:
				h.Frame()
				h.Frame()
			}

			if _, ok := h.AccessByRole(ui.RoleList, ""); ok {
				t.Fatalf("%s: suggestions popup remained mounted after owner became unavailable", mode)
			}
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(values.Peek(), []string{"existing"}) || changes != 0 {
				t.Fatalf("%s: unavailable input adopted suggestion: values=%v changes=%d", mode, values.Peek(), changes)
			}
			if h.FrameRequested() {
				t.Fatalf("%s: retired taginput left frame requested", mode)
			}
			if mode == "route-hidden" || mode == "window-hidden" {
				h.AssertBudget(mode+"/idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
					h.Advance(time.Second)
				})
			} else {
				h.Advance(31 * time.Second)
				h.AssertBudget(mode+"/idle-after-caret", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
					h.Advance(time.Second)
				})
			}

			// Restore availability: popup must not silently resurrect; fresh interaction works.
			unavailable.Set(false)
			if mode == "window-hidden" {
				h.SetWindowHidden(false)
			}
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleList, ""); ok {
				t.Fatalf("%s: suggestions popup resurrected on restore", mode)
			}
			if err := h.Click("Tags"); err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyDown)
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(values.Peek(), []string{"existing", "release"}) || changes != 1 {
				t.Fatalf("%s: fresh adoption after restore failed: values=%v changes=%d", mode, values.Peek(), changes)
			}
		})
	}
}

func TestTagInputFocusRingAcrossAppearancesAndInvalid(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceLight, HighContrast: true},
		{Mode: theme.AppearanceDark, HighContrast: true},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(opts)
			tok := app.Tokens()
			var state taginput.State
			values := ui.NewSignalFunc([]string{"release"}, slices.Equal)
			invalid := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Percent(100)),
					s.Height(s.Percent(100)),
					s.Padding(24),
					s.Background(tok.Surface.Canvas),
				).Children(func() {
					taginput.Input(&state, values, taginput.Options{
						Label:   prop.Str("Tags"),
						Invalid: invalid.Get,
					})
				})
			}, testkit.WithSize(360, 180), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			editor, ok := h.AccessByRole(ui.RoleTextField, "Tags")
			if !ok {
				t.Fatal("missing Tags field")
			}
			// Frame wraps editor with 6 DIP padding + 1 DIP border.
			frameTop := int(editor.Bounds.Y) - 7
			cx := int(editor.Bounds.X + editor.Bounds.W/2)
			canvas := color.RGBA{tok.Surface.Canvas.R, tok.Surface.Canvas.G, tok.Surface.Canvas.B, 255}

			if err := h.Click("Tags"); err != nil {
				t.Fatal(err)
			}
			img := h.Image()
			wantRing := testkit.ColorFromStyle(tok.Focus.Ring)
			wantInvalid := testkit.ColorFromStyle(tok.Focus.InvalidRing)
			// Single-ring focus paints flush along the frame edge (2 DIP std, 3 DIP HC)
			// with no outer gapped ring or halo above frameTop.
			ringPix := img.RGBAAt(cx, frameTop)
			innerPix := img.RGBAAt(cx, frameTop+1)
			if ringPix != wantRing || innerPix != wantRing {
				t.Fatalf("focused tag input did not paint 2-DIP single-ring focus border at y=%d/%d: got %v/%v, want %v", frameTop, frameTop+1, ringPix, innerPix, wantRing)
			}
			for dy := 1; dy <= int(tok.Focus.Offset+tok.Focus.Width)+2; dy++ {
				if pix := img.RGBAAt(cx, frameTop-dy); pix != canvas {
					t.Fatalf("single-ring tag input painted stray outer pixel at y=%d: %v (want canvas %v)", frameTop-dy, pix, canvas)
				}
			}

			// Invalid state switches the single-ring focus border cleanly.
			invalid.Set(true)
			h.Frame()
			invalidImage := h.Image()
			invalidPix := invalidImage.RGBAAt(cx, frameTop)
			invalidInner := invalidImage.RGBAAt(cx, frameTop+1)
			if invalidPix != wantInvalid || invalidInner != wantInvalid {
				t.Fatalf("invalid single-ring focus border = %v/%v, want %v", invalidPix, invalidInner, wantInvalid)
			}
			if pix := invalidImage.RGBAAt(cx, frameTop-int(tok.Focus.Offset)-1); pix != canvas {
				t.Fatalf("invalid single-ring tag input painted stray outer pixel: %v", pix)
			}
		})
	}
}

func TestTagInputArrowsFollowRTLOrder(t *testing.T) {
	host := newTagHost([]string{"first", "last"})
	h := host.harness(t, taginput.Options{})
	h.SetDirection(ui.RightToLeft)
	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		key     ui.Key
		focused string
	}{
		{ui.KeyRight, "Remove last"},
		{ui.KeyRight, "Remove first"},
		{ui.KeyLeft, "Remove last"},
		{ui.KeyLeft, "Tags"},
		{ui.KeyBackspace, "Remove last"},
	} {
		h.Key(0, step.key)
		if !h.Focused(step.focused) || !slices.Equal(host.values.Peek(), []string{"first", "last"}) {
			t.Fatalf("key %v did not focus %q without changing tags: %v", step.key, step.focused, host.values.Peek())
		}
	}
}

func TestArmedTagTypingDisarmsAndEnterNeverDeletes(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"release", "web"}, slices.Equal)
	calls := 0
	hostShortcuts := 0
	h := testkit.New(t, func() {
		ui.Shortcut(ui.Ctrl, ui.KeyK, func() { hostShortcuts++ })
		ui.Shortcut(ui.Cmd, ui.KeyK, func() { hostShortcuts++ })
		ui.Shortcut(ui.Alt, ui.KeyK, func() { hostShortcuts++ })
		ui.Column().Style(s.Width(320)).Children(func() {
			taginput.Input(&state, values, taginput.Options{
				Label:    prop.Str("Tags"),
				Comma:    true,
				OnChange: func([]string) { calls++ },
			})
		})
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyBackspace)
	if !h.Focused("Remove web") {
		t.Fatal("Backspace on empty draft did not arm last tag")
	}

	// Enter on an armed tag must never remove it.
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"release", "web"}) || calls != 0 || !h.Focused("Remove web") {
		t.Fatalf("Enter removed or disarmed tag unexpectedly: values=%v calls=%d", values.Peek(), calls)
	}

	// Host Ctrl/Cmd/Alt shortcuts pass through cleanly while a tag is armed.
	h.Key(ui.Ctrl, ui.KeyK)
	h.Key(ui.Cmd, ui.KeyK)
	h.Key(ui.Alt, ui.KeyK)
	if hostShortcuts != 3 || !slices.Equal(values.Peek(), []string{"release", "web"}) || state.Draft.Peek() != "" {
		t.Fatalf("host shortcuts blocked or mutated armed tag: shortcuts=%d values=%v draft=%q", hostShortcuts, values.Peek(), state.Draft.Peek())
	}

	// Space disarms into the editor with a space and never deletes the armed tag.
	h.Key(0, ui.KeySpace)
	h.Type(" ")
	if !h.Focused("Tags") || state.Draft.Peek() != " " || !slices.Equal(values.Peek(), []string{"release", "web"}) || calls != 0 {
		t.Fatalf("Space on armed tag: focused=%t draft=%q values=%v calls=%d", h.Focused("Tags"), state.Draft.Peek(), values.Peek(), calls)
	}
	state.Draft.Set("")
	h.Frame()

	// Escape returns focus to editor without removing the armed tag.
	h.Key(0, ui.KeyBackspace)
	if !h.Focused("Remove web") {
		t.Fatal("expected web armed before Escape")
	}
	h.Key(0, ui.KeyEscape)
	if !h.Focused("Tags") || !slices.Equal(values.Peek(), []string{"release", "web"}) || calls != 0 {
		t.Fatalf("Escape from armed tag: focused=%t values=%v calls=%d", h.Focused("Tags"), values.Peek(), calls)
	}

	// Typing printable text immediately disarms and appends to the editor at the caret end.
	h.Key(0, ui.KeyBackspace)
	h.Type("a")
	if !h.Focused("Tags") || state.Draft.Peek() != "a" || !slices.Equal(values.Peek(), []string{"release", "web"}) {
		t.Fatalf("first printable char from armed state: focused=%t draft=%q values=%v", h.Focused("Tags"), state.Draft.Peek(), values.Peek())
	}
	h.Type("pi")
	if state.Draft.Peek() != "api" {
		t.Fatalf("subsequent typing did not append after caret: draft=%q", state.Draft.Peek())
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"release", "web", "api"}) || state.Draft.Peek() != "" || calls != 1 {
		t.Fatalf("Enter after typing from armed state: values=%v draft=%q calls=%d", values.Peek(), state.Draft.Peek(), calls)
	}

	// Compound ZWJ emoji typed from armed state stays intact and commits cleanly.
	h.Key(0, ui.KeyBackspace)
	if !h.Focused("Remove api") {
		t.Fatal("expected api armed before emoji")
	}
	const emoji = "👩\u200d💻"
	h.Type(emoji)
	if !h.Focused("Tags") || state.Draft.Peek() != emoji {
		t.Fatalf("compound ZWJ emoji corrupted from armed tag: focused=%t draft=%q want=%q", h.Focused("Tags"), state.Draft.Peek(), emoji)
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"release", "web", "api", emoji}) || state.Draft.Peek() != "" || calls != 2 {
		t.Fatalf("compound ZWJ emoji commit failed: values=%v draft=%q calls=%d", values.Peek(), state.Draft.Peek(), calls)
	}

	// Existing non-empty Draft appends new text at the end when disarming from a focused chip.
	state.Draft.Set("pre")
	h.Frame()
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("Remove " + emoji) {
		t.Fatal("Shift+Tab did not focus last tag with existing draft")
	}
	h.Type("fix")
	if !h.Focused("Tags") || state.Draft.Peek() != "prefix" {
		t.Fatalf("typing with existing draft from armed tag: focused=%t draft=%q", h.Focused("Tags"), state.Draft.Peek())
	}
	state.Draft.Set("")
	h.Frame()

	// Direct comma-terminated printable input commits cleanly without deleting armed tag.
	h.Key(0, ui.KeyBackspace)
	if !h.Focused("Remove " + emoji) {
		t.Fatal("expected emoji armed")
	}
	h.Type("中文,")
	if !slices.Equal(values.Peek(), []string{"release", "web", "api", emoji, "中文"}) || state.Draft.Peek() != "" || !h.Focused("Tags") || calls != 3 {
		t.Fatalf("comma text from armed tag: values=%v draft=%q focused=%t calls=%d", values.Peek(), state.Draft.Peek(), h.Focused("Tags"), calls)
	}

	// Real IME composition on an armed tag suppresses trailing comma delimiter just like the editor.
	h.Key(0, ui.KeyBackspace)
	if !h.Focused("Remove 中文") {
		t.Fatal("expected 中文 armed before IME")
	}
	h.Compose("zhong", 5)
	h.Key(0, ui.KeyEnter)
	h.Type("设计,")
	if !h.Focused("Tags") || state.Draft.Peek() != "设计," || !slices.Equal(values.Peek(), []string{"release", "web", "api", emoji, "中文"}) || calls != 3 {
		t.Fatalf("IME commit with trailing comma on armed tag split unexpectedly: focused=%t draft=%q values=%v calls=%d", h.Focused("Tags"), state.Draft.Peek(), values.Peek(), calls)
	}
	state.Draft.Set("")
	h.Frame()

	// Delete removes the armed tag and returns focus to editor.
	h.Key(0, ui.KeyBackspace)
	h.Key(0, ui.KeyDelete)
	if !slices.Equal(values.Peek(), []string{"release", "web", "api", emoji}) || !h.Focused("Tags") || calls != 4 {
		t.Fatalf("Delete removal regressed: values=%v focused=%t calls=%d", values.Peek(), h.Focused("Tags"), calls)
	}

	// Double Backspace still removes the armed tag.
	h.Key(0, ui.KeyBackspace)
	h.Key(0, ui.KeyBackspace)
	if !slices.Equal(values.Peek(), []string{"release", "web", "api"}) || !h.Focused("Tags") || calls != 5 {
		t.Fatalf("double Backspace removal regressed: values=%v focused=%t calls=%d", values.Peek(), h.Focused("Tags"), calls)
	}
}

func TestArmedTagTypingWithSuggestionsOpensPopup(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"release"}, slices.Equal)
	suggestions := []string{"design", "docs"}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320)).Children(func() {
			taginput.Input(&state, values, taginput.Options{
				Label:       prop.Str("Tags"),
				Suggestions: func() []string { return suggestions },
			})
		})
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyBackspace)
	if !h.Focused("Remove release") {
		t.Fatal("expected release armed")
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(values.Peek(), []string{"release"}) {
		t.Fatalf("Enter deleted armed tag in suggestions mode: %v", values.Peek())
	}
	h.Type("de")
	if !h.Focused("Tags") || state.Draft.Peek() != "de" {
		t.Fatalf("typing from armed tag in suggestions mode: focused=%t draft=%q", h.Focused("Tags"), state.Draft.Peek())
	}
	if _, ok := h.AccessByRole(ui.RoleListItem, "design"); !ok {
		t.Fatal("expected matching suggestion option after typing from armed tag")
	}
}

func TestLargeTagSetTurnoverKeepsNodesBounded(t *testing.T) {
	var state taginput.State
	makeBatch := func(prefix string, n int) []string {
		out := make([]string, n)
		for i := range n {
			out[i] = fmt.Sprintf("%s-%02d", prefix, i)
		}
		return out
	}
	values := ui.NewSignalFunc(makeBatch("init", 16), slices.Equal)
	h := testkit.New(t, func() {
		taginput.Input(&state, values, taginput.Options{Label: prop.Str("Tags")})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	h.Frame()
	baseline := len(h.AccessAll())

	for round := range 5 {
		values.Set(makeBatch(fmt.Sprintf("r%d", round), 16))
		h.Frame()
		if got := len(h.AccessAll()); got != baseline {
			t.Fatalf("round %d nodes=%d, want %d", round, got, baseline)
		}
	}
	values.Set(makeBatch("small", 4))
	h.Frame()
	values.Set(makeBatch("large", 16))
	h.Frame()
	if got := len(h.AccessAll()); got != baseline {
		t.Fatalf("after shrink/expand nodes=%d, want %d", got, baseline)
	}
	values.Set(makeBatch("bulk", 270))
	h.Frame()
	bulkPeak := len(h.AccessAll())
	values.Set(makeBatch("bulk-next", 270))
	h.Frame()
	if got := len(h.AccessAll()); got != bulkPeak {
		t.Fatalf("after >256 turnover nodes=%d, want %d", got, bulkPeak)
	}
}

func TestChipPressThenAncestorDisableDoesNotRemove(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"release", "web"}, slices.Equal)
	ancDisabled := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320)).Disabled(ancDisabled).Children(func() {
			taginput.Input(&state, values, taginput.Options{
				Label:    prop.Str("Tags"),
				OnChange: func([]string) { calls++ },
			})
		})
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	chip, ok := h.AccessByRole(ui.RoleButton, "Remove web")
	if !ok {
		t.Fatal("missing chip")
	}
	pt := ui.Point{X: chip.Bounds.X + chip.Bounds.W/2, Y: chip.Bounds.Y + chip.Bounds.H/2}
	h.Press(pt, 0)
	ancDisabled.Set(true)
	// No intermediate h.Frame(): release immediately in the same turn.
	h.Release(pt)
	if !slices.Equal(values.Peek(), []string{"release", "web"}) || calls != 0 {
		t.Fatalf("releasing chip after no-frame ancestor disabled removed tag: values=%v calls=%d", values.Peek(), calls)
	}
}

func TestArmedChipHandlesNativePasteCommand(t *testing.T) {
	t.Run("sanitizes paste hands focus to editor places caret at end and respects comma policy", func(t *testing.T) {
		var state taginput.State
		values := ui.NewSignalFunc([]string{"release", "web"}, slices.Equal)
		commaOn := ui.NewSignal(true)
		changes := 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
				ui.DynamicOn(commaOn.Get, func(comma bool) {
					taginput.Input(&state, values, taginput.Options{
						Label:    prop.Str("Tags"),
						Comma:    comma,
						OnChange: func([]string) { changes++ },
					})
				})
			})
		}, testkit.WithSize(380, 220), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		// Focus editor, then press Left on empty draft to arm the last chip.
		if err := h.Click("Tags"); err != nil {
			t.Fatal(err)
		}
		h.Key(0, ui.KeyLeft)
		if !h.Focused("Remove web") {
			t.Fatal("expected last chip to be focused")
		}

		// Control-only clipboard refuses paste and leaves focus on chip.
		h.SetClipboard("\r\n\t")
		if h.Command("paste") {
			t.Fatal("control-only clipboard should not accept paste")
		}
		if !h.Focused("Remove web") || state.Draft.Peek() != "" {
			t.Fatalf("control-only paste mutated state: focused=%v draft=%q", h.Focused("Remove web"), state.Draft.Peek())
		}

		// Native paste sanitizes newlines/tabs, focuses editor, and places caret at end.
		h.SetClipboard("ops\n\tteam")
		if !h.Command("paste") {
			t.Fatal("armed chip rejected native paste command")
		}
		if !h.Focused("Tags") {
			t.Fatal("native paste on armed chip did not move focus to editor")
		}
		if got := state.Draft.Peek(); got != "opsteam" {
			t.Fatalf("draft after paste = %q, want %q", got, "opsteam")
		}
		h.Type("!")
		if got := state.Draft.Peek(); got != "opsteam!" {
			t.Fatalf("caret was not placed at end after chip paste: draft=%q", got)
		}

		// Clear draft, re-arm chip, and paste trailing comma with CommaCommit=true.
		state.Draft.Set("")
		h.Frame()
		h.Key(0, ui.KeyLeft)
		if !h.Focused("Remove web") {
			t.Fatal("failed to re-arm last chip")
		}
		h.SetClipboard("infra,")
		if !h.Command("pasteAndMatchStyle") {
			t.Fatal("armed chip rejected pasteAndMatchStyle")
		}
		if !slices.Equal(values.Peek(), []string{"release", "web", "infra"}) || changes != 1 || state.Draft.Peek() != "" {
			t.Fatalf("comma paste commit failed: values=%v changes=%d draft=%q", values.Peek(), changes, state.Draft.Peek())
		}

		// With Comma=false, trailing comma stays in draft without committing.
		commaOn.Set(false)
		h.Frame()
		if err := h.Click("Tags"); err != nil {
			t.Fatal(err)
		}
		h.Key(0, ui.KeyLeft)
		if !h.Focused("Remove infra") {
			t.Fatal("failed to arm newest chip")
		}
		h.SetClipboard("keep,")
		if !h.Command("paste") {
			t.Fatal("armed chip rejected paste when CommaCommit=false")
		}
		if state.Draft.Peek() != "keep," || !slices.Equal(values.Peek(), []string{"release", "web", "infra"}) || changes != 1 {
			t.Fatalf("paste with CommaCommit=false committed unexpectedly: draft=%q values=%v changes=%d", state.Draft.Peek(), values.Peek(), changes)
		}
	})

	t.Run("disabled ancestor rejects paste command cleanly", func(t *testing.T) {
		var state taginput.State
		values := ui.NewSignalFunc([]string{"web"}, slices.Equal)
		ancDisabled := ui.NewSignal(false)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(12)).Disabled(ancDisabled).Children(func() {
				taginput.Input(&state, values, taginput.Options{
					Label: prop.Str("Tags"),
				})
			})
		}, testkit.WithSize(380, 220), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		if err := h.Click("Tags"); err != nil {
			t.Fatal(err)
		}
		h.Key(0, ui.KeyLeft)
		if !h.Focused("Remove web") {
			t.Fatal("expected chip focus")
		}
		h.SetClipboard("blocked")
		ancDisabled.Set(true)
		if h.Command("paste") {
			t.Fatal("disabled ancestor allowed paste command on chip")
		}
		if state.Draft.Peek() != "" || !slices.Equal(values.Peek(), []string{"web"}) {
			t.Fatalf("disabled paste mutated state: draft=%q values=%v", state.Draft.Peek(), values.Peek())
		}
	})
}

func TestRepeatedTagOccurrencesHaveIndependentFocus(t *testing.T) {
	want := []string{"a", "b", "b", "z"}
	host := newTagHost(want)
	changes := 0
	h := host.harness(t, taginput.Options{OnChange: func([]string) { changes++ }})
	check := func() {
		t.Helper()
		count := 0
		for _, row := range h.AccessAll() {
			if row.Name == "Remove b" && row.Role == ui.RoleButton {
				count++
			}
		}
		if count != 2 || !slices.Equal(host.values.Peek(), want) {
			t.Fatalf("chips=%d values=%q", count, host.values.Peek())
		}
	}
	check()
	host.values.Set([]string{"a", "b", "c", "z"})
	h.Frame()
	host.values.Set(slices.Clone(want))
	h.Frame()
	check()
	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	for range want {
		h.Key(0, ui.KeyLeft)
	}
	if !h.Focused("Remove a") {
		t.Fatal("missing first chip focus")
	}
	for _, name := range []string{"Remove b", "Remove b", "Remove z", "Tags"} {
		h.Key(0, ui.KeyRight)
		if !h.Focused(name) {
			t.Fatalf("expected focus on %q", name)
		}
	}
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyDelete)
	if changes != 1 || !slices.Equal(host.values.Peek(), []string{"a", "b", "z"}) {
		t.Fatalf("values=%q changes=%d", host.values.Peek(), changes)
	}
}

func BenchmarkTagInputHotFrame200Tags(b *testing.B) {
	var state taginput.State
	vals := make([]string, 200)
	for i := range vals {
		vals[i] = fmt.Sprintf("service-tag-%03d", i)
	}
	values := ui.NewSignalFunc(vals, slices.Equal)
	tt := ui.NewTester(func() {
		theme.WithReducedMotion(ui.NewSignal(true), func() {
			ui.Column().Style(s.Width(480)).Children(func() {
				taginput.Input(&state, values, taginput.Options{Label: prop.Str("Tags")})
			})
		})
	}, 540, 800)
	defer tt.Close()
	tt.Frame()
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}

func TestTagInputDisabledContract(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"a", "b", "c", "d"}, slices.Equal)
	invalid := ui.NewSignal(false)
	changes := 0

	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return taginput.Input(&state, values, taginput.Options{
				Label:    prop.Str("Tags"),
				Invalid:  invalid.Get,
				OnChange: func([]string) { changes++ },
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			invalid.Set(!invalid.Peek())
			h.Frame()
		},
		Trigger: func(h *testkit.Harness) {
			if btn, ok := h.AccessByRole(ui.RoleButton, ""); ok {
				h.ClickAt(btn.Bounds.Center())
			}
		},
		Fires: func() int {
			return changes
		},
	})
}

func TestTagInputFreeEntryNativeUndoClearsDuplicateFeedback(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"alpha"}, slices.Equal)
	h := testkit.New(t, func() {
		taginput.Input(&state, values, taginput.Options{
			Label: prop.Str("Tags"),
		})
	}, testkit.WithSize(360, 180), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.MustClick("Tags")
	h.Type("alpha")
	h.Key(0, ui.KeyEnter)
	if !h.HasText("alpha is already added.") {
		t.Fatalf("missing duplicate warning; texts=%v", h.Texts())
	}
	h.Command("undo")
	h.Frame()
	if h.HasText("alpha is already added.") {
		t.Fatalf("native undo left stale duplicate warning; draft=%q texts=%v", state.Draft.Peek(), h.Texts())
	}
}

func TestHeldBackspaceStopsBeforeTags(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"alpha", "beta", "gamma"}, slices.Equal)
	calls := 0
	h := testkit.New(t, func() {
		taginput.Input(&state, values, taginput.Options{Label: prop.Str("Tags"), OnChange: func([]string) { calls++ }})
	})
	h.SetLocale("en")
	if err := h.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	hold := func() {
		h.KeyPress(0, ui.KeyBackspace)
		for range 7 {
			h.KeyRepeat(0, ui.KeyBackspace)
		}
		h.KeyRelease(0, ui.KeyBackspace)
	}
	h.Type("ab")
	hold()
	if state.Draft.Peek() != "" || !h.Focused("Tags") || calls != 0 {
		t.Fatalf("draft=%q tags=%v calls=%d", state.Draft.Peek(), values.Peek(), calls)
	}
	hold()
	if !h.Focused("Remove gamma") || calls != 0 {
		t.Fatal("expected only selection")
	}
	hold()
	if !slices.Equal(values.Peek(), []string{"alpha", "beta"}) || calls != 1 {
		t.Fatalf("tags=%v calls=%d", values.Peek(), calls)
	}
}

func TestHeldChipDeletionStopsBeforeDraft(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyBackspace, ui.KeyDelete} {
		t.Run(fmt.Sprint(key), func(t *testing.T) {
			var state taginput.State
			values := ui.NewSignalFunc([]string{"alpha", "beta"}, slices.Equal)
			h := testkit.New(t, func() {
				ui.Column().OnKey(func(k ui.KeyEvent) bool {
					if k.Repeat && k.Key == key {
						t.Error("repeat escaped field")
					}
					return false
				}).Children(func() { taginput.Input(&state, values, taginput.Options{Label: prop.Str("Tags")}) })
			})
			h.SetLocale("en")
			h.MustClick("Tags")
			h.Type("hello")
			if key == ui.KeyDelete {
				h.Key(0, ui.KeyHome)
			}
			h.MustFocus("Remove beta")
			h.KeyPress(0, key)
			h.KeyRepeat(0, key)
			h.KeyRelease(0, key)
			if !h.Focused("Tags") || state.Draft.Peek() != "hello" || !slices.Equal(values.Peek(), []string{"alpha"}) {
				t.Fatalf("draft=%q tags=%v", state.Draft.Peek(), values.Peek())
			}
			h.Key(0, key)
			if len(state.Draft.Peek()) != 4 {
				t.Fatalf("fresh press ignored: %q", state.Draft.Peek())
			}
		})
	}
}

func TestWrappedTagWhitespaceFocus(t *testing.T) {
	var state taginput.State
	values := ui.NewSignalFunc([]string{"release", "web", "design-system", "review", "product"}, slices.Equal)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(250)).Children(func() {
			taginput.Input(&state, values, taginput.Options{Label: prop.Str("Tags"), Suggestions: func() []string { return []string{"next"} }})
		})
	}, testkit.WithSize(320, 300))
	h.SetLocale("en")
	first := h.MustAccessByRole(ui.RoleButton, "Remove release").Bounds
	last := h.MustAccessByRole(ui.RoleButton, "Remove product").Bounds
	if last.Y <= first.Y {
		t.Fatal("tags did not wrap")
	}
	h.ClickAt(ui.Point{X: 245, Y: first.Center().Y})
	if !h.MustAccessByRole(ui.RoleComboBox, "Tags").Expanded {
		t.Error("blank click did not open suggestions")
	}
	h.Type("next")
	if state.Draft.Peek() != "next" || len(values.Peek()) != 5 {
		t.Fatalf("draft=%q tags=%v", state.Draft.Peek(), values.Peek())
	}
	h.MustClick("Remove release")
	if len(values.Peek()) != 4 {
		t.Fatal("chip click did not remove exactly one tag")
	}
}
