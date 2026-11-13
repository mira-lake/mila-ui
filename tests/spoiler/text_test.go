package spoiler_test

import (
	"bytes"
	"image/png"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/spoiler"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func snapshot(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, tt.Image()); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestDisclosureKeyboardPointerAndImmediateConcealment(t *testing.T) {
	var state spoiler.State
	value := "reader@example.com"
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("account")
			spoiler.Text(c, &state, value, spoiler.Options{Label: "Account"})
		})
	}, 360, 160)
	tt.SetLocale("en")
	info, ok := tt.AccessByRole(ui.RoleButton, "Show Account")
	if !ok || info.Expanded || strings.Contains(info.Description, value) || tt.HasText(value) {
		t.Fatalf("concealed value leaked or lost its native button: %+v", info)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !state.Revealed || !tt.Focused("Hide Account") || !tt.HasText(value) {
		t.Fatal("Enter did not reveal in place with focus retained")
	}
	tt.Advance(time.Second)
	info, _ = tt.AccessByRole(ui.RoleButton, "Hide Account")
	if !info.Expanded || info.Description != value {
		t.Fatalf("revealed text missing from accessibility: %+v", info)
	}
	before := builds
	tt.Advance(time.Second)
	if tt.FramePending() || builds != before {
		t.Fatal("revealed control failed to settle")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Revealed || tt.HasText(value) {
		t.Fatal("Escape left the value mounted during the closing animation")
	}
	tt.Advance(time.Second)
	tt.Key(0, ui.KeySpace)
	if !state.Revealed {
		t.Fatal("Space did not reveal")
	}
	if err := tt.Click("Hide Account"); err != nil {
		t.Fatal(err)
	}
	if state.Revealed || tt.HasText(value) {
		t.Fatal("pointer activation did not conceal immediately")
	}
	if err := tt.Click("Show Account"); err != nil {
		t.Fatal(err)
	}
	value = "other@example.com"
	tt.Frame()
	if state.Revealed || tt.HasText(value) || tt.HasText("reader@example.com") {
		t.Fatal("replacing the original value did not conceal it")
	}
	state.Revealed = true
	tt.Frame()
	state.Reset()
	tt.Frame()
	if tt.HasText(value) || state.Revealed {
		t.Fatal("host Reset did not conceal")
	}
}

func TestHiddenTextAbsentFromPixelsSelectionAndAccessibility(t *testing.T) {
	var images [][]byte
	for _, value := range []string{"short", "a much longer secret@example.com"} {
		var state spoiler.State
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Padding(16).Selectable().Children(func() {
				ui.Text(c, "Public heading")
				c.Key("hidden")
				spoiler.Text(c, &state, value, spoiler.Options{Label: "Account", ReduceMotion: true})
			})
		}, 360, 160)
		tt.SetLocale("en")
		if _, found := tt.Access(value); found || tt.HasText(value) {
			t.Fatal("concealed text remained in the semantic or text tree")
		}
		tt.ClickAt(25, 24)
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(ui.Cmd, ui.KeyC)
		if strings.Contains(tt.Clipboard(), value) {
			t.Fatal("parent text selection copied the concealed value")
		}
		tt.Move(0, 0)
		images = append(images, snapshot(t, tt))
	}
	if !bytes.Equal(images[0], images[1]) {
		t.Fatal("concealed pixels depended on the original text")
	}
}

func TestFiniteRevealAndOriginalRecordIdentity(t *testing.T) {
	var states [2]spoiler.State
	order := []int{0, 1}
	visible := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(12).Gap(8).Children(func() {
			if !visible {
				return
			}
			for _, i := range order {
				c.Key(i)
				label := []string{"First", "Second"}[i]
				spoiler.Text(c, &states[i], "Shared value", spoiler.Options{Label: label})
			}
		})
	}, 320, 160)
	tt.SetLocale("en")
	if err := tt.Click("Show First"); err != nil {
		t.Fatal(err)
	}
	tt.Move(0, 0)
	tt.Advance(80 * time.Millisecond)
	during := snapshot(t, tt)
	tt.Advance(time.Second)
	if bytes.Equal(during, snapshot(t, tt)) || tt.FramePending() {
		t.Fatal("reveal did not animate to a finite resting state")
	}
	if !states[0].Revealed || states[1].Revealed {
		t.Fatal("identical values shared disclosure state")
	}
	order = []int{1, 0}
	tt.Frame()
	if !tt.Focused("Hide First") {
		t.Fatal("reordering records lost original focus")
	}
	visible = false
	tt.Frame()
	tt.Frame()
	visible = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Hide First"); !ok {
		t.Fatal("remount discarded caller-owned visibility")
	}
}

func TestVariantsLayoutDisabledNilAndReducedMotion(t *testing.T) {
	for _, variant := range []spoiler.Variant{spoiler.Grain, spoiler.Veil} {
		for _, dark := range []bool{false, true} {
			for _, width := range []int{140, 420} {
				for _, systemReduced := range []bool{false, true} {
					var state spoiler.State
					disabled := false
					value := strings.Repeat("长账号 / very-long-value ", 5) + "\nSecond line"
					builds := 0
					tt := ui.NewTester(func(c *ui.Context) {
						builds++
						c.SetTheme(theme.Theme(dark))
						ui.Column(c).FillWidth().Padding(12).Children(func() {
							c.Key("value")
							spoiler.Text(c, &state, value, spoiler.Options{Label: "Account", Variant: variant, Width: float32(math.NaN()), Disabled: disabled, ReduceMotion: !systemReduced})
						})
					}, width, 900)
					tt.SetLocale("en")
					tt.SetPreferences(ui.Preferences{ReduceMotion: systemReduced})
					before := snapshot(t, tt)
					tt.Advance(time.Second)
					if !bytes.Equal(before, snapshot(t, tt)) || tt.FramePending() {
						t.Fatal("concealed cover did not rest")
					}
					disabled = true
					tt.Frame()
					info, _ := tt.AccessByRole(ui.RoleButton, "Show Account")
					tt.ClickAt(info.Bounds.X+4, info.Bounds.Y+4)
					if state.Revealed || !info.Disabled {
						t.Fatal("disabled value revealed")
					}
					disabled = false
					tt.SetDirection(ui.RightToLeft)
					tt.Frame()
					if err := tt.Click("Show Account"); err != nil {
						t.Fatal(err)
					}
					info, _ = tt.AccessByRole(ui.RoleButton, "Hide Account")
					if !state.Revealed || !tt.HasText(value) || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > float32(width)+1 || info.Bounds.H < 50 {
						t.Fatalf("revealed text failed to wrap within the parent: %+v", info.Bounds)
					}
					n := builds
					tt.Advance(time.Second)
					if tt.FramePending() || builds != n {
						t.Fatal("reduced motion still scheduled a transition")
					}
				}
			}
		}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			spoiler.Text(c, nil, "secret", spoiler.Options{Label: "Missing state"})
			c.Key("empty")
			spoiler.Text(c, &spoiler.State{}, "", spoiler.Options{Label: "Empty"})
		})
	}, 300, 100)
	tt.SetLocale("en")
	for _, name := range []string{"Show Missing state", "Show Empty"} {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok || !info.Disabled || info.Expanded {
			t.Fatalf("missing data must be disabled and concealed: %+v", info)
		}
	}
	tt.SetLocale("zh-Hans")
	if _, ok := tt.AccessByRole(ui.RoleButton, "显示Empty"); !ok {
		t.Fatal("default control chrome did not follow the locale")
	}
}
