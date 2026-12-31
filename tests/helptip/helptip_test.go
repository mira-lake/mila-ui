package helptip_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newEnTester(t *testing.T, view func(), w, h float32, opts ...testkit.Option) *testkit.Harness {
	all := append([]testkit.Option{testkit.WithSize(w, h)}, opts...)
	tt := testkit.New(t, view, all...)
	tt.SetLocale("en")
	tt.Frame()
	return tt
}

func clickCenter(tt *testkit.Harness, b ui.Rect) {
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Frame()
}

func TestClickHelpTipMarkdownSectionsDividersAndFooterAction(t *testing.T) {
	actionCount := 0
	var openLog []bool

	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			helptip.HelpTip(helptip.Options{
				Variant:      helptip.VariantHelp,
				Label:        prop.Str("Quota help"),
				Title:        prop.Str("Workspace Quota"),
				Markdown:     prop.Str("Tracks **active runs** and `cache` storage.\n\n- Resets daily\n---\nPaused jobs do not count."),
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
							ui.Text("Custom status legend")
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
	type tipSpec struct {
		key, label, title string
	}
	order := ui.NewSignalFunc([]tipSpec{
		{key: "help-a", label: "Help A", title: "Dialog A"},
		{key: "help-b", label: "Help B", title: "Dialog B"},
	}, slices.Equal)
	var logA, logB []bool

	tt := newEnTester(t, func() {
		ui.Row().Style(s.Size(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
			ui.For(order, func(spec tipSpec) string { return spec.key }, func(spec tipSpec) {
				logPtr := &logA
				if spec.key == "help-b" {
					logPtr = &logB
				}
				helptip.HelpTip(helptip.Options{
					Label:        prop.Str(spec.label),
					Title:        prop.Str(spec.title),
					Markdown:     prop.Str("Body for " + spec.title),
					OnOpenChange: func(open bool) { *logPtr = append(*logPtr, open) },
				})
			})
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
	order.Set([]tipSpec{
		{key: "help-b", label: "Help B", title: "Dialog B"},
		{key: "help-a", label: "Help A", title: "Dialog A"},
	})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Dialog A"); !ok {
		t.Fatal("expected Dialog A to remain open after sibling reorder")
	}

	// Open B (outside click dismisses A; click B again if needed to open B).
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
	order.Set([]tipSpec{
		{key: "help-a", label: "Help A", title: "Dialog A"},
	})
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
	mounted := ui.NewSignal(true)
	openA := ui.NewSignal(false)
	openB := ui.NewSignal(false)
	useBinding := ui.NewSignal("A") // "A", "B", or "none"
	trigger := ui.NewSignal(helptip.TriggerClick)
	var logA, logB, logNone []bool

	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			ui.Show(mounted, func() {
				ui.DynamicOn(func() string {
					return string(rune('0'+trigger.Get())) + ":" + useBinding.Get()
				}, func(_ string) {
					var openSig *ui.Signal[bool]
					var onOpen func(bool)
					switch useBinding.Peek() {
					case "A":
						openSig = openA
						onOpen = func(v bool) { logA = append(logA, v) }
					case "B":
						openSig = openB
						onOpen = func(v bool) { logB = append(logB, v) }
					default:
						onOpen = func(v bool) { logNone = append(logNone, v) }
					}
					helptip.HelpTip(helptip.Options{
						Trigger:      trigger.Peek(),
						Label:        prop.Str("Lifecycle tip"),
						Title:        prop.Str("Lifecycle Dialog"),
						Markdown:     prop.Str("Details"),
						Open:         openSig,
						OnOpenChange: onOpen,
					})
				})
			})
		})
	}, 640, 400)

	btn, ok := tt.AccessByRole(ui.RoleButton, "Lifecycle tip")
	if !ok {
		t.Fatal("expected Lifecycle tip button")
	}
	clickCenter(tt, btn.Bounds)
	if !openA.Peek() || !slices.Equal(logA, []bool{true}) {
		t.Fatalf("after click: openA=%v logA=%v", openA.Peek(), logA)
	}

	// Unmount while open clears openA and notifies logA once.
	mounted.Set(false)
	tt.Frame()
	if openA.Peek() || !slices.Equal(logA, []bool{true, false}) {
		t.Fatalf("after unmount: openA=%v logA=%v", openA.Peek(), logA)
	}

	// Remount stays closed.
	mounted.Set(true)
	tt.Frame()
	if tt.HasText("Lifecycle Dialog") {
		t.Fatal("remounted HelpTip should start closed")
	}

	// 2. Open A, swap binding A -> B: A closes via logA, logB stays empty.
	btn, _ = tt.AccessByRole(ui.RoleButton, "Lifecycle tip")
	clickCenter(tt, btn.Bounds)
	if !openA.Peek() {
		t.Fatal("expected openA=true")
	}
	useBinding.Set("B")
	tt.Frame()
	if openA.Peek() || openB.Peek() {
		t.Fatalf("after A->B swap: openA=%v openB=%v, want both false", openA.Peek(), openB.Peek())
	}
	if !slices.Equal(logA, []bool{true, false, true, false}) {
		t.Fatalf("expected A callback to get close on swap, got logA=%v", logA)
	}
	if len(logB) != 0 {
		t.Fatalf("expected B callback untouched on A->B swap, got logB=%v", logB)
	}

	// 3. Direct host mutations on openB sync silently without spurious callbacks.
	openB.Set(true)
	tt.Frame()
	if !tt.HasText("Lifecycle Dialog") {
		t.Fatal("host setting openB=true should open dialog")
	}
	openB.Set(false)
	tt.Frame()
	openB.Set(true)
	tt.Frame()
	openB.Set(false)
	tt.Frame()
	if len(logB) != 0 {
		t.Fatalf("direct host writes must not emit spurious OnOpenChange, got logB=%v", logB)
	}

	// 4. Uncontrolled open -> TriggerHover -> TriggerClick starts closed.
	useBinding.Set("none")
	tt.Frame()
	btn, _ = tt.AccessByRole(ui.RoleButton, "Lifecycle tip")
	clickCenter(tt, btn.Bounds)
	if !tt.HasText("Lifecycle Dialog") {
		t.Fatal("expected uncontrolled dialog open")
	}
	trigger.Set(helptip.TriggerHover)
	tt.Frame()
	if tt.HasText("Lifecycle Dialog") {
		t.Fatal("switching Click->Hover must close Click dialog")
	}
	trigger.Set(helptip.TriggerClick)
	tt.Frame()
	if tt.HasText("Lifecycle Dialog") {
		t.Fatal("switching Hover->Click must not resurrect old open state")
	}
	if !slices.Equal(logNone, []bool{true, false}) {
		t.Fatalf("expected uncontrolled mode switch log [true, false], got %v", logNone)
	}
}

func TestHiddenRouteImmediateCloseNotificationAndReentrantVeto(t *testing.T) {
	open := ui.NewSignal(false)
	hidden := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	veto := false
	reopenOnDismiss := false
	var log []bool

	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).
			Hidden(hidden).
			Disabled(disabled).
			Children(func() {
				helptip.HelpTip(helptip.Options{
					Label:    prop.Str("Watch tip"),
					Title:    prop.Str("Watched Dialog"),
					Markdown: prop.Str("Explains `CreateExplicit`."),
					Open:     open,
					OnOpenChange: func(next bool) {
						log = append(log, next)
						if veto && next {
							open.Set(false)
						}
						if reopenOnDismiss && !next {
							open.Set(true)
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
	if !open.Peek() || !slices.Equal(log, []bool{true}) {
		t.Fatalf("expected opened, open=%v log=%v", open.Peek(), log)
	}

	// Hiding ancestor retires popover and emits OnOpenChange(false) immediately.
	hidden.Set(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if open.Peek() || tt.HasText("Watched Dialog") {
		t.Fatalf("hidden ancestor must close popover, open=%v", open.Peek())
	}
	if !slices.Equal(log, []bool{true, false}) {
		t.Fatalf("hidden ancestor must emit OnOpenChange(false) immediately, got %v", log)
	}

	// Restore and verify Escape dismissal emits once.
	hidden.Set(false)
	tt.Frame()
	btn, _ = tt.AccessByRole(ui.RoleButton, "Watch tip")
	clickCenter(tt, btn.Bounds)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || !slices.Equal(log, []bool{true, false, true, false}) {
		t.Fatalf("Escape should emit close once, open=%v log=%v", open.Peek(), log)
	}

	// Reentrant veto inside OnOpenChange(true) prevents opening without extra false.
	veto = true
	btn, _ = tt.AccessByRole(ui.RoleButton, "Watch tip")
	clickCenter(tt, btn.Bounds)
	if open.Peek() || tt.HasText("Watched Dialog") {
		t.Fatalf("reentrant veto should keep dialog closed, open=%v", open.Peek())
	}
	if !slices.Equal(log, []bool{true, false, true, false, true}) {
		t.Fatalf("reentrant veto should not emit spurious false, got %v", log)
	}

	// Synchronous reopen inside OnOpenChange(false) on Escape keeps popover open.
	veto = false
	btn, _ = tt.AccessByRole(ui.RoleButton, "Watch tip")
	clickCenter(tt, btn.Bounds)
	if !open.Peek() || !tt.HasText("Watched Dialog") {
		t.Fatal("expected dialog open before reopen-on-dismiss test")
	}
	reopenOnDismiss = true
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !open.Peek() || !tt.HasText("Watched Dialog") {
		t.Fatalf("synchronous reopen inside OnOpenChange(false) failed: open=%v", open.Peek())
	}
	reopenOnDismiss = false
}

func TestDisabledRenderContentAndGuardedFooterLink(t *testing.T) {
	// 1. Standalone RenderContent respects Options.Disabled for both action and URL.
	cbCount := 0
	ttDisabled := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
			helptip.RenderContent(helptip.Options{
				Title: prop.Str("Disabled Action"),
				Footer: &helptip.Action{
					Label:   "Run action",
					OnClick: func() { cbCount++ },
				},
			}).Disabled(true)
			helptip.RenderContent(helptip.Options{
				Title: prop.Str("Disabled Link"),
				Footer: &helptip.Action{
					Label: "Read docs",
					URL:   "https://example.com/docs",
				},
			}).Disabled(true)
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
	anchorDisabled := ui.NewSignal(false)
	open := ui.NewSignal(true)
	ttPop := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Disabled(anchorDisabled).Children(func() {
			helptip.HelpTip(helptip.Options{
				Label: prop.Str("Link tip"),
				Title: prop.Str("External Guide"),
				Open:  open,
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
	pt := ui.Point{X: lnk.Bounds.X + lnk.Bounds.W/2, Y: lnk.Bounds.Y + lnk.Bounds.H/2}
	ttPop.Press(pt, 0)
	ttPop.Frame()
	anchorDisabled.Set(true)
	ttPop.Release(pt)
	ttPop.Frame()
	if urls := ttPop.OpenedURLs(); len(urls) != 0 {
		t.Fatalf("disabled anchor on pointer release must block URL open, got %v", urls)
	}

	// Normal enabled click opens URL exactly once and closes popover.
	anchorDisabled.Set(false)
	open.Set(true)
	ttPop.Frame()
	ttPop.Frame()
	lnk, ok = ttPop.AccessByRole(ui.RoleLink, "Open guide")
	if !ok {
		t.Fatal("expected re-enabled footer RoleLink")
	}
	clickCenter(ttPop, lnk.Bounds)
	if urls := ttPop.OpenedURLs(); !slices.Equal(urls, []string{"https://example.com/guide"}) {
		t.Fatalf("expected single OpenedURL, got %v", urls)
	}
	if open.Peek() {
		t.Fatal("clicking footer link without KeepOpen should close popover")
	}
}

func TestKeepFocusPointerAndKeyboardTabReachability(t *testing.T) {
	text := ui.NewSignal("abc")

	tt := newEnTester(t, func() {
		ui.Row().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.TextInputBase(text).Style(s.Width(180), s.Height(32)).Label("Editor")
			helptip.HelpTip(helptip.Options{
				Label:     prop.Str("Editor help"),
				Title:     prop.Str("Editor Shortcuts"),
				Markdown:  prop.Str("Type freely."),
				KeepFocus: true,
			})
			ui.Button("Next button")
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
	if text.Peek() != "abcd" {
		t.Fatalf("pointer click with KeepFocus stole focus; text=%q want %q", text.Peek(), "abcd")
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

	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
			helptip.HelpTip(helptip.Options{
				Variant:  helptip.VariantHelp,
				Trigger:  helptip.TriggerHover,
				Label:    prop.Str("Hover help"),
				Title:    prop.Str("Hover Cheat Sheet"),
				Markdown: prop.Str("Press `Tab` to drill in."),
				Scope:    &scope,
				Sections: []helptip.Section{
					{
						Heading: "Custom Slot",
						Body: func() {
							ui.ButtonBase().Style(s.Width(120), s.Height(24)).Label("Hidden action").OnClick(func() {
								bodyClicks++
							}).Children(func() {
								ui.Text("Hidden action")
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
	tt.MoveTo(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})

	// Still closed strictly before hovercard.DefaultOpenDelay (accounting for Advance trailing 16ms frame).
	tt.Advance(hovercard.DefaultOpenDelay - 36*time.Millisecond)
	if _, open := tt.AccessByRole(ui.RoleTooltip, ""); open {
		t.Fatal("hover HelpTip opened before DefaultOpenDelay elapsed")
	}

	// Opens after DefaultOpenDelay plus one scheduling step.
	tt.Advance(50 * time.Millisecond)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("expected RoleTooltip after hover dwell")
	}

	// Click coordinates across the body and footer region inside the hover card:
	// neither the hidden custom button nor the read-only footer may fire.
	for _, fracY := range []float32{0.55, 0.72, 0.88} {
		tt.ClickAt(ui.Point{X: tip.Bounds.X + tip.Bounds.W/2, Y: tip.Bounds.Y + tip.Bounds.H*fracY})
		tt.Frame()
	}
	if bodyClicks != 0 || footerClicks != 0 || len(tt.OpenedURLs()) != 0 {
		t.Fatalf("TriggerHover executed interaction: bodyClicks=%d footerClicks=%d urls=%v", bodyClicks, footerClicks, tt.OpenedURLs())
	}
}

func TestHairlineDividersWhitespaceSectionAndLongShortcutNote(t *testing.T) {
	measureHeight := func(extraEmpty bool) float32 {
		sections := []helptip.Section{
			{Heading: "Group A", Markdown: "Line A"},
		}
		if extraEmpty {
			sections = append(sections, helptip.Section{Markdown: "   \n\t  "})
		}
		sections = append(sections, helptip.Section{Heading: "Group B", Markdown: "Line B"})

		var el ui.Element
		tt := newEnTester(t, func() {
			ui.Column().Style(s.Width(264), s.Padding(8)).Children(func() {
				el = helptip.RenderContent(helptip.Options{
					Title:    prop.Str("Header"),
					Sections: sections,
				})
			})
		}, 320, 400, testkit.WithMode(theme.AppearanceDark))
		tt.Frame()
		bounds := el.Bounds()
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
	ttLong := newEnTester(t, func() {
		ui.Column().Style(s.Width(264)).Children(func() {
			helptip.RenderContent(helptip.Options{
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
	md := ui.NewSignal("Initial **bold** and `code`")
	tt := newEnTester(t, func() {
		ui.Column().Style(s.Width(264)).Children(func() {
			helptip.RenderContent(helptip.Options{
				Title:    prop.Str("Dynamic"),
				Markdown: md.Get,
			})
		})
	}, 320, 300, testkit.WithMode(theme.AppearanceLight))
	if !tt.HasText("Initial") || !tt.HasText("bold") || !tt.HasText("code") {
		t.Fatal("expected initial Markdown content")
	}

	tt.Frame()
	tt.Frame()

	// Changing text and appearance immediately updates blocks and spans.
	md.Set("Updated *italic* and `fresh`")
	tt.SetMode(theme.AppearanceBlack)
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
		open := ui.NewSignal(true)
		tt := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Variant:  helptip.VariantHelp,
					Label:    prop.Str("Shortcuts"),
					Title:    prop.Str("Shortcuts"),
					Markdown: prop.Str("Keep **focus** on input."),
					Open:     open,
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
		}, 640, 480, testkit.WithMode(mode), testkit.WithReduceMotion(true))
		if !tt.HasText("Shortcuts") || !tt.HasText("Navigation") {
			t.Fatalf("mode %v failed to render HelpTip", mode)
		}
		tt.Advance(300 * time.Millisecond)
		tt.Advance(2 * time.Second)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("mode %v idle HelpTip requested spontaneous frames=%v timers=%d", mode, tt.FrameRequested(), tt.Timers())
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
			tt := newEnTester(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
					helptip.HelpTip(helptip.Options{
						Label:     prop.Str("Help"),
						Markdown:  prop.Str("Details"),
						Trigger:   helptip.TriggerHover,
						OpenDelay: tc.delay,
					})
				})
			}, 400, 240, testkit.WithReduceMotion(true))
			trigger, ok := tt.AccessByRole(ui.RoleButton, "Help")
			if !ok {
				t.Fatal("missing help trigger")
			}
			tt.MoveTo(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
			if tc.want > 0 {
				tt.Advance(tc.want - 36*time.Millisecond)
				if _, open := tt.AccessByRole(ui.RoleTooltip, ""); open {
					t.Fatal("tooltip opened early")
				}
				tt.Advance(50 * time.Millisecond)
			} else {
				tt.Advance(20 * time.Millisecond)
			}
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
			tt := newEnTester(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
					helptip.HelpTip(helptip.Options{
						Variant:   helptip.VariantInfo,
						Placement: helptip.PlacementBelowStart,
						Label:     prop.Str("Sync status"),
						Title:     prop.Str("Directory Sync Status"),
						Markdown:  prop.Str("Entries always reflect the latest confirmed snapshot from the host."),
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
		tt := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Label:     prop.Str("Sync status"),
					Title:     prop.Str("Directory Sync Status"),
					Markdown:  prop.Str("Entries reflect the latest confirmed snapshot."),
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

		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyPageDown)
		tt.Advance(time.Second)
		if after, ok := tt.Find("Final Section"); !ok || after.Y >= finalBefore.Y || !tt.Focused("Re-verify sync status") {
			t.Errorf("keyboard did not scroll body from footer: %v -> %v", finalBefore, after)
		}
		tt.Key(0, ui.KeyHome)
		tt.Advance(time.Second)

		// Wheel-scroll the upper scrollable viewport until Final Section enters view.
		scrollPt := ui.Point{X: dlg.Bounds.X + dlg.Bounds.W/2, Y: dlg.Bounds.Y + 40}
		tt.Wheel(scrollPt, 0, 4000, false, 0)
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
		ttCb := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Label:    prop.Str("Help callback"),
					Title:    prop.Str("Callback Help"),
					Markdown: prop.Str("Body text."),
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

		ttURL := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Label:    prop.Str("Help link"),
					Title:    prop.Str("Link Help"),
					Markdown: prop.Str("Body text."),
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
			var el ui.Element
			tt := newEnTester(t, func() {
				ui.Column().Style(s.Width(264)).Children(func() {
					el = helptip.RenderContent(helptip.Options{
						Title:    prop.Str("No Footer"),
						Markdown: prop.Str("Body copy only."),
						Footer:   footer,
					})
				})
			}, 320, 320)
			tt.Frame()
			return el.Bounds().H
		}
		hNil := measure(nil)
		hBlank := measure(&helptip.Action{Label: "   \t  ", URL: "https://example.com"})
		if hNil != hBlank {
			t.Fatalf("whitespace footer changed card height: nil=%v blank=%v", hNil, hBlank)
		}
	})

	t.Run("tiny-max-height-falls-back-to-single-scroll", func(t *testing.T) {
		clicked := 0
		tt := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Label:     prop.Str("Tiny help"),
					Title:     prop.Str("Tiny Bubble"),
					Markdown:  prop.Str("Short summary text."),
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
		tt.Wheel(ui.Point{X: dlg.Bounds.X + dlg.Bounds.W/2, Y: dlg.Bounds.Y + dlg.Bounds.H/2}, 0, 2000, false, 0)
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
		tt := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Label:    prop.Str("No footer help"),
					Title:    prop.Str("Long Guide"),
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
		tt := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Justify(s.End), s.Padding(24)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Placement: helptip.PlacementAuto,
					Label:     prop.Str("Bottom help"),
					Title:     prop.Str("Flipped Bubble"),
					Markdown:  prop.Str("Positioned near the bottom edge so PlacementAuto flips above."),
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
		tt.Resize(320, 260)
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
		{name: "brisk-300ms", tooltipDelay: 300 * time.Millisecond, before: 55 * time.Millisecond, after: 45 * time.Millisecond},
		{name: "calm-1000ms", tooltipDelay: 1000 * time.Millisecond, before: 220 * time.Millisecond, after: 65 * time.Millisecond},
		{name: "negative-anti-flicker-floor", tooltipDelay: -1, before: 55 * time.Millisecond, after: 45 * time.Millisecond},
		{name: "explicit-immediate-open", tooltipDelay: 1000 * time.Millisecond, openDelay: -1, before: 0, after: 20 * time.Millisecond},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			app.Theme.TooltipDelay = tc.tooltipDelay
			tt := newEnTester(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
					helptip.HelpTip(helptip.Options{
						Trigger:   helptip.TriggerHover,
						Label:     prop.Str("Timing help"),
						Title:     prop.Str("Hover Timing"),
						Markdown:  prop.Str("Scales proportionally with host tooltip delay."),
						OpenDelay: tc.openDelay,
					})
				})
			}, 640, 360, testkit.WithoutTheme(), testkit.WithReduceMotion(true))

			trigger, ok := tt.AccessByRole(ui.RoleButton, "Timing help")
			if !ok {
				t.Fatal("missing Timing help trigger")
			}
			tt.MoveTo(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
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

func TestHelpTipHoverCleanupOnUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			ui.Show(mounted, func() {
				helptip.HelpTip(helptip.Options{
					Trigger:  helptip.TriggerHover,
					Label:    prop.Str("Hover cleanup"),
					Title:    prop.Str("Cleanup Tip"),
					Markdown: prop.Str("Cancels dwell timer cleanly on unmount."),
				})
			})
		})
	}, 400, 240, testkit.WithReduceMotion(true))

	trigger, ok := tt.AccessByRole(ui.RoleButton, "Hover cleanup")
	if !ok || trigger.Disabled {
		t.Fatalf("missing enabled hover trigger: %+v", trigger)
	}
	// Start hover dwell, then unmount before deadline -> 0 stray timers.
	tt.MoveTo(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
	tt.Frame()
	mounted.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("unmounting hover HelpTip left %d stray timers", tt.Timers())
	}
}

func TestHelpTipKeepFocusEditorAndKeepOpenFooterNoBlurChurn(t *testing.T) {
	// 1. KeepFocus editor + KeepOpen footer: complete focus/blur sequence shows zero blur on editor.
	text := ui.NewSignal("hi")
	var editorFocusLog []bool
	footerHits := 0
	tt := newEnTester(t, func() {
		ui.Row().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
			ui.TextInputBase(text).Style(s.Width(180), s.Height(32)).Label("Editor").OnFocus(func(f bool) {
				editorFocusLog = append(editorFocusLog, f)
			})
			helptip.HelpTip(helptip.Options{
				Label:     prop.Str("Editor help"),
				Title:     prop.Str("Keep Focus Help"),
				Markdown:  prop.Str("Stays out of focus path."),
				KeepFocus: true,
				Footer: &helptip.Action{
					Label:    "Ping",
					KeepOpen: true,
					OnClick:  func() { footerHits++ },
				},
			})
		})
	}, 640, 400)

	ed, ok := tt.AccessByRole(ui.RoleTextField, "Editor")
	if !ok {
		t.Fatal("missing Editor")
	}
	clickCenter(tt, ed.Bounds)
	editorFocusLog = nil

	btn, ok := tt.AccessByRole(ui.RoleButton, "Editor help")
	if !ok {
		t.Fatal("missing Editor help trigger")
	}
	clickCenter(tt, btn.Bounds)
	ping, ok := tt.AccessByRole(ui.RoleButton, "Ping")
	if !ok {
		t.Fatal("missing KeepOpen footer Ping")
	}
	clickCenter(tt, ping.Bounds)
	clickCenter(tt, ping.Bounds)
	if footerHits != 2 {
		t.Fatalf("KeepOpen footer hits = %d, want 2", footerHits)
	}
	if len(editorFocusLog) != 0 {
		t.Fatalf("KeepFocus trigger/footer blurred editor: focus events=%v", editorFocusLog)
	}
	tt.Type("!")
	tt.Frame()
	if text.Peek() != "hi!" {
		t.Fatalf("editor lost input focus: text=%q want %q", text.Peek(), "hi!")
	}

	// 2. Keyboard-focused KeepOpen footer retains focus across consecutive Enters
	// and blocks same-turn zero-frame ancestor disable cleanly.
	anchorDis := ui.NewSignal(false)
	open := ui.NewSignal(true)
	kbHits := 0
	var triggerFocusLog []bool
	ttKB := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Disabled(anchorDis).Children(func() {
			helptip.HelpTip(helptip.Options{
				Label: prop.Str("KB tip"),
				Title: prop.Str("KB Dialog"),
				Open:  open,
				Footer: &helptip.Action{
					Label:    "Repeat",
					KeepOpen: true,
					OnClick:  func() { kbHits++ },
				},
			}).OnFocus(func(f bool) {
				triggerFocusLog = append(triggerFocusLog, f)
			})
		})
	}, 640, 400)

	for range 6 {
		if ttKB.Focused("Repeat") {
			break
		}
		ttKB.Key(0, ui.KeyTab)
	}
	if !ttKB.Focused("Repeat") {
		t.Fatal("could not focus Repeat footer button")
	}
	triggerFocusLog = nil
	ttKB.Key(0, ui.KeyEnter)
	ttKB.Frame()
	if kbHits != 1 || !ttKB.Focused("Repeat") {
		t.Fatalf("first Enter failed or blurred Repeat: hits=%d focused=%v", kbHits, ttKB.Focused("Repeat"))
	}
	ttKB.Key(0, ui.KeyEnter)
	ttKB.Frame()
	if kbHits != 2 || !ttKB.Focused("Repeat") {
		t.Fatalf("second Enter failed or blurred Repeat: hits=%d focused=%v", kbHits, ttKB.Focused("Repeat"))
	}
	if len(triggerFocusLog) != 0 {
		t.Fatalf("Repeat activation bounced focus through trigger: %v", triggerFocusLog)
	}

	// Zero-frame ancestor disable before Enter blocks third activation and closes popover.
	anchorDis.Set(true)
	ttKB.Key(0, ui.KeyEnter)
	ttKB.Frame()
	if kbHits != 2 || open.Peek() {
		t.Fatalf("same-turn ancestor disable allowed Repeat or kept open: hits=%d open=%v", kbHits, open.Peek())
	}
}

func TestHelpTipTriggerPressSwapRejectsStaleRelease(t *testing.T) {
	for _, tc := range []string{"A-to-B", "A-to-nil-to-A", "click-to-hover-to-click"} {
		t.Run(tc, func(t *testing.T) {
			openA := ui.NewSignal(false)
			openB := ui.NewSignal(false)
			binding := ui.NewSignal("A")
			mode := ui.NewSignal(helptip.TriggerClick)
			var logA, logB []bool

			tt := newEnTester(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
					ui.DynamicOn(func() string {
						return string(rune('0'+mode.Get())) + ":" + binding.Get()
					}, func(_ string) {
						var openSig *ui.Signal[bool]
						var onOpen func(bool)
						switch binding.Peek() {
						case "A":
							openSig = openA
							onOpen = func(v bool) { logA = append(logA, v) }
						case "B":
							openSig = openB
							onOpen = func(v bool) { logB = append(logB, v) }
						default:
							onOpen = func(v bool) { logA = append(logA, v) }
						}
						helptip.HelpTip(helptip.Options{
							Label:        prop.Str("Swap tip"),
							Title:        prop.Str("Swap Dialog"),
							Trigger:      mode.Peek(),
							Open:         openSig,
							OnOpenChange: onOpen,
						})
					})
				})
			}, 480, 320)

			btn, ok := tt.AccessByRole(ui.RoleButton, "Swap tip")
			if !ok {
				t.Fatal("missing Swap tip button")
			}
			pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
			tt.Press(pt, 0)

			switch tc {
			case "A-to-B":
				binding.Set("B")
				tt.Frame()
			case "A-to-nil-to-A":
				binding.Set("nil")
				tt.Frame()
				binding.Set("A")
				tt.Frame()
			case "click-to-hover-to-click":
				mode.Set(helptip.TriggerHover)
				tt.Frame()
				mode.Set(helptip.TriggerClick)
				tt.Frame()
			}

			tt.Release(pt)
			tt.Frame()
			if openA.Peek() || openB.Peek() || len(logA) != 0 || len(logB) != 0 {
				t.Fatalf("%s stale release opened target: openA=%v openB=%v logA=%v logB=%v", tc, openA.Peek(), openB.Peek(), logA, logB)
			}

			// Fresh click works normally afterwards.
			clickCenter(tt, btn.Bounds)
			if tc == "A-to-B" {
				if !openB.Peek() || !slices.Equal(logB, []bool{true}) {
					t.Fatalf("fresh click on B failed: openB=%v logB=%v", openB.Peek(), logB)
				}
			} else {
				if !openA.Peek() || !slices.Equal(logA, []bool{true}) {
					t.Fatalf("fresh click on A failed: openA=%v logA=%v", openA.Peek(), logA)
				}
			}
			// Independent keyboard activation after close works too.
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			for range 4 {
				if tt.Focused("Swap tip") {
					break
				}
				tt.Key(0, ui.KeyTab)
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if !tt.HasText("Swap Dialog") {
				t.Fatalf("%s independent keyboard activation failed after stale release", tc)
			}
		})
	}
}

func TestHelpTipFooterCallbackSwitchToOpenedReplacementPreservesNewSession(t *testing.T) {
	openA := ui.NewSignal(true)
	openB := ui.NewSignal(false)
	active := ui.NewSignal("A")
	var logA, logB []bool
	normalCount := 0
	keepOpenCount := 0

	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
			ui.DynamicOn(active.Get, func(cur string) {
				if cur == "B" {
					helptip.HelpTip(helptip.Options{
						Label:        prop.Str("Switch tip"),
						Title:        prop.Str("Dialog B"),
						Open:         openB,
						OnOpenChange: func(v bool) { logB = append(logB, v) },
						Footer: &helptip.Action{
							Label:   "Close B",
							OnClick: func() { normalCount++ },
						},
					})
					return
				}
				helptip.HelpTip(helptip.Options{
					Label:        prop.Str("Switch tip"),
					Title:        prop.Str("Dialog A"),
					Open:         openA,
					OnOpenChange: func(v bool) { logA = append(logA, v) },
					Footer: &helptip.Action{
						Label: "Switch to B",
						OnClick: func() {
							active.Set("B")
							openB.Set(true)
							ui.Flush()
						},
					},
				})
			})
			helptip.HelpTip(helptip.Options{
				Label: prop.Str("KeepOpen tip"),
				Title: prop.Str("KeepOpen Dialog"),
				Footer: &helptip.Action{
					Label:    "Stay open",
					KeepOpen: true,
					OnClick:  func() { keepOpenCount++ },
				},
			})
		})
	}, 640, 440)

	swBtn, ok := tt.AccessByRole(ui.RoleButton, "Switch to B")
	if !ok {
		t.Fatal("missing Switch to B footer button")
	}
	clickCenter(tt, swBtn.Bounds)

	// B must remain open and receive zero close notifications; A retired cleanly.
	if openA.Peek() || !openB.Peek() {
		t.Fatalf("after footer A->B switch: openA=%v openB=%v, want false/true", openA.Peek(), openB.Peek())
	}
	if !tt.HasText("Dialog B") {
		t.Fatal("Dialog B was closed by stale footer A auto-close")
	}
	if len(logB) != 0 {
		t.Fatalf("unexpected OnOpenChange on B after host open: %v", logB)
	}
	if !slices.Equal(logA, []bool{false}) {
		t.Fatalf("expected A retire close [false], got %v", logA)
	}

	// Positive control 1: normal footer without binding swap closes B cleanly.
	closeB, ok := tt.AccessByRole(ui.RoleButton, "Close B")
	if !ok {
		t.Fatal("missing Close B footer button")
	}
	clickCenter(tt, closeB.Bounds)
	if normalCount != 1 || openB.Peek() || !slices.Equal(logB, []bool{false}) {
		t.Fatalf("normal Close B failed: count=%d openB=%v logB=%v", normalCount, openB.Peek(), logB)
	}

	// Positive control 2: KeepOpen footer stays open.
	koTrig, ok := tt.AccessByRole(ui.RoleButton, "KeepOpen tip")
	if !ok {
		t.Fatal("missing KeepOpen tip")
	}
	clickCenter(tt, koTrig.Bounds)
	stayBtn, ok := tt.AccessByRole(ui.RoleButton, "Stay open")
	if !ok {
		t.Fatal("missing Stay open footer button")
	}
	clickCenter(tt, stayBtn.Bounds)
	if keepOpenCount != 1 || !tt.HasText("KeepOpen Dialog") {
		t.Fatalf("KeepOpen control failed: count=%d open=%v", keepOpenCount, tt.HasText("KeepOpen Dialog"))
	}
}

func TestHelpTipDynamicKeepFocusRemountBidirectional(t *testing.T) {
	text := ui.NewSignal("a")
	keepFocus := ui.NewSignal(false)

	tt := newEnTester(t, func() {
		ui.Row().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.TextInputBase(text).Style(s.Width(160), s.Height(32)).Label("Editor")
			ui.DynamicOn(keepFocus.Get, func(kf bool) {
				helptip.HelpTip(helptip.Options{
					Label:     prop.Str("Dyn tip"),
					Title:     prop.Str("Dyn Dialog"),
					Markdown:  prop.Str("Body"),
					KeepFocus: kf,
				})
			})
		})
	}, 640, 360)

	ed, _ := tt.AccessByRole(ui.RoleTextField, "Editor")
	clickCenter(tt, ed.Bounds)
	if !tt.Focused("Editor") {
		t.Fatal("Editor should be focused initially")
	}

	// 1. keepFocus=false: clicking trigger moves focus away from Editor.
	btn, _ := tt.AccessByRole(ui.RoleButton, "Dyn tip")
	clickCenter(tt, btn.Bounds)
	if tt.Focused("Editor") {
		t.Fatal("keepFocus=false should allow pointer click to move focus from Editor")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// 2. Toggle false -> true: clicking trigger preserves Editor focus; Tab still reaches trigger.
	keepFocus.Set(true)
	tt.Frame()
	clickCenter(tt, ed.Bounds)
	btn, _ = tt.AccessByRole(ui.RoleButton, "Dyn tip")
	clickCenter(tt, btn.Bounds)
	if !tt.Focused("Editor") || !tt.HasText("Dyn Dialog") {
		t.Fatalf("keepFocus false->true did not preserve Editor focus: focused=%v open=%v", tt.Focused("Editor"), tt.HasText("Dyn Dialog"))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Dyn tip") {
		t.Fatal("Tab did not reach trigger under keepFocus=true")
	}

	// 3. Toggle true -> false: clicking trigger moves focus away from Editor again.
	keepFocus.Set(false)
	tt.Frame()
	clickCenter(tt, ed.Bounds)
	btn, _ = tt.AccessByRole(ui.RoleButton, "Dyn tip")
	clickCenter(tt, btn.Bounds)
	if tt.Focused("Editor") || !tt.HasText("Dyn Dialog") {
		t.Fatalf("keepFocus true->false did not restore normal focus transfer: editorFocused=%v open=%v", tt.Focused("Editor"), tt.HasText("Dyn Dialog"))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// 4. Toggle false -> true a second time.
	keepFocus.Set(true)
	tt.Frame()
	clickCenter(tt, ed.Bounds)
	btn, _ = tt.AccessByRole(ui.RoleButton, "Dyn tip")
	clickCenter(tt, btn.Bounds)
	if !tt.Focused("Editor") || !tt.HasText("Dyn Dialog") {
		t.Fatalf("second keepFocus false->true toggle failed: editorFocused=%v open=%v", tt.Focused("Editor"), tt.HasText("Dyn Dialog"))
	}
}

func TestHelpTipDisabledContract(t *testing.T) {
	t.Run("click-trigger", func(t *testing.T) {
		var opens int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return helptip.HelpTip(helptip.Options{
					Label:    prop.Str("Help trigger"),
					Title:    prop.Str("Help Dialog"),
					Markdown: prop.Str("Details"),
					OnOpenChange: func(open bool) {
						if open {
							opens++
						}
					},
				})
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Help trigger"); ok {
					clickCenter(h, btn.Bounds)
					if h.HasText("Help Dialog") {
						h.Key(0, ui.KeyEscape)
						h.Frame()
					}
				}
			},
			Fires: func() int { return opens },
		})
	})

	t.Run("render-content", func(t *testing.T) {
		var clicks int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return helptip.RenderContent(helptip.Options{
					Title:    prop.Str("Content"),
					Markdown: prop.Str("Details"),
					Footer: &helptip.Action{
						Label:   "Inspect",
						OnClick: func() { clicks++ },
					},
				})
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Inspect"); ok {
					clickCenter(h, btn.Bounds)
				}
			},
			Fires: func() int { return clicks },
		})
	})
}

func TestHelpTipSecondaryButtonHijackRejected(t *testing.T) {
	t.Run("trigger-and-footer-button", func(t *testing.T) {
		var other ui.Element
		footerClicks := 0
		tt := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
				other = ui.Button("Other")
				helptip.HelpTip(helptip.Options{
					Label:    prop.Str("Help trigger"),
					Title:    prop.Str("Help Dialog"),
					Markdown: prop.Str("Details"),
					Footer: &helptip.Action{
						Label:    "Run action",
						KeepOpen: true,
						OnClick:  func() { footerClicks++ },
					},
				})
			})
		}, 520, 360, testkit.WithReduceMotion(true))

		otherPt := other.Bounds().Center()
		trigPt := testkit.AccessCenter(tt.MustAccessByRole(ui.RoleButton, "Help trigger"))

		for _, secBtn := range []int{1, 2} {
			tt.Press(otherPt, 0)
			tt.PressButton(trigPt, secBtn, 0)
			tt.Release(trigPt)
			tt.ReleaseButton(trigPt, secBtn)
			tt.Frame()
			if tt.HasText("Help Dialog") {
				t.Fatalf("button=%d hijack opened HelpTip trigger", secBtn)
			}
		}

		tt.ClickAt(trigPt)
		tt.Frame()
		if !tt.HasText("Help Dialog") {
			t.Fatal("normal trigger click did not open HelpTip")
		}
		footerPt := testkit.AccessCenter(tt.MustAccessByRole(ui.RoleButton, "Run action"))
		for _, secBtn := range []int{1, 2} {
			tt.Press(trigPt, 0)
			tt.PressButton(footerPt, secBtn, 0)
			tt.Release(footerPt)
			tt.ReleaseButton(footerPt, secBtn)
			tt.Frame()
			if footerClicks != 0 {
				t.Fatalf("button=%d hijack fired HelpTip footer button", secBtn)
			}
		}
		tt.ClickAt(footerPt)
		tt.Frame()
		if footerClicks != 1 {
			t.Fatalf("normal HelpTip footer click = %d, want 1", footerClicks)
		}
	})

	t.Run("footer-url-link", func(t *testing.T) {
		openSig := ui.NewSignal(true)
		tt := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Label:    prop.Str("Docs trigger"),
					Title:    prop.Str("Docs Dialog"),
					Markdown: prop.Str("Read more"),
					Open:     openSig,
					Footer: &helptip.Action{
						Label:    "Open docs",
						URL:      "https://example.com/docs",
						KeepOpen: true,
					},
				})
			})
		}, 520, 360, testkit.WithReduceMotion(true))

		trigPt := testkit.AccessCenter(tt.MustAccessByRole(ui.RoleButton, "Docs trigger"))
		linkPt := testkit.AccessCenter(tt.MustAccessByRole(ui.RoleLink, "Open docs"))
		for _, secBtn := range []int{1, 2} {
			tt.Press(trigPt, 0)
			tt.PressButton(linkPt, secBtn, 0)
			tt.Release(linkPt)
			tt.ReleaseButton(linkPt, secBtn)
			tt.Frame()
			if len(tt.OpenedURLs()) != 0 {
				t.Fatalf("button=%d hijack opened HelpTip footer URL: %v", secBtn, tt.OpenedURLs())
			}
		}
		if !openSig.Peek() {
			t.Fatal("Docs dialog closed unexpectedly during hijack sequence")
		}
		tt.ClickAt(linkPt)
		tt.Frame()
		if len(tt.OpenedURLs()) != 1 || tt.OpenedURLs()[0] != "https://example.com/docs" {
			t.Fatalf("normal HelpTip footer URL click = %v", tt.OpenedURLs())
		}
	})
}

func TestHelpTipHoverOwnAndAncestorDisabledBeforeAndAfterFrame(t *testing.T) {
	for _, scope := range []string{"own-disabled", "ancestor-disabled"} {
		for _, timing := range []string{"before-frame", "after-frame"} {
			t.Run(scope+"/"+timing, func(t *testing.T) {
				dis := ui.NewSignal(false)
				tt := newEnTester(t, func() {
					col := ui.Column().Style(s.Size(s.Fill), s.Padding(24))
					if scope == "ancestor-disabled" {
						col.Disabled(dis)
					}
					col.Children(func() {
						tip := helptip.HelpTip(helptip.Options{
							Label:     prop.Str("Hover help"),
							Title:     prop.Str("Hover Title"),
							Markdown:  prop.Str("Hover details"),
							Trigger:   helptip.TriggerHover,
							OpenDelay: 50 * time.Millisecond,
						})
						if scope == "own-disabled" {
							tip.Disabled(dis)
						}
					})
				}, 420, 260, testkit.WithReduceMotion(true))

				trigPt := testkit.AccessCenter(tt.MustAccessByRole(ui.RoleButton, "Hover help"))
				outsidePt := ui.Point{X: 4, Y: 4}

				// Disable before or after a frame, then hover and advance past OpenDelay: must NOT open.
				dis.Set(true)
				if timing == "after-frame" {
					tt.Frame()
				}
				tt.MoveTo(trigPt)
				tt.Advance(200 * time.Millisecond)
				if tt.HasText("Hover Title") {
					t.Fatalf("%s/%s: hover opened disabled HelpTip", scope, timing)
				}

				// Move away, re-enable, hover again: opens cleanly.
				tt.MoveTo(outsidePt)
				dis.Set(false)
				tt.Frame()
				tt.MoveTo(trigPt)
				tt.Advance(200 * time.Millisecond)
				if !tt.HasText("Hover Title") {
					t.Fatalf("%s/%s: re-enabled hover HelpTip did not open", scope, timing)
				}

				// Disabling while open closes the hover bubble.
				dis.Set(true)
				tt.Frame()
				tt.Frame()
				if tt.HasText("Hover Title") {
					t.Fatalf("%s/%s: disabling while open did not close hover HelpTip", scope, timing)
				}
			})
		}
	}
}

func TestHoverHelpTipReflectsExpandedStateAndRTLEndIcon(t *testing.T) {
	t.Run("hover trigger exposes expanded state while open", func(t *testing.T) {
		tt := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
				helptip.HelpTip(helptip.Options{
					Trigger:   helptip.TriggerHover,
					Label:     prop.Str("Hover state"),
					Title:     prop.Str("Hover Title"),
					Markdown:  prop.Str("Hover details"),
					OpenDelay: -1,
				})
			})
		}, 420, 260, testkit.WithReduceMotion(true))

		trig := tt.MustAccessByRole(ui.RoleButton, "Hover state")
		if trig.Expanded {
			t.Fatal("closed hover HelpTip trigger reported Expanded=true")
		}
		tt.MoveTo(testkit.AccessCenter(trig))
		tt.Frame()
		if !tt.HasText("Hover Title") {
			t.Fatal("hover HelpTip did not open")
		}
		trigOpen := tt.MustAccessByRole(ui.RoleButton, "Hover state")
		if !trigOpen.Expanded {
			t.Fatal("open hover HelpTip trigger still reported Expanded=false")
		}
	})

	t.Run("RTL footer button mirrors chevron direction", func(t *testing.T) {
		render := func(dir ui.Direction) []byte {
			tt := newEnTester(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
					helptip.HelpTip(helptip.Options{
						Label:    prop.Str("RTL help"),
						Title:    prop.Str("Heading"),
						Markdown: prop.Str("Details"),
						Footer: &helptip.Action{
							Label:   "Open",
							OnClick: func() {},
						},
					})
				})
			}, 420, 260, testkit.WithReduceMotion(true))
			tt.SetDirection(dir)
			tt.Frame()
			clickCenter(tt, tt.MustAccessByRole(ui.RoleButton, "RTL help").Bounds)
			btn := tt.MustAccessByRole(ui.RoleButton, "Open")
			// Sample the trailing icon slot: right edge in LTR, left edge in RTL.
			var box ui.Rect
			if dir == ui.LeftToRight {
				box = ui.Rect{X: btn.Bounds.X + btn.Bounds.W - 22, Y: btn.Bounds.Y + 4, W: 18, H: 18}
			} else {
				box = ui.Rect{X: btn.Bounds.X + 4, Y: btn.Bounds.Y + 4, W: 18, H: 18}
			}
			img := tt.Image()
			x0, y0 := int(box.X), int(box.Y)
			w, h := int(box.W), int(box.H)
			out := make([]byte, 0, w*h*4)
			for y := y0; y < y0+h; y++ {
				for x := x0; x < x0+w; x++ {
					px := img.RGBAAt(x, y)
					out = append(out, px.R, px.G, px.B, px.A)
				}
			}
			return out
		}
		ltr := render(ui.LeftToRight)
		rtl := render(ui.RightToLeft)
		if slices.Equal(ltr, rtl) {
			t.Fatal("RTL footer action chevron rendered identically to LTR instead of mirroring")
		}
	})
}

func TestHelpTipDynamicHeaderAvoidsSectionRebuild(t *testing.T) {
	open := ui.NewSignal(true)
	title := ui.NewSignal("Shortcuts")
	markdown := ui.NewSignal("Use **Tab** to drill in and `Esc` to close.")
	sectionMounts := 0

	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			helptip.HelpTip(helptip.Options{
				Label:    prop.Str("Help"),
				Title:    title.Get,
				Markdown: markdown.Get,
				Open:     open,
				Sections: []helptip.Section{
					{
						Heading: "Navigation",
						Shortcuts: []helptip.ShortcutItem{
							{Label: "Move", Keys: []string{"↑", "↓"}},
							{Label: "Hidden", Note: "Type leading `.`"},
						},
						Body: func() {
							sectionMounts++
							ui.Text("Stable custom body")
						},
					},
				},
			})
		})
	}, 640, 480, testkit.WithReduceMotion(true))

	if sectionMounts != 1 {
		t.Fatalf("initial sectionMounts = %d, want 1", sectionMounts)
	}
	if !tt.HasText("Shortcuts") || !tt.HasText("Tab") || !tt.HasText("Stable custom body") {
		t.Fatalf("missing initial help tip content: %v", tt.Texts())
	}
	madeBefore := tt.Stats().Made

	// Updating dynamic title and single-paragraph markdown updates text in place without rebuilding sections.
	title.Set("快捷键")
	markdown.Set("按 **Tab** 进入目录，按 `Esc` 关闭。")
	tt.Frame()
	if sectionMounts != 1 {
		t.Fatalf("header update remounted sections: sectionMounts = %d, want 1", sectionMounts)
	}
	if got := tt.Stats().Made; got != madeBefore {
		t.Fatalf("single-paragraph header update rebuilt nodes: made %d -> %d", madeBefore, got)
	}
	for _, want := range []string{"快捷键", "按 ", "Tab", "Esc", "Stable custom body"} {
		if !tt.HasText(want) {
			t.Fatalf("missing updated help content %q: %v", want, tt.Texts())
		}
	}

	// Switching to multi-block markdown still keeps sections mounted.
	markdown.Set("Intro line\n\n- Bullet **item**\n---\nClosing line")
	tt.Frame()
	if sectionMounts != 1 {
		t.Fatalf("multi-block markdown update remounted sections: sectionMounts = %d, want 1", sectionMounts)
	}
	if !tt.HasText("Intro line") || !tt.HasText("Bullet ") || !tt.HasText("Closing line") {
		t.Fatalf("missing multi-block markdown content: %v", tt.Texts())
	}

	// Clearing both title and markdown hides the header without remounting sections.
	title.Set("")
	markdown.Set("")
	tt.Frame()
	if sectionMounts != 1 {
		t.Fatalf("clearing header remounted sections: sectionMounts = %d, want 1", sectionMounts)
	}
	if tt.HasText("快捷键") || tt.HasText("Intro line") {
		t.Fatalf("cleared header text still visible: %v", tt.Texts())
	}
	if !tt.HasText("Stable custom body") {
		t.Fatalf("sections missing after clearing header: %v", tt.Texts())
	}
}

func TestHelpTipKeyboardScrollFromOutsideBody(t *testing.T) {
	for _, kind := range []string{"plain", "tiny", "pinned", "link"} {
		t.Run(kind, func(t *testing.T) {
			outer := ui.NewScrollState()
			height := float32(200)
			if kind == "tiny" {
				height = 86
			}
			var footer *helptip.Action
			if kind != "plain" {
				footer = &helptip.Action{Label: "Guide", URL: "https://example.com/guide"}
			}
			tt := newEnTester(t, func() {
				ui.ScrollView().TrackScroll(outer).Style(s.Size(s.Fill)).Children(func() {
					helptip.HelpTip(helptip.Options{Label: prop.Str("Details"), MaxHeight: height, Footer: footer,
						Sections: []helptip.Section{{Body: func() {
							ui.Box().Style(s.Height(450), s.NoShrink(true))
							ui.Text("Last line")
						}}},
					})
					ui.Box().Style(s.Height(900), s.NoShrink(true))
				})
			}, 640, 480)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			tt.Advance(time.Second)
			if !tt.Focused("Details") {
				t.Fatal("trigger lost focus on open")
			}
			key := ui.KeyPageDown
			if kind == "link" {
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Guide") {
					t.Fatal("link not focused")
				}
				key = ui.KeySpace
			}
			before, ok := tt.Find("Last line")
			if !ok {
				t.Fatal("missing content")
			}
			tt.Key(0, key)
			tt.Advance(time.Second)
			if after, ok := tt.Find("Last line"); !ok || after.Y >= before.Y || outer.Y() != 0 {
				t.Fatalf("last line %v -> %v, outer scroll %v", before, after, outer.Y())
			}
			if kind == "link" {
				tt.Key(ui.Shift, ui.KeySpace)
				tt.Advance(time.Second)
				if after, _ := tt.Find("Last line"); after.Y != before.Y || len(tt.OpenedURLs()) != 0 {
					t.Fatal("Space activated link or Shift+Space did not scroll back")
				}
				tt.Key(0, ui.KeyEnter)
				if !slices.Equal(tt.OpenedURLs(), []string{footer.URL}) {
					t.Fatal("Enter did not open link")
				}
			}
		})
	}
}
