package helptip_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newEnTester(view func(*ui.Context), w, h int) *ui.Tester {
	tt := ui.NewTester(view, w, h)
	tt.SetLocale("en")
	tt.Frame()
	return tt
}

func clickCenter(tt *ui.Tester, b ui.Rect) {
	tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
	tt.Frame()
}

func TestClickHelpTipMarkdownSectionsDividersAndFooterAction(t *testing.T) {
	actionCount := 0
	var openLog []bool

	tt := newEnTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("quota-help")
			helptip.HelpTip(c, helptip.Options{
				Variant:      helptip.VariantHelp,
				Label:        "Quota help",
				Title:        "Workspace Quota",
				Markdown:     "Tracks **active runs** and `cache` storage.\n\n- Resets daily\n---\nPaused jobs do not count.",
				OnOpenChange: func(open bool) { openLog = append(openLog, open) },
				Sections: []helptip.Section{
					{
						Heading: "Navigation",
						Shortcuts: []helptip.ShortcutItem{
							{Label: "Move selection", Keys: []string{"↑", "↓"}},
							{Label: "Reveal dotfiles", Note: "Type leading `.`"},
						},
					},
					{
						Heading: "Custom",
						Body: func() {
							ui.Text(c, "Custom status legend")
						},
					},
				},
				Footer: &helptip.Action{
					Label: "Inspect rules",
					OnClick: func() {
						actionCount++
					},
				},
			})
		})
	}, 640, 480)

	if tt.HasText("Workspace Quota") {
		t.Fatal("help popover should be closed initially")
	}

	trigger, ok := tt.AccessByRole(ui.RoleButton, "Quota help")
	if !ok {
		t.Fatal("expected Quota help trigger button")
	}
	clickCenter(tt, trigger.Bounds)

	dlg, ok := tt.AccessByRole(ui.RoleDialog, "Workspace Quota")
	if !ok {
		t.Fatal("expected HelpTip RoleDialog when open")
	}
	if dlg.Bounds.H < 120 {
		t.Fatalf("unexpectedly small dialog height: %v", dlg.Bounds)
	}
	for _, want := range []string{"Workspace Quota", "active runs", "cache", "Resets daily", "Navigation", "Move selection", "Custom status legend", "Inspect rules"} {
		if !tt.HasText(want) {
			t.Fatalf("expected opened HelpTip to display %q", want)
		}
	}
	if !slices.Equal(openLog, []bool{true}) {
		t.Fatalf("expected OnOpenChange [true], got %v", openLog)
	}

	// Clicking footer action runs callback and closes popover.
	actBtn, ok := tt.AccessByRole(ui.RoleButton, "Inspect rules")
	if !ok {
		t.Fatal("expected footer action button")
	}
	clickCenter(tt, actBtn.Bounds)
	if actionCount != 1 {
		t.Fatalf("footer action count = %d, want 1", actionCount)
	}
	if tt.HasText("Workspace Quota") {
		t.Fatal("expected footer action to dismiss popover")
	}
	if !slices.Equal(openLog, []bool{true, false}) {
		t.Fatalf("expected OnOpenChange [true, false], got %v", openLog)
	}
}

func TestSiblingHelpTipsUnderSameParentPreserveCallerKeys(t *testing.T) {
	swapped := false
	mountSecond := true
	var logA, logB []bool

	renderOne := func(c *ui.Context, key, label, title string, log *[]bool) {
		c.Key(key)
		helptip.HelpTip(c, helptip.Options{
			Label:        label,
			Title:        title,
			Markdown:     "Body for " + title,
			OnOpenChange: func(open bool) { *log = append(*log, open) },
		})
	}

	tt := newEnTester(func(c *ui.Context) {
		ui.Row(c).Fill().Padding(24).Gap(16).Children(func() {
			if !swapped {
				renderOne(c, "help-a", "Help A", "Dialog A", &logA)
				if mountSecond {
					renderOne(c, "help-b", "Help B", "Dialog B", &logB)
				}
			} else {
				if mountSecond {
					renderOne(c, "help-b", "Help B", "Dialog B", &logB)
				}
				renderOne(c, "help-a", "Help A", "Dialog A", &logA)
			}
		})
	}, 640, 400)

	btnA, ok := tt.AccessByRole(ui.RoleButton, "Help A")
	if !ok {
		t.Fatal("expected Help A button")
	}
	btnB, ok := tt.AccessByRole(ui.RoleButton, "Help B")
	if !ok {
		t.Fatal("expected Help B button")
	}

	clickCenter(tt, btnA.Bounds)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Dialog A"); !ok {
		t.Fatal("expected Dialog A open")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Dialog B"); ok {
		t.Fatal("Dialog B must remain closed when Help A opens")
	}

	// Swap order while Dialog A is open; state follows key "help-a".
	swapped = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Dialog A"); !ok {
		t.Fatal("expected Dialog A to remain open after sibling reorder")
	}

	// Open B (outside click dismisses A; click B again to open B).
	btnB, _ = tt.AccessByRole(ui.RoleButton, "Help B")
	clickCenter(tt, btnB.Bounds)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Dialog B"); !ok {
		btnB, _ = tt.AccessByRole(ui.RoleButton, "Help B")
		clickCenter(tt, btnB.Bounds)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Dialog B"); !ok {
		t.Fatal("expected Dialog B open")
	}

	// Unmounting Help B cleanly closes Dialog B and fires OnOpenChange(false).
	mountSecond = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Dialog B"); ok {
		t.Fatal("unmounted Help B must dismiss Dialog B")
	}
	if len(logA) < 2 || logA[len(logA)-1] {
		t.Fatalf("unexpected logA: %v", logA)
	}
	if len(logB) < 2 || logB[len(logB)-1] {
		t.Fatalf("expected Help B unmount to report close, got logB=%v", logB)
	}
}

func TestControlledLifecycleUnmountModeSwitchBindingSwapAndHostSync(t *testing.T) {
	// 1. Controlled unmount clears *Open and fires OnOpenChange(false); remount starts closed.
	mounted := true
	openA := false
	openB := false
	useBinding := "A" // "A", "B", or "none"
	trigger := helptip.TriggerClick
	var logA, logB, logNone []bool

	tt := newEnTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			if !mounted {
				return
			}
			opts := helptip.Options{
				Trigger:  trigger,
				Label:    "Lifecycle tip",
				Title:    "Lifecycle Dialog",
				Markdown: "Details",
			}
			switch useBinding {
			case "A":
				opts.Open = &openA
				opts.OnOpenChange = func(v bool) { logA = append(logA, v) }
			case "B":
				opts.Open = &openB
				opts.OnOpenChange = func(v bool) { logB = append(logB, v) }
			default:
				opts.OnOpenChange = func(v bool) { logNone = append(logNone, v) }
			}
			c.Key("life")
			helptip.HelpTip(c, opts)
		})
	}, 640, 400)

	btn, ok := tt.AccessByRole(ui.RoleButton, "Lifecycle tip")
	if !ok {
		t.Fatal("expected Lifecycle tip button")
	}
	clickCenter(tt, btn.Bounds)
	if !openA || !slices.Equal(logA, []bool{true}) {
		t.Fatalf("after click: openA=%v logA=%v", openA, logA)
	}

	// Unmount while open clears openA and notifies logA once.
	mounted = false
	tt.Frame()
	if openA || !slices.Equal(logA, []bool{true, false}) {
		t.Fatalf("after unmount: openA=%v logA=%v", openA, logA)
	}

	// Remount stays closed.
	mounted = true
	tt.Frame()
	if tt.HasText("Lifecycle Dialog") {
		t.Fatal("remounted HelpTip should start closed")
	}

	// 2. Open A, swap binding A -> B: A closes via logA, logB stays empty.
	btn, _ = tt.AccessByRole(ui.RoleButton, "Lifecycle tip")
	clickCenter(tt, btn.Bounds)
	if !openA {
		t.Fatal("expected openA=true")
	}
	useBinding = "B"
	tt.Frame()
	if openA || openB {
		t.Fatalf("after A->B swap: openA=%v openB=%v, want both false", openA, openB)
	}
	if !slices.Equal(logA, []bool{true, false, true, false}) {
		t.Fatalf("expected A callback to get close on swap, got logA=%v", logA)
	}
	if len(logB) != 0 {
		t.Fatalf("expected B callback untouched on A->B swap, got logB=%v", logB)
	}

	// 3. Direct host mutations on *openB sync silently without spurious callbacks.
	openB = true
	tt.Frame()
	if !tt.HasText("Lifecycle Dialog") {
		t.Fatal("host setting openB=true should open dialog")
	}
	openB = false
	tt.Frame()
	openB = true
	tt.Frame()
	openB = false
	tt.Frame()
	if len(logB) != 0 {
		t.Fatalf("direct host writes must not emit spurious OnOpenChange, got logB=%v", logB)
	}

	// 4. Uncontrolled open -> TriggerHover -> TriggerClick starts closed.
	useBinding = "none"
	tt.Frame()
	btn, _ = tt.AccessByRole(ui.RoleButton, "Lifecycle tip")
	clickCenter(tt, btn.Bounds)
	if !tt.HasText("Lifecycle Dialog") {
		t.Fatal("expected uncontrolled dialog open")
	}
	trigger = helptip.TriggerHover
	tt.Frame()
	if tt.HasText("Lifecycle Dialog") {
		t.Fatal("switching Click->Hover must close Click dialog")
	}
	trigger = helptip.TriggerClick
	tt.Frame()
	if tt.HasText("Lifecycle Dialog") {
		t.Fatal("switching Hover->Click must not resurrect old open state")
	}
	if !slices.Equal(logNone, []bool{true, false}) {
		t.Fatalf("expected uncontrolled mode switch log [true, false], got %v", logNone)
	}
}

func TestHiddenRouteImmediateCloseNotificationAndReentrantVeto(t *testing.T) {
	open := false
	hidden := false
	disabled := false
	veto := false
	var log []bool

	tt := newEnTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Hidden(hidden).Disabled(disabled).Children(func() {
			c.Key("watch-help")
			helptip.HelpTip(c, helptip.Options{
				Label:    "Watch tip",
				Title:    "Watched Dialog",
				Markdown: "Explains `CreateExplicit`.",
				Open:     &open,
				OnOpenChange: func(next bool) {
					log = append(log, next)
					if veto && next {
						open = false
					}
				},
			})
		})
	}, 640, 480)

	btn, ok := tt.AccessByRole(ui.RoleButton, "Watch tip")
	if !ok {
		t.Fatal("expected Watch tip button")
	}
	clickCenter(tt, btn.Bounds)
	if !open || !slices.Equal(log, []bool{true}) {
		t.Fatalf("expected opened, open=%v log=%v", open, log)
	}

	// Hiding ancestor retires popover and emits OnOpenChange(false) immediately
	// after invalidation without requiring an unrelated host rebuild.
	hidden = true
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if open || tt.HasText("Watched Dialog") {
		t.Fatalf("hidden ancestor must close popover, open=%v", open)
	}
	if !slices.Equal(log, []bool{true, false}) {
		t.Fatalf("hidden ancestor must emit OnOpenChange(false) immediately, got %v", log)
	}

	// Restore and verify Escape dismissal emits once.
	hidden = false
	tt.Frame()
	btn, _ = tt.AccessByRole(ui.RoleButton, "Watch tip")
	clickCenter(tt, btn.Bounds)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open || !slices.Equal(log, []bool{true, false, true, false}) {
		t.Fatalf("Escape should emit close once, open=%v log=%v", open, log)
	}

	// Reentrant veto inside OnOpenChange(true) prevents opening without extra false.
	veto = true
	btn, _ = tt.AccessByRole(ui.RoleButton, "Watch tip")
	clickCenter(tt, btn.Bounds)
	if open || tt.HasText("Watched Dialog") {
		t.Fatalf("reentrant veto should keep dialog closed, open=%v", open)
	}
	if !slices.Equal(log, []bool{true, false, true, false, true}) {
		t.Fatalf("reentrant veto should not emit spurious false, got %v", log)
	}
}

func TestDisabledRenderContentAndGuardedFooterLink(t *testing.T) {
	// 1. Standalone RenderContent respects Options.Disabled for both action and URL.
	cbCount := 0
	ttDisabled := newEnTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Gap(12).Children(func() {
			c.Key("rc-act")
			helptip.RenderContent(c, helptip.Options{
				Title:    "Disabled Action",
				Disabled: true,
				Footer: &helptip.Action{
					Label:   "Run action",
					OnClick: func() { cbCount++ },
				},
			})
			c.Key("rc-url")
			helptip.RenderContent(c, helptip.Options{
				Title:    "Disabled Link",
				Disabled: true,
				Footer: &helptip.Action{
					Label: "Read docs",
					URL:   "https://example.com/docs",
				},
			})
		})
	}, 640, 480)

	if btn, ok := ttDisabled.AccessByRole(ui.RoleButton, "Run action"); ok {
		clickCenter(ttDisabled, btn.Bounds)
	}
	if lnk, ok := ttDisabled.AccessByRole(ui.RoleLink, "Read docs"); ok {
		clickCenter(ttDisabled, lnk.Bounds)
	}
	if cbCount != 0 {
		t.Fatalf("disabled RenderContent action fired %d times, want 0", cbCount)
	}
	if urls := ttDisabled.OpenedURLs(); len(urls) != 0 {
		t.Fatalf("disabled RenderContent link opened %v, want none", urls)
	}

	// 2. Popover URL link held down while anchor disables on release frame must not navigate.
	anchorDisabled := false
	open := true
	ttPop := newEnTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Disabled(anchorDisabled).Children(func() {
			c.Key("link-tip")
			helptip.HelpTip(c, helptip.Options{
				Label: "Link tip",
				Title: "External Guide",
				Open:  &open,
				Footer: &helptip.Action{
					Label: "Open guide",
					URL:   "https://example.com/guide",
				},
			})
		})
	}, 640, 480)

	lnk, ok := ttPop.AccessByRole(ui.RoleLink, "Open guide")
	if !ok {
		t.Fatal("expected footer RoleLink")
	}
	cx, cy := lnk.Bounds.X+lnk.Bounds.W/2, lnk.Bounds.Y+lnk.Bounds.H/2
	ttPop.Press(cx, cy)
	ttPop.Frame()
	anchorDisabled = true
	ttPop.Frame()
	ttPop.Release(cx, cy)
	ttPop.Frame()
	if urls := ttPop.OpenedURLs(); len(urls) != 0 {
		t.Fatalf("disabled anchor on pointer release must block URL open, got %v", urls)
	}

	// Normal enabled click opens URL exactly once and closes popover.
	anchorDisabled = false
	open = true
	ttPop.Frame()
	lnk, ok = ttPop.AccessByRole(ui.RoleLink, "Open guide")
	if !ok {
		t.Fatal("expected re-enabled footer RoleLink")
	}
	clickCenter(ttPop, lnk.Bounds)
	if urls := ttPop.OpenedURLs(); !slices.Equal(urls, []string{"https://example.com/guide"}) {
		t.Fatalf("expected single OpenedURL, got %v", urls)
	}
	if open {
		t.Fatal("clicking footer link without KeepOpen should close popover")
	}
}

func TestKeepFocusPointerAndKeyboardTabReachability(t *testing.T) {
	text := "abc"

	tt := newEnTester(func(c *ui.Context) {
		ui.Row(c).Fill().Padding(24).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.TextInputBase(c, &text).Width(180).Height(32).Label("Editor")
			c.Key("kf-help")
			helptip.HelpTip(c, helptip.Options{
				Label:     "Editor help",
				Title:     "Editor Shortcuts",
				Markdown:  "Type freely.",
				KeepFocus: true,
			})
			ui.Button(c, "Next button")
		})
	}, 640, 400)

	ed, ok := tt.AccessByRole(ui.RoleTextField, "Editor")
	if !ok {
		t.Fatal("expected Editor text field")
	}
	clickCenter(tt, ed.Bounds)

	// Pointer click on KeepFocus trigger opens help WITHOUT stealing editor focus.
	btn, ok := tt.AccessByRole(ui.RoleButton, "Editor help")
	if !ok {
		t.Fatal("expected Editor help button")
	}
	clickCenter(tt, btn.Bounds)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Editor Shortcuts"); !ok {
		t.Fatal("expected Editor Shortcuts dialog open")
	}
	tt.Type("d")
	tt.Frame()
	if text != "abcd" {
		t.Fatalf("pointer click with KeepFocus stole focus; text=%q want %q", text, "abcd")
	}

	// Dismiss via Escape, then Tab from Editor must reach the help trigger (not skip to Next button).
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Editor Shortcuts"); !ok {
		t.Fatal("keyboard Tab -> Enter must be able to open KeepFocus HelpTip")
	}
}

func TestHoverTriggerDelayReadOnlyFooterAndCustomBody(t *testing.T) {
	var scope hovercard.Scope
	footerClicks := 0
	bodyClicks := 0

	tt := newEnTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Gap(12).Children(func() {
			c.Key("hover-help")
			helptip.HelpTip(c, helptip.Options{
				Variant:  helptip.VariantHelp,
				Trigger:  helptip.TriggerHover,
				Label:    "Hover help",
				Title:    "Hover Cheat Sheet",
				Markdown: "Press `Tab` to drill in.",
				Scope:    &scope,
				Sections: []helptip.Section{
					{
						Heading: "Custom Slot",
						Body: func() {
							ui.ButtonBase(c).Size(120, 24).Label("Hidden action").OnClick(func() {
								bodyClicks++
							}).Children(func() {
								ui.Text(c, "Hidden action")
							})
						},
					},
				},
				Footer: &helptip.Action{
					Label:   "Read-only footer",
					URL:     "https://example.com/hover",
					OnClick: func() { footerClicks++ },
				},
			})
		})
	}, 640, 480)

	trigger, ok := tt.AccessByRole(ui.RoleButton, "Hover help")
	if !ok {
		t.Fatal("expected Hover help button")
	}
	tt.Move(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
	tt.Frame()

	// Still closed strictly before hovercard.DefaultOpenDelay.
	tt.Advance(hovercard.DefaultOpenDelay - 10*time.Millisecond)
	if _, open := tt.AccessByRole(ui.RoleTooltip, ""); open {
		t.Fatal("hover HelpTip opened before DefaultOpenDelay elapsed")
	}

	// Opens after DefaultOpenDelay plus one scheduling step.
	tt.Advance(25 * time.Millisecond)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("expected RoleTooltip after hover dwell")
	}

	// Click coordinates across the body and footer region inside the hover card:
	// neither the hidden custom button nor the read-only footer may fire.
	for _, fracY := range []float32{0.55, 0.72, 0.88} {
		tt.ClickAt(tip.Bounds.X+tip.Bounds.W/2, tip.Bounds.Y+tip.Bounds.H*fracY)
		tt.Frame()
	}
	if bodyClicks != 0 || footerClicks != 0 || len(tt.OpenedURLs()) != 0 {
		t.Fatalf("TriggerHover executed interaction: bodyClicks=%d footerClicks=%d urls=%v", bodyClicks, footerClicks, tt.OpenedURLs())
	}
}

func TestHairlineDividersWhitespaceSectionAndLongShortcutNote(t *testing.T) {
	// 1. Hairline divider paints visible pixels and whitespace-only section adds zero extra height.
	measureHeight := func(extraEmpty bool) float32 {
		sections := []helptip.Section{
			{Heading: "Group A", Markdown: "Line A"},
		}
		if extraEmpty {
			sections = append(sections, helptip.Section{Markdown: "   \n\t  "})
		}
		sections = append(sections, helptip.Section{Heading: "Group B", Markdown: "Line B"})

		var bounds ui.Rect
		tt := newEnTester(func(c *ui.Context) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			theme.Adopt(c, app)
			ui.Column(c).Width(264).Padding(8).Children(func() {
				el := helptip.RenderContent(c, helptip.Options{
					Title:    "Header",
					Sections: sections,
				})
				bounds = el.Bounds()
			})
		}, 320, 400)
		tt.Frame()
		// Verify divider band between Header and Group A actually painted visible divider pixels.
		img := tt.Image()
		if img == nil {
			t.Fatal("expected rendered image")
		}
		hRect, okH := tt.Find("Header")
		gRect, okG := tt.Find("Group A")
		if !okH || !okG {
			t.Fatalf("expected Header and Group A rects, got okH=%v okG=%v", okH, okG)
		}
		bg := img.RGBAAt(2, 2)
		dividerPainted := false
		for y := int(hRect.Y + hRect.H); y < int(gRect.Y); y++ {
			px := img.RGBAAt(int(bounds.X+bounds.W/2), y)
			if px != bg {
				dividerPainted = true
				break
			}
		}
		if !dividerPainted {
			t.Fatalf("expected painted hairline divider between Header (%v) and Group A (%v)", hRect, gRect)
		}
		return bounds.H
	}

	hClean := measureHeight(false)
	hWithBlank := measureHeight(true)
	if hClean != hWithBlank {
		t.Fatalf("whitespace-only Section altered height: clean=%v withBlank=%v", hClean, hWithBlank)
	}

	// 2. Extreme long shortcut Note never collapses the leading action label to 0 width.
	longNote := strings.Repeat("x", 200)
	ttLong := newEnTester(func(c *ui.Context) {
		ui.Column(c).Width(264).Children(func() {
			helptip.RenderContent(c, helptip.Options{
				Sections: []helptip.Section{
					{
						Heading: "Shortcuts",
						Shortcuts: []helptip.ShortcutItem{
							{Label: "Reveal dotfiles", Note: longNote},
						},
					},
				},
			})
		})
	}, 320, 400)
	labelBounds, ok := ttLong.Find("Reveal dotfiles")
	if !ok {
		t.Fatal("expected Reveal dotfiles label rect")
	}
	if labelBounds.W < 60 {
		t.Fatalf("long shortcut Note squashed action label width to %v DIP (want >= 60)", labelBounds.W)
	}
	if !ttLong.HasText(longNote[:40]) {
		t.Fatal("expected long shortcut Note text to remain readable")
	}
}

func TestMarkdownCacheUpdatesOnTextAndThemeChanges(t *testing.T) {
	md := "Initial **bold** and `code`"
	mode := theme.AppearanceLight
	tt := newEnTester(func(c *ui.Context) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		theme.Adopt(c, app)
		ui.Column(c).Width(264).Children(func() {
			helptip.RenderContent(c, helptip.Options{
				Title:    "Dynamic",
				Markdown: md,
			})
		})
	}, 320, 300)
	if !tt.HasText("Initial") || !tt.HasText("bold") || !tt.HasText("code") {
		t.Fatal("expected initial Markdown content")
	}

	// Repeated rebuilds with identical input stay stable.
	tt.Frame()
	tt.Frame()

	// Changing text and appearance immediately invalidates cached blocks and spans.
	md = "Updated *italic* and `fresh`"
	mode = theme.AppearanceBlack
	tt.Frame()
	if !tt.HasText("Updated") || !tt.HasText("italic") || !tt.HasText("fresh") {
		t.Fatal("expected updated Markdown after text and theme change")
	}
	if tt.HasText("Initial") {
		t.Fatal("stale cached Markdown leaked after update")
	}
}

func TestAllThreeAppearancesAndIdleZeroFrames(t *testing.T) {
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}
	for _, mode := range modes {
		open := true
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		builds := 0
		tt := newEnTester(func(c *ui.Context) {
			builds++
			theme.Adopt(c, app)
			ui.Column(c).Fill().Padding(24).Children(func() {
				c.Key("themed-help")
				helptip.HelpTip(c, helptip.Options{
					Variant:  helptip.VariantHelp,
					Label:    "Shortcuts",
					Title:    "Shortcuts",
					Markdown: "Keep **focus** on input.",
					Open:     &open,

					ReduceMotion: true,
					Sections: []helptip.Section{
						{
							Heading: "Navigation",
							Shortcuts: []helptip.ShortcutItem{
								{Label: "Move", Keys: []string{"↑", "↓"}},
							},
						},
					},
				})
			})
		}, 640, 480)
		if !tt.HasText("Shortcuts") || !tt.HasText("Navigation") {
			t.Fatalf("mode %v failed to render HelpTip", mode)
		}
		tt.Advance(300 * time.Millisecond)
		before := builds
		tt.Advance(2 * time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("mode %v idle HelpTip requested spontaneous frames: before=%d after=%d pending=%v", mode, before, builds, tt.FramePending())
		}
	}
}

func TestHoverOpenDelay(t *testing.T) {
	for _, tc := range []struct {
		name        string
		delay, want time.Duration
	}{
		{"default", 0, hovercard.DefaultOpenDelay},
		{"custom", 2 * hovercard.DefaultOpenDelay, 2 * hovercard.DefaultOpenDelay},
		{"immediate", -time.Millisecond, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := newEnTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(24).Children(func() {
					helptip.HelpTip(c, helptip.Options{Label: "Help", Markdown: "Details", Trigger: helptip.TriggerHover, OpenDelay: tc.delay, ReduceMotion: true})
				})
			}, 400, 240)
			trigger, ok := tt.AccessByRole(ui.RoleButton, "Help")
			if !ok {
				t.Fatal("missing help trigger")
			}
			tt.Move(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
			tt.Frame()
			if tc.want > 0 {
				tt.Advance(tc.want - time.Millisecond)
				if _, open := tt.AccessByRole(ui.RoleTooltip, ""); open {
					t.Fatal("tooltip opened early")
				}
				tt.Advance(time.Millisecond)
			}
			tt.Advance(time.Millisecond)
			if _, open := tt.AccessByRole(ui.RoleTooltip, ""); !open {
				t.Fatal("tooltip did not open after dwell and layout confirmation")
			}
		})
	}
}

func TestHelpTipFooterClearanceAndOverflowPinning(t *testing.T) {
	for _, tc := range []struct {
		name      string
		maxHeight float32
		sections  int
	}{
		{"multi-section-default", 0, 2},
		{"overflow-pinned-footer", 200, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clicked := 0
			sections := make([]helptip.Section, tc.sections)
			for i := range sections {
				sections[i] = helptip.Section{
					Heading:  "Section Heading",
					Markdown: "- Older `RequestID` replies are discarded automatically\n- Marshal background replies onto the UI thread via `Window.Update`",
				}
			}
			tt := newEnTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(24).Children(func() {
					c.Key("footer-test")
					helptip.HelpTip(c, helptip.Options{
						Variant:   helptip.VariantInfo,
						Placement: helptip.PlacementBelowStart,
						Label:     "Sync status",
						Title:     "Directory Sync Status",
						Markdown:  "Entries always reflect the latest confirmed snapshot from the host.",
						Width:     280,
						MaxHeight: tc.maxHeight,
						Sections:  sections,
						Footer: &helptip.Action{
							Label: "Re-verify sync status",
							OnClick: func() {
								clicked++
							},
						},
					})
				})
			}, 640, 760)

			trigger, ok := tt.AccessByRole(ui.RoleButton, "Sync status")
			if !ok {
				t.Fatal("missing trigger")
			}
			clickCenter(tt, trigger.Bounds)

			dlg, ok := tt.AccessByRole(ui.RoleDialog, "Directory Sync Status")
			if !ok {
				t.Fatal("dialog did not open")
			}
			act, ok := tt.AccessByRole(ui.RoleButton, "Re-verify sync status")
			if !ok {
				t.Fatal("footer action missing")
			}
			clearance := (dlg.Bounds.Y + dlg.Bounds.H) - (act.Bounds.Y + act.Bounds.H)
			if clearance < 10 {
				t.Fatalf("footer clipped: clearance=%v (act=%+v dlg=%+v)", clearance, act.Bounds, dlg.Bounds)
			}
			if tc.maxHeight > 0 && dlg.Bounds.H > tc.maxHeight+1 {
				t.Fatalf("dialog exceeded MaxHeight %v: %+v", tc.maxHeight, dlg.Bounds)
			}
			clickCenter(tt, act.Bounds)
			if clicked != 1 {
				t.Fatalf("footer click count = %d, want 1", clicked)
			}
		})
	}
}

func TestHelpTipPinnedScrollKeyboardTinyHeightFlipAndResize(t *testing.T) {
	t.Run("upper-scroll-reveals-last-section-with-stationary-footer", func(t *testing.T) {
		sections := make([]helptip.Section, 6)
		for i := range sections {
			heading := "Intermediate Section"
			if i == len(sections)-1 {
				heading = "Final Section"
			}
			sections[i] = helptip.Section{
				Heading:  heading,
				Markdown: "- Older `RequestID` replies are discarded automatically\n- Marshal background replies onto the UI thread via `Window.Update`",
			}
		}
		tt := newEnTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(24).Children(func() {
				c.Key("scroll-pin")
				helptip.HelpTip(c, helptip.Options{
					Label:     "Sync status",
					Title:     "Directory Sync Status",
					Markdown:  "Entries reflect the latest confirmed snapshot.",
					Width:     280,
					MaxHeight: 200,
					Sections:  sections,
					Footer:    &helptip.Action{Label: "Re-verify sync status", OnClick: func() {}},
				})
			})
		}, 640, 640)

		trigger, _ := tt.AccessByRole(ui.RoleButton, "Sync status")
		clickCenter(tt, trigger.Bounds)

		dlg, ok := tt.AccessByRole(ui.RoleDialog, "Directory Sync Status")
		if !ok {
			t.Fatal("dialog did not open")
		}
		footerBefore, ok := tt.AccessByRole(ui.RoleButton, "Re-verify sync status")
		if !ok {
			t.Fatal("missing footer action")
		}
		finalBefore, ok := tt.Find("Final Section")
		if !ok {
			t.Fatal("missing Final Section text")
		}
		if finalBefore.Y < footerBefore.Bounds.Y {
			t.Fatalf("expected Final Section initially below pinned footer viewport: final=%+v footer=%+v", finalBefore, footerBefore.Bounds)
		}

		// Wheel-scroll the upper scrollable viewport until Final Section enters view.
		scrollX := dlg.Bounds.X + dlg.Bounds.W/2
		scrollY := dlg.Bounds.Y + 40
		tt.Wheel(scrollX, scrollY, 0, 4000)
		tt.Advance(time.Second)
		footerAfter, ok := tt.AccessByRole(ui.RoleButton, "Re-verify sync status")
		if !ok {
			t.Fatal("footer disappeared after scrolling")
		}
		if footerAfter.Bounds != footerBefore.Bounds {
			t.Fatalf("pinned footer moved during upper scroll: before=%+v after=%+v", footerBefore.Bounds, footerAfter.Bounds)
		}
		finalAfter, ok := tt.Find("Final Section")
		if !ok {
			t.Fatal("missing Final Section after scroll")
		}
		if finalAfter.Y >= finalBefore.Y-20 || finalAfter.Y < dlg.Bounds.Y || finalAfter.Y+finalAfter.H > footerAfter.Bounds.Y {
			t.Fatalf("upper scroll did not bring Final Section into view above footer: before=%+v after=%+v footer=%+v dlg=%+v",
				finalBefore, finalAfter, footerAfter.Bounds, dlg.Bounds)
		}
	})

	t.Run("keyboard-tab-enter-callback-and-url", func(t *testing.T) {
		clicked := 0
		ttCb := newEnTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(24).Children(func() {
				c.Key("kb-cb")
				helptip.HelpTip(c, helptip.Options{
					Label:    "Help callback",
					Title:    "Callback Help",
					Markdown: "Body text.",
					Footer:   &helptip.Action{Label: "Run check", OnClick: func() { clicked++ }},
				})
			})
		}, 480, 400)
		ttCb.Key(0, ui.KeyTab)
		ttCb.Key(0, ui.KeyEnter)
		ttCb.Frame()
		ttCb.Key(0, ui.KeyTab)
		ttCb.Key(0, ui.KeyEnter)
		ttCb.Frame()
		if clicked != 1 {
			t.Fatalf("Tab+Enter callback count = %d, want 1", clicked)
		}

		ttURL := newEnTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(24).Children(func() {
				c.Key("kb-url")
				helptip.HelpTip(c, helptip.Options{
					Label:    "Help link",
					Title:    "Link Help",
					Markdown: "Body text.",
					Footer:   &helptip.Action{Label: "Open docs", URL: "https://example.com/docs"},
				})
			})
		}, 480, 400)
		ttURL.Key(0, ui.KeyTab)
		ttURL.Key(0, ui.KeyEnter)
		ttURL.Frame()
		ttURL.Key(0, ui.KeyTab)
		ttURL.Key(0, ui.KeyEnter)
		ttURL.Frame()
		urls := ttURL.OpenedURLs()
		if len(urls) != 1 || urls[0] != "https://example.com/docs" {
			t.Fatalf("Tab+Enter URL opened = %v, want [https://example.com/docs]", urls)
		}
	})

	t.Run("whitespace-footer-adds-no-divider-or-height", func(t *testing.T) {
		measure := func(footer *helptip.Action) float32 {
			var h float32
			tt := newEnTester(func(c *ui.Context) {
				ui.Column(c).Width(264).Children(func() {
					el := helptip.RenderContent(c, helptip.Options{
						Title:    "No Footer",
						Markdown: "Body copy only.",
						Footer:   footer,
					})
					h = el.Bounds().H
				})
			}, 320, 320)
			tt.Frame()
			return h
		}
		hNil := measure(nil)
		hBlank := measure(&helptip.Action{Label: "   \t  ", URL: "https://example.com"})
		if hNil != hBlank {
			t.Fatalf("whitespace footer changed card height: nil=%v blank=%v", hNil, hBlank)
		}
	})

	t.Run("tiny-max-height-falls-back-to-single-scroll", func(t *testing.T) {
		clicked := 0
		tt := newEnTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(24).Children(func() {
				c.Key("tiny")
				helptip.HelpTip(c, helptip.Options{
					Label:     "Tiny help",
					Title:     "Tiny Bubble",
					Markdown:  "Short summary text.",
					MaxHeight: 24,
					Footer:    &helptip.Action{Label: "Re-verify", OnClick: func() { clicked++ }},
				})
			})
		}, 480, 360)
		trigger, _ := tt.AccessByRole(ui.RoleButton, "Tiny help")
		clickCenter(tt, trigger.Bounds)
		dlg, ok := tt.AccessByRole(ui.RoleDialog, "Tiny Bubble")
		if !ok {
			t.Fatal("tiny dialog did not open")
		}
		if dlg.Bounds.H > 25 {
			t.Fatalf("tiny dialog exceeded MaxHeight 24: %+v", dlg.Bounds)
		}
		// Scroll the outer single scroll container down so the footer enters the dialog band.
		tt.Wheel(dlg.Bounds.X+dlg.Bounds.W/2, dlg.Bounds.Y+dlg.Bounds.H/2, 0, 2000)
		tt.Advance(time.Second)
		act, ok := tt.AccessByRole(ui.RoleButton, "Re-verify")
		if !ok {
			t.Fatal("footer missing in tiny dialog")
		}
		if act.Offscreen || act.Bounds.Y+act.Bounds.H <= dlg.Bounds.Y || act.Bounds.Y >= dlg.Bounds.Y+dlg.Bounds.H {
			t.Fatalf("scrolling tiny dialog did not reach footer: act=%+v dlg=%+v", act, dlg.Bounds)
		}
	})

	t.Run("no-footer-keeps-360-default-max-height", func(t *testing.T) {
		sections := make([]helptip.Section, 8)
		for i := range sections {
			sections[i] = helptip.Section{
				Heading:  "Section",
				Markdown: "- Line one of long documentation text\n- Line two of long documentation text",
			}
		}
		tt := newEnTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(24).Children(func() {
				c.Key("no-footer-cap")
				helptip.HelpTip(c, helptip.Options{
					Label:    "No footer help",
					Title:    "Long Guide",
					Sections: sections,
				})
			})
		}, 640, 800)
		trigger, _ := tt.AccessByRole(ui.RoleButton, "No footer help")
		clickCenter(tt, trigger.Bounds)
		dlg, ok := tt.AccessByRole(ui.RoleDialog, "Long Guide")
		if !ok {
			t.Fatal("dialog did not open")
		}
		if dlg.Bounds.H > 361 {
			t.Fatalf("no-footer HelpTip exceeded 360 DIP default max height: %+v", dlg.Bounds)
		}
	})

	t.Run("anchor-flip-near-bottom-and-window-shrink", func(t *testing.T) {
		tt := newEnTester(func(c *ui.Context) {
			ui.Column(c).Fill().Justify(ui.End).Padding(24).Children(func() {
				c.Key("bottom-anchor")
				helptip.HelpTip(c, helptip.Options{
					Placement: helptip.PlacementAuto,
					Label:     "Bottom help",
					Title:     "Flipped Bubble",
					Markdown:  "Positioned near the bottom edge so PlacementAuto flips above.",
					Sections: []helptip.Section{
						{Heading: "Rules", Markdown: "- Stays inside the viewport\n- Keeps footer visible"},
					},
					Footer: &helptip.Action{Label: "Re-verify status", OnClick: func() {}},
				})
			})
		}, 600, 480)
		trigger, _ := tt.AccessByRole(ui.RoleButton, "Bottom help")
		clickCenter(tt, trigger.Bounds)
		dlg, ok := tt.AccessByRole(ui.RoleDialog, "Flipped Bubble")
		if !ok {
			t.Fatal("flipped dialog did not open")
		}
		if dlg.Bounds.Y+dlg.Bounds.H > trigger.Bounds.Y+1 {
			t.Fatalf("expected PlacementAuto to flip above bottom trigger: dlg=%+v trigger=%+v", dlg.Bounds, trigger.Bounds)
		}
		act, ok := tt.AccessByRole(ui.RoleButton, "Re-verify status")
		if !ok {
			t.Fatal("missing footer in flipped dialog")
		}
		if (dlg.Bounds.Y+dlg.Bounds.H)-(act.Bounds.Y+act.Bounds.H) < 10 {
			t.Fatalf("footer clipped in flipped dialog: act=%+v dlg=%+v", act.Bounds, dlg.Bounds)
		}

		// Shrink window and confirm bubble and footer remain within viewport bounds.
		tt.SetSize(320, 260)
		tt.Frame()
		dlg, ok = tt.AccessByRole(ui.RoleDialog, "Flipped Bubble")
		if !ok {
			t.Fatal("dialog vanished after window shrink")
		}
		act, ok = tt.AccessByRole(ui.RoleButton, "Re-verify status")
		if !ok {
			t.Fatal("footer vanished after window shrink")
		}
		if dlg.Bounds.X < 0 || dlg.Bounds.X+dlg.Bounds.W > 321 || dlg.Bounds.Y < 0 || dlg.Bounds.Y+dlg.Bounds.H > 261 {
			t.Fatalf("dialog overflowed shrunk 320x260 window: %+v", dlg.Bounds)
		}
		if (dlg.Bounds.Y+dlg.Bounds.H)-(act.Bounds.Y+act.Bounds.H) < 10 {
			t.Fatalf("footer clipped after window shrink: act=%+v dlg=%+v", act.Bounds, dlg.Bounds)
		}
	})
}

func TestHoverHelpTipTooltipDelayScalingAndAntiFlickerFloor(t *testing.T) {
	cases := []struct {
		name         string
		tooltipDelay time.Duration
		openDelay    time.Duration
		before       time.Duration
		after        time.Duration
	}{
		{name: "brisk-300ms", tooltipDelay: 300 * time.Millisecond, before: 60 * time.Millisecond, after: 30 * time.Millisecond},
		{name: "calm-1000ms", tooltipDelay: 1000 * time.Millisecond, before: 240 * time.Millisecond, after: 40 * time.Millisecond},
		{name: "negative-anti-flicker-floor", tooltipDelay: -1, before: 60 * time.Millisecond, after: 30 * time.Millisecond},
		{name: "explicit-immediate-open", tooltipDelay: 1000 * time.Millisecond, openDelay: -1, before: 0, after: time.Millisecond},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			app.Theme.TooltipDelay = tc.tooltipDelay
			tt := newEnTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(24).Children(func() {
					c.Key("hover-help")
					helptip.HelpTip(c, helptip.Options{
						Trigger:      helptip.TriggerHover,
						Label:        "Timing help",
						Title:        "Hover Timing",
						Markdown:     "Scales proportionally with host tooltip delay.",
						OpenDelay:    tc.openDelay,
						ReduceMotion: true,
					})
				})
			}, 640, 360)

			trigger, ok := tt.AccessByRole(ui.RoleButton, "Timing help")
			if !ok {
				t.Fatal("missing Timing help trigger")
			}
			tt.Move(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
			if tc.before > 0 {
				tt.Advance(tc.before)
				if tt.HasText("Hover Timing") {
					t.Fatalf("opened early at %v for tooltipDelay=%v", tc.before, tc.tooltipDelay)
				}
			}
			tt.Advance(tc.after)
			if !tt.HasText("Hover Timing") {
				t.Fatalf("did not open after %v for tooltipDelay=%v openDelay=%v", tc.before+tc.after, tc.tooltipDelay, tc.openDelay)
			}
		})
	}
}
