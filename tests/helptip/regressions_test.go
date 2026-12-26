package helptip_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestHelpTipFooterPressWhileAncestorDisabledRejectedAfterRecovery(t *testing.T) {
	for _, kind := range []string{"callback", "url"} {
		t.Run(kind, func(t *testing.T) {
			disabled := ui.NewSignal(false)
			clicks := 0
			act := &helptip.Action{Label: "Run footer"}
			role := ui.RoleButton
			if kind == "url" {
				act.URL = "https://example.com/help"
				role = ui.RoleLink
			} else {
				act.OnClick = func() { clicks++ }
			}

			var winCtx *ui.Context
			tt := newEnTester(t, func() {
				winCtx = ui.Current()
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Disabled(disabled).Children(func() {
					helptip.HelpTip(helptip.Options{
						Label:    prop.Str("Footer guard help"),
						Title:    prop.Str("Footer Guard"),
						Markdown: prop.Str("Checks footer release guard."),
						Footer:   act,
					})
				})
			}, 520, 420, testkit.WithReduceMotion(true))

			trigger, ok := tt.AccessByRole(ui.RoleButton, "Footer guard help")
			if !ok {
				t.Fatal("missing trigger")
			}
			clickCenter(tt, trigger.Bounds)

			footer, ok := tt.AccessByRole(role, "Run footer")
			if !ok {
				t.Fatalf("missing footer %s", kind)
			}
			pt := footer.Bounds.Center()

			// Disable the anchor ancestor synchronously before the next paint,
			// press the footer while disabled, restore before the next frame
			// paints, then release.
			disabled.Set(true)
			ui.Flush()
			winCtx.Post(func() {
				disabled.Set(false)
			})
			tt.Press(pt, 0)
			tt.Release(pt)
			tt.Frame()

			if kind == "callback" && clicks != 0 {
				t.Fatalf("callback footer activated after press while ancestor disabled: clicks=%d", clicks)
			}
			if kind == "url" && len(tt.OpenedURLs()) != 0 {
				t.Fatalf("url footer opened after press while ancestor disabled: urls=%v", tt.OpenedURLs())
			}
		})
	}
}

func TestHelpTipTriggerPressWhileHiddenRejectedAfterReveal(t *testing.T) {
	for _, keepFocus := range []bool{false, true} {
		name := "normal"
		if keepFocus {
			name = "keep-focus"
		}
		t.Run(name, func(t *testing.T) {
			hidden := ui.NewSignal(false)
			var opens []bool
			tt := newEnTester(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Hidden(hidden).Children(func() {
					helptip.HelpTip(helptip.Options{
						Label:        prop.Str("Hidden press help"),
						Title:        prop.Str("Hidden Press"),
						Markdown:     prop.Str("Should not open after mid-press hide."),
						KeepFocus:    keepFocus,
						OnOpenChange: func(open bool) { opens = append(opens, open) },
					})
				})
			}, 480, 320, testkit.WithReduceMotion(true))

			trigger, ok := tt.AccessByRole(ui.RoleButton, "Hidden press help")
			if !ok {
				t.Fatal("missing trigger")
			}
			pt := trigger.Bounds.Center()

			tt.Press(pt, 0)
			hidden.Set(true)
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
			hidden.Set(false)
			tt.Frame()
			tt.Release(pt)
			tt.Frame()

			if len(opens) != 0 || tt.HasText("Hidden Press") {
				t.Fatalf("stale trigger press opened after hide/reveal: opens=%v", opens)
			}

			// A fresh click after reveal still works normally.
			clickCenter(tt, trigger.Bounds)
			if len(opens) != 1 || !opens[0] || !tt.HasText("Hidden Press") {
				t.Fatalf("fresh click after reveal failed: opens=%v", opens)
			}
		})
	}
}

func TestHelpTipPinnedFooterTogglePreservesBodyAndFocus(t *testing.T) {
	t.Run("window-height-crosses-pin-threshold", func(t *testing.T) {
		bodyMounts, bodyCleanups := 0, 0
		var bodyBtn ui.Element

		tt := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Label:    prop.Str("Pinned toggle help"),
					Title:    prop.Str("Pinned Toggle"),
					Markdown: prop.Str("Summary line."),
					Sections: []helptip.Section{
						{
							Heading: "Controls",
							Body: func() {
								bodyMounts++
								ui.OnCleanup(func() { bodyCleanups++ })
								bodyBtn = ui.Button("Body Action")
							},
						},
					},
					Footer: &helptip.Action{Label: "Footer Action", OnClick: func() {}},
				})
			})
		}, 600, 420, testkit.WithReduceMotion(true))

		trigger, ok := tt.AccessByRole(ui.RoleButton, "Pinned toggle help")
		if !ok {
			t.Fatal("missing trigger")
		}
		clickCenter(tt, trigger.Bounds)
		if bodyMounts != 1 || bodyCleanups != 0 {
			t.Fatalf("initial body lifecycle = (%d, %d), want (1, 0)", bodyMounts, bodyCleanups)
		}

		bodyBtn.Focus()
		tt.Frame()
		if !tt.Focused("Body Action") {
			t.Fatal("setup: body button did not take focus")
		}

		for _, h := range []float32{162, 155, 175, 420} {
			tt.Resize(600, h)
			tt.Frame()
			if bodyMounts != 1 || bodyCleanups != 0 {
				t.Fatalf("height %v rebuilt body: mounts=%d cleanups=%d", h, bodyMounts, bodyCleanups)
			}
			if !tt.Focused("Body Action") {
				t.Fatalf("height %v dropped focus on Body Action", h)
			}
		}
	})

	t.Run("clearing-dynamic-title-preserves-footer-focus", func(t *testing.T) {
		title := ui.NewSignal("Dynamic Heading")
		tt := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Label:  prop.Str("Title toggle help"),
					Title:  title.Get,
					Footer: &helptip.Action{Label: "Keep Focus Footer", OnClick: func() {}},
				})
			})
		}, 600, 420, testkit.WithReduceMotion(true))

		trigger, ok := tt.AccessByRole(ui.RoleButton, "Title toggle help")
		if !ok {
			t.Fatal("missing trigger")
		}
		clickCenter(tt, trigger.Bounds)

		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused("Keep Focus Footer") {
			t.Fatal("setup: footer button did not receive focus")
		}

		title.Set("")
		tt.Frame()
		if !tt.Focused("Keep Focus Footer") {
			t.Fatal("clearing dynamic title dropped focus on footer button")
		}

		title.Set("Restored Heading")
		tt.Frame()
		if !tt.Focused("Keep Focus Footer") {
			t.Fatal("restoring dynamic title dropped focus on footer button")
		}
	})
}

func TestHelpTipMultiBlockMarkdownUpdatesInPlace(t *testing.T) {
	makeList := func(last string) string {
		var sb strings.Builder
		for i := range 100 {
			fmt.Fprintf(&sb, "- Item %d\n", i)
		}
		fmt.Fprintf(&sb, "- %s", last)
		return sb.String()
	}

	open := ui.NewSignal(true)
	md := ui.NewSignal(makeList("Bar"))
	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			helptip.HelpTip(helptip.Options{
				Label:    prop.Str("Markdown list help"),
				Title:    prop.Str("Markdown List"),
				Markdown: md.Get,
				Open:     open,
			})
		})
	}, 640, 480, testkit.WithReduceMotion(true))

	if !tt.HasText("Bar") {
		t.Fatal("setup: missing initial last item")
	}
	madeBefore := tt.Stats().Made

	md.Set(makeList("Baz"))
	tt.Frame()
	if !tt.HasText("Baz") || tt.HasText("Bar") {
		t.Fatalf("multi-block markdown did not update text")
	}
	if got := tt.Stats().Made; got != madeBefore {
		t.Fatalf("single-character update in same-shape multi-block markdown rebuilt nodes: made %d -> %d", madeBefore, got)
	}

	// Changing block structure still updates accurately.
	md.Set("Paragraph one\n\n---\n\n- Single bullet")
	tt.Frame()
	if !tt.HasText("Paragraph one") || !tt.HasText("Single bullet") {
		t.Fatalf("structural markdown update missing expected text: %v", tt.Texts())
	}
}

func TestHelpTipWhitespaceLabelAndTitleFallbackToLocalizedName(t *testing.T) {
	for _, blank := range []string{"", "   ", "\t\n "} {
		for _, tc := range []struct {
			name        string
			variant     helptip.Variant
			wantTrigger string
		}{
			{"help", helptip.VariantHelp, "Help"},
			{"info", helptip.VariantInfo, "Information"},
		} {
			t.Run(fmt.Sprintf("%s/%q", tc.name, blank), func(t *testing.T) {
				tt := newEnTester(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
						helptip.HelpTip(helptip.Options{
							Variant:  tc.variant,
							Label:    prop.Str(blank),
							Title:    prop.Str(blank),
							Markdown: prop.Str("Concise body."),
						})
					})
				}, 480, 320, testkit.WithReduceMotion(true))

				trigger, ok := tt.AccessByRole(ui.RoleButton, tc.wantTrigger)
				if !ok {
					t.Fatalf("blank label %q did not fall back to %q", blank, tc.wantTrigger)
				}
				clickCenter(tt, trigger.Bounds)
				if _, ok := tt.AccessByRole(ui.RoleDialog, "Contextual help"); !ok {
					t.Fatalf("blank title %q did not fall back to Contextual help", blank)
				}
			})
		}
	}
}

func TestHelpTipFooterFocusLossCancelsPress(t *testing.T) {
	clicks := 0
	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Gap(8)).Children(func() {
			helptip.HelpTip(helptip.Options{
				Label:    prop.Str("Focus loss help"),
				Title:    prop.Str("Focus Loss"),
				Markdown: prop.Str("Footer focus guard."),
				Footer:   &helptip.Action{Label: "Run guarded", OnClick: func() { clicks++ }},
			})
			ui.Button("Outside Button")
		})
	}, 520, 360, testkit.WithReduceMotion(true))

	trigger, ok := tt.AccessByRole(ui.RoleButton, "Focus loss help")
	if !ok {
		t.Fatal("missing trigger")
	}
	clickCenter(tt, trigger.Bounds)
	footer, ok := tt.AccessByRole(ui.RoleButton, "Run guarded")
	if !ok {
		t.Fatal("missing footer button")
	}
	pt := footer.Bounds.Center()
	tt.Press(pt, 0)
	tt.Key(0, ui.KeyTab)
	tt.Release(pt)
	tt.Frame()
	if clicks != 0 {
		t.Fatalf("footer activated after losing focus mid-press: clicks=%d", clicks)
	}
}
