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

			// Positive control: a fresh click after recovery still activates.
			footer, ok = tt.AccessByRole(role, "Run footer")
			if !ok {
				t.Fatalf("missing footer %s after recovery", kind)
			}
			clickCenter(tt, footer.Bounds)
			if kind == "callback" && clicks != 1 {
				t.Fatalf("fresh callback footer click after recovery failed: clicks=%d", clicks)
			}
			if kind == "url" && len(tt.OpenedURLs()) != 1 {
				t.Fatalf("fresh url footer click after recovery failed: urls=%v", tt.OpenedURLs())
			}
		})
	}
}

func TestHelpTipFooterPressAcrossSyncReopenRejected(t *testing.T) {
	for _, kind := range []string{"callback", "url"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(false)
			clicks := 0
			act := &helptip.Action{Label: "Session footer"}
			role := ui.RoleButton
			if kind == "url" {
				act.URL = "https://example.com/session"
				role = ui.RoleLink
			} else {
				act.OnClick = func() { clicks++ }
			}

			tt := newEnTester(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
					helptip.HelpTip(helptip.Options{
						Label:    prop.Str("Session guard help"),
						Title:    prop.Str("Session Guard"),
						Markdown: prop.Str("Checks footer session generation."),
						Open:     open,
						Footer:   act,
					})
				})
			}, 520, 420, testkit.WithReduceMotion(true))

			trigger, ok := tt.AccessByRole(ui.RoleButton, "Session guard help")
			if !ok {
				t.Fatal("missing trigger")
			}
			clickCenter(tt, trigger.Bounds)

			footer, ok := tt.AccessByRole(role, "Session footer")
			if !ok {
				t.Fatalf("missing footer %s", kind)
			}
			pt := footer.Bounds.Center()

			// Press while enabled, then synchronously close and reopen (bumping
			// session generation without unmounting the pressed element) before release.
			tt.Press(pt, 0)
			open.Set(false)
			ui.Flush()
			open.Set(true)
			ui.Flush()
			tt.Release(pt)
			tt.Frame()

			if kind == "callback" && clicks != 0 {
				t.Fatalf("stale release activated across sync reopen: clicks=%d", clicks)
			}
			if kind == "url" && len(tt.OpenedURLs()) != 0 {
				t.Fatalf("stale release opened url across sync reopen: urls=%v", tt.OpenedURLs())
			}

			// Positive control: a fresh click in the new session activates normally.
			footer, ok = tt.AccessByRole(role, "Session footer")
			if !ok {
				t.Fatalf("missing footer %s in new session", kind)
			}
			clickCenter(tt, footer.Bounds)
			if kind == "callback" && clicks != 1 {
				t.Fatalf("fresh callback click in new session failed: clicks=%d", clicks)
			}
			if kind == "url" && len(tt.OpenedURLs()) != 1 {
				t.Fatalf("fresh url click in new session failed: urls=%v", tt.OpenedURLs())
			}
		})
	}
}

func TestHelpTipFooterReleaseWhileAncestorDisabledRetiresPopover(t *testing.T) {
	for _, kind := range []string{"callback", "url"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			clicks := 0
			var openLog []bool
			act := &helptip.Action{Label: "Retire footer"}
			role := ui.RoleButton
			if kind == "url" {
				act.URL = "https://example.com/retire"
				role = ui.RoleLink
			} else {
				act.OnClick = func() { clicks++ }
			}

			var winCtx *ui.Context
			tt := newEnTester(t, func() {
				winCtx = ui.Current()
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Disabled(disabled).Children(func() {
					helptip.HelpTip(helptip.Options{
						Label:        prop.Str("Retire guard help"),
						Title:        prop.Str("Retire Guard"),
						Markdown:     prop.Str("Retires synchronously when disabled at release."),
						Open:         open,
						OnOpenChange: func(next bool) { openLog = append(openLog, next) },
						Footer:       act,
					})
				})
			}, 520, 420, testkit.WithReduceMotion(true))

			trigger, ok := tt.AccessByRole(ui.RoleButton, "Retire guard help")
			if !ok {
				t.Fatal("missing trigger")
			}
			clickCenter(tt, trigger.Bounds)

			footer, ok := tt.AccessByRole(role, "Retire footer")
			if !ok {
				t.Fatalf("missing footer %s", kind)
			}
			pt := footer.Bounds.Center()

			// Press while enabled; disable synchronously right before release,
			// then re-enable in a post before the next frame paints. The release
			// itself must still reject activation AND retire open immediately.
			tt.Press(pt, 0)
			disabled.Set(true)
			ui.Flush()
			winCtx.Post(func() {
				disabled.Set(false)
			})
			tt.Release(pt)
			tt.Frame()

			if kind == "callback" && clicks != 0 {
				t.Fatalf("callback footer activated while ancestor disabled at release: clicks=%d", clicks)
			}
			if kind == "url" && len(tt.OpenedURLs()) != 0 {
				t.Fatalf("url footer opened while ancestor disabled at release: urls=%v", tt.OpenedURLs())
			}
			if open.Peek() || len(openLog) < 2 || openLog[len(openLog)-1] {
				t.Fatalf("release while ancestor disabled failed to retire popover synchronously: open=%v log=%v", open.Peek(), openLog)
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

func TestHelpTipFooterReleaseWithKeepOpen(t *testing.T) {
	for _, release := range []string{"primary", "secondary", "cancel"} {
		t.Run(release, func(t *testing.T) {
			open, disabled := ui.NewSignal(false), ui.NewSignal(false)
			clicks, closes := 0, 0
			var c *ui.Context
			tt := newEnTester(t, func() {
				c = ui.Current()
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Disabled(disabled).Children(func() {
					helptip.HelpTip(helptip.Options{
						Label:     prop.Str("Help"),
						Title:     prop.Str("Details"),
						Open:      open,
						KeepFocus: true,
						OnOpenChange: func(next bool) {
							if !next {
								closes++
							}
						},
						Footer: &helptip.Action{Label: "Apply", KeepOpen: true, OnClick: func() { clicks++ }},
					})
				})
			}, 520, 420, testkit.WithReduceMotion(true))
			tt.MustClick("Help")
			pt := tt.MustAccessByRole(ui.RoleButton, "Apply").Bounds.Center()
			button := 0
			if release == "secondary" {
				button = 1
			}
			tt.PressButton(pt, button, 1)
			disabled.Set(true)
			ui.Flush()
			c.Post(func() { disabled.Set(false) })
			if release == "cancel" {
				tt.CancelPress()
			} else {
				tt.ReleaseButton(pt, button)
			}
			tt.SettleFrames(3)
			wantCloses := 0
			if release == "primary" {
				wantCloses = 1
			}
			if clicks != 0 || closes != wantCloses || open.Peek() != (wantCloses == 0) {
				t.Fatalf("clicks=%d closes=%d open=%t", clicks, closes, open.Peek())
			}
			if !open.Peek() {
				tt.MustClick("Help")
			}
			tt.MustClick("Apply")
			if clicks != 1 || closes != wantCloses || !open.Peek() {
				t.Fatalf("fresh click: clicks=%d closes=%d open=%t", clicks, closes, open.Peek())
			}
		})
	}
}

func TestHelpTipFooterKeyWhileAncestorDisabled(t *testing.T) {
	for _, tc := range []struct {
		name   string
		link   bool
		key    ui.Key
		retire bool
	}{
		{"button enter", false, ui.KeyEnter, true},
		{"link enter", true, ui.KeyEnter, true},
		{"button space", false, ui.KeySpace, true},
		{"link space", true, ui.KeySpace, false},
		{"escape", false, ui.KeyEscape, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open, disabled := ui.NewSignal(false), ui.NewSignal(false)
			var c *ui.Context
			clicks, closes := 0, 0
			act := &helptip.Action{Label: "Footer", KeepOpen: true}
			if tc.link {
				act.URL = "https://example.com/footer"
			} else {
				act.OnClick = func() { clicks++ }
			}
			tt := newEnTester(t, func() {
				c = ui.Current()
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Disabled(disabled).Children(func() {
					helptip.HelpTip(helptip.Options{
						Label: prop.Str("Show help"), Title: prop.Str("Help"), Open: open, Footer: act,
						OnOpenChange: func(next bool) {
							if !next {
								closes++
							}
						},
					})
				})
			}, 520, 420, testkit.WithReduceMotion(true))
			if err := tt.Click("Show help"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Focus("Footer"); err != nil || !tt.Focused("Footer") {
				t.Fatalf("could not focus footer: %v", err)
			}
			if tc.key == ui.KeySpace {
				tt.KeyPress(0, tc.key)
			}
			disabled.Set(true)
			ui.Flush()
			c.Post(func() { disabled.Set(false) })
			if tc.key == ui.KeySpace {
				tt.KeyRelease(0, tc.key)
			} else {
				tt.Key(0, tc.key)
			}
			tt.Frame()
			want := 0
			if tc.retire {
				want = 1
			}
			if open.Peek() == tc.retire || closes != want || clicks != 0 || len(tt.OpenedURLs()) != 0 {
				t.Fatalf("open=%v closes=%d clicks=%d urls=%v", open.Peek(), closes, clicks, tt.OpenedURLs())
			}
		})
	}
}

func TestKeepOpenFooterRequiresFreshPress(t *testing.T) {
	clicks := 0
	tt := newEnTester(t, func() {
		helptip.HelpTip(helptip.Options{
			Label: prop.Str("Show help"), Title: prop.Str("Help"),
			Footer: &helptip.Action{Label: "Footer", KeepOpen: true, OnClick: func() { clicks++ }},
		})
	}, 520, 420, testkit.WithReduceMotion(true))
	tt.MustClick("Show help")
	if err := tt.Focus("Footer"); err != nil {
		t.Fatal(err)
	}
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	if clicks != 1 {
		t.Fatalf("one press activated footer %d times", clicks)
	}
}

func TestFooterLinkLeavesHeldSpaceToScroll(t *testing.T) {
	scroll := ui.NewScrollState()
	h := newEnTester(t, func() {
		ui.ScrollView().Style(s.Size(s.Fill)).TrackScroll(scroll).Children(func() {
			helptip.RenderContent(helptip.Options{Title: prop.Str("Help"), Footer: &helptip.Action{Label: "Guide", URL: "https://example.com/guide"}})
			ui.Box().Style(s.Height(1500), s.NoShrink(true))
		})
	}, 520, 420, testkit.WithReduceMotion(true))
	h.MustFocus("Guide")
	h.KeyPress(0, ui.KeySpace)
	h.Advance(time.Second)
	first := scroll.Y()
	h.KeyRepeat(0, ui.KeySpace)
	h.KeyRelease(0, ui.KeySpace)
	h.Advance(time.Second)
	if first <= 0 || scroll.Y() <= first {
		t.Fatalf("held Space scrolled to %v then %v", first, scroll.Y())
	}
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if len(h.OpenedURLs()) != 1 {
		t.Fatalf("one Enter opened %v", h.OpenedURLs())
	}
}
