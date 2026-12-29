package floatinput_test

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/floatinput"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFloatInputNativeEditingUndoHandleAndOwnerSwap(t *testing.T) {
	first, second := ui.NewSignal("old-draft"), ui.NewSignal("preset-owner")
	bound := ui.NewSignal(first)
	withIcon := ui.NewSignal(true)
	invalid := ui.NewSignal(false)
	changes, submits := 0, 0
	var editor *ui.TextInputElement

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
			ui.DynamicOn(bound.Get, func(sig *ui.Signal[string]) {
				editor = floatinput.Input(sig, floatinput.Options{
					Label: prop.Str("API Token"),
					Icon: func() *ui.SVG {
						if withIcon.Get() {
							return icons.KeyRound()
						}
						return nil
					},
					Invalid: invalid.Get,
				})
				editor.OnChange(func() { changes++ }).OnSubmit(func() { submits++ })
			})
			ui.Button("Focus via Editor").OnClick(func() {
				if editor != nil && editor.Valid() {
					editor.Element.Focus()
				}
			})
		})
	}, testkit.WithSize(360, 180))

	if err := h.Click("Focus via Editor"); err != nil {
		t.Fatal(err)
	}
	if !h.Focused("API Token") {
		t.Fatal("returned editor did not focus native text input")
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("new-draft")
	if first.Peek() != "new-draft" || changes == 0 {
		t.Fatalf("typing failed: value=%q changes=%d", first.Peek(), changes)
	}
	h.Key(0, ui.KeyEnter)
	if submits != 1 {
		t.Fatalf("OnSubmit count = %d, want 1", submits)
	}
	// Changing decorations or validation state preserves native focus and undo history.
	withIcon.Set(false)
	invalid.Set(true)
	h.Frame()
	if !h.Focused("API Token") {
		t.Fatal("decoration change lost native focus")
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if first.Peek() == "new-draft" {
		t.Fatal("decoration change replaced native undo state")
	}

	// Re-apply an edit to first, then remount to second: Ctrl+Z on second must NOT restore first's draft.
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("first-final")
	if first.Peek() != "first-final" {
		t.Fatalf("first = %q, want first-final", first.Peek())
	}
	bound.Set(second)
	h.Frame()
	if h.Animating() {
		t.Fatal("remounting owner pointer scheduled cross-binding animation frames")
	}
	if err := h.Click("API Token"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if second.Peek() != "preset-owner" {
		t.Fatalf("owner remount leaked prior owner's undo history into new owner: second=%q", second.Peek())
	}
}

func TestFloatInputSameValueOwnerSwapIsolatesUndoAndIMEPreedit(t *testing.T) {
	ownerA := ui.NewSignal("shared")
	ownerB := ui.NewSignal("shared")
	bound := ui.NewSignal(ownerA)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			ui.DynamicOn(bound.Get, func(sig *ui.Signal[string]) {
				floatinput.Input(sig, floatinput.Options{
					Label: prop.Str("Name"),
				})
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))

	if err := h.Click("Name"); err != nil {
		t.Fatal(err)
	}
	h.Type("x")
	h.Key(0, ui.KeyBackspace)
	if ownerA.Peek() != "shared" {
		t.Fatalf("ownerA = %q, want shared", ownerA.Peek())
	}
	h.Compose("ni", 2)

	bound.Set(ownerB)
	h.Frame()
	if err := h.Click("Name"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	h.Type("!")
	if ownerB.Peek() != "shared!" {
		t.Fatalf("same-value owner swap leaked undo or IME preedit: ownerB=%q", ownerB.Peek())
	}
	if ownerA.Peek() != "shared" {
		t.Fatalf("editing ownerB mutated ownerA: ownerA=%q", ownerA.Peek())
	}
}

func TestFloatInputNilValueUsesStableFallback(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
			floatinput.Input(nil, floatinput.Options{Label: prop.Str("Optional")})
			ui.Button("Blur")
		})
	}, testkit.WithSize(300, 140))
	if !h.HasText("Optional") {
		t.Fatal("nil value FloatInput failed to render")
	}
	if err := h.Click("Optional"); err != nil {
		t.Fatal(err)
	}
	h.Type("local")
	field, ok := h.AccessByRole(ui.RoleTextField, "Optional")
	if !ok || field.Value != "local" {
		t.Fatalf("nil value fallback did not retain typed draft: %+v", field)
	}
	if err := h.Click("Blur"); err != nil {
		t.Fatal(err)
	}
	h.SettleMotion(2 * time.Second)
	h.AssertBudget("settled nil-value FloatInput idle", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero,
	}, func() {
		h.Advance(time.Second)
	})
	if h.Animating() || h.FrameRequested() {
		t.Fatal("settled nil-value FloatInput scheduled idle frames")
	}
}

func TestFloatInputPasswordRevealFocusOrderAndLeadingIcon(t *testing.T) {
	secret := ui.NewSignal("local-pass")
	visible := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			floatinput.Input(secret, floatinput.Options{
				Label:    prop.Str("Passphrase"),
				Icon:     icons.Lock,
				Password: true,
				Reveal:   visible,
			})
		})
	}, testkit.WithSize(360, 140))
	h.SetLocale("en")

	before, ok := h.AccessByRole(ui.RoleTextField, "Passphrase")
	if !ok || !before.Password {
		t.Fatalf("password field not masked initially: %+v", before)
	}
	if err := h.Click("Passphrase"); err != nil {
		t.Fatal(err)
	}
	if !h.Focused("Passphrase") {
		t.Fatal("clicking Passphrase did not focus editor")
	}
	h.Type("1")
	h.Key(0, ui.KeyTab)
	if !h.Focused("Show password") {
		t.Fatal("Tab from Passphrase editor did not focus Show password button")
	}
	if err := h.Click("Show password"); err != nil {
		t.Fatal(err)
	}
	after, _ := h.AccessByRole(ui.RoleTextField, "Passphrase")
	if !visible.Peek() || after.Password || secret.Peek() != "local-pass1" || before.Bounds.W != after.Bounds.W {
		t.Fatalf("reveal altered value or geometry: visible=%v password=%v value=%q before=%v after=%v", visible.Peek(), after.Password, secret.Peek(), before.Bounds, after.Bounds)
	}
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("Passphrase") {
		t.Fatal("Shift+Tab from Hide password did not return focus to editor")
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if secret.Peek() != "local-pass" {
		t.Fatalf("visibility toggle broke native undo: secret=%q", secret.Peek())
	}
	if err := h.Click("Hide password"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Passphrase"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Key(ui.Ctrl, ui.KeyC)
	if h.Clipboard() == secret.Peek() {
		t.Fatal("masked password leaked through clipboard copy")
	}
}

func TestFloatInputErrorHelpReadOnlyAndDisabled(t *testing.T) {
	value := ui.NewSignal("immutable")
	readOnly := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	ancestorDisabled := ui.NewSignal(false)
	errMsg := "Must include a domain"
	helpMsg := "Visible to team members"

	h := testkit.New(t, func() {
		toks := theme.TokensOf()
		ui.Column().Style(
			s.Size(s.Fill),
			s.Padding(24),
			s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
		).Disabled(ancestorDisabled).Children(func() {
			floatinput.Input(value, floatinput.Options{
				Label:    prop.Str("Account"),
				Error:    prop.Str(errMsg),
				Help:     prop.Str(helpMsg),
				ReadOnly: readOnly.Get,
			}).Disabled(disabled)
		})
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	info, ok := h.AccessByRole(ui.RoleTextField, "Account")
	if !ok || !info.Invalid || !info.ReadOnly {
		t.Fatalf("expected invalid read-only field: %+v", info)
	}
	if !h.HasText(errMsg) || !h.HasText(helpMsg) {
		t.Fatal("missing error or help text below FloatInput")
	}
	if !strings.Contains(info.Description, errMsg) && !strings.Contains(info.Description, helpMsg) {
		t.Fatalf("accessibility Description missing linked error/help text: %q", info.Description)
	}
	if err := h.Click("Account"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Key(ui.Ctrl, ui.KeyC)
	h.Type("overwrite")
	if value.Peek() != "immutable" || h.Clipboard() != "immutable" {
		t.Fatalf("read-only broke copy or allowed edit: value=%q clip=%q", value.Peek(), h.Clipboard())
	}

	readOnly.Set(false)
	disabled.Set(true)
	h.Frame()
	info, _ = h.AccessByRole(ui.RoleTextField, "Account")
	if !info.Disabled {
		t.Fatal("expected self-disabled field")
	}
	h.Type("nope")
	if value.Peek() != "immutable" {
		t.Fatal("disabled field accepted input")
	}

	disabled.Set(false)
	ancestorDisabled.Set(true)
	h.Frame()
	info, _ = h.AccessByRole(ui.RoleTextField, "Account")
	if !info.Disabled {
		t.Fatal("ancestor Disabled(true) did not disable FloatInput")
	}
}

func TestFloatInputPostChildrenDisabledVisualsAndRecovery(t *testing.T) {
	value := ui.NewSignal("immutable")
	postDisabled := ui.NewSignal(false)
	errMsg := "Must include a domain"

	h := testkit.New(t, func() {
		toks := theme.TokensOf()
		ui.Column().Style(
			s.Size(s.Fill),
			s.Padding(24),
			s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
		).DimDisabled(false).Children(func() {
			floatinput.Input(value, floatinput.Options{
				Label: prop.Str("Account"),
				Error: prop.Str(errMsg),
			})
		}).Disabled(postDisabled)
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tok := h.Tokens().Peek()

	postDisabled.Set(true)
	h.Frame()
	h.Frame()
	info, ok := h.AccessByRole(ui.RoleTextField, "Account")
	if !ok || !info.Disabled {
		t.Fatalf("post-Children ancestor Disabled(true) did not disable FloatInput: %+v", info)
	}
	frameTop := info.Bounds.Y - 1
	frameLeft := info.Bounds.X - 1
	frameW := info.Bounds.W + 2
	rightBorder := ui.Rect{X: frameLeft + frameW - 32, Y: frameTop, W: 16, H: 2}
	if inputContainsColor(h.Image(), rightBorder, tok.Status.Danger.Mark) {
		t.Fatalf("post-Children Disabled(true) kept enabled invalid border in %v", rightBorder)
	}
	interiorFill := ui.Rect{X: frameLeft + frameW - 40, Y: frameTop + 10, W: 20, H: 16}
	if !inputContainsColor(h.Image(), interiorFill, tok.Disabled.Surface) {
		t.Fatalf("post-Children Disabled(true) did not apply disabled surface token in %v", interiorFill)
	}
	labelBand := ui.Rect{X: frameLeft + 8, Y: frameTop - 10, W: 80, H: 18}
	if !areaHasTint(h.Image(), labelBand, tok.Disabled.Text, tok.Surface.Canvas) {
		t.Fatalf("post-Children Disabled(true) did not apply disabled text token in %v", labelBand)
	}
	h.AssertBudget("post-Children disabled FloatInput idle", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero,
	}, func() {
		h.Advance(time.Second)
	})
	if h.Animating() || h.FrameRequested() {
		t.Fatal("post-Children disabled FloatInput scheduled idle frames")
	}

	postDisabled.Set(false)
	h.Frame()
	h.Frame()
	info, _ = h.AccessByRole(ui.RoleTextField, "Account")
	if info.Disabled {
		t.Fatal("clearing post-Children Disabled(false) left FloatInput disabled")
	}
	if !inputContainsColor(h.Image(), rightBorder, tok.Status.Danger.Mark) {
		t.Fatalf("clearing post-Children Disabled(false) did not restore invalid border token in %v", rightBorder)
	}
	if err := h.Click("Account"); err != nil {
		t.Fatal(err)
	}
	h.Type("!")
	if value.Peek() != "immutable!" {
		t.Fatalf("re-enabled FloatInput rejected input: value=%q", value.Peek())
	}

	passVal := ui.NewSignal("secret")
	reveal := ui.NewSignal(false)
	passPostDis := ui.NewSignal(true)
	hPass := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			floatinput.Input(passVal, floatinput.Options{
				Label:    prop.Str("Secret"),
				Password: true,
				Reveal:   reveal,
			})
		}).Disabled(passPostDis)
	}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))
	hPass.SetLocale("en")
	hPass.Frame()
	hPass.Frame()
	revInfo, ok := hPass.AccessByRole(ui.RoleButton, "Show password")
	if !ok || !revInfo.Disabled {
		t.Fatalf("post-Children Disabled(true) did not disable Reveal button: %+v", revInfo)
	}
	passPostDis.Set(false)
	hPass.Frame()
	hPass.Frame()
	revInfo, _ = hPass.AccessByRole(ui.RoleButton, "Show password")
	if revInfo.Disabled {
		t.Fatal("clearing post-Children Disabled(false) did not re-enable Reveal button")
	}
}

func TestFloatInputAppearancesModesHighContrastAndFocusRing(t *testing.T) {
	for _, style := range []floatinput.Style{floatinput.Notch, floatinput.Inside} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			for _, highContrast := range []bool{false, true} {
				for _, face := range []input.Appearance{input.Outlined, input.Filled, input.Underlined} {
					t.Run(fmt.Sprintf("style=%d/%s/hc=%t/face=%d", style, mode, highContrast, face), func(t *testing.T) {
						value := ui.NewSignal("")
						invalid := ui.NewSignal(false)
						h := testkit.New(t, func() {
							toks := theme.TokensOf()
							ui.Column().Style(
								s.Size(s.Fill),
								s.Padding(20),
								s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
							).Children(func() {
								floatinput.Input(value, floatinput.Options{
									Label:      prop.Str("Endpoint"),
									Appearance: face,
									Style:      style,
									Invalid:    invalid.Get,
								})
							})
						}, testkit.WithSize(320, 120), testkit.WithMode(mode), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))

						tok := h.Tokens().Peek()
						backdrop := tok.Surface.Canvas
						if style == floatinput.Inside && face == input.Outlined {
							backdrop = tok.FieldSurface()
						}
						if face == input.Filled {
							backdrop = tok.Surface.Base
						}
						if ratio := theme.ContrastRatio(tok.Action.InlineText, backdrop); ratio < theme.ContrastNormalText {
							t.Fatalf("focused action label contrast = %.2f < %.1f", ratio, theme.ContrastNormalText)
						}
						if ratio := theme.ContrastRatio(tok.Status.Danger.Text, backdrop); ratio < theme.ContrastNormalText {
							t.Fatalf("error label contrast = %.2f < %.1f", ratio, theme.ContrastNormalText)
						}

						h.Key(0, ui.KeyTab)
						if !h.Focused("Endpoint") {
							t.Fatal("Tab did not focus FloatInput")
						}
						info, _ := h.AccessByRole(ui.RoleTextField, "Endpoint")
						r := info.Bounds
						outerArea := ui.Rect{X: r.X + r.W - 24, Y: r.Y - 8, W: 10, H: 6}
						edgeArea := ui.Rect{X: r.X + r.W - 24, Y: r.Y - 1, W: 10, H: 2}
						if style == floatinput.Inside {
							edgeArea = ui.Rect{X: r.X + r.W - 24, Y: r.Y + r.H - 1, W: 10, H: 2}
						}
						if face == input.Underlined {
							if inputContainsColor(h.Image(), outerArea, tok.Focus.Ring) {
								t.Fatalf("underlined FloatInput must not draw outer focus ring above %v", r)
							}
							underlineArea := ui.Rect{X: r.X + r.W - 24, Y: r.Y + r.H - 2, W: 10, H: 8}
							if !inputContainsColor(h.Image(), underlineArea, tok.Focus.Ring) {
								t.Fatalf("underlined FloatInput missing bottom focus highlight near %v", r)
							}
							invalid.Set(true)
							h.Frame()
							if inputContainsColor(h.Image(), outerArea, tok.Focus.InvalidRing) {
								t.Fatalf("invalid underlined FloatInput must not draw outer focus ring above %v", r)
							}
							if !inputContainsColor(h.Image(), underlineArea, tok.Focus.InvalidRing) {
								t.Fatalf("invalid underlined FloatInput missing bottom focus highlight near %v", r)
							}
							return
						}
						if !inputContainsColor(h.Image(), edgeArea, tok.Focus.Ring) {
							t.Fatalf("missing single-ring focus border on %v (edge=%v)", r, edgeArea)
						}
						if inputContainsColor(h.Image(), outerArea, tok.Focus.Ring) {
							t.Fatalf("unexpected outer gap focus ring above single-ring FloatInput %v", r)
						}
						invalid.Set(true)
						h.Frame()
						if !inputContainsColor(h.Image(), edgeArea, tok.Focus.InvalidRing) {
							t.Fatalf("missing invalid single-ring focus border on %v", r)
						}
						if inputContainsColor(h.Image(), outerArea, tok.Focus.InvalidRing) {
							t.Fatalf("unexpected outer gap invalid focus ring above single-ring FloatInput %v", r)
						}
					})
				}
			}
		}
	}
}

func TestFloatInputReduceMotionSystemPreferenceAndHiddenRoute(t *testing.T) {
	t.Run("mid-flight-reduce-motion", func(t *testing.T) {
		value := ui.NewSignal("")
		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Size(s.Fill),
				s.Padding(24),
				s.Gap(12),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Children(func() {
				floatinput.Input(value, floatinput.Options{Label: prop.Str("Title")})
				ui.Button("Other")
			})
		}, testkit.WithSize(320, 140), testkit.WithMode(theme.AppearanceLight))
		tok := h.Tokens().Peek()

		field, _ := h.AccessByRole(ui.RoleTextField, "Title")
		inner := ui.Rect{X: field.Bounds.X + 14, Y: field.Bounds.Y + 2, W: field.Bounds.W - 28, H: field.Bounds.H - 4}
		restInk, _ := floatInkBounds(h.Image(), inner, tok.Surface.Canvas)

		if err := h.Click("Title"); err != nil {
			t.Fatal(err)
		}
		h.Advance(60 * time.Millisecond)
		midInk, _ := floatInkBounds(h.Image(), ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y - 12, W: field.Bounds.W - 20, H: field.Bounds.H + 10}, tok.Surface.Canvas)
		h.SetReduceMotion(true)
		h.Frame()
		snappedInk, _ := paintedTintBounds(h.Image(), ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y - 12, W: field.Bounds.W - 20, H: 18}, tok.Action.InlineText, tok.Surface.Canvas)
		if !(snappedInk.Y < midInk.Y && snappedInk.Y < restInk.Y) {
			t.Fatalf("mid-flight ReduceMotion did not converge immediately: rest=%v mid=%v snap=%v", restInk, midInk, snappedInk)
		}
		if h.Animating() {
			t.Fatal("mid-flight ReduceMotion did not stop animation")
		}
	})

	t.Run("system-reduce-motion", func(t *testing.T) {
		value := ui.NewSignal("")
		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Size(s.Fill),
				s.Padding(24),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Children(func() {
				floatinput.Input(value, floatinput.Options{Label: prop.Str("Host")})
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight))
		tok := h.Tokens().Peek()
		h.SetReduceMotion(true)
		field, _ := h.AccessByRole(ui.RoleTextField, "Host")
		inner := ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y + 2, W: field.Bounds.W - 20, H: field.Bounds.H - 4}
		restInk, _ := floatInkBounds(h.Image(), inner, tok.Surface.Canvas)
		if err := h.Click("Host"); err != nil {
			t.Fatal(err)
		}
		if h.Animating() {
			t.Fatal("system ReduceMotion started animation frames")
		}
		topScan := ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y - 12, W: field.Bounds.W - 20, H: 18}
		if snappedBounds, ok := floatInkBounds(h.Image(), topScan, tok.Surface.Canvas); !ok || !(snappedBounds.Y < restInk.Y-6) {
			t.Fatalf("system ReduceMotion did not snap label immediately on click frame: rest=%v snapped=%v", restInk, snappedBounds)
		}
		// Allow MyGo's scaleWatch baseline settle to sharpen scaled glyphs.
		settleRasterScale(t, h)
		immediateInk, ok := paintedTintBounds(h.Image(), topScan, tok.Action.InlineText, tok.Surface.Canvas)
		if !ok || !(immediateInk.Y < restInk.Y-6) {
			t.Fatalf("system ReduceMotion did not snap immediately: rest=%v immediate=%v", restInk, immediateInk)
		}
	})

	t.Run("hidden-route-stops-frames", func(t *testing.T) {
		value := ui.NewSignal("")
		hidden := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Hidden(hidden).Children(func() {
				floatinput.Input(value, floatinput.Options{Label: prop.Str("HiddenField")})
			})
		}, testkit.WithSize(320, 120))
		if err := h.Click("HiddenField"); err != nil {
			t.Fatal(err)
		}
		h.Advance(50 * time.Millisecond)
		hidden.Set(true)
		h.Frame()
		h.AssertBudget("hidden FloatInput idle", testkit.Budget{
			Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero,
		}, func() {
			h.Advance(time.Second)
		})
		if h.Animating() || h.FrameRequested() {
			t.Fatal("hidden FloatInput kept scheduling frames")
		}
	})
}

func TestFloatInputLongLabelRTLSizesAndDPIScaling(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style floatinput.Style
	}{
		{"notch", floatinput.Notch},
		{"inside", floatinput.Inside},
	} {
		t.Run("long-label-with-endicon-and-reveal-"+tc.name, func(t *testing.T) {
			valueA, valueB := ui.NewSignal(""), ui.NewSignal("")
			revealA, revealB := ui.NewSignal(false), ui.NewSignal(false)
			longLabel := "Very long organization workspace identifier label that must truncate cleanly"
			render := func(val *ui.Signal[string], rev *ui.Signal[bool], label string) *testkit.Harness {
				h := testkit.New(t, func() {
					toks := theme.TokensOf()
					ui.Column().Style(
						s.Width(220),
						s.Padding(16),
						s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
					).Children(func() {
						floatinput.Input(val, floatinput.Options{
							Label:    prop.Str(label),
							Icon:     icons.Search,
							EndIcon:  icons.Globe,
							Style:    tc.style,
							Password: true,
							Reveal:   rev,
						})
					})
				}, testkit.WithSize(260, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				return h
			}
			hWithLabel := render(valueA, revealA, longLabel)
			hNoLabel := render(valueB, revealB, "")

			field, ok := hWithLabel.AccessByRole(ui.RoleTextField, longLabel)
			if !ok {
				t.Fatal("missing long label field")
			}
			revealBtn, ok := hWithLabel.AccessByRole(ui.RoleButton, "Show password")
			if !ok {
				t.Fatal("missing reveal button")
			}
			fullFrame := ui.Rect{X: 16, Y: field.Bounds.Y, W: 220 - 32, H: field.Bounds.H}
			labelDiff, ok := floatDiffBounds(hWithLabel.Image(), hNoLabel.Image(), fullFrame)
			if !ok {
				t.Fatal("long label painted no pixels in full frame diff")
			}
			if labelDiff.X+labelDiff.W > field.Bounds.X+field.Bounds.W+1 {
				t.Fatalf("long label spilled past editor slot into EndIcon/Reveal: labelDiff=%v field=%v reveal=%v", labelDiff, field.Bounds, revealBtn.Bounds)
			}
		})
	}

	t.Run("rtl-inside-mirrors-icon-and-origin", func(t *testing.T) {
		value := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Direction(ui.RightToLeft).Children(func() {
				floatinput.Input(value, floatinput.Options{
					Label: prop.Str("Email"),
					Icon:  icons.Mail,
					Style: floatinput.Inside,
				})
			})
		}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tok := h.Tokens().Peek()
		field, ok := h.AccessByRole(ui.RoleTextField, "Email")
		if !ok {
			t.Fatal("missing RTL field")
		}
		inner := ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: field.Bounds.H - 4}
		restInk, ok := floatInkBounds(h.Image(), inner, tok.FieldSurface())
		if !ok {
			t.Fatal("missing RTL resting label ink")
		}
		if err := h.Click("Email"); err != nil {
			t.Fatal(err)
		}
		if h.Animating() {
			t.Fatal("RTL ReduceMotion FloatInput animated instead of snapping")
		}
		// Allow MyGo's scaleWatch baseline settle to sharpen scaled glyphs.
		settleRasterScale(t, h)
		floatedInk, ok := paintedTintBounds(h.Image(), ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: 20}, tok.Action.InlineText, tok.FieldSurface())
		if !ok {
			t.Fatal("missing floated RTL label ink")
		}
		restRight := restInk.X + restInk.W
		floatedRight := floatedInk.X + floatedInk.W
		if absf(restRight-floatedRight) > 3 {
			t.Fatalf("RTL floated label drifted from right start edge: rest=%v floated=%v", restInk, floatedInk)
		}
		if !(floatedInk.Y < restInk.Y-6) {
			t.Fatalf("RTL label did not float upward: rest=%v floated=%v", restInk, floatedInk)
		}
	})

	t.Run("inside-sizes-and-dpi-scales", func(t *testing.T) {
		for _, scale := range []float32{1, 1.5, 2} {
			for _, tc := range []struct {
				name   string
				size   button.Size
				height float32
			}{
				{"mini", theme.ControlMini, 46},
				{"compact", theme.ControlCompact, 46},
				{"small", button.Small, 46},
				{"medium", button.Medium, 52},
				{"large", button.Large, 58},
			} {
				value := ui.NewSignal("hello")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(280), s.Padding(16)).Children(func() {
						floatinput.Input(value, floatinput.Options{
							Label: prop.Str("Field"),
							Size:  tc.size,
							Style: floatinput.Inside,
						})
					})
				}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
				h.SetScale(scale)
				info, ok := h.AccessByRole(ui.RoleTextField, "Field")
				if !ok {
					t.Fatalf("scale=%v size=%s missing editor", scale, tc.name)
				}
				if absf(info.Bounds.H-(tc.height-2)) > 1 {
					t.Fatalf("scale=%v size=%s editor height=%v, want %v", scale, tc.name, info.Bounds.H, tc.height-2)
				}
			}
		}
	})
}

func absf(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func TestFloatNotchPathReuseDualInstancesAndHaloRingSameFrame(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight, HighContrast: true},
		{Mode: theme.AppearanceDark, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%v/hc=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			valA, valB := ui.NewSignal("one"), ui.NewSignal("two")
			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(24),
					s.Gap(28),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					floatinput.Input(valA, floatinput.Options{
						Label: prop.Str("Code"),
					})
					floatinput.Input(valB, floatinput.Options{
						Label: prop.Str("Workspace Identifier"),
					})
				})
			}, testkit.WithSize(420, 220), testkit.WithAppearanceOptions(opts), testkit.WithHighContrast(opts.HighContrast), testkit.WithReduceMotion(true))

			tok := h.Tokens().Peek()
			if tok.Focus.Halo.A == 0 {
				t.Fatalf("expected non-zero focus halo for %+v", opts)
			}

			unfocused := h.Image()
			if err := h.Click("Code"); err != nil {
				t.Fatal(err)
			}
			imgA := h.Image()

			fieldA, ok := h.AccessByRole(ui.RoleTextField, "Code")
			if !ok {
				t.Fatal("missing Code field")
			}
			fieldB, ok := h.AccessByRole(ui.RoleTextField, "Workspace Identifier")
			if !ok {
				t.Fatal("missing Workspace Identifier field")
			}

			checkFocusedNotch := func(img *image.RGBA, field ui.AccessInfo, label string) {
				t.Helper()
				frameLeft := field.Bounds.X - 1
				frameTop := field.Bounds.Y - 1
				frameW := field.Bounds.W + 2

				labelBand := ui.Rect{X: frameLeft + 8, Y: frameTop - 10, W: frameW - 16, H: 18}
				labelInk, ok := paintedTintBounds(unfocused, labelBand, tok.Text.Secondary, tok.Surface.Canvas)
				if !ok {
					t.Fatalf("%s: missing raised label ink in the unfocused reference", label)
				}
				rightShoulder := ui.Rect{X: frameLeft + frameW - 36, Y: frameTop, W: 20, H: 3}
				if !inputContainsColor(img, rightShoulder, tok.Focus.Ring) {
					t.Fatalf("%s: missing single-ring focus border shoulder %v", label, rightShoulder)
				}
				borderGap := ui.Rect{X: labelInk.X + 2, Y: frameTop, W: max(float32(4), labelInk.W-4), H: 3}
				if inputContainsColor(img, borderGap, tok.Focus.Ring) {
					t.Fatalf("%s: focus border crossed notch gap %v", label, borderGap)
				}
				ringExpand := tok.Focus.Offset + tok.Focus.Width
				aboveShoulder := ui.Rect{X: frameLeft + frameW - 36, Y: frameTop - ringExpand - 2, W: 20, H: ringExpand + 1}
				if inputContainsColor(img, aboveShoulder, tok.Focus.Ring) {
					t.Fatalf("%s: single-ring notch painted stray outer ring %v", label, aboveShoulder)
				}
				notchRingCut := ui.Rect{X: labelInk.X + 2, Y: frameTop - ringExpand - 3, W: max(float32(4), labelInk.W-4), H: ringExpand + 2}
				bg := testkit.ColorFromStyle(tok.Surface.Canvas)
				for y := int(notchRingCut.Y); y < int(notchRingCut.Y+notchRingCut.H); y++ {
					for x := int(notchRingCut.X); x < int(notchRingCut.X+notchRingCut.W); x++ {
						if unfocused.RGBAAt(x, y) == bg && img.RGBAAt(x, y) != bg {
							t.Fatalf("%s: focus paint crossed the opening at (%d,%d)", label, x, y)
						}
					}
				}
			}

			checkUnfocusedNotch := func(img *image.RGBA, field ui.AccessInfo, label string) {
				t.Helper()
				frameLeft := field.Bounds.X - 1
				frameTop := field.Bounds.Y - 1
				frameW := field.Bounds.W + 2

				labelBand := ui.Rect{X: frameLeft + 8, Y: frameTop - 10, W: frameW - 16, H: 18}
				labelInk, ok := paintedTintBounds(img, labelBand, tok.Text.Secondary, tok.Surface.Canvas)
				if !ok {
					t.Fatalf("%s: missing unfocused secondary label ink", label)
				}
				rightShoulder := ui.Rect{X: frameLeft + frameW - 36, Y: frameTop, W: 20, H: 2}
				if !inputContainsColor(img, rightShoulder, tok.Border.Control) {
					t.Fatalf("%s: missing unfocused top border shoulder %v", label, rightShoulder)
				}
				borderGap := ui.Rect{X: labelInk.X + 2, Y: frameTop, W: max(float32(4), labelInk.W-4), H: 2}
				if inputContainsColor(img, borderGap, tok.Border.Control) {
					t.Fatalf("%s: unfocused border crossed notch gap %v", label, borderGap)
				}
				ringExpand := tok.Focus.Offset + tok.Focus.Width
				aboveShoulder := ui.Rect{X: frameLeft + frameW - 36, Y: frameTop - ringExpand - 3, W: 20, H: ringExpand + 2}
				if inputContainsColor(img, aboveShoulder, tok.Focus.Ring) {
					t.Fatalf("%s: unfocused field painted stray focus ring %v", label, aboveShoulder)
				}
			}

			checkFocusedNotch(imgA, fieldA, "Code")
			checkUnfocusedNotch(imgA, fieldB, "Workspace Identifier")

			h.Frame()
			imgA2 := h.Image()
			if n := testkit.DiffPixels(imgA, imgA2); n != 0 {
				t.Fatalf("steady-state reused path frame differed by %d pixels", n)
			}

			if err := h.Click("Workspace Identifier"); err != nil {
				t.Fatal(err)
			}
			imgB := h.Image()
			checkUnfocusedNotch(imgB, fieldA, "Code")
			checkFocusedNotch(imgB, fieldB, "Workspace Identifier")
		})
	}
}

func TestFloatReadOnlyCancelsComposition(t *testing.T) {
	for _, hostOff := range []bool{false, true} {
		value, ro := ui.NewSignal("a"), ui.NewSignal(false)
		var c *ui.Context
		var ed *ui.TextInputElement
		calls := 0
		h := testkit.New(t, func() {
			c = ui.Current()
			ed = floatinput.Input(value, floatinput.Options{Label: prop.Str("Account"), ReadOnly: ro.Get}).OnChange(func() { calls++ })
			if hostOff {
				ed.InputMethod(false)
			}
		}, testkit.WithSize(360, 140), testkit.WithReduceMotion(true))
		h.MustClick("Account")
		h.Key(0, ui.KeyEnd)
		h.Compose("文", 1)
		if ed.Composing() == hostOff {
			t.Fatalf("unexpected initial composition, hostOff=%t", hostOff)
		}
		ro.Set(true)
		h.Frame()
		ro.Set(false)
		h.Frame()
		if active, off := h.TextInputActive(); !active || off != hostOff {
			t.Errorf("hostOff=%t active=%t off=%t", hostOff, active, off)
		}
		c.Blur()
		h.Frame()
		if value.Peek() != "a" || calls != 0 {
			t.Errorf("hostOff=%t value=%q changes=%d", hostOff, value.Peek(), calls)
		}
	}
}
