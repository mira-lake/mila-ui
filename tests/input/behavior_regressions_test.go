package input_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInputMaxLengthUTF16CodeUnits(t *testing.T) {
	for _, kind := range []string{"input", "search"} {
		for _, tc := range []struct {
			maxLen int
			input  string
			want   string
		}{
			{1, "😀a", ""},
			{2, "😀a", "😀"},
			{3, "😀a", "😀a"},
		} {
			t.Run(fmt.Sprintf("%s/max=%d", kind, tc.maxLen), func(t *testing.T) {
				val := ui.NewSignal("")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
						if kind == "search" {
							input.SearchInput(val, input.SearchOptions{
								Label:     prop.Str("Query"),
								MaxLength: tc.maxLen,
							})
						} else {
							input.Input(val, input.Options{
								Label:     prop.Str("Query"),
								MaxLength: tc.maxLen,
							})
						}
					})
				}, testkit.WithSize(340, 120), testkit.WithReduceMotion(true))
				h.MustClick("Query")
				h.Type(tc.input)
				if got := val.Peek(); got != tc.want {
					t.Fatalf("MaxLength(%d) typing %q = %q, want %q", tc.maxLen, tc.input, got, tc.want)
				}
				// Host assignments are not truncated by MaxLength.
				val.Set("host-value-longer-than-limit")
				h.Frame()
				if got := h.MustAccessByRole(ui.RoleTextField, "Query").Value; got != "host-value-longer-than-limit" {
					t.Fatalf("host Set was unexpectedly truncated: %q", got)
				}
			})
		}
	}
}

func TestSelectInputOpenPopupBlocksStaleCommit(t *testing.T) {
	cases := []string{
		"editor-disabled",
		"editor-disabled-same-frame",
		"ancestor-disabled",
		"readonly",
		"choices-replaced",
		"choices-emptied",
	}
	for _, mode := range []string{"click", "enter"} {
		for _, tc := range cases {
			t.Run(mode+"/"+tc, func(t *testing.T) {
				selected := ui.NewSignal("one")
				draft := ui.NewSignal("keep")
				edDis := ui.NewSignal(false)
				ancDis := ui.NewSignal(false)
				readOnly := ui.NewSignal(false)
				choices := ui.NewSignalFunc([]string{"one", "two"}, slices.Equal[[]string])
				var ed *ui.TextInputElement

				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(300), s.Padding(12)).Disabled(ancDis).Children(func() {
						ed = input.SelectInput(selected, draft, input.SelectInputOptions{
							SelectLabel: prop.Str("Kind"),
							Choices:     choices.Get,
							Input: input.Options{
								Label:    prop.Str("Value"),
								ReadOnly: readOnly.Get,
							},
						})
						ed.Disabled(edDis)
					})
				}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				h.MustClick("Value")
				h.Type("!")
				h.MustClick("Kind")
				twoNode, ok := h.AccessByRole(ui.RoleListItem, "two")
				if !ok {
					t.Fatal("popup did not open with option two")
				}
				twoPt := twoNode.Bounds.Center()
				if mode == "enter" {
					h.Key(0, ui.KeyDown)
				}

				switch tc {
				case "editor-disabled":
					edDis.Set(true)
					h.SettleFrames(3)
				case "editor-disabled-same-frame":
					edDis.Set(true)
				case "ancestor-disabled":
					ancDis.Set(true)
					h.SettleFrames(3)
				case "readonly":
					readOnly.Set(true)
					h.SettleFrames(3)
				case "choices-replaced":
					choices.Set([]string{"one", "new"})
					h.SettleFrames(3)
				case "choices-emptied":
					choices.Set(nil)
					h.SettleFrames(3)
				}

				if tc != "editor-disabled-same-frame" {
					if _, stillOpen := h.AccessByRole(ui.RoleListItem, "two"); stillOpen {
						t.Fatalf("stale option two remained open after %s", tc)
					}
				}

				if mode == "click" {
					h.ClickAt(twoPt)
				} else {
					h.Key(0, ui.KeyEnter)
				}
				h.Frame()

				if selected.Peek() != "one" {
					t.Fatalf("stale selection committed %q after %s (%s), want %q", selected.Peek(), tc, mode, "one")
				}
				if !ed.Valid() || draft.Peek() != "keep!" {
					t.Fatalf("editor destroyed or draft lost: valid=%v draft=%q", ed.Valid(), draft.Peek())
				}
			})
		}
	}
}

func TestAccessoryButtonsBlockSameFrameEditorDisable(t *testing.T) {
	for _, trigger := range []string{"pointer", "space"} {
		t.Run("PasswordInput/"+trigger, func(t *testing.T) {
			val := ui.NewSignal("secret")
			reveal := ui.NewSignal(false)
			dis := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
					input.PasswordInput(val, input.Options{
						Label:  prop.Str("Secret"),
						Reveal: reveal,
					}).Disabled(dis)
				})
			}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)

			btn := h.MustAccessByRole(ui.RoleButton, "Show password")
			if trigger == "pointer" {
				h.Press(btn.Bounds.Center(), 0)
				dis.Set(true)
				h.Release(btn.Bounds.Center())
			} else {
				h.MustFocus("Show password")
				h.KeyPress(0, ui.KeySpace)
				dis.Set(true)
				h.KeyRelease(0, ui.KeySpace)
			}
			if reveal.Peek() {
				t.Fatalf("PasswordInput revealed after same-frame disable (%s)", trigger)
			}
		})

		t.Run("SearchInput/"+trigger, func(t *testing.T) {
			query := ui.NewSignal("hello")
			dis := ui.NewSignal(false)
			clears := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
					input.SearchInput(query, input.SearchOptions{
						Label:   prop.Str("Search"),
						OnClear: func() { clears++ },
					}).Disabled(dis)
				})
			}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)

			btn := h.MustAccessByRole(ui.RoleButton, "Clear search")
			if trigger == "pointer" {
				h.Press(btn.Bounds.Center(), 0)
				dis.Set(true)
				h.Release(btn.Bounds.Center())
			} else {
				h.MustFocus("Clear search")
				h.KeyPress(0, ui.KeySpace)
				dis.Set(true)
				h.KeyRelease(0, ui.KeySpace)
			}
			if query.Peek() != "hello" || clears != 0 {
				t.Fatalf("SearchInput cleared after same-frame disable (%s): query=%q clears=%d", trigger, query.Peek(), clears)
			}
		})

		t.Run("ActionInput/"+trigger, func(t *testing.T) {
			val := ui.NewSignal("cmd")
			dis := ui.NewSignal(false)
			submits := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
					input.ActionInput(val, input.ActionInputOptions{
						Input:    input.Options{Label: prop.Str("Query")},
						Action:   prop.Str("Run"),
						OnSubmit: func(string) { submits++ },
					}).Disabled(dis)
				})
			}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)

			btn := h.MustAccessByRole(ui.RoleButton, "Run")
			if trigger == "pointer" {
				h.Press(btn.Bounds.Center(), 0)
				dis.Set(true)
				h.Release(btn.Bounds.Center())
			} else {
				h.MustFocus("Run")
				h.KeyPress(0, ui.KeySpace)
				dis.Set(true)
				h.KeyRelease(0, ui.KeySpace)
			}
			if submits != 0 {
				t.Fatalf("ActionInput submitted after same-frame disable (%s): submits=%d", trigger, submits)
			}
		})
	}
}

func TestAccessoryButtonsRejectSecondaryCaptureSteal(t *testing.T) {
	t.Run("PasswordInput", func(t *testing.T) {
		val := ui.NewSignal("secret")
		reveal := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(300), s.Gap(8)).Children(func() {
				ui.Button("Other")
				input.PasswordInput(val, input.Options{
					Label:  prop.Str("Password"),
					Reveal: reveal,
				})
			})
		}, testkit.WithSize(340, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		other := h.MustAccessByRole(ui.RoleButton, "Other").Bounds.Center()
		btn := h.MustAccessByRole(ui.RoleButton, "Show password").Bounds.Center()
		h.PressButton(other, 0, 1)
		h.PressButton(btn, 1, 1)
		h.ReleaseButton(btn, 0)
		h.ReleaseButton(btn, 1)
		h.Frame()
		if reveal.Peek() {
			t.Fatal("PasswordInput reveal toggled after secondary-button capture transfer")
		}
	})

	t.Run("SearchInput", func(t *testing.T) {
		query := ui.NewSignal("hello")
		clears := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(300), s.Gap(8)).Children(func() {
				ui.Button("Other")
				input.SearchInput(query, input.SearchOptions{
					Label:   prop.Str("Search"),
					OnClear: func() { clears++ },
				})
			})
		}, testkit.WithSize(340, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		other := h.MustAccessByRole(ui.RoleButton, "Other").Bounds.Center()
		btn := h.MustAccessByRole(ui.RoleButton, "Clear search").Bounds.Center()
		h.PressButton(other, 0, 1)
		h.PressButton(btn, 1, 1)
		h.ReleaseButton(btn, 0)
		h.ReleaseButton(btn, 1)
		h.Frame()
		if query.Peek() != "hello" || clears != 0 {
			t.Fatalf("SearchInput clear fired after secondary-button capture transfer: query=%q clears=%d", query.Peek(), clears)
		}
	})
}

func TestDynamicGroupPreservesLocalDraftAndIdentity(t *testing.T) {
	t.Run("Size and Appearance keep nil-value local draft", func(t *testing.T) {
		for _, kind := range []string{"size", "appearance"} {
			t.Run(kind, func(t *testing.T) {
				segs := []input.InputSegment{
					{ID: "a", Options: input.Options{Label: prop.Str("Field"), Size: theme.ControlMedium, Appearance: input.Outlined}},
				}
				sig := ui.NewSignalFunc(segs, func(_, _ []input.InputSegment) bool { return false })
				h := testkit.New(t, func() {
					input.Group("Group", sig)
				}, testkit.WithSize(340, 100))

				h.MustClick("Field")
				h.Type("hello")
				if got := h.MustAccessByRole(ui.RoleTextField, "Field").Value; got != "hello" {
					t.Fatalf("typed %q, want hello", got)
				}

				next := slices.Clone(sig.Peek())
				if kind == "size" {
					next[0].Options.Size = theme.ControlSmall
				} else {
					next[0].Options.Appearance = input.Filled
				}
				sig.Set(next)
				h.Frame()

				if got := h.MustAccessByRole(ui.RoleTextField, "Field").Value; got != "hello" {
					t.Fatalf("%s update lost local draft: got %q, want hello", kind, got)
				}
			})
		}
	})

	t.Run("Ref and MaxLength update in place without remount or draft loss", func(t *testing.T) {
		var refA, refB ui.Element
		segs := []input.InputSegment{
			{ID: "a", Ref: &refA, Options: input.Options{Label: prop.Str("Field"), MaxLength: 10}},
		}
		sig := ui.NewSignalFunc(segs, func(_, _ []input.InputSegment) bool { return false })
		h := testkit.New(t, func() {
			input.Group("Group", sig)
		}, testkit.WithSize(340, 100))

		origEl := refA
		if !origEl.Valid() {
			t.Fatal("initial refA invalid")
		}
		h.MustClick("Field")
		h.Type("hello")

		// Swap Ref only: editor identity, focus, local draft, and undo stay intact.
		next := slices.Clone(sig.Peek())
		next[0].Ref = &refB
		sig.Set(next)
		h.Frame()

		if refA != (ui.Element{}) {
			t.Fatal("old refA was not cleared on Ref swap")
		}
		if refB != origEl || !refB.Valid() {
			t.Fatal("Ref swap remounted editor or failed to populate refB")
		}
		if !h.Focused("Field") || h.MustAccessByRole(ui.RoleTextField, "Field").Value != "hello" {
			t.Fatal("Ref swap lost focus or local draft")
		}

		// Update MaxLength only: editor stays mounted and enforces new limit.
		next = slices.Clone(sig.Peek())
		next[0].Options.MaxLength = 6
		sig.Set(next)
		h.Frame()

		if refB != origEl || !h.Focused("Field") {
			t.Fatal("MaxLength update remounted editor or lost focus")
		}
		h.Key(0, ui.KeyEnd)
		h.Type("123")
		if got := h.MustAccessByRole(ui.RoleTextField, "Field").Value; got != "hello1" {
			t.Fatalf("updated MaxLength(6) produced %q, want hello1", got)
		}
		h.Key(ui.Ctrl, ui.KeyZ)
		if got := h.MustAccessByRole(ui.RoleTextField, "Field").Value; got != "hello" {
			t.Fatalf("undo after MaxLength update produced %q, want hello", got)
		}
	})
}

func TestSettingRowSyncsInputFrameInvalidAndCombinesWithOption(t *testing.T) {
	t.Run("Error updates outer Input border and focus ring", func(t *testing.T) {
		draft := ui.NewSignal("abc")
		failure := ui.NewSignal("")
		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Size(s.Fill),
				s.Padding(20),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Children(func() {
				input.SettingRow(input.FieldOptions{
					Label:   prop.Str("Name"),
					Error:   failure.Get,
					Stacked: true,
				}, func() ui.Element {
					return input.Input(draft, input.Options{}).Element
				})
			})
		}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		tok := h.Tokens().Peek()
		h.MustClick("Name")
		info := h.MustAccessByRole(ui.RoleTextField, "Name")
		if info.Invalid {
			t.Fatal("unexpected Invalid before error is set")
		}

		failure.Set("Required")
		h.Frame()
		info = h.MustAccessByRole(ui.RoleTextField, "Name")
		if !info.Invalid {
			t.Fatal("accessibility Invalid did not become true")
		}
		r := info.Bounds
		x, topBorderY := int(r.X+r.W/2), int(r.Y)-1
		if got := h.Image().RGBAAt(x, topBorderY); got != inputColor(tok.Focus.InvalidRing) {
			t.Fatalf("focused invalid single-ring border at (%d,%d) = %v, want InvalidRing %v", x, topBorderY, got, tok.Focus.InvalidRing)
		}
		if got := h.Image().RGBAAt(x, topBorderY+1); got != inputColor(tok.Focus.InvalidRing) {
			t.Fatalf("focused invalid single-ring border inner pixel at (%d,%d) = %v, want InvalidRing %v", x, topBorderY+1, got, tok.Focus.InvalidRing)
		}
		outerArea := ui.Rect{X: float32(x), Y: float32(topBorderY) - 6, W: 1, H: 5}
		if inputContainsColor(h.Image(), outerArea, tok.Focus.InvalidRing) {
			t.Fatalf("focused invalid input painted stray outer gap ring above %v", r)
		}
	})

	t.Run("Options.Invalid and FieldOptions.Error merge without clobbering", func(t *testing.T) {
		draft := ui.NewSignal("abc")
		optInvalid := ui.NewSignal(true)
		failure := ui.NewSignal("Required")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
				input.SettingRow(input.FieldOptions{
					Label:   prop.Str("Name"),
					Error:   failure.Get,
					Stacked: true,
				}, func() ui.Element {
					return input.Input(draft, input.Options{Invalid: optInvalid.Get}).Element
				})
			})
		}, testkit.WithSize(360, 180))

		if !h.MustAccessByRole(ui.RoleTextField, "Name").Invalid {
			t.Fatal("expected Invalid=true initially")
		}
		optInvalid.Set(false)
		h.Frame()
		if !h.MustAccessByRole(ui.RoleTextField, "Name").Invalid {
			t.Fatal("clearing Options.Invalid clobbered active FieldOptions.Error")
		}
		optInvalid.Set(true)
		failure.Set("")
		h.Frame()
		if !h.MustAccessByRole(ui.RoleTextField, "Name").Invalid {
			t.Fatal("clearing FieldOptions.Error clobbered active Options.Invalid")
		}
		optInvalid.Set(false)
		h.Frame()
		if h.MustAccessByRole(ui.RoleTextField, "Name").Invalid {
			t.Fatal("expected Invalid=false when both sources cleared")
		}
	})
}

func TestLongAffixesKeepEditorVisibleAndEditable(t *testing.T) {
	longText := strings.Repeat("W", 45)
	for _, tc := range []struct {
		name  string
		build func(val *ui.Signal[string], pfx, sfx *ui.Signal[string])
	}{
		{
			name: "prefix-only",
			build: func(val, pfx, _ *ui.Signal[string]) {
				input.Input(val, input.Options{Label: prop.Str("Field"), Prefix: pfx.Get})
			},
		},
		{
			name: "prefix-and-suffix",
			build: func(val, pfx, sfx *ui.Signal[string]) {
				input.Input(val, input.Options{Label: prop.Str("Field"), Prefix: pfx.Get, Suffix: sfx.Get})
			},
		},
		{
			name: "select-input-with-prefix",
			build: func(val, pfx, _ *ui.Signal[string]) {
				input.SelectInput(ui.NewSignal("HTTP"), val, input.SelectInputOptions{
					SelectLabel: prop.Str("Scheme"),
					Choices:     func() []string { return []string{"HTTP", "HTTPS"} },
					Input:       input.Options{Label: prop.Str("Field"), Prefix: pfx.Get},
				})
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			val := ui.NewSignal("")
			pfx := ui.NewSignal("x")
			sfx := ui.NewSignal("y")
			var row ui.Element
			h := testkit.New(t, func() {
				row = ui.Column().Style(s.Width(240))
				row.Children(func() {
					tc.build(val, pfx, sfx)
				})
			}, testkit.WithSize(320, 120))

			pfx.Set(longText)
			sfx.Set(longText)
			h.Frame()

			rb := row.Bounds()
			ed := h.MustAccessByRole(ui.RoleTextField, "Field")
			if ed.Bounds.W < 40 || ed.Bounds.X < rb.X || ed.Bounds.X+ed.Bounds.W > rb.X+rb.W+0.5 {
				t.Fatalf("long affixes pushed editor out of frame: row=%+v editor=%+v", rb, ed.Bounds)
			}
			h.MustClick("Field")
			h.Type("ok")
			if val.Peek() != "ok" {
				t.Fatalf("editor typing failed: %q", val.Peek())
			}
		})
	}
}

func TestSearchInputOnClearKeepsHostFocusDecision(t *testing.T) {
	for _, via := range []string{"button", "escape"} {
		t.Run("host-moves-focus/"+via, func(t *testing.T) {
			query := ui.NewSignal("hello")
			var target ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280), s.Gap(8)).Children(func() {
					input.SearchInput(query, input.SearchOptions{
						Label: prop.Str("Search"),
						OnClear: func() {
							target.Focus()
						},
					})
					target = ui.Button("Results")
				})
			}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			if via == "button" {
				h.MustClick("Clear search")
			} else {
				h.MustClick("Search")
				h.Key(0, ui.KeyEscape)
			}
			h.Frame()
			if query.Peek() != "" {
				t.Fatalf("query not cleared: %q", query.Peek())
			}
			if !h.Focused("Results") {
				t.Fatalf("SearchInput stole focus back from host OnClear target (%s)", via)
			}
		})
	}
}

func TestAffixAndSettingRowAvoidRedundantReactiveReads(t *testing.T) {
	t.Run("Input Prefix and Suffix read once per update", func(t *testing.T) {
		val := ui.NewSignal("")
		pfxSig := ui.NewSignal("$")
		sfxSig := ui.NewSignal("USD")
		pfxReads, sfxReads := 0, 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(300)).Children(func() {
				input.Input(val, input.Options{
					Label: prop.Str("Amount"),
					Prefix: func() string {
						pfxReads++
						return pfxSig.Get()
					},
					Suffix: func() string {
						sfxReads++
						return sfxSig.Get()
					},
				})
			})
		}, testkit.WithSize(340, 100))
		h.Frame()
		pfxReads, sfxReads = 0, 0
		pfxSig.Set("EUR")
		sfxSig.Set("EUR")
		h.Frame()
		if pfxReads != 1 || sfxReads != 1 {
			t.Fatalf("redundant affix reads: prefix=%d suffix=%d, want 1 each", pfxReads, sfxReads)
		}
	})

	t.Run("SettingRow Error and Help read once per update", func(t *testing.T) {
		draft := ui.NewSignal("")
		errSig := ui.NewSignal("")
		helpSig := ui.NewSignal("hint")
		errReads, helpReads := 0, 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(360)).Children(func() {
				input.SettingRow(input.FieldOptions{
					Label: prop.Str("Name"),
					Error: func() string {
						errReads++
						return errSig.Get()
					},
					Help: func() string {
						helpReads++
						return helpSig.Get()
					},
				}, func() ui.Element {
					return input.StyleInput(ui.TextInput(draft)).Element
				})
			})
		}, testkit.WithSize(400, 140))
		h.Frame()
		errReads, helpReads = 0, 0
		errSig.Set("Invalid")
		helpSig.Set("Updated hint")
		h.Frame()
		if errReads != 1 || helpReads != 1 {
			t.Fatalf("redundant SettingRow reads: error=%d help=%d, want 1 each", errReads, helpReads)
		}
	})

	t.Run("Dynamic Group single-segment width update avoids multiplied prefix reads", func(t *testing.T) {
		const n = 15
		segs := make([]input.InputSegment, n)
		prefixCalls := 0
		for i := range n {
			v := ui.NewSignal("")
			label := fmt.Sprintf("Seg %d", i)
			segs[i] = input.InputSegment{
				ID:    fmt.Sprintf("s%d", i),
				Value: v,
				Width: 40,
				Options: input.Options{
					Label: prop.Str(label),
					Prefix: func() string {
						prefixCalls++
						return "#"
					},
				},
			}
		}
		segSig := ui.NewSignalFunc(segs, func(_, _ []input.InputSegment) bool { return false })
		h := testkit.New(t, func() {
			input.Group("Bulk", segSig)
		}, testkit.WithSize(700, 100))
		h.Frame()

		seg0Before := h.MustAccessByRole(ui.RoleTextField, "Seg 0").Bounds
		seg1Before := h.MustAccessByRole(ui.RoleTextField, "Seg 1").Bounds

		prefixCalls = 0
		segs[0].Width = 60
		segSig.Notify()
		h.Frame()
		seg0After := h.MustAccessByRole(ui.RoleTextField, "Seg 0").Bounds
		seg1After := h.MustAccessByRole(ui.RoleTextField, "Seg 1").Bounds
		if seg0After.W < seg0Before.W+15 || seg1After.X < seg1Before.X+15 {
			t.Fatalf("width update did not resize segment 0 or shift segment 1: seg0 %+v->%+v seg1 %+v->%+v",
				seg0Before, seg0After, seg1Before, seg1After)
		}
		if prefixCalls > n {
			t.Fatalf("single-segment Width update evaluated Prefix %d times across %d segments, want <= %d", prefixCalls, n, n)
		}
	})
}

func TestActionInputEnterReadsBusyOnce(t *testing.T) {
	val := ui.NewSignal("hello")
	busySig := ui.NewSignal(false)
	busyReads := 0
	submits := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			input.ActionInput(val, input.ActionInputOptions{
				Input:  input.Options{Label: prop.Str("Query")},
				Action: prop.Str("Run"),
				Busy: func() bool {
					busyReads++
					return busySig.Get()
				},
				OnSubmit: func(string) { submits++ },
			})
		})
	}, testkit.WithSize(340, 100))
	h.MustClick("Query")
	h.Frame()

	busyReads = 0
	h.Key(0, ui.KeyEnter)
	if submits != 1 || busyReads != 1 {
		t.Fatalf("Enter read Busy %d times (submits=%d), want 1", busyReads, submits)
	}
}

func TestQueryEditorSameBatchMixedWritesAndSameText(t *testing.T) {
	for _, tc := range []struct {
		name      string
		keyAction func(k ui.TextKey, value *ui.Signal[string])
		wantText  string
		wantEdits []string
	}{
		{name: "host-restore", keyAction: func(k ui.TextKey, value *ui.Signal[string]) { k.SetText("hist"); value.Set("other"); value.Set("init") }, wantText: "init"},
		{
			name: "setText-then-hostSet",
			keyAction: func(k ui.TextKey, value *ui.Signal[string]) {
				k.SetText("hist")
				value.Set("host")
			},
			wantText:  "host",
			wantEdits: nil,
		},
		{
			name: "hostSet-then-setText",
			keyAction: func(k ui.TextKey, value *ui.Signal[string]) {
				value.Set("host")
				k.SetText("hist")
			},
			wantText:  "host",
			wantEdits: nil,
		},
		{
			name: "setText-same-content",
			keyAction: func(k ui.TextKey, _ *ui.Signal[string]) {
				k.SetText("init")
			},
			wantText:  "init",
			wantEdits: []string{"init"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("init")
			var edits []string
			h := testkit.New(t, func() {
				_, ed := input.QueryEditor(value, input.QueryOptions{
					OnEdit: func(text string) { edits = append(edits, text) },
				})
				input.StyleInput(ed).Label("Query")
				ed.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyUp {
						return false
					}
					tc.keyAction(k, value)
					return true
				})
			}, testkit.WithSize(320, 100))
			h.MustFocus("Query")
			h.Key(0, ui.KeyUp)
			if value.Peek() != tc.wantText || !slices.Equal(edits, tc.wantEdits) {
				t.Fatalf("text=%q edits=%v, want text=%q edits=%v", value.Peek(), edits, tc.wantText, tc.wantEdits)
			}
		})
	}
}

func TestActionInputEnterKeyRepeatSemantics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target string
		mods   ui.Modifiers
	}{
		{name: "editor-enter", target: "Query", mods: 0},
		{name: "editor-shift-enter", target: "Query", mods: ui.Shift},
		{name: "button-enter", target: "Send", mods: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			val := ui.NewSignal("msg")
			submits := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300)).Children(func() {
					input.ActionInput(val, input.ActionInputOptions{
						Input:    input.Options{Label: prop.Str("Query")},
						Action:   prop.Str("Send"),
						OnSubmit: func(string) { submits++ },
					})
				})
			}, testkit.WithSize(340, 100))
			h.MustFocus(tc.target)
			h.KeyPress(tc.mods, ui.KeyEnter)
			h.KeyRepeat(tc.mods, ui.KeyEnter)
			h.KeyRepeat(tc.mods, ui.KeyEnter)
			h.KeyRepeat(tc.mods, ui.KeyEnter)
			h.KeyRelease(tc.mods, ui.KeyEnter)
			if submits != 1 {
				t.Fatalf("held Enter submitted %d times, want 1", submits)
			}
			// A fresh physical press still submits once.
			h.KeyPress(tc.mods, ui.KeyEnter)
			h.KeyRelease(tc.mods, ui.KeyEnter)
			if submits != 2 {
				t.Fatalf("second physical Enter submitted %d times total, want 2", submits)
			}
		})
	}
}

func BenchmarkDynamicGroupSingleWidthUpdate(b *testing.B) {
	const n = 15
	segs := make([]input.InputSegment, n)
	for i := range n {
		v := ui.NewSignal("")
		label := fmt.Sprintf("Seg %d", i)
		segs[i] = input.InputSegment{
			ID:    fmt.Sprintf("s%d", i),
			Value: v,
			Width: 40,
			Options: input.Options{
				Label:  prop.Str(label),
				Prefix: prop.Str("#"),
				Icon:   icons.Search,
			},
		}
	}
	segSig := ui.NewSignalFunc(segs, func(_, _ []input.InputSegment) bool { return false })
	h := testkit.New(b, func() {
		input.Group("Bulk", segSig)
	}, testkit.WithSize(700, 100))
	h.Frame()

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i&1 == 0 {
			segs[0].Width = 60
		} else {
			segs[0].Width = 40
		}
		segSig.Notify()
		h.Frame()
	}
}

func TestSelectInputHostRejectionAllowsReselect(t *testing.T) {
	selected := ui.NewSignal("one")
	draft := ui.NewSignal("keep")
	show := ui.NewSignal(true)
	rejectTwo := true

	h := testkit.New(t, func() {
		// Outer watch registered before the SelectInput subtree rejects "two"
		// synchronously back to "one".
		ui.Watch(selected.Get, func(next, _ string) {
			if rejectTwo && next == "two" {
				selected.Set("one")
			}
		})
		ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
			ui.Show(show.Get, func() {
				input.SelectInput(selected, draft, input.SelectInputOptions{
					SelectLabel: prop.Str("Kind"),
					Choices:     func() []string { return []string{"one", "two"} },
					Input:       input.Options{Label: prop.Str("Value")},
				})
			})
		})
	}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))

	// First attempt: host rejects "two" back to "one".
	h.MustClick("Kind")
	h.MustClick("two")
	h.Frame()
	if selected.Peek() != "one" {
		t.Fatalf("expected host rejection to keep %q, got %q", "one", selected.Peek())
	}

	// Once host allows "two", re-selecting "two" must commit.
	rejectTwo = false
	h.MustClick("Kind")
	h.MustClick("two")
	h.Frame()
	if selected.Peek() != "two" {
		t.Fatalf("re-selecting previously rejected option left selected=%q, want %q", selected.Peek(), "two")
	}
}

func TestSettingRowDefersErrorUntilAfterBuildAndScopesToReturnedControl(t *testing.T) {
	t.Run("Error closure may read editor assigned during build", func(t *testing.T) {
		draft := ui.NewSignal("abc")
		errSig := ui.NewSignal("")
		var ed *ui.TextInputElement

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
				input.SettingRow(input.FieldOptions{
					Label:   prop.Str("Name"),
					Stacked: true,
					Error: func() string {
						if ed.Focused() {
							return "Editing error"
						}
						return errSig.Get()
					},
				}, func() ui.Element {
					ed = input.Input(draft, input.Options{})
					return ed.Element
				})
			})
		}, testkit.WithSize(360, 180))

		if h.MustAccessByRole(ui.RoleTextField, "Name").Invalid {
			t.Fatal("unexpected Invalid before focus or error")
		}
		h.MustClick("Name")
		h.Frame()
		if !h.MustAccessByRole(ui.RoleTextField, "Name").Invalid {
			t.Fatal("expected Invalid=true when Error reads ed.Focused()")
		}
	})

	t.Run("Only returned control receives row error when build mounts multiple inputs", func(t *testing.T) {
		draftA := ui.NewSignal("a")
		draftB := ui.NewSignal("b")
		failure := ui.NewSignal("")

		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Size(s.Fill),
				s.Padding(20),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Children(func() {
				input.SettingRow(input.FieldOptions{
					Label:   prop.Str("Primary"),
					Error:   failure.Get,
					Stacked: true,
				}, func() ui.Element {
					var primary *ui.TextInputElement
					ui.Row().Style(s.Gap(8)).Children(func() {
						primary = input.Input(draftA, input.Options{})
						input.Input(draftB, input.Options{Label: prop.Str("Aux")})
					})
					return primary.Element
				})
			})
		}, testkit.WithSize(400, 180), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		tok := h.Tokens().Peek()
		failure.Set("Required")
		h.Frame()

		primaryInfo := h.MustAccessByRole(ui.RoleTextField, "Primary")
		auxInfo := h.MustAccessByRole(ui.RoleTextField, "Aux")
		if !primaryInfo.Invalid {
			t.Fatal("returned Primary input did not become Invalid")
		}
		if auxInfo.Invalid {
			t.Fatal("non-returned Aux input unexpectedly inherited row Invalid")
		}
		px, py := int(primaryInfo.Bounds.X+primaryInfo.Bounds.W/2), int(primaryInfo.Bounds.Y)-1
		if got := h.Image().RGBAAt(px, py); got != inputColor(tok.Status.Danger.Mark) {
			t.Fatalf("Primary outer frame border = %v, want danger %v", got, tok.Status.Danger.Mark)
		}
		ax, ay := int(auxInfo.Bounds.X+auxInfo.Bounds.W/2), int(auxInfo.Bounds.Y)-1
		if got := h.Image().RGBAAt(ax, ay); got == inputColor(tok.Status.Danger.Mark) {
			t.Fatalf("Aux outer frame border unexpectedly switched to danger %v", got)
		}
	})
}

func TestDynamicGroupIconOnlyMatchesStaticWidthAndPreservesIconWithText(t *testing.T) {
	t.Run("dynamic icon-only segment matches static Group geometry", func(t *testing.T) {
		staticVal := ui.NewSignal("")
		dynVal := ui.NewSignal("")
		dynSegs := ui.NewSignalFunc([]input.InputSegment{
			{ID: "a", Value: dynVal, Width: 80, Options: input.Options{Label: prop.Str("Dynamic"), Icon: icons.Search}},
		}, func(_, _ []input.InputSegment) bool { return false })
		var staticRow, dynRow ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(200), s.Gap(8)).Children(func() {
				staticRow = input.Group("StaticGroup", []input.InputSegment{
					{ID: "a", Value: staticVal, Width: 80, Options: input.Options{Label: prop.Str("Static"), Icon: icons.Search}},
				})
				dynRow = input.Group("DynamicGroup", dynSegs)
			})
		}, testkit.WithSize(240, 140))

		stEd := h.MustAccessByRole(ui.RoleTextField, "Static").Bounds
		dyEd := h.MustAccessByRole(ui.RoleTextField, "Dynamic").Bounds
		stOffset := stEd.X - staticRow.Bounds().X
		dyOffset := dyEd.X - dynRow.Bounds().X
		if stOffset < 35 {
			t.Fatalf("static icon leading offset = %.1f, want >= 35", stOffset)
		}
		if diff := stOffset - dyOffset; diff < -0.5 || diff > 0.5 {
			t.Fatalf("dynamic icon-only leading offset %.1f != static %.1f (static=%+v dynamic=%+v)", dyOffset, stOffset, stEd, dyEd)
		}
		if diff := stEd.W - dyEd.W; diff < -0.5 || diff > 0.5 {
			t.Fatalf("dynamic icon-only editor width %.1f != static %.1f", dyEd.W, stEd.W)
		}
	})

	t.Run("narrow input with icon and dynamic text preserves icon space", func(t *testing.T) {
		val := ui.NewSignal("")
		pfx := ui.NewSignal(strings.Repeat("W", 45))
		var row ui.Element

		h := testkit.New(t, func() {
			row = ui.Column().Style(s.Width(80))
			row.Children(func() {
				input.Input(val, input.Options{
					Label:  prop.Str("Narrow"),
					Icon:   icons.Search,
					Prefix: pfx.Get,
				})
			})
		}, testkit.WithSize(160, 100))

		rb := row.Bounds()
		withText := h.MustAccessByRole(ui.RoleTextField, "Narrow").Bounds
		if withText.X-rb.X < 44 {
			t.Fatalf("icon area clipped when long prefix present: offset=%.1f row=%+v ed=%+v", withText.X-rb.X, rb, withText)
		}
		if withText.W < 30 || withText.X+withText.W > rb.X+rb.W+0.5 {
			t.Fatalf("editor pushed out of narrow frame: row=%+v ed=%+v", rb, withText)
		}

		// Clearing prefix returns leading affix row to exact icon-only width (36 DIP + 1 DIP border).
		pfx.Set("")
		h.Frame()
		iconOnly := h.MustAccessByRole(ui.RoleTextField, "Narrow").Bounds
		if got := iconOnly.X - rb.X; got < 36 || got > 38 {
			t.Fatalf("clearing prefix did not restore icon-only offset: got %.1f, want ~37", got)
		}
	})
}

func TestSelectInputOpenPopupEqualChoicesNotifyZeroClone(t *testing.T) {
	items := make([]string, 1024)
	for i := range items {
		items[i] = fmt.Sprintf("opt-%d", i)
	}
	selected := ui.NewSignal("opt-0")
	draft := ui.NewSignal("")
	choices := ui.NewSignalFunc(items, func(_, _ []string) bool { return false })

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
			input.SelectInput(selected, draft, input.SelectInputOptions{
				SelectLabel: prop.Str("Kind"),
				Choices:     choices.Get,
				Input:       input.Options{Label: prop.Str("Value")},
			})
		})
	}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))

	h.MustClick("Kind")
	if _, open := h.AccessByRole(ui.RoleListItem, "opt-0"); !open {
		t.Fatal("popup did not open")
	}

	// Warm up once, then verify equal Notify does not clone the choices slice.
	choices.Notify()
	ui.Flush()
	allocs := testing.AllocsPerRun(20, func() {
		choices.Notify()
		ui.Flush()
	})
	if allocs > 0 {
		t.Fatalf("equal Choices Notify while open allocated %.1f times/op, want 0", allocs)
	}
	if _, stillOpen := h.AccessByRole(ui.RoleListItem, "opt-0"); !stillOpen {
		t.Fatal("equal Choices Notify unexpectedly closed popup")
	}

	// In-place mutation followed by Notify must still close the popup.
	items[1] = "opt-changed"
	choices.Notify()
	h.SettleFrames(2)
	if _, stillOpen := h.AccessByRole(ui.RoleListItem, "opt-0"); stillOpen {
		t.Fatal("mutated Choices Notify did not close popup")
	}
}
