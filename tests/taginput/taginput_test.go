package taginput_test

import (
	"fmt"
	"image/color"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/taginput"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestConfirmationDuplicateFocusAndRemoval(t *testing.T) {
	var state taginput.State
	values := []string{"release", "web"}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(280).Children(func() {
			c.Key("tags")
			taginput.Input(c, &state, &values, taginput.Options{Label: "Tags", Comma: true, OnChange: func(next []string) { calls++; next[0] = "isolated" }})
		})
	}, 350, 300)
	tt.SetLocale("en")
	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Type("  中文  ")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values, []string{"release", "web", "中文"}) || state.Draft != "" || calls != 1 {
		t.Fatalf("confirm: %v %q %d", values, state.Draft, calls)
	}
	tt.Type("RELEASE")
	tt.Key(0, ui.KeyEnter)
	if len(values) != 3 || calls != 1 || !tt.HasText("release is already added.") {
		t.Fatal("duplicate not rejected with feedback")
	}
	state.Draft = ""
	tt.Frame()
	tt.Type("release,")
	if state.Draft != "release" || len(values) != 3 || !tt.HasText("release is already added.") {
		t.Fatal("duplicate comma must remove only delimiter")
	}
	state.Draft = ""
	tt.Frame()
	tt.Key(0, ui.KeyBackspace)
	if len(values) != 3 || !tt.Focused("Remove 中文") {
		t.Fatal("first Backspace must select last tag")
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Remove web") {
		t.Fatal("Left did not navigate")
	}
	tt.Key(0, ui.KeyDelete)
	if !slices.Equal(values, []string{"release", "中文"}) || !tt.Focused("Tags") || calls != 2 {
		t.Fatal("delete/focus contract")
	}
	if err := tt.Click("Remove release"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(values, []string{"中文"}) || !tt.Focused("Tags") {
		t.Fatal("mouse removal")
	}
	tt.Type("design,")
	if !slices.Equal(values, []string{"中文", "design"}) || state.Draft != "" {
		t.Fatalf("comma: %v %q", values, state.Draft)
	}
	tt.Type("   ")
	tt.Key(0, ui.KeyEnter)
	if len(values) != 2 || state.Draft != "" || calls != 4 {
		t.Fatal("blank confirmation")
	}
}

type tagHost struct {
	values     []string
	afterInput func()
}

func (h *tagHost) tester(o taginput.Options) *ui.Tester {
	var state taginput.State
	o.Label, o.ReduceMotion = "Tags", true
	tt := ui.NewTester(func(c *ui.Context) {
		taginput.Input(c.Key("tags"), &state, &h.values, o)
		if h.afterInput != nil {
			h.afterInput()
			h.afterInput = nil
		}
	}, 420, 180)
	tt.SetLocale("en")
	return tt
}

func focusBeta(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Remove beta") {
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
			name    string
			update  []string
			inPlace bool
			calls   int
			want    []string
		}{
			{"unchanged", nil, false, 1, remaining},
			{"reordered", reordered, false, 1, remaining},
			{"removed", remaining, false, 0, remaining},
			{"reordered-in-place", reordered, true, 1, remaining},
			{"removed-in-place", remaining, true, 0, remaining},
			{"renamed", renamed, true, 0, renamed},
			{"new-neighbors", []string{"gamma", "delta", "beta", "alpha"}, false, 1, []string{"gamma", "delta", "alpha"}},
		} {
			t.Run(action.name+"/"+tc.name, func(t *testing.T) {
				host := tagHost{values: []string{"alpha", "beta", "gamma"}}
				var changes [][]string
				tt := host.tester(taginput.Options{Suggestions: action.suggestions, OnChange: func(next []string) {
					changes = append(changes, next)
				}})
				var x, y float32
				if action.key == ui.KeyUnknown {
					chip, ok := tt.AccessByRole(ui.RoleButton, "Remove beta")
					if !ok {
						t.Fatal("missing Remove beta button")
					}
					x, y = chip.Bounds.X+chip.Bounds.W/2, chip.Bounds.Y+chip.Bounds.H/2
					tt.Press(x, y)
				} else {
					focusBeta(t, tt)
				}
				if tc.update != nil {
					host.afterInput = func() {
						if tc.inPlace {
							copy(host.values, tc.update)
							host.values = host.values[:len(tc.update)]
						} else {
							host.values = slices.Clone(tc.update)
						}
					}
				}
				if action.key == ui.KeyUnknown {
					tt.Release(x, y)
				} else {
					tt.Key(0, action.key)
				}
				if !slices.Equal(host.values, tc.want) || len(changes) != tc.calls || !tt.Focused("Tags") {
					t.Fatalf("values=%q changes=%q editor focused=%t", host.values, changes, tt.Focused("Tags"))
				}
				if tc.calls == 1 {
					if !slices.Equal(changes[0], tc.want) {
						t.Fatalf("OnChange received %q, want %q", changes[0], tc.want)
					}
					changes[0][0] = "changed snapshot"
					if !slices.Equal(host.values, tc.want) {
						t.Fatalf("snapshot edit changed host values to %q", host.values)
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
		{"removed", []string{}, ui.KeyLeft, "Tags"},
		{"inserted-neighbor", []string{"alpha", "beta", "delta"}, ui.KeyRight, "Remove delta"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := tagHost{values: []string{"alpha", "beta", "gamma"}}
			tt := host.tester(taginput.Options{})
			focusBeta(t, tt)
			host.afterInput = func() { host.values = tc.update }
			tt.Key(0, tc.key)
			if !tt.Focused(tc.focus) {
				t.Fatalf("expected focus on %q after host update to %q", tc.focus, host.values)
			}
		})
	}
}

func TestEmptyEditorFocusesNewLastTag(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyBackspace} {
		host := tagHost{values: []string{"alpha"}}
		tt := host.tester(taginput.Options{})
		if err := tt.Click("Tags"); err != nil {
			t.Fatal(err)
		}
		host.afterInput = func() { host.values = append(host.values, "beta") }
		tt.Frame()
		// OnTextKey receives the key before the next build can bind beta.
		if _, rendered := tt.AccessByRole(ui.RoleButton, "Remove beta"); rendered {
			t.Fatal("beta already rendered before the key arrived")
		}
		tt.Key(0, key)
		if !tt.Focused("Remove beta") || !slices.Equal(host.values, []string{"alpha", "beta"}) {
			t.Errorf("key=%v values=%q, expected focus on the new last tag", key, host.values)
		}
	}
}

func TestIMEExternalUpdatesAndInstanceIsolation(t *testing.T) {
	var a, b taginput.State
	av, bv := []string{}, []string{"other"}
	disabled, readonly := false, false
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(260).Children(func() {
			c.Key("a")
			taginput.Input(c, &a, &av, taginput.Options{Label: "First", Comma: true, Disabled: disabled, ReadOnly: readonly, OnChange: func([]string) { calls++ }})
			c.Key("b")
			taginput.Input(c, &b, &bv, taginput.Options{Label: "Second"})
		})
	}, 350, 350)
	tt.SetLocale("en")
	_ = tt.Click("First")
	tt.Compose("zhong,", 6)
	tt.Key(0, ui.KeyEnter)
	if len(av) != 0 {
		t.Fatal("composition submitted")
	}
	a.Draft = ""
	tt.Frame()
	tt.Compose("zhong", 5)
	tt.Type("中文")
	tt.Compose("", 0)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(av, []string{"中文"}) {
		t.Fatalf("IME commit: %v draft %q", av, a.Draft)
	}
	tt.Type("unfinished")
	_ = tt.Click("Second")
	if a.Draft != "unfinished" || b.Draft != "" || len(av) != 1 {
		t.Fatal("blur or second instance changed current draft")
	}
	av = []string{"external"}
	a.Draft = "replacement"
	tt.Frame()
	if calls != 1 || a.Draft != "replacement" {
		t.Fatal("external update callback or draft")
	}
	disabled = true
	tt.Frame()
	_ = tt.Click("First")
	tt.Type("x")
	_ = tt.Click("Remove external")
	if len(av) != 1 || a.Draft != "replacement" {
		t.Fatal("disabled edited")
	}
	disabled = false
	readonly = true
	tt.Frame()
	_ = tt.Click("First")
	tt.Type("x")
	tt.Key(0, ui.KeyEnter)
	if a.Draft != "replacement" || len(av) != 1 {
		t.Fatal("readonly edited")
	}
	av = nil
	a.Draft = ""
	readonly = false
	tt.Frame()
	_ = tt.Click("First")
	tt.Type("fresh")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(av, []string{"fresh"}) || !slices.Equal(bv, []string{"other"}) {
		t.Fatal("clear/isolation")
	}
}

func TestWrappingLongTagsAndStableEditor(t *testing.T) {
	state := taginput.State{Draft: "unfinished"}
	values := []string{"release", "web", "A very long label that must stay within the available field width", "中文标签"}
	width := float32(220)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(width).Children(func() {
			c.Key("tags")
			taginput.Input(c, &state, &values, taginput.Options{Label: "Tags", ReduceMotion: true})
		})
	}, 520, 500)
	tt.SetLocale("en")
	editor, ok := tt.AccessByRole(ui.RoleTextField, "Tags")
	if !ok {
		t.Fatal("missing editor")
	}
	for _, v := range values {
		a, ok := tt.AccessByRole(ui.RoleButton, "Remove "+v)
		if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > width+1 {
			t.Fatalf("overflow: %q %+v", v, a.Bounds)
		}
	}
	if editor.Bounds.Y < 50 {
		t.Fatal("rows did not grow")
	}
	_ = tt.Click("Tags")
	tt.Key(0, ui.KeyEnd)
	tt.Type(" text")
	width = 460
	tt.Frame()
	if state.Draft != "unfinished text" || !tt.Focused("Tags") {
		t.Fatal("width change lost editing identity")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if state.Draft == "unfinished text" {
		t.Fatal("width change lost undo")
	}
	values = []string{"new"}
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("resume")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values, []string{"new", "resume"}) {
		t.Fatal("external update replaced editor")
	}
}

func TestDuplicateFeedbackEndsWithoutChangingDraft(t *testing.T) {
	for _, change := range []string{"blur", "readonly", "disabled", "external"} {
		t.Run(change, func(t *testing.T) {
			var state taginput.State
			values := []string{"web"}
			readonly, disabled := false, false
			calls := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Width(260).Children(func() {
					c.Key("tags")
					taginput.Input(c, &state, &values, taginput.Options{Label: "Tags", ReadOnly: readonly, Disabled: disabled, Description: "Add project tags", OnChange: func([]string) { calls++ }})
					ui.Button(c, "Outside")
				})
			}, 320, 220)
			if err := tt.Click("Tags"); err != nil {
				t.Fatal(err)
			}
			tt.Type("WEB")
			tt.Key(0, ui.KeyEnter)
			if !tt.HasText("「web」已在标签中。") {
				t.Fatal("missing unambiguous duplicate message")
			}
			switch change {
			case "blur":
				if err := tt.Click("Outside"); err != nil {
					t.Fatal(err)
				}
			case "readonly":
				readonly = true
			case "disabled":
				disabled = true
			case "external":
				values = []string{"host"}
			}
			tt.Frame()
			if tt.HasText("「web」已在标签中。") || !tt.HasText("Add project tags") || state.Draft != "WEB" || calls != 0 {
				t.Fatal("ending feedback changed the draft, called the host, or retained stale status")
			}
		})
	}
}

func TestOnlyTruncatedTagsHaveHoverAndKeyboardTooltips(t *testing.T) {
	var state taginput.State
	long := "customer-facing-accessibility-review"
	values := []string{"web", long}
	width := float32(170)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(width).Children(func() {
			c.Key("tags")
			taginput.Input(c, &state, &values, taginput.Options{Label: "Tags", ReduceMotion: true})
		})
	}, 600, 240)
	tt.SetLocale("en")
	tt.Frame()
	short, _ := tt.AccessByRole(ui.RoleButton, "Remove web")
	clipped, _ := tt.AccessByRole(ui.RoleButton, "Remove "+long)
	if short.Description != "" || clipped.Description != long {
		t.Fatalf("tooltip descriptions: short=%q long=%q", short.Description, clipped.Description)
	}
	tt.Move(short.Bounds.X+short.Bounds.W/2, short.Bounds.Y+short.Bounds.H/2)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("complete short tag shows redundant tooltip")
	}
	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Advance(time.Second)
	if !tt.Focused("Remove " + long) {
		t.Fatal("keyboard pick lost tag identity")
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatalf("keyboard-focused clipped tag has no full-value tooltip; texts=%q", tt.Texts())
	}
	width = 560
	tt.Frame()
	tt.Frame()
	expanded, _ := tt.AccessByRole(ui.RoleButton, "Remove "+long)
	if expanded.Description != "" {
		t.Fatal("tooltip remains after value fits")
	}
	if !tt.Focused("Remove " + long) {
		t.Fatal("resize lost focus")
	}
}

func TestSuggestionsSelectionCreationAndHostChanges(t *testing.T) {
	var state taginput.State
	values := []string{"free value"}
	directory := []string{"设计系统", "设计评审", "Release", " release "}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(240).Children(func() {
			c.Key("tags")
			taginput.Input(c, &state, &values, taginput.Options{Label: "Tags", Suggestions: directory, Comma: true, OnChange: func([]string) { calls++ }})
			ui.Button(c, "Outside")
		})
	}, 450, 500)
	tt.SetLocale("en")
	_ = tt.Click("Tags")
	tt.Type("设")
	if !tt.HasText("设计系统") || !tt.HasText("设计评审") || !tt.HasText("Create “设”") {
		t.Fatalf("filter: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values, []string{"free value", "设计系统"}) || state.Draft != "" || calls != 1 || !tt.Focused("Tags") {
		t.Fatalf("choose: %v %q %d", values, state.Draft, calls)
	}
	tt.Type("新标签")
	tt.Key(0, ui.KeyEnter)
	if !slices.Contains(values, "新标签") || calls != 2 {
		t.Fatalf("create: %v", values)
	}
	tt.Type("release")
	if tt.HasText("Create “release”") {
		t.Fatal("exact match offered creation")
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Contains(values, "Release") || slices.Contains(values, "release") {
		t.Fatalf("canonical exact: %v", values)
	}
	tt.Type("draft")
	tt.Key(0, ui.KeyEscape)
	if state.Draft != "draft" || tt.HasText("Create “draft”") {
		t.Fatal("Escape erased draft or retained popup")
	}
	_ = tt.Click("Outside")
	if state.Draft != "draft" || calls != 3 {
		t.Fatal("blur committed")
	}
	values = []string{"host", "unknown free value"}
	state.Draft = ""
	directory = []string{"updated"}
	tt.Frame()
	_ = tt.Click("Tags")
	tt.Type("up")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values, []string{"host", "unknown free value", "updated"}) || calls != 4 {
		t.Fatalf("host updates: %v %d", values, calls)
	}
	values = nil
	state.Draft = ""
	directory = []string{}
	tt.Frame()
	tt.Type("fresh,")
	if len(values) != 0 {
		t.Fatal("comma bypassed explicit creation")
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values, []string{"fresh,"}) {
		t.Fatalf("empty directory: %v", values)
	}
}

func TestSuggestionCompositionAndDirectoryChange(t *testing.T) {
	var state taginput.State
	var values []string
	directory := []string{"中文", "Chinese"}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(240).Children(func() { taginput.Input(c, &state, &values, taginput.Options{Label: "Tags", Suggestions: directory}) })
	}, 400, 400)
	_ = tt.Click("Tags")
	tt.Compose("zhong", 5)
	tt.Key(0, ui.KeyEnter)
	if len(values) != 0 {
		t.Fatal("composition committed")
	}
	tt.Compose("", 0)
	tt.Frame()
	state.Draft = "中"
	tt.Frame()
	tt.Type("文")
	directory = []string{"中文新目录"}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if slices.Contains(values, "中文") {
		t.Fatal("removed directory value committed from stale row")
	}
}

func TestExplicitCreationBesideMatchesAndDuplicate(t *testing.T) {
	var state taginput.State
	var values []string
	disabled, readonly := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(240).Children(func() {
			taginput.Input(c, &state, &values, taginput.Options{Label: "Tags", Suggestions: []string{"设计系统", "设计评审"}, Disabled: disabled, ReadOnly: readonly})
		})
	}, 400, 400)
	tt.SetLocale("en")
	_ = tt.Click("Tags")
	tt.Type("设")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values, []string{"设"}) {
		t.Fatalf("explicit create beside matches: %v", values)
	}
	tt.Type("设")
	tt.Key(0, ui.KeyEnter)
	if len(values) != 1 || !tt.HasText("设 is already added.") {
		t.Fatalf("selected duplicate: %v %v", values, tt.Texts())
	}
	state.Draft = "设计"
	tt.Frame()
	tt.Type("系")
	disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if len(values) != 1 {
		t.Fatal("disabled candidate committed")
	}
	disabled = false
	readonly = true
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if len(values) != 1 {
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
			appearance := theme.NewAppearance(options)
			for _, width := range []float32{120, 200, 520} {
				var state taginput.State
				var values []string
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Column(c).Width(460).Children(func() {
						taginput.Input(c, &state, &values, taginput.Options{Label: "Tags", Suggestions: []string{"Alpha", "Beta"}})
					})
				}, int(width), 300)
				_ = tt.Click("Tags")
				tt.Type("A")
				panel, ok := tt.AccessByRole(ui.RoleListBox, "")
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
	var values []string
	directory := []string{"release"}
	tt := ui.NewTester(func(c *ui.Context) {
		taginput.Input(c, &state, &values, taginput.Options{Label: "Tags", Suggestions: directory})
	}, 360, 260)
	tt.SetLocale("en")
	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Type("release")
	row, ok := tt.AccessByRole(ui.RoleOption, "release")
	if !ok {
		t.Fatal("missing exact directory option")
	}
	x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2
	tt.Press(x, y)
	directory = []string{}
	tt.Frame()
	tt.Release(x, y)
	if len(values) != 0 || state.Draft != "release" {
		t.Fatalf("removed option activated Create: values=%q draft=%q", values, state.Draft)
	}
	if err := tt.Click("Create “release”"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(values, []string{"release"}) || !tt.Focused("Tags") {
		t.Fatalf("explicit Create: values=%q draft=%q", values, state.Draft)
	}
}

func TestSuggestionsUseConsistentUnicodeFold(t *testing.T) {
	var state taginput.State
	var values []string
	tt := ui.NewTester(func(c *ui.Context) {
		taginput.Input(c, &state, &values, taginput.Options{Label: "Tags", Suggestions: []string{"finalς", "FINALΣ", "finalσ"}})
	}, 360, 260)
	tt.SetLocale("en")
	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Type("σ")
	if !tt.HasText("finalς") || tt.HasText("FINALΣ") || tt.HasText("finalσ") {
		t.Fatalf("fold must find and deduplicate all forms, keeping first spelling: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values, []string{"finalς"}) {
		t.Fatalf("selected spelling: %q", values)
	}
}

func TestSuggestionsNativeEditingAndPopupLifetime(t *testing.T) {
	var state taginput.State
	values := []string{"existing"}
	directory := []string{"existing", "release"}
	readOnly, disabled := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			taginput.Input(c, &state, &values, taginput.Options{
				Label: "Tags", Suggestions: directory, ReadOnly: readOnly, Disabled: disabled,
			})
			ui.Button(c, "Outside")
		})
	}, 360, 340)
	tt.SetLocale("en")
	checkPopup := func(want bool) {
		t.Helper()
		if _, ok := tt.AccessByRole(ui.RoleListBox, ""); ok != want {
			t.Fatalf("popup visible=%t, want %t; texts=%q", ok, want, tt.Texts())
		}
	}
	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Type("release")
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Tags") || state.Draft != "release" {
		t.Fatal("Left on a nonempty draft must move the caret")
	}
	tt.Key(ui.Shift, ui.KeyLeft)
	tt.Command("copy")
	if got := tt.Clipboard(); got != "s" {
		t.Fatalf("native selection copied %q, want s", got)
	}
	tt.SetClipboard("z")
	tt.Command("paste")
	if state.Draft != "releaze" {
		t.Fatalf("clipboard replacement gave %q", state.Draft)
	}
	tt.Command("undo")
	if state.Draft != "release" {
		t.Fatalf("undo gave %q", state.Draft)
	}
	checkPopup(true)
	tt.Compose("zhong", 5)
	checkPopup(false)
	tt.Key(0, ui.KeyDown)
	checkPopup(false)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values, []string{"existing"}) {
		t.Fatalf("composition chose a row: %q", values)
	}
	tt.Compose("", 0)
	draft := state.Draft
	tt.Key(0, ui.KeyDown)
	checkPopup(true)
	readOnly = true
	tt.Frame()
	checkPopup(false)
	tt.Key(0, ui.KeyDown)
	checkPopup(false)
	readOnly = false
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	checkPopup(true)
	disabled = true
	tt.Frame()
	checkPopup(false)
	disabled = false
	tt.Frame()
	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	checkPopup(true)
	tt.Key(0, ui.KeyTab)
	checkPopup(false)
	if !tt.Focused("Outside") || state.Draft != draft || !slices.Equal(values, []string{"existing"}) {
		t.Fatalf("focus and drafts after Tab: focused=%t values=%q draft=%q", tt.Focused("Outside"), values, state.Draft)
	}
}

func TestRowTurnoverKeepsWindowHandlesBounded(t *testing.T) {
	var state taginput.State
	var values []string
	setRow := func(id string) { values = []string{id} }
	setRow("Initial row")
	var registered int
	tt := ui.NewTester(func(c *ui.Context) {
		taginput.Input(c, &state, &values, taginput.Options{ReduceMotion: true})
		// MyGo registers native focus handles for the lifetime of the window.
		registered = reflect.ValueOf(c).Elem().FieldByName("rt").Elem().FieldByName("refs").Len()
	}, 640, 480)
	tt.Frame()
	want := registered
	for i := range 10 {
		id := fmt.Sprintf("Replacement %d", i)
		setRow(id)
		tt.Frame()
		if !tt.HasText(id) {
			t.Fatalf("replacement %q did not render", id)
		}
		if registered != want {
			t.Fatalf("replacement %d registered %d handles, want %d", i, registered, want)
		}
	}
}

func TestDisabledTagInputWithoutStateKeepsWindowHandlesBounded(t *testing.T) {
	values := []string{"Existing tag"}
	var registered int
	tt := ui.NewTester(func(c *ui.Context) {
		taginput.Input(c.Key("tags"), nil, &values, taginput.Options{ReduceMotion: true})
		registered = reflect.ValueOf(c).Elem().FieldByName("rt").Elem().FieldByName("refs").Len()
	}, 400, 250)
	want := registered
	for range 10 {
		tt.Frame()
		if registered != want {
			t.Fatalf("disabled input registered %d handles, want %d", registered, want)
		}
	}
	if !tt.HasText(values[0]) {
		t.Fatal("disabled input hid the host's tag")
	}
}

func TestTagInputSuggestionsPopupRetiresOnUnavailableOwner(t *testing.T) {
	for _, mode := range []string{"ancestor-disabled", "ancestor-disabled-click", "late-ancestor-disabled", "route-hidden", "window-hidden"} {
		t.Run(mode, func(t *testing.T) {
			var state taginput.State
			values := []string{"existing"}
			directory := []string{"release", "design"}
			unavailable := false
			changes, builds := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				route := ui.Column(c).Width(280).
					Hidden(unavailable && mode == "route-hidden").
					Disabled(unavailable && (mode == "ancestor-disabled" || mode == "ancestor-disabled-click"))
				route.Children(func() {
					c.Key("tags")
					taginput.Input(c, &state, &values, taginput.Options{
						Label:        "Tags",
						Suggestions:  directory,
						ReduceMotion: true,
						OnChange:     func([]string) { changes++ },
					})
				})
				if mode == "late-ancestor-disabled" {
					route.Disabled(unavailable)
				}
			}, 360, 320)
			tt.SetLocale("en")

			if err := tt.Click("Tags"); err != nil {
				t.Fatal(err)
			}
			tt.Type("rel")
			opt, ok := tt.AccessByRole(ui.RoleOption, "release")
			if !ok {
				t.Fatal("suggestion option did not open")
			}
			if _, ok := tt.AccessByRole(ui.RoleListBox, ""); !ok {
				t.Fatal("suggestion listbox not mounted")
			}

			unavailable = true
			switch mode {
			case "window-hidden":
				tt.SetWindowHidden(true)
				tt.Frame()
			case "ancestor-disabled-click":
				tt.ClickAt(opt.Bounds.X+opt.Bounds.W/2, opt.Bounds.Y+opt.Bounds.H/2)
				tt.Frame()
			default:
				tt.Frame()
			}

			if _, ok := tt.AccessByRole(ui.RoleListBox, ""); ok {
				t.Fatalf("%s: suggestions popup remained mounted after owner became unavailable", mode)
			}
			tt.Key(0, ui.KeyEnter)
			if !slices.Equal(values, []string{"existing"}) || changes != 0 {
				t.Fatalf("%s: unavailable input adopted suggestion: values=%v changes=%d", mode, values, changes)
			}
			if tt.FramePending() {
				t.Fatalf("%s: retired taginput left frame pending", mode)
			}
			if mode == "route-hidden" || mode == "window-hidden" {
				idle := builds
				tt.Advance(time.Second)
				if builds != idle {
					t.Fatalf("%s: retired taginput triggered %d idle builds", mode, builds-idle)
				}
			} else {
				// MyGo's native TextInput caret blinks for 30s if still focused while an
				// ancestor disables it; past that timeout the retired field must be quiet.
				tt.Advance(31 * time.Second)
				idle := builds
				tt.Advance(time.Second)
				if builds != idle {
					t.Fatalf("%s: retired taginput triggered %d idle builds after caret timeout", mode, builds-idle)
				}
			}

			// Restore availability: popup must not silently resurrect; fresh interaction works.
			unavailable = false
			if mode == "window-hidden" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleListBox, ""); ok {
				t.Fatalf("%s: suggestions popup resurrected on restore", mode)
			}
			if err := tt.Click("Tags"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if !slices.Equal(values, []string{"existing", "release"}) || changes != 1 {
				t.Fatalf("%s: fresh adoption after restore failed: values=%v changes=%d", mode, values, changes)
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
			tok := theme.TokensForAppearance(app)
			var state taginput.State
			values := []string{"release"}
			invalid := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).Fill().Padding(24).Background(tok.Surface.Canvas).Children(func() {
					c.Key("tags")
					taginput.Input(c, &state, &values, taginput.Options{
						Label:        "Tags",
						Invalid:      invalid,
						ReduceMotion: true,
					})
				})
			}, 360, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")

			editor, ok := tt.AccessByRole(ui.RoleTextField, "Tags")
			if !ok {
				t.Fatal("missing Tags field")
			}
			// Frame wraps editor with 6 DIP padding + 1 DIP border.
			frameTop := int(editor.Bounds.Y) - 7
			cx := int(editor.Bounds.X + editor.Bounds.W/2)
			canvas := color.RGBA{tok.Surface.Canvas.R, tok.Surface.Canvas.G, tok.Surface.Canvas.B, 255}

			if err := tt.Click("Tags"); err != nil {
				t.Fatal(err)
			}
			img := tt.Image()
			ringY := frameTop - int(tok.Focus.Offset+tok.Focus.Width/2)
			ringPix := img.RGBAAt(cx, ringY)
			if ringPix == canvas {
				t.Fatalf("focused tag input did not paint outer focus ring at y=%d (got canvas %v)", ringY, ringPix)
			}
			haloY := frameTop - int(tok.Focus.Offset+tok.Focus.Width) - 1
			haloPix := img.RGBAAt(cx, haloY)
			wantHalo := opts.HighContrast && opts.Mode != theme.AppearanceBlack
			if (haloPix != canvas) != wantHalo {
				t.Fatalf("outer focus halo at y=%d: pixel=%v canvas=%v want halo=%t", haloY, haloPix, canvas, wantHalo)
			}

			// Invalid state switches the outer focus ring color cleanly.
			invalid = true
			tt.Frame()
			invalidImage := tt.Image()
			if pix := invalidImage.RGBAAt(cx, haloY); (pix != canvas) != wantHalo {
				t.Fatalf("outer invalid halo at y=%d: pixel=%v canvas=%v want halo=%t", haloY, pix, canvas, wantHalo)
			}
			invalidPix := invalidImage.RGBAAt(cx, ringY)
			if invalidPix == ringPix || invalidPix == canvas {
				t.Fatalf("invalid focus ring did not switch from normal ring: normal=%v invalid=%v", ringPix, invalidPix)
			}
		})
	}
}

func TestTagInputArrowsFollowRTLOrder(t *testing.T) {
	h := tagHost{values: []string{"first", "last"}}
	tt := h.tester(taginput.Options{})
	tt.SetDirection(ui.RightToLeft)
	if err := tt.Click("Tags"); err != nil {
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
		tt.Key(0, step.key)
		if !tt.Focused(step.focused) || !slices.Equal(h.values, []string{"first", "last"}) {
			t.Fatalf("key %v did not focus %q without changing tags: %v", step.key, step.focused, h.values)
		}
	}
}

func TestArmedTagTypingDisarmsAndEnterNeverDeletes(t *testing.T) {
	var state taginput.State
	values := []string{"release", "web"}
	calls := 0
	hostShortcuts := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.OnWindowShortcut(ui.Ctrl, ui.KeyK, func() { hostShortcuts++ })
		c.OnWindowShortcut(ui.Cmd, ui.KeyK, func() { hostShortcuts++ })
		c.OnWindowShortcut(ui.Alt, ui.KeyK, func() { hostShortcuts++ })
		ui.Column(c).Width(320).Children(func() {
			c.Key("tags")
			taginput.Input(c, &state, &values, taginput.Options{
				Label:        "Tags",
				Comma:        true,
				ReduceMotion: true,
				OnChange:     func([]string) { calls++ },
			})
		})
	}, 400, 240)
	tt.SetLocale("en")

	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyBackspace)
	if !tt.Focused("Remove web") {
		t.Fatal("Backspace on empty draft did not arm last tag")
	}

	// Enter on an armed tag must never remove it.
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values, []string{"release", "web"}) || calls != 0 || !tt.Focused("Remove web") {
		t.Fatalf("Enter removed or disarmed tag unexpectedly: values=%v calls=%d", values, calls)
	}

	// Host Ctrl/Cmd/Alt shortcuts pass through cleanly while a tag is armed.
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Key(ui.Alt, ui.KeyK)
	if hostShortcuts != 3 || !slices.Equal(values, []string{"release", "web"}) || state.Draft != "" {
		t.Fatalf("host shortcuts blocked or mutated armed tag: shortcuts=%d values=%v draft=%q", hostShortcuts, values, state.Draft)
	}

	// Space via TypeKey disarms into the editor with a space and never deletes the armed tag.
	tt.TypeKey(0, ui.KeySpace, " ")
	if !tt.Focused("Tags") || state.Draft != " " || !slices.Equal(values, []string{"release", "web"}) || calls != 0 {
		t.Fatalf("TypeKey Space on armed tag: focused=%t draft=%q values=%v calls=%d", tt.Focused("Tags"), state.Draft, values, calls)
	}
	state.Draft = ""
	tt.Frame()

	// Escape returns focus to editor without removing the armed tag.
	tt.Key(0, ui.KeyBackspace)
	if !tt.Focused("Remove web") {
		t.Fatal("expected web armed before Escape")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Tags") || !slices.Equal(values, []string{"release", "web"}) || calls != 0 {
		t.Fatalf("Escape from armed tag: focused=%t values=%v calls=%d", tt.Focused("Tags"), values, calls)
	}

	// Typing printable text immediately disarms and appends to the editor at the caret end.
	tt.Key(0, ui.KeyBackspace)
	tt.Type("a")
	if !tt.Focused("Tags") || state.Draft != "a" || !slices.Equal(values, []string{"release", "web"}) {
		t.Fatalf("first printable char from armed state: focused=%t draft=%q values=%v", tt.Focused("Tags"), state.Draft, values)
	}
	tt.Type("pi")
	if state.Draft != "api" {
		t.Fatalf("subsequent typing did not append after caret: draft=%q", state.Draft)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values, []string{"release", "web", "api"}) || state.Draft != "" || calls != 1 {
		t.Fatalf("Enter after typing from armed state: values=%v draft=%q calls=%d", values, state.Draft, calls)
	}

	// Compound ZWJ emoji typed from armed state stays intact and commits cleanly.
	tt.Key(0, ui.KeyBackspace)
	if !tt.Focused("Remove api") {
		t.Fatal("expected api armed before emoji")
	}
	const emoji = "👩\u200d💻"
	tt.Type(emoji)
	if !tt.Focused("Tags") || state.Draft != emoji {
		t.Fatalf("compound ZWJ emoji corrupted from armed tag: focused=%t draft=%q want=%q", tt.Focused("Tags"), state.Draft, emoji)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values, []string{"release", "web", "api", emoji}) || state.Draft != "" || calls != 2 {
		t.Fatalf("compound ZWJ emoji commit failed: values=%v draft=%q calls=%d", values, state.Draft, calls)
	}

	// Existing non-empty Draft appends new text at the end when disarming from a focused chip.
	state.Draft = "pre"
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Remove " + emoji) {
		t.Fatal("Shift+Tab did not focus last tag with existing draft")
	}
	tt.Type("fix")
	if !tt.Focused("Tags") || state.Draft != "prefix" {
		t.Fatalf("typing with existing draft from armed tag: focused=%t draft=%q", tt.Focused("Tags"), state.Draft)
	}
	state.Draft = ""
	tt.Frame()

	// Direct comma-terminated printable input commits cleanly without deleting armed tag.
	tt.Key(0, ui.KeyBackspace)
	if !tt.Focused("Remove " + emoji) {
		t.Fatal("expected emoji armed")
	}
	tt.Type("中文,")
	if !slices.Equal(values, []string{"release", "web", "api", emoji, "中文"}) || state.Draft != "" || !tt.Focused("Tags") || calls != 3 {
		t.Fatalf("comma text from armed tag: values=%v draft=%q focused=%t calls=%d", values, state.Draft, tt.Focused("Tags"), calls)
	}

	// Real IME composition on an armed tag suppresses trailing comma delimiter just like the editor.
	tt.Key(0, ui.KeyBackspace)
	if !tt.Focused("Remove 中文") {
		t.Fatal("expected 中文 armed before IME")
	}
	tt.Compose("zhong", 5)
	tt.Key(0, ui.KeyEnter)
	tt.Type("设计,")
	if !tt.Focused("Tags") || state.Draft != "设计," || !slices.Equal(values, []string{"release", "web", "api", emoji, "中文"}) || calls != 3 {
		t.Fatalf("IME commit with trailing comma on armed tag split unexpectedly: focused=%t draft=%q values=%v calls=%d", tt.Focused("Tags"), state.Draft, values, calls)
	}
	state.Draft = ""
	tt.Frame()

	// Delete removes the armed tag and returns focus to editor.
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyDelete)
	if !slices.Equal(values, []string{"release", "web", "api", emoji}) || !tt.Focused("Tags") || calls != 4 {
		t.Fatalf("Delete removal regressed: values=%v focused=%t calls=%d", values, tt.Focused("Tags"), calls)
	}

	// Double Backspace still removes the armed tag.
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	if !slices.Equal(values, []string{"release", "web", "api"}) || !tt.Focused("Tags") || calls != 5 {
		t.Fatalf("double Backspace removal regressed: values=%v focused=%t calls=%d", values, tt.Focused("Tags"), calls)
	}
}

func TestArmedTagTypingWithSuggestionsOpensPopup(t *testing.T) {
	var state taginput.State
	values := []string{"release"}
	suggestions := []string{"design", "docs"}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(320).Children(func() {
			c.Key("tags")
			taginput.Input(c, &state, &values, taginput.Options{
				Label:        "Tags",
				Suggestions:  suggestions,
				ReduceMotion: true,
			})
		})
	}, 400, 300)
	tt.SetLocale("en")

	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyBackspace)
	if !tt.Focused("Remove release") {
		t.Fatal("expected release armed")
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(values, []string{"release"}) {
		t.Fatalf("Enter deleted armed tag in suggestions mode: %v", values)
	}
	tt.Type("de")
	if !tt.Focused("Tags") || state.Draft != "de" {
		t.Fatalf("typing from armed tag in suggestions mode: focused=%t draft=%q", tt.Focused("Tags"), state.Draft)
	}
	if _, ok := tt.AccessByRole(ui.RoleOption, "design"); !ok {
		t.Fatal("expected matching suggestion option after typing from armed tag")
	}
}

func TestLargeTagSetTurnoverReturnsHandlesExactlyOnce(t *testing.T) {
	var state taginput.State
	makeBatch := func(prefix string, n int) []string {
		out := make([]string, n)
		for i := range n {
			out[i] = fmt.Sprintf("%s-%02d", prefix, i)
		}
		return out
	}
	values := makeBatch("init", 16)
	var registered int
	tt := ui.NewTester(func(c *ui.Context) {
		taginput.Input(c.Key("tags"), &state, &values, taginput.Options{Label: "Tags", ReduceMotion: true})
		registered = reflect.ValueOf(c).Elem().FieldByName("rt").Elem().FieldByName("refs").Len()
	}, 640, 480)
	tt.Frame()
	baseline := registered

	for round := range 5 {
		values = makeBatch(fmt.Sprintf("r%d", round), 16)
		tt.Frame()
		if registered != baseline {
			t.Fatalf("round %d registered %d handles, want %d", round, registered, baseline)
		}
	}
	// Shrink below 8 and expand back above 8 without leaking handles.
	values = makeBatch("small", 4)
	tt.Frame()
	values = makeBatch("large", 16)
	tt.Frame()
	if registered != baseline {
		t.Fatalf("after shrink/expand registered %d handles, want %d", registered, baseline)
	}
}

func TestChipWidthCacheInvalidatesOnFontAndScaleChange(t *testing.T) {
	var state taginput.State
	// Narrow enough that proportional font fits, while monospace overflows and requires a tooltip.
	label := "iiiiiiiiiiiiiiiiiiii"
	values := []string{label}
	fontName := ""
	tt := ui.NewTester(func(c *ui.Context) {
		th := theme.Theme(false)
		if fontName != "" {
			th.Font = fontName
		}
		c.SetTheme(th)
		ui.Column(c).Width(150).Children(func() {
			c.Key("tags")
			taginput.Input(c, &state, &values, taginput.Options{Label: "Tags", ReduceMotion: true})
		})
	}, 260, 140)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	chip, ok := tt.AccessByRole(ui.RoleButton, "Remove "+label)
	if !ok {
		t.Fatal("missing chip button")
	}
	if chip.Description != "" {
		t.Fatalf("expected chip to fit in proportional font without tooltip, got %q", chip.Description)
	}

	// Switching to monospace must invalidate cached width and enable the full-value tooltip.
	fontName = "monospace"
	tt.Frame()
	tt.Frame()
	chip, _ = tt.AccessByRole(ui.RoleButton, "Remove "+label)
	if chip.Description != label {
		t.Fatalf("monospace font switch did not enable truncated chip tooltip: got %q, want %q", chip.Description, label)
	}

	// Changing TextScale and returning to proportional font must invalidate again and clear tooltip.
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	fontName = ""
	tt.Frame()
	tt.Frame()
	chip, _ = tt.AccessByRole(ui.RoleButton, "Remove "+label)
	if chip.Description != "" {
		t.Fatalf("restoring proportional font kept stale chip tooltip: %q", chip.Description)
	}
}

func BenchmarkTagInputHotFrame200Tags(b *testing.B) {
	var state taginput.State
	values := make([]string, 200)
	for i := range values {
		values[i] = fmt.Sprintf("service-tag-%03d", i)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(480).Children(func() {
			c.Key("tags")
			taginput.Input(c, &state, &values, taginput.Options{Label: "Tags", ReduceMotion: true})
		})
	}, 540, 800)
	tt.Frame()
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}
