package threadpanel_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCompanionCollabCardKeyNamespacesDedupAndAnonymousCallbacks(t *testing.T) {
	collabOpen := ui.NewSignal(true)
	var hoverScope hovercard.Scope
	var clickedIDs []string
	var anonOwnClicks, panelOpens int
	onOpenPanel := func() { panelOpens++ }
	includeLeading := true
	version := ui.NewSignal(0)
	var anonClickFn func()

	makeWorkers := func() []threadpanel.WorkerItem {
		var list []threadpanel.WorkerItem
		if includeLeading {
			list = append(list, threadpanel.WorkerItem{
				ID:       "lead",
				Title:    "Leading worker",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     session.Running,
				Summary:  "Leading worker summary",
			})
		}
		list = append(list,
			threadpanel.WorkerItem{
				ID:       "",
				Title:    "Anon worker",
				Relation: threadpanel.CollabRelationSubagent,
				Tone:     session.Running,
				Summary:  "Anonymous worker summary",
				OnClick:  anonClickFn,
			},
			threadpanel.WorkerItem{
				ID:       "idx-0",
				Title:    "Real idx-0",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     session.Running,
				Summary:  "Real idx-0 summary",
			},
			threadpanel.WorkerItem{
				ID:       "anon-0",
				Title:    "Real anon-0",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     session.Running,
				Summary:  "Real anon-0 summary",
			},
			threadpanel.WorkerItem{
				ID:       "same-1",
				Title:    "Duplicate title",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     session.Running,
				Summary:  "First duplicate title summary",
			},
			threadpanel.WorkerItem{
				ID:       "same-2",
				Title:    "Duplicate title",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     session.Waiting,
				Summary:  "Second duplicate title summary",
			},
			threadpanel.WorkerItem{
				ID:       "same-1",
				Title:    "Duplicate ID ignored",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     session.Error,
			},
		)
		return list
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Key("left").Style(s.Grow(1), s.Height(s.Fill))
			ui.Column().Key("right").Style(s.Width(280), s.Padding(theme.SpaceTight)).Children(func() {
				ui.DynamicOn(version.Get, func(int) {
					threadpanel.CompanionCollabCard(collabOpen, makeWorkers(), threadpanel.CompanionCollabCardOptions{
						HoverScope:    &hoverScope,
						OnClickWorker: func(id string) { clickedIDs = append(clickedIDs, id) },
						OnOpenPanel:   onOpenPanel,
					}).Key("collab")
				})
			})
		})
	}, 860, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Duplicate non-empty ID is skipped first-wins; duplicate titles with distinct IDs both mount.
	if tt.HasText("Duplicate ID ignored") {
		t.Fatal("duplicate non-empty worker ID should be deduplicated first-wins")
	}
	var dupBtns []ui.AccessInfo
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == "Duplicate title" {
			dupBtns = append(dupBtns, node)
		}
	}
	if len(dupBtns) != 2 {
		t.Fatalf("expected 2 buttons with duplicate title and distinct IDs, got %d", len(dupBtns))
	}
	for _, b := range dupBtns {
		tt.ClickAt(ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2})
		tt.Frame()
	}
	if !slices.Equal(clickedIDs, []string{"same-1", "same-2"}) {
		t.Fatalf("duplicate title clicks = %v, want [same-1 same-2]", clickedIDs)
	}

	// Anonymous row without OnClick falls back to OnOpenPanel and NEVER calls OnClickWorker("").
	if err := tt.Click("Anon worker"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if panelOpens != 1 || slices.Contains(clickedIDs, "") {
		t.Fatalf("expected anonymous row without OnClick to call OnOpenPanel only: panelOpens=%d clickedIDs=%v", panelOpens, clickedIDs)
	}

	// Anonymous row with OnClick invokes its own callback and never calls OnClickWorker("").
	anonClickFn = func() { anonOwnClicks++ }
	version.Set(1)
	tt.Frame()
	if err := tt.Click("Anon worker"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if anonOwnClicks != 1 || slices.Contains(clickedIDs, "") {
		t.Fatalf("expected anonymous row OnClick to fire without empty OnClickWorker: anonOwnClicks=%d clickedIDs=%v", anonOwnClicks, clickedIDs)
	}

	// Move pointer away after click so HoverCard's post-click suppression clears, then
	// hover anonymous worker (currently index 1), open its HoverCard, and delete the
	// preceding row so the anonymous worker shifts to index 0 alongside real "idx-0" and "anon-0".
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	tt.Frame()
	anonBtn, ok := tt.AccessByRole(ui.RoleButton, "Anon worker")
	if !ok {
		t.Fatal("missing Anon worker button")
	}
	tt.MoveTo(ui.Point{X: anonBtn.Bounds.X + 20, Y: anonBtn.Bounds.Y + anonBtn.Bounds.H/2})
	tt.Advance(hovercard.SlowOpenDelay + 40*time.Millisecond)
	if !tt.HasText("Anonymous worker summary") {
		t.Fatalf("expected anonymous worker HoverCard open before deletion, texts=%v", tt.Texts())
	}

	includeLeading = false
	version.Set(2)
	tt.Frame()
	tt.Frame()
	if tt.HasText("Anonymous worker summary") {
		t.Fatal("expected previous anonymous hover card to close when preceding item deletion shifts index")
	}
	// Real idx-0 and anon-0 rows still mount cleanly alongside index-0 anonymous row and dispatch real IDs.
	if err := tt.Click("Real idx-0"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Real anon-0"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(clickedIDs[len(clickedIDs)-2:], []string{"idx-0", "anon-0"}) {
		t.Fatalf("real idx-0 / anon-0 clicks = %v", clickedIDs)
	}
}

func TestCompanionPrefsNormalizePreservesOrderAndDefaults(t *testing.T) {
	cards := []threadpanel.CompanionCard{
		{ID: "env", Title: "Environment"},
		{ID: "plan", Title: "Plan", DefaultHidden: true},
		{ID: "collab", Title: "Collaboration"},
	}
	prefs := threadpanel.CompanionPrefs{
		Order: []string{"custom-unknown", "env", "", "env", "collab"},
	}
	prefs.Normalize(cards)
	if !prefs.IsUserOpen() || prefs.UserClosed {
		t.Fatal("expected Normalize to default IsUserOpen=true on first use")
	}
	if !slices.Equal(prefs.Order, []string{"custom-unknown", "env", "collab", "plan"}) {
		t.Fatalf("normalized order = %v, want [custom-unknown env collab plan]", prefs.Order)
	}
	if prefs.IsVisible("plan") || !prefs.IsVisible("env") {
		t.Fatalf("expected first-run DefaultHidden applied to plan only: plan=%v env=%v", prefs.IsVisible("plan"), prefs.IsVisible("env"))
	}

	// Steady-state Normalize must not replace the Order backing slice.
	firstElemPtr := &prefs.Order[0]
	prefs.Normalize(cards)
	if &prefs.Order[0] != firstElemPtr {
		t.Fatal("steady-state Normalize replaced already-normalized Order backing slice")
	}
}

func TestCompanionPrefsJSONRoundTripPreservesClosedAndVisibleOverrides(t *testing.T) {
	cards := []threadpanel.CompanionCard{
		{ID: "env", Title: "Environment"},
		{ID: "collab", Title: "Collaboration"},
		{ID: "plan", Title: "Plan", DefaultHidden: true},
	}

	var saved threadpanel.CompanionPrefs
	saved.EnsureDefaults(cards)
	saved.SetUserOpen(false)
	saved.Order = []string{"collab", "plan", "env"}
	saved.SetVisible("plan", true)
	saved.SetVisible("env", false)

	raw, err := json.Marshal(saved)
	if err != nil {
		t.Fatalf("marshal CompanionPrefs: %v", err)
	}

	var restored threadpanel.CompanionPrefs
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatalf("unmarshal CompanionPrefs: %v", err)
	}
	restored.EnsureDefaults(cards)

	if restored.IsUserOpen() || !restored.UserClosed {
		t.Fatal("expected restored CompanionPrefs to preserve UserClosed=true after EnsureDefaults")
	}
	if !slices.Equal(restored.Order, []string{"collab", "plan", "env"}) {
		t.Fatalf("restored order = %v, want [collab plan env]", restored.Order)
	}
	if !restored.IsVisible("plan") || restored.IsVisible("env") || !restored.IsVisible("collab") {
		t.Fatalf("restored visibility mismatch: plan=%v env=%v collab=%v", restored.IsVisible("plan"), restored.IsVisible("env"), restored.IsVisible("collab"))
	}
	metrics := threadpanel.ResolveCompanionMetrics(1000, &restored, threadpanel.CompanionOptions{})
	if !metrics.CanDock || metrics.Docked || metrics.ReserveWidth != 0 {
		t.Fatalf("restored closed prefs should not dock: %+v", metrics)
	}
}

func TestSessionCanvasRTLCompanionAndBodyDoNotOverlap(t *testing.T) {
	for _, fullBleed := range []bool{false, true} {
		name := "standard"
		if fullBleed {
			name = "fullbleed"
		}
		t.Run(name, func(t *testing.T) {
			var state threadpanel.SessionCanvasState
			var prefs threadpanel.CompanionPrefs
			envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(true)
			var canvasH, bodyH, dockH, railH ui.Element

			tt := panelTester(t, func() {
				cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
					FullBleed: fullBleed,
					LeftRail: func() {
						ui.Box().Key("rail-box").Style(s.Width(32), s.Height(80)).Ref(&railH)
					},
					Body: func() {
						ui.Column().Key("body-box").Style(s.Width(s.Fill), s.Gap(theme.SpaceTight)).Ref(&bodyH).Children(func() {
							ui.Text("RTL body content").Key("turn-0").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
						})
					},
					BottomDock: func() {
						ui.Box().Key("dock-box").Style(s.Width(s.Fill), s.Height(48)).Ref(&dockH).Children(func() {
							ui.Text("RTL bottom dock").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
						})
					},
					Companion: threadpanel.CompanionOptions{
						Prefs: &prefs,
						Cards: cards,
					},
				}).Key("canvas-rtl").Ref(&canvasH)
			}, 1100, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			tt.Frame()

			dockedComp, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel")
			if !ok {
				t.Fatal("expected docked companion complementary region in RTL")
			}
			anchor, ok := tt.AccessByRole(ui.RoleButton, "Collapse companion panel")
			if !ok {
				t.Fatal("missing docked companion anchor button in RTL")
			}

			// In RTL, End is on the left side, so docked companion and its top-right
			// capsule controls sit near canvas left edge and body/dock stay to their right without overlap.
			if dockedComp.Bounds.X > canvasH.Bounds().X+40 {
				t.Fatalf("expected RTL docked companion near left (End) edge, got %+v in canvas %+v", dockedComp.Bounds, canvasH.Bounds())
			}
			settingsBtn, ok := tt.AccessByRole(ui.RoleButton, "Companion panel settings")
			if !ok {
				t.Fatal("missing companion settings button in RTL")
			}
			if settingsBtn.Bounds.X > canvasH.Bounds().X+40 {
				t.Fatalf("expected RTL companion settings near left (End) edge, got %+v in canvas %+v", settingsBtn.Bounds, canvasH.Bounds())
			}
			if anchor.Bounds.X > canvasH.Bounds().X+72 {
				t.Fatalf("expected RTL companion anchor inside left-aligned capsule, got %+v in canvas %+v", anchor.Bounds, canvasH.Bounds())
			}
			if bodyH.Bounds().X < dockedComp.Bounds.X+dockedComp.Bounds.W-0.5 {
				t.Fatalf("RTL body overlaps docked companion: bodyLeft=%.1f companionRight=%.1f", bodyH.Bounds().X, dockedComp.Bounds.X+dockedComp.Bounds.W)
			}
			if dockH.Bounds().X < dockedComp.Bounds.X+dockedComp.Bounds.W-0.5 {
				t.Fatalf("RTL dock overlaps docked companion: dockLeft=%.1f companionRight=%.1f", dockH.Bounds().X, dockedComp.Bounds.X+dockedComp.Bounds.W)
			}
			// LeftRail uses Start, so in RTL it sits near the right edge and clears the body.
			if railH.Bounds().W > 0 {
				if railH.Bounds().X+railH.Bounds().W < canvasH.Bounds().X+canvasH.Bounds().W-40 {
					t.Fatalf("expected RTL start rail near right edge, got %+v in canvas %+v", railH.Bounds(), canvasH.Bounds())
				}
				if !fullBleed && bodyH.Bounds().X+bodyH.Bounds().W > railH.Bounds().X+0.5 {
					t.Fatalf("RTL body overlaps start rail: bodyRight=%.1f railLeft=%.1f", bodyH.Bounds().X+bodyH.Bounds().W, railH.Bounds().X)
				}
			}
		})
	}
}

func TestCompanionConfigPopoverScrollsInShortWindowAndReturnsFocus(t *testing.T) {
	var state threadpanel.CompanionState
	var prefs threadpanel.CompanionPrefs
	const globalLabel = "Hide companion everywhere"

	makeCards := func() []threadpanel.CompanionCard {
		cards := make([]threadpanel.CompanionCard, 0, 6)
		for i := range 6 {
			id := fmt.Sprintf("card-%d", i+1)
			title := fmt.Sprintf("Companion Card %d", i+1)
			cards = append(cards, threadpanel.CompanionCard{
				ID:    id,
				Title: title,
				Icon:  icons.Layers(),
				Render: func() {
					ui.Text(title)
				},
			})
		}
		return cards
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
			Prefs: &prefs,
			Cards: makeCards(),
			Labels: threadpanel.CompanionLabels{
				GlobalDisable: prop.Str(globalLabel),
			},
			AvailableWidth:  func() float32 { return 420 },
			AvailableHeight: func() float32 { return 190 },
		}).Key("comp-short")
	}, 420, 190, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	const anchorLabel = "Open companion panel overlay"
	anchor, ok := tt.AccessByRole(ui.RoleButton, anchorLabel)
	if !ok {
		t.Fatal("missing narrow companion anchor button")
	}
	tt.RightClickAt(ui.Point{X: anchor.Bounds.X + anchor.Bounds.W/2, Y: anchor.Bounds.Y + anchor.Bounds.H/2})
	tt.Frame()
	tt.Frame()

	if !state.ConfigOpen {
		t.Fatal("expected ConfigOpen=true after right-clicking companion anchor")
	}

	// Scroll the config popover down inside the short 190-DIP window to reach the trailing global switch.
	globalSw, ok := tt.AccessByRole(ui.RoleSwitch, globalLabel)
	if !ok {
		t.Fatal("missing trailing global disable switch in companion config popover")
	}
	if globalSw.Bounds.Y+globalSw.Bounds.H > 184 {
		tt.Wheel(ui.Point{X: anchor.Bounds.X - 40, Y: anchor.Bounds.Y + anchor.Bounds.H + 40}, 0, 320, false, 0)
		tt.Frame()
		globalSw, ok = tt.AccessByRole(ui.RoleSwitch, globalLabel)
		if !ok {
			t.Fatal("global disable switch disappeared after scrolling config popover")
		}
	}
	if globalSw.Bounds.Y < 0 || globalSw.Bounds.Y+globalSw.Bounds.H > 190 {
		t.Fatalf("global disable switch remains clipped outside short window after scroll: %+v", globalSw.Bounds)
	}

	// Toggle the switch on, then back off so the popover stays open for the Escape focus test.
	tt.ClickAt(ui.Point{X: globalSw.Bounds.X + globalSw.Bounds.W/2, Y: globalSw.Bounds.Y + globalSw.Bounds.H/2})
	tt.Frame()
	if !prefs.GlobalDisabled {
		t.Fatal("expected GlobalDisabled=true after clicking scrolled global switch")
	}
	tt.ClickAt(ui.Point{X: globalSw.Bounds.X + globalSw.Bounds.W/2, Y: globalSw.Bounds.Y + globalSw.Bounds.H/2})
	tt.Frame()
	if prefs.GlobalDisabled {
		t.Fatal("expected GlobalDisabled=false after toggling global switch back")
	}

	// Escape closes the config popover and returns focus to the companion anchor button.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.ConfigOpen {
		t.Fatal("expected ConfigOpen=false after Escape")
	}
	anchor, ok = tt.AccessByRole(ui.RoleButton, anchorLabel)
	if !ok || !anchor.Focused {
		t.Fatalf("expected focus returned to companion anchor after Escape, got ok=%v focused=%v", ok, anchor.Focused)
	}
}

func TestCompanionDirectSettingsButtonAndEscapeFocus(t *testing.T) {
	var state threadpanel.CompanionState
	var prefs threadpanel.CompanionPrefs
	envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(true)

	tt := panelTester(t, func() {
		cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
			Prefs:           &prefs,
			Cards:           cards,
			AvailableWidth:  func() float32 { return 960 },
			AvailableHeight: func() float32 { return 680 },
		}).Key("comp-settings")
	}, 960, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	// Left-clicking the dedicated settings button opens the config popover directly.
	if err := tt.Click("Companion panel settings"); err != nil {
		t.Fatalf("click settings button: %v", err)
	}
	tt.Frame()
	if !state.ConfigOpen {
		t.Fatal("expected ConfigOpen=true after clicking settings button")
	}
	if !tt.HasText("Companion cards") {
		t.Fatalf("expected config popover contents, texts=%v", tt.Texts())
	}

	// Escape closes the config popover and returns focus to the settings button.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.ConfigOpen {
		t.Fatal("expected ConfigOpen=false after Escape")
	}
	settingsBtn, ok := tt.AccessByRole(ui.RoleButton, "Companion panel settings")
	if !ok || !settingsBtn.Focused {
		t.Fatalf("expected focus returned to settings button after Escape, got ok=%v focused=%v", ok, settingsBtn.Focused)
	}
}

func TestCachePolicyControlSplitToggleAndMenu(t *testing.T) {
	// Nil state must panic clearly.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on nil *CachePolicyState")
			}
		}()
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.CachePolicyControl(nil, threadpanel.CachePolicyOptions{}).Key("nil-cache")
		}, 320, 120)
		tt.Frame()
	}()

	for _, appearance := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprintf("appearance-%v", appearance), func(t *testing.T) {
			var canvasState threadpanel.SessionCanvasState
			var prefs threadpanel.CompanionPrefs
			var cacheState threadpanel.CachePolicyState
			mode := threadpanel.CachePolicyOff
			policy := ui.NewSignal(mode)
			envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(true)

			tt := panelTester(t, func() {
				cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: appearance}))
				threadpanel.SessionCanvas(&canvasState, threadpanel.SessionCanvasOptions{
					Body: func() {
						ui.Text("Session content").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
					},
					Companion: threadpanel.CompanionOptions{
						Prefs: &prefs,
						Cards: cards,
						LeadingActions: func() {
							threadpanel.CachePolicyControl(&cacheState, threadpanel.CachePolicyOptions{
								Mode: policy.Get,
								OnChange: func(next threadpanel.CachePolicyMode) {
									mode = next
									policy.Set(next)
								},
							}).Key("cache-policy")
						},
					},
				}).Key("canvas")
			}, 1040, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			tt.Frame()

			groupOff, ok := tt.AccessByRole(ui.RoleGroup, "Cache policy")
			if !ok {
				t.Fatal("missing Cache policy group in companion capsule")
			}
			anchorOff, ok := tt.AccessByRole(ui.RoleButton, "Collapse companion panel")
			if !ok {
				t.Fatal("missing companion collapse toggle")
			}

			// 1. Click main toggle from Off -> activates default AutoCompact without opening menu.
			if err := tt.Click("Enable auto compact"); err != nil {
				t.Fatalf("click main toggle from off: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyAutoCompact {
				t.Fatalf("mode after first toggle click = %q, want %q", mode, threadpanel.CachePolicyAutoCompact)
			}
			if cacheState.MenuOpen {
				t.Fatal("main toggle click must not open the mode menu")
			}
			groupCompact, ok := tt.AccessByRole(ui.RoleGroup, "Cache policy")
			if !ok || !almostEqual(groupCompact.Bounds.W, groupOff.Bounds.W, 0.5) {
				t.Fatalf("expected fixed icon-only width across Off/AutoCompact: off=%+v compact=%+v", groupOff.Bounds, groupCompact.Bounds)
			}
			anchorCompact, ok := tt.AccessByRole(ui.RoleButton, "Collapse companion panel")
			if !ok || !almostEqual(anchorCompact.Bounds.X, anchorOff.Bounds.X, 0.5) {
				t.Fatalf("companion toggle shifted horizontally: off=%+v compact=%+v", anchorOff.Bounds, anchorCompact.Bounds)
			}

			// 2. Click main toggle again -> disables back to Off.
			if err := tt.Click("Disable cache policy"); err != nil {
				t.Fatalf("click main toggle to disable: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyOff {
				t.Fatalf("mode after second toggle click = %q, want %q", mode, threadpanel.CachePolicyOff)
			}

			// 3. From Off, click caret -> open 2-item pure-text menu and select KeepWarm directly.
			if err := tt.Click("Choose cache policy"); err != nil {
				t.Fatalf("open cache policy menu: %v", err)
			}
			tt.Frame()
			if !cacheState.MenuOpen {
				t.Fatal("expected cache policy menu open after clicking caret")
			}
			if !tt.HasText("Auto compact") || !tt.HasText("Keep warm") {
				t.Fatalf("missing expected pure-text menu entries; texts=%v", tt.Texts())
			}
			if err := tt.Click("Keep warm"); err != nil {
				t.Fatalf("select Keep warm: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyKeepWarm {
				t.Fatalf("mode after menu selection = %q, want %q", mode, threadpanel.CachePolicyKeepWarm)
			}
			if cacheState.MenuOpen {
				t.Fatal("expected cache policy menu closed after selecting mode")
			}
			groupWarm, ok := tt.AccessByRole(ui.RoleGroup, "Cache policy")
			if !ok || !almostEqual(groupWarm.Bounds.W, groupOff.Bounds.W, 0.5) {
				t.Fatalf("expected fixed icon-only width in KeepWarm: off=%+v warm=%+v", groupOff.Bounds, groupWarm.Bounds)
			}

			// 4. Disable from KeepWarm -> sticky strategy remains KeepWarm; re-enabling reactivates KeepWarm.
			if err := tt.Click("Disable cache policy"); err != nil {
				t.Fatalf("disable Keep warm: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyOff {
				t.Fatalf("mode after disabling KeepWarm = %q, want %q", mode, threadpanel.CachePolicyOff)
			}
			if err := tt.Click("Enable keep warm"); err != nil {
				t.Fatalf("re-enable sticky Keep warm via main toggle: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyKeepWarm {
				t.Fatalf("re-enabling via main toggle must preserve sticky KeepWarm, got %q", mode)
			}

			// 5. Switch back to AutoCompact via menu -> sticky strategy updates to AutoCompact.
			if err := tt.Click("Choose cache policy"); err != nil {
				t.Fatalf("open menu to switch back to AutoCompact: %v", err)
			}
			tt.Frame()
			if err := tt.Click("Auto compact"); err != nil {
				t.Fatalf("select Auto compact: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyAutoCompact {
				t.Fatalf("mode after switching back to AutoCompact = %q, want %q", mode, threadpanel.CachePolicyAutoCompact)
			}
			if err := tt.Click("Disable cache policy"); err != nil {
				t.Fatalf("disable AutoCompact: %v", err)
			}
			tt.Frame()
			if err := tt.Click("Enable auto compact"); err != nil {
				t.Fatalf("re-enable sticky AutoCompact: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyAutoCompact {
				t.Fatalf("re-enabling after switching back must use AutoCompact, got %q", mode)
			}

			// 6. DismissTransient closes menu without altering mode or sticky strategy.
			if err := tt.Click("Choose cache policy"); err != nil {
				t.Fatalf("re-open menu for DismissTransient: %v", err)
			}
			tt.Frame()
			if !cacheState.MenuOpen {
				t.Fatal("expected menu open before DismissTransient")
			}
			cacheState.DismissTransient()
			tt.Frame()
			if cacheState.MenuOpen {
				t.Fatal("expected DismissTransient to close menu")
			}
			if mode != threadpanel.CachePolicyAutoCompact {
				t.Fatalf("DismissTransient must preserve mode, got %q", mode)
			}
		})
	}
}

func TestSessionCanvasBottomScrollFade(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode})
			tok := app.Tokens()
			var canvasState threadpanel.SessionCanvasState
			tt := panelTester(t, func() {
				theme.AdoptAppearance(app)
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)).Children(func() {
					threadpanel.SessionCanvas(&canvasState, threadpanel.SessionCanvasOptions{
						MaxWidth:          500,
						BodyPaddingTop:    4,
						BodyPaddingBottom: 4,
						Body: func() {
							// Tall high-contrast solid block so bottom scroll clipping is measurable.
							ui.Box().Key("tall-block").Style(s.Width(s.Fill), s.Height(900), s.Background(tok.Text.Primary))
						},
						BottomDock: func() {
							ui.Box().Key("dock").Style(s.Width(s.Fill), s.Height(50), s.Background(tok.Surface.Raised))
						},
					}).Key("canvas")
				})
			}, 640, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			tt.Frame()

			if canvasState.Scroll.MaxY() <= 2 {
				t.Fatalf("expected scrollable overflow, got MaxY=%.1f", canvasState.Scroll.MaxY())
			}
			// Sample inside the 24-DIP bottom fade band (viewport y ∈ [0,250)) yet
			// strictly above BodyPaddingBottom=4 (y < 246) so the pixel belongs to
			// tall-block at both scroll top and scroll bottom.
			sampleY := int(canvasState.ScrollBounds().Y+canvasState.ScrollBounds().H) - 10
			imgOverflow := tt.Image()
			edgePx := imgOverflow.RGBAAt(320, sampleY)
			midPx := imgOverflow.RGBAAt(320, 120)
			if edgePx == midPx {
				t.Fatalf("expected bottom scroll fade when content overflows below: edge=%+v mid=%+v", edgePx, midPx)
			}

			// Scrolling all the way to the bottom clears the fade so bottom content stays crisp.
			for range 8 {
				tt.Wheel(ui.Point{X: 320, Y: 120}, 0, 400, false, 0)
				tt.Frame()
			}
			if canvasState.Scroll.Y() < canvasState.Scroll.MaxY()-2 {
				t.Fatalf("failed to scroll to bottom: Y=%.1f MaxY=%.1f", canvasState.Scroll.Y(), canvasState.Scroll.MaxY())
			}
			tt.Frame()
			imgBottom := tt.Image()
			bottomEdgePx := imgBottom.RGBAAt(320, sampleY)
			if bottomEdgePx != midPx {
				t.Fatalf("expected bottom fade to clear at scroll end: edge=%+v mid=%+v", bottomEdgePx, midPx)
			}
		})
	}
}

func TestSessionCanvasDefaultTopPaddingClearsFloatingCompanionCapsule(t *testing.T) {
	var state threadpanel.SessionCanvasState
	var prefs threadpanel.CompanionPrefs
	envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(false)
	var firstMsgH ui.Element

	tt := panelTester(t, func() {
		cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
			Body: func() {
				ui.Box().Key("first-msg").Style(s.Width(s.Fill), s.Height(60)).Ref(&firstMsgH)
			},
			Companion: threadpanel.CompanionOptions{
				Prefs: &prefs,
				Cards: cards,
			},
		}).Key("canvas")
	}, 760, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	anchor, ok := tt.AccessByRole(ui.RoleButton, "Open companion panel overlay")
	if !ok {
		t.Fatal("expected narrow-mode companion overlay button at 760 DIP")
	}
	if firstMsgH.Bounds().Y < anchor.Bounds.Y+anchor.Bounds.H+2 {
		t.Fatalf("first message Y=%.1f overlaps top-right companion capsule bottom=%.1f",
			firstMsgH.Bounds().Y, anchor.Bounds.Y+anchor.Bounds.H)
	}
}

func TestCompanionConfigBreakpointReturnsFocusToInvokingControl(t *testing.T) {
	for _, tc := range []struct {
		name      string
		openVia   string
		wantFocus string
	}{
		{name: "settings-button", openVia: "settings", wantFocus: "Companion panel settings"},
		{name: "layers-right-click", openVia: "right-click", wantFocus: "Open companion panel overlay"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state threadpanel.SessionCanvasState
			var prefs threadpanel.CompanionPrefs
			envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(false)

			tt := panelTester(t, func() {
				cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
					Body: func() {
						ui.Box().Key("body").Style(s.Width(s.Fill), s.Height(120))
					},
					Companion: threadpanel.CompanionOptions{
						Prefs: &prefs,
						Cards: cards,
					},
				}).Key("canvas")
			}, 960, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			tt.Frame()

			if tc.openVia == "settings" {
				if err := tt.Click("Companion panel settings"); err != nil {
					t.Fatalf("click settings button: %v", err)
				}
			} else {
				if err := tt.RightClick("Collapse companion panel"); err != nil {
					t.Fatalf("right-click layers button: %v", err)
				}
			}
			tt.Frame()
			if !state.Companion.ConfigOpen {
				t.Fatal("expected config popover open before crossing breakpoint")
			}

			// Narrow across 880-DIP docking breakpoint: popover dismisses and focus
			// returns to the button that opened it (settings gear vs layers toggle).
			tt.Resize(800, 720)
			tt.Frame()
			tt.Frame()
			if state.Companion.ConfigOpen {
				t.Fatal("expected config popover dismissed across 880-DIP breakpoint")
			}
			if !tt.Focused(tc.wantFocus) {
				t.Fatalf("expected focus on %q after breakpoint dismissal", tc.wantFocus)
			}
		})
	}
}
