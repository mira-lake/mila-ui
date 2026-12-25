package composer_test

import (
	"bytes"
	"image/color"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestComposerOnTextChangeFiresForUserMutations(t *testing.T) {
	t.Run("CompletionSelectAndAtomicRefDelete", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		var seen []string
		tt := newTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(theme.SpacePanel)).Children(func() {
				composer.Composer(st, composer.Options{
					Label:        prop.Str("Draft"),
					OnTextChange: func(text string) { seen = append(seen, text) },
					Completion: composer.CompletionOptions{
						Items: func() []composer.CompletionItem {
							return []composer.CompletionItem{{
								ID: "f1", Trigger: composer.TriggerMention, Category: "file",
								Label: "main.go", ShortToken: "src/main.go",
							}}
						},
					},
				})
			})
		}, 720, 320, testkit.WithReduceMotion(true))
		tt.Frame()

		input := tt.MustAccessByRole(ui.RoleTextField, "Draft")
		tt.ClickAt(testkit.AccessCenter(input))
		tt.Type("see @main")
		tt.Frame()

		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if st.Text != "see @main.go " {
			t.Fatalf("unexpected text after completion: %q", st.Text)
		}
		if len(seen) == 0 || seen[len(seen)-1] != "see @main.go " {
			t.Fatalf("OnTextChange missed completion selection; seen=%v", seen)
		}

		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
		if st.Text != "see " {
			t.Fatalf("unexpected text after atomic ref delete: %q", st.Text)
		}
		if seen[len(seen)-1] != "see " {
			t.Fatalf("OnTextChange missed atomic ref delete; seen=%v", seen)
		}

		// Programmatic ReplaceDraft must remain silent.
		beforeProg := len(seen)
		st.ReplaceDraft("programmatic")
		tt.Frame()
		if len(seen) != beforeProg {
			t.Fatalf("programmatic ReplaceDraft unexpectedly fired OnTextChange; seen=%v", seen)
		}
	})

	t.Run("PastedSnippetRestoreFiresOnTextChange", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		st.AddPastedSnippet("line1\nline2\nline3")
		var seen []string
		tt := newTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(theme.SpacePanel)).Children(func() {
				composer.Composer(st, composer.Options{
					Label:        prop.Str("Draft"),
					OnTextChange: func(text string) { seen = append(seen, text) },
					Attachments:  composer.AttachmentOptions{Enabled: prop.True},
				})
			})
		}, 720, 380, testkit.WithReduceMotion(true))
		tt.Frame()

		click(t, tt, "Preview pasted text (3 lines)")
		tt.SettleFrames(2)
		click(t, tt, "Restore to editor")
		tt.SettleFrames(2)
		if !strings.Contains(st.Text, "line1") {
			t.Fatalf("snippet restore did not populate editor text: %q", st.Text)
		}
		if len(seen) == 0 || seen[len(seen)-1] != st.Text {
			t.Fatalf("OnTextChange missed pasted snippet restore; text=%q seen=%v", st.Text, seen)
		}
	})
}

func TestComposerDockPostRemoveFocusLongAndSpecialIDs(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, nil)
	f.files.Replace([]dropzone.Item{
		{ID: "att~1|long-identifier-exceeding-forty-bytes-0001", Name: "alpha.txt", Size: 64, MIMEType: "text/plain"},
		{ID: "att~2|long-identifier-exceeding-forty-bytes-0002", Name: "beta.txt", Size: 128, MIMEType: "text/plain"},
	})
	tt.Frame()

	// Remove the second (last) chip so focus must move backward via pendingFocusID
	// rather than falling through to positional focusPath restoration at index 0.
	reached := false
	for range 20 {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if tt.Focused("Remove beta.txt") {
			reached = true
			break
		}
	}
	if !reached {
		t.Fatal("Tab traversal never reached Remove beta.txt")
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if f.files.Len() != 1 {
		t.Fatalf("files after keyboard remove = %d, want 1", f.files.Len())
	}
	if !tt.Focused("Remove alpha.txt") {
		t.Fatal("expected focus to move to Remove alpha.txt after removing last long/special-ID chip")
	}
}

func TestComposerScopeCheckRowFocusBorderReactive(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.AddDraftAttachment(composer.QueuedAttachment{ID: "a1", Kind: "file", Name: "spec.md"})
	st.AddDraftAttachment(composer.QueuedAttachment{ID: "a2", Kind: "file", Name: "notes.md"})
	st.ToggleDraftAttachmentIncluded("a1") // Uncheck so border starts transparent.

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Justify(s.End), s.Padding(theme.SpacePanel)).Children(func() {
			composer.Composer(st, composer.Options{
				Label:       prop.Str("Draft"),
				Attachments: composer.AttachmentOptions{Enabled: prop.True},
			})
		})
	}, testkit.WithSize(720, 460), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	click(t, tt, "Select attachments and references for next send")
	tt.SettleFrames(2)

	row := tt.MustAccessByRole(ui.RoleCheckBox, "spec.md")
	b := row.Bounds
	before := tt.Image().RGBAAt(int(b.X+b.W/2), int(b.Y))

	tt.MustFocus("spec.md")
	tt.SettleFrames(2)
	after := tt.Image().RGBAAt(int(b.X+b.W/2), int(b.Y))
	tok := tt.Tokens().Peek()
	if before == after || !composerColorNear(after, tok.Focus.Ring) {
		t.Fatalf("focusing scope check row did not paint Focus.Ring border: before=%v after=%v want=%v", before, after, tok.Focus.Ring)
	}
}

func TestComposerSubtreeRTLNarrowProviderKeysAndOrchDrag(t *testing.T) {
	t.Run("NarrowProviderBarRTLKeys", func(t *testing.T) {
		var es composer.ExecutionState
		t.Cleanup(es.Dismiss)
		provID := ui.NewSignal("p2")
		provs := []composer.ExecutionProvider{
			{ID: "p1", Label: "First"},
			{ID: "p2", Label: "Second"},
			{ID: "p3", Label: "Third"},
		}
		models := []composer.ExecutionModel{
			{ID: "m1", Label: "M1", ProviderID: "p1"},
			{ID: "m2", Label: "M2", ProviderID: "p2"},
			{ID: "m3", Label: "M3", ProviderID: "p3"},
		}
		tt := newTester(t, func() {
			ui.Column().Direction(ui.RightToLeft).Style(s.Width(380), s.Padding(8)).Children(func() {
				composer.ExecutionPanel(&es, composer.ExecutionOptions{
					Providers:        func() []composer.ExecutionProvider { return provs },
					ProviderID:       provID.Get,
					OnProviderChange: func(id string) { provID.Set(id) },
					Models:           func() []composer.ExecutionModel { return models },
					ModelID:          prop.Str("m2"),
				}, 380)
			})
		}, 420, 480, testkit.WithReduceMotion(true))
		tt.SettleFrames(2)

		tt.MustFocus("Second")
		tt.Frame()
		tt.Key(0, ui.KeyLeft) // In RTL horizontal bar, Left moves forward to Third.
		tt.Frame()
		if got := provID.Peek(); got != "p3" {
			t.Fatalf("narrow provider bar in RTL subtree: KeyLeft selected %q, want %q", got, "p3")
		}
		tt.Key(0, ui.KeyRight) // In RTL horizontal bar, Right moves backward to Second.
		tt.Frame()
		if got := provID.Peek(); got != "p2" {
			t.Fatalf("narrow provider bar in RTL subtree: KeyRight selected %q, want %q", got, "p2")
		}
	})

	t.Run("OrchestrationDragInsertionInSubtreeRTL", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		st.EnqueueBlock("First task", nil, nil)
		st.EnqueueBlock("Second task", nil, nil)

		tt := newTester(t, func() {
			ui.Column().Direction(ui.RightToLeft).Style(s.Width(680), s.Padding(12)).Children(func() {
				composer.Composer(st, composer.Options{
					Label: prop.Str("Draft"),
					Orchestration: composer.OrchestrationOptions{
						Enabled: true,
					},
				})
			})
		}, 720, 320, testkit.WithReduceMotion(true))
		tt.SettleFrames(2)

		var first, second ui.Rect
		for _, n := range tt.AccessAll() {
			if n.Role != ui.RoleGroup {
				continue
			}
			if strings.Contains(n.Name, "First task") {
				first = n.Bounds
			}
			if strings.Contains(n.Name, "Second task") {
				second = n.Bounds
			}
		}
		if first.W <= 0 || second.W <= 0 {
			t.Fatalf("missing orchestration pills; access=%v", tt.AccessAll())
		}
		// In RTL, First task is to the RIGHT of Second task. Drag First past the
		// left edge of Second so it reorders after Second (not merges into it).
		if first.X <= second.X {
			t.Fatalf("expected RTL layout with first.X > second.X; first=%+v second=%+v", first, second)
		}
		start := ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2}
		drop := ui.Point{X: second.X - 6, Y: second.Y + second.H/2}
		tt.PressButton(start, 0, 1)
		tt.MoveTo(ui.Point{X: start.X - 24, Y: start.Y})
		tt.Frame()
		tt.MoveTo(drop)
		tt.Frame()
		tt.ReleaseButton(drop, 0)
		tt.SettleFrames(2)

		blocks := st.OrchestrationBlocks()
		if len(blocks) != 2 || len(blocks[0].Messages) == 0 || len(blocks[1].Messages) == 0 ||
			blocks[0].Messages[0].Text != "Second task" || blocks[1].Messages[0].Text != "First task" {
			t.Fatalf("RTL subtree orchestration drag failed to reorder: got %+v", blocks)
		}
	})

	t.Run("OrchestrationDirectionSwitchRebuildsRailOnceAndDragFollows", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		st.EnqueueBlock("First task", nil, nil)
		st.EnqueueBlock("Second task", nil, nil)

		tt := newTester(t, func() {
			ui.Column().Style(s.Width(680), s.Padding(12)).Children(func() {
				composer.Composer(st, composer.Options{
					Label: prop.Str("Draft"),
					Orchestration: composer.OrchestrationOptions{
						Enabled: true,
					},
				})
			})
		}, 720, 320, testkit.WithReduceMotion(true))
		tt.SettleFrames(2)

		beforeRemakes := len(tt.Remakes())
		tt.SetDirection(ui.RightToLeft)
		tt.SettleFrames(2)

		remakes := tt.Remakes()[beforeRemakes:]
		railBoundaries := map[string]bool{}
		for _, r := range remakes {
			if strings.Contains(r.At, "x/composer/orchestration.go:") && r.Inside != "" {
				railBoundaries[r.Inside] = true
			}
		}
		railRemakes := 0
		for _, r := range remakes {
			if r.Remade() && railBoundaries[r.At] {
				railRemakes += r.Runs
			}
		}
		if len(railBoundaries) != 1 || railRemakes != 1 {
			t.Fatalf("switching direction remade orchestration rail %d times across %d boundary(s), want 1 (%+v)", railRemakes, len(railBoundaries), remakes)
		}

		var first, second ui.Rect
		for _, n := range tt.AccessAll() {
			if n.Role != ui.RoleGroup {
				continue
			}
			if strings.Contains(n.Name, "First task") {
				first = n.Bounds
			}
			if strings.Contains(n.Name, "Second task") {
				second = n.Bounds
			}
		}
		if first.W <= 0 || second.W <= 0 || first.X <= second.X {
			t.Fatalf("expected RTL pill geometry after SetDirection: first=%+v second=%+v", first, second)
		}
		start := ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2}
		drop := ui.Point{X: second.X - 6, Y: second.Y + second.H/2}
		tt.PressButton(start, 0, 1)
		tt.MoveTo(ui.Point{X: start.X - 24, Y: start.Y})
		tt.Frame()
		tt.MoveTo(drop)
		tt.Frame()
		tt.ReleaseButton(drop, 0)
		tt.SettleFrames(2)

		blocks := st.OrchestrationBlocks()
		if len(blocks) != 2 || blocks[0].Messages[0].Text != "Second task" || blocks[1].Messages[0].Text != "First task" {
			t.Fatalf("drag after SetDirection(RightToLeft) failed to reorder: got %+v", blocks)
		}
	})
}

func TestComposerDynamicSubtreeThemeExecutionAndGoal(t *testing.T) {
	lightTok := theme.Resolve(theme.AppearanceLight, false)
	light := *lightTok.Native
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	dark := *darkTok.Native
	subTheme := ui.NewSignal(&light)
	var es composer.ExecutionState
	t.Cleanup(es.Dismiss)
	var gs composer.GoalState
	t.Cleanup(gs.Dismiss)

	var panelEl ui.Element
	tt := newTester(t, func() {
		ui.Themed(subTheme).Style(s.Width(580), s.Padding(12), s.Gap(8)).Children(func() {
			panelEl = composer.ExecutionPanel(&es, composer.ExecutionOptions{
				Models:  modelsVal([]composer.ExecutionModel{{ID: "m1", Label: "Alpha"}}),
				ModelID: prop.Str("m1"),
				Permissions: func() []composer.ExecutionPermission {
					return []composer.ExecutionPermission{
						{ID: "p1", Label: "Ask"},
						{ID: "p2", Label: "Auto"},
					}
				},
				PermissionID: prop.Str("p1"),
			}, 580)
			composer.GoalPopover(&gs, composer.GoalOptions{
				Status: func() composer.GoalStatus { return composer.GoalActive },
				Title:  prop.Str("Ship fixes"),
			})
		})
	}, 640, 560, testkit.WithReduceMotion(true))
	tt.SettleFrames(3)

	goalBtn := tt.MustAccessByRole(ui.RoleButton, "Goal")
	goalBefore := testkit.CropRGBA(tt.Image(), goalBtn.Bounds).Pix
	goalBeforeCopy := append([]byte(nil), goalBefore...)

	subTheme.Set(&dark)
	tt.SettleFrames(4)

	pb := panelEl.Bounds()
	bg := tt.Image().RGBAAt(int(pb.X+pb.W-8), int(pb.Y+8))
	if !composerColorNear(bg, darkTok.Surface.Base) && !composerColorNear(bg, darkTok.Surface.Overlay) {
		t.Fatalf("ExecutionPanel surface ignored dynamic ui.Themed dark switch: got %v, want dark surface (%v / %v)", bg, darkTok.Surface.Base, darkTok.Surface.Overlay)
	}

	goalBtn = tt.MustAccessByRole(ui.RoleButton, "Goal")
	goalAfter := testkit.CropRGBA(tt.Image(), goalBtn.Bounds).Pix
	if bytes.Equal(goalBeforeCopy, goalAfter) {
		t.Fatal("GoalPopover trigger ignored dynamic ui.Themed dark switch (pixels unchanged)")
	}
	gb := goalBtn.Bounds
	goalBg := tt.Image().RGBAAt(int(gb.X+3), int(gb.Y+3))
	if lum := (int(goalBg.R) + int(goalBg.G) + int(goalBg.B)) / 3; lum > 140 {
		t.Fatalf("GoalPopover trigger surface stayed light under dark ui.Themed switch: got %v (lum=%d, light surface=%v)", goalBg, lum, lightTok.Surface.Base)
	}

	tt.ClickAt(testkit.AccessCenter(goalBtn))
	tt.SettleFrames(3)
	dlg := tt.MustAccessByRole(ui.RoleDialog, "Goal")
	db := dlg.Bounds
	dlgBg := tt.Image().RGBAAt(int(db.X+db.W-6), int(db.Y+db.H-6))
	if !composerColorNear(dlgBg, darkTok.Surface.Overlay) && !composerColorNear(dlgBg, darkTok.Surface.Base) {
		t.Fatalf("GoalPopover dialog surface ignored dynamic ui.Themed dark switch: got %v, want dark surface (%v / %v)", dlgBg, darkTok.Surface.Overlay, darkTok.Surface.Base)
	}

	subTheme.Set(&light)
	tt.SettleFrames(4)
	dlg = tt.MustAccessByRole(ui.RoleDialog, "Goal")
	db = dlg.Bounds
	dlgLightBg := tt.Image().RGBAAt(int(db.X+db.W-6), int(db.Y+db.H-6))
	if !composerColorNear(dlgLightBg, lightTok.Surface.Overlay) && !composerColorNear(dlgLightBg, lightTok.Surface.Base) {
		t.Fatalf("open GoalPopover dialog ignored live ui.Themed light switch: got %v, want light surface (%v / %v)", dlgLightBg, lightTok.Surface.Overlay, lightTok.Surface.Base)
	}
}

func TestComposerExpandButtonAndFixedFontLocaleSwitch(t *testing.T) {
	t.Run("ExpandButtonUpdatesInPlaceOnLocaleSwitch", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		mounts := 0
		tt := newTester(t, func() {
			mounts++
			ui.Column().Style(s.Size(s.Fill), s.Padding(theme.SpacePanel)).Children(func() {
				composer.Composer(st, composer.Options{Label: prop.Str("Draft")})
			})
		}, 720, 320, testkit.WithReduceMotion(true))
		tt.MustAccessByRole(ui.RoleButton, "Expand composer")
		if mounts != 1 {
			t.Fatalf("initial mount count = %d, want 1", mounts)
		}

		tt.SetLocale("zh-Hans")
		tt.Frame()
		if mounts != 1 {
			t.Fatalf("SetLocale remounted root view (mounts=%d) because expandButton read locale in body", mounts)
		}
		if _, stale := tt.AccessByRole(ui.RoleButton, "Expand composer"); stale {
			t.Fatal("expand button kept stale English label after SetLocale(\"zh-Hans\")")
		}
		tt.MustAccessByRole(ui.RoleButton, "展开输入框")
	})

	t.Run("FixedFontToolbarUpdatesInPlaceOnLocaleSwitch", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		st.PlanMode = true
		fixed := *theme.Resolve(theme.AppearanceLight, false)
		fixed.Typography.UIFont = "sans-serif"
		fixedSig := ui.NewSignal(&fixed)
		mounts := 0
		tt := testkit.New(t, func() {
			mounts++
			theme.AdoptTokens(fixedSig)
			ui.Column().Style(s.Size(s.Fill), s.Padding(theme.SpacePanel)).Children(func() {
				composer.Composer(st, composer.Options{
					Label:              prop.Str("Draft"),
					DisableExpand:      true,
					SendModeVisibility: composer.SendModeAlways,
					OnSubmit:           func(composer.SubmitEvent) {},
				})
			})
		}, testkit.WithoutTheme(), testkit.WithSize(720, 320), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		mountsBefore := mounts
		tt.MustAccessByRole(ui.RoleMenuButton, "Queue")

		tt.SetLocale("zh-Hans")
		tt.Frame()
		if mounts != mountsBefore {
			t.Fatalf("SetLocale remounted root view under fixed font (mounts=%d -> %d)", mountsBefore, mounts)
		}
		if _, stale := tt.AccessByRole(ui.RoleMenuButton, "Queue"); stale {
			t.Fatalf("send mode button kept stale English label on locale switch under fixed font; access=%v", tt.AccessAll())
		}
		tt.MustAccessByRole(ui.RoleMenuButton, "排队")
	})
}

func TestComposerExecutionPermissionsPreservesSegmentedOnChange(t *testing.T) {
	var es composer.ExecutionState
	t.Cleanup(es.Dismiss)
	permID := ui.NewSignal("ask")
	perms := []composer.ExecutionPermission{
		{ID: "read", Label: "Read"},
		{ID: "ask", Label: "Ask"},
		{ID: "auto", Label: "Auto"},
	}
	tt := newTester(t, func() {
		ui.Column().Style(s.Width(640), s.Padding(8)).Children(func() {
			composer.ExecutionPanel(&es, composer.ExecutionOptions{
				Permissions:        func() []composer.ExecutionPermission { return perms },
				PermissionID:       permID.Get,
				OnPermissionChange: func(id string) { permID.Set(id) },
			}, 640)
		})
	}, 680, 320, testkit.WithReduceMotion(true))
	tt.SettleFrames(2)

	before := tt.Stats()
	permID.Set("auto")
	tt.Frame()
	after := tt.Stats()
	if made := after.Made - before.Made; made != 0 {
		t.Fatalf("changing ExecutionPanel permission rebuilt %d nodes (want 0)", made)
	}
}

func TestComposerCompletionPopupHoverMovesFolderDrillButton(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	tt := newTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(theme.SpacePanel)).Children(func() {
			composer.Composer(st, composer.Options{
				Label: prop.Str("Draft"),
				Completion: composer.CompletionOptions{
					Items: func() []composer.CompletionItem {
						return []composer.CompletionItem{
							{ID: "d1", Trigger: composer.TriggerMention, Category: "folder", Label: "alpha/", ShortToken: "alpha/"},
							{ID: "d2", Trigger: composer.TriggerMention, Category: "folder", Label: "beta/", ShortToken: "beta/"},
						}
					},
				},
			})
		})
	}, 720, 420, testkit.WithReduceMotion(true))
	tt.Frame()

	input := tt.MustAccessByRole(ui.RoleTextField, "Draft")
	tt.ClickAt(testkit.AccessCenter(input))
	tt.Type("@")
	tt.SettleFrames(2)

	betaRow := tt.MustAccessByRole(ui.RoleButton, "beta/")
	tt.MoveTo(testkit.AccessCenter(betaRow))
	tt.SettleFrames(2)

	tabRect, ok := tt.Find("Tab")
	if !ok {
		t.Fatalf("missing active folder Tab drill button after hover; texts=%v", tt.Texts())
	}
	if tabRect.Y < betaRow.Bounds.Y-4 || tabRect.Y > betaRow.Bounds.Y+betaRow.Bounds.H+4 {
		t.Fatalf("hovering beta/ left Tab drill button on previous row: tab=%+v betaRow=%+v", tabRect, betaRow.Bounds)
	}
}

func TestComposerTransientStateCleanup(t *testing.T) {
	t.Run("PlusMenuCloseClearsFocusPin", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		disabled := ui.NewSignal(false)
		tt := newTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Justify(s.End), s.Padding(24)).Children(func() {
				composer.Composer(st, composer.Options{
					Label: prop.Str("Draft"),
					Toolbar: composer.ToolbarOptions{
						Actions: actionsVal([]composer.ToolbarAction{
							{ID: "first", Label: "First", Pinnable: true},
							{ID: "second", Label: "Second", Pinnable: true},
						}),
					},
				}).Disabled(disabled)
			})
		}, 720, 480, testkit.WithReduceMotion(true))
		tt.Frame()

		click(t, tt, "More actions")
		tt.SettleFrames(2)
		tt.MustFocus("Pin Second to toolbar")
		tt.Frame()
		// Disable composer while pin button is focused -> unmounts menu while pinBtn.Focused()==true.
		disabled.Set(true)
		tt.SettleFrames(2)
		disabled.Set(false)
		tt.SettleFrames(2)

		click(t, tt, "More actions")
		tt.SettleFrames(2)
		if tt.Focused("Pin Second to toolbar") {
			t.Fatal("stale focusPin hijacked focus to Pin Second to toolbar on reopen")
		}
	})

	t.Run("PastedSnippetChipUpdatesExpandedOnOpen", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		st.AddPastedSnippet("a\nb\nc")
		tt := newTester(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(theme.SpacePanel)).Children(func() {
				composer.Composer(st, composer.Options{
					Label:       prop.Str("Draft"),
					Attachments: composer.AttachmentOptions{Enabled: prop.True},
				})
			})
		}, 720, 420, testkit.WithReduceMotion(true))
		tt.Frame()

		chip := tt.MustAccessByRole(ui.RoleButton, "Preview pasted text (3 lines)")
		if chip.Expanded {
			t.Fatal("expected chip Expanded=false initially")
		}
		tt.ClickAt(testkit.AccessCenter(chip))
		tt.SettleFrames(2)
		chip = tt.MustAccessByRole(ui.RoleButton, "Preview pasted text (3 lines)")
		if !chip.Expanded {
			t.Fatal("pasted snippet chip Expanded stayed false after opening popover")
		}
	})
}

func TestComposerDraftSlotIndicatorRespectsDisablePlanMode(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.PlanMode = true
	st.ReplaceDraft("slot 0")
	st.SelectDraftSlot(1)
	st.ReplaceDraft("slot 1")

	tt := newTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(theme.SpacePanel)).Children(func() {
			composer.Composer(st, composer.Options{
				Label:           prop.Str("Draft"),
				DisablePlanMode: true,
				DraftBox:        composer.DraftBoxOptions{Slots: 3},
			})
		})
	}, 720, 320, testkit.WithReduceMotion(true))
	tt.SettleFrames(2)

	var ind ui.Rect
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleStatus && strings.Contains(n.Name, "2") {
			ind = n.Bounds
			break
		}
	}
	if ind.W <= 0 {
		t.Fatalf("missing draft slot indicator; access=%v", tt.AccessAll())
	}
	tok := theme.Resolve(theme.AppearanceLight, false)
	planGreen := tok.Accent.Green.Mark
	img := tt.Image()
	b := ind
	foundGreen := false
	for y := int(b.Y); y < int(b.Y+b.H); y++ {
		for x := int(b.X); x < int(b.X+b.W); x++ {
			if colorNearRGB(img.RGBAAt(x, y), planGreen, 30) {
				foundGreen = true
				break
			}
		}
	}
	if foundGreen {
		t.Fatalf("draft slot indicator rendered Plan green (%v) despite DisablePlanMode=true", planGreen)
	}
}

func colorNearRGB(a color.RGBA, b s.Color, tol int) bool {
	diff := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol
}
