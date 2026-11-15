package taginput_test

import (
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
