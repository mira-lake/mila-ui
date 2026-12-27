package changespanel_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func sampleLongDeletedChangesData() changespanel.Data {
	const longDeleted = "\treturn store.SetLegacyViewedWithoutRevisionCheck(path, true, \"fallback-before-revision-binding-tail-token\")"
	const trailingLine = "\t// trailing-line-must-stay-visible"
	return changespanel.Data{
		Scope:        changespanel.ScopeUncommitted,
		BaseLabel:    "main",
		HeadLabel:    "worktree",
		AllowStaging: true,
		Files: []changespanel.File{
			{
				Path:     "internal/review/view.go",
				Revision: "rev-long-1",
				Staged:   true,
				Added:    4,
				Deleted:  2,
				Language: "go",
				OldText:  "package review\n\nfunc MarkViewed(path string) bool {\n" + longDeleted + "\n" + trailingLine + "\n}\n",
				NewText:  "package review\n\nfunc MarkViewed(path, rev string) bool {\n\treturn store.SetRevision(path, rev)\n" + trailingLine + "\n}\n",
			},
			{
				Path:     "internal/review/next.go",
				Revision: "rev-next-1",
				Staged:   true,
				Added:    1,
				Language: "go",
				OldText:  "package review\n",
				NewText:  "package review\n\nfunc Next() {}\n",
			},
		},
	}
}

func findAccessLineContaining(t *testing.T, tt *ui.Tester, needle string) ui.Rect {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if strings.Contains(a.Name, needle) && a.Bounds.H > 0 {
			return a.Bounds
		}
	}
	t.Fatalf("missing line containing %q in diff viewer; access=%v", needle, formatAccess(tt))
	return ui.Rect{}
}

func TestChangesPanelToolbarWrapToggleAndSync(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, mc := range modes {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(mc.name+"-"+locale, func(t *testing.T) {
				wrapName := "Wrap lines"
				optionsName := "Panel options"
				if locale == "zh-Hans" {
					wrapName = "自动换行"
					optionsName = "面板选项"
				}

				data := sampleLongDeletedChangesData()
				state := &changespanel.State{}
				state.SetExpanded("internal/review/view.go", true)
				prefs := &changespanel.Prefs{}
				var events []changespanel.Prefs
				mounted := ui.NewSignal(true)

				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mc.mode})
				dataSig := ui.NewSignal(&data)
				tt := panelTester(t, func() {
					theme.AdoptAppearance(app)
					ui.Show(mounted.Get, func() {
						changespanel.Panel(state, dataSig, changespanel.Options{
							Prefs:         prefs,
							OnPrefsChange: func(next changespanel.Prefs) { events = append(events, next) },
						}).Key("changes")
					})
				}, 340, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale(locale)
				tt.Frame()
				tt.Frame()

				// Never force-enable WrapLines: default preference remains false.
				if prefs.WrapLines {
					t.Fatal("Panel must not force WrapLines=true on narrow widths")
				}
				if len(events) != 0 {
					t.Fatalf("initial render fired OnPrefsChange %d times", len(events))
				}

				wrapBtn, ok := tt.AccessByRole(ui.RoleButton, wrapName)
				if !ok || wrapBtn.Checked {
					t.Fatalf("expected unchecked toolbar wrap button %q at 340 DIP: ok=%v checked=%v", wrapName, ok, wrapBtn.Checked)
				}
				if wrapBtn.Bounds.X+wrapBtn.Bounds.W > 340.5 {
					t.Fatalf("wrap button clipped at 340 DIP: %+v", wrapBtn.Bounds)
				}

				nextHeaderBounds := func() ui.Rect {
					info, ok := tt.AccessByRole(ui.RoleButton, "internal/review/next.go")
					if !ok {
						t.Fatalf("missing next file header; access=%v", formatAccess(tt))
					}
					return info.Bounds
				}

				// Measure deleted line, trailing line, and following file header before toggling wrap.
				beforeLine := findAccessLineContaining(t, tt, "fallback-before-revision-binding-tail-token")
				beforeTrail := findAccessLineContaining(t, tt, "trailing-line-must-stay-visible")
				beforeNext := nextHeaderBounds()
				if beforeTrail.Y+beforeTrail.H > beforeNext.Y+0.5 {
					t.Fatalf("unwrapped trailing line clipped before wrap: trail=%+v next=%+v", beforeTrail, beforeNext)
				}

				// Click toolbar Wrap button -> enables wrap, expands FitContent height so trailing line stays unclipped.
				tt.ClickAt(wrapBtn.Bounds.Center())
				tt.Frame()
				tt.Frame()
				if !prefs.WrapLines || len(events) != 1 || !events[0].WrapLines {
					t.Fatalf("toolbar wrap toggle failed: prefs.WrapLines=%v events=%+v", prefs.WrapLines, events)
				}
				wrapBtn, _ = tt.AccessByRole(ui.RoleButton, wrapName)
				if !wrapBtn.Checked {
					t.Fatal("toolbar wrap button did not reflect Checked=true after click")
				}
				afterLine := findAccessLineContaining(t, tt, "fallback-before-revision-binding-tail-token")
				afterTrail := findAccessLineContaining(t, tt, "trailing-line-must-stay-visible")
				afterNext := nextHeaderBounds()
				if afterLine.H <= beforeLine.H {
					t.Fatalf("wrapping long deleted line at 340 DIP did not expand wrapped height: before=%.1f after=%.1f", beforeLine.H, afterLine.H)
				}
				if afterNext.Y <= beforeNext.Y {
					t.Fatalf("FitContent diff container did not grow on wrap: beforeNextY=%.1f afterNextY=%.1f", beforeNext.Y, afterNext.Y)
				}
				if afterTrail.Y+afterTrail.H > afterNext.Y+0.5 {
					t.Fatalf("FitContent clipped trailing line after wrap: trail=%+v nextHeader=%+v", afterTrail, afterNext)
				}
				// Steady-state check: one-shot post-paint refresh leaves zero idle timers and stable layout.
				tt.Frame()
				if tt.Timers() != 0 {
					t.Fatalf("wrapped diff kept %d idle timers", tt.Timers())
				}

				// Collapse and reopen while wrapped: trailing line remains unclipped with zero idle spin.
				clickCenter(t, tt, ui.RoleButton, "internal/review/view.go")
				tt.Frame()
				if tt.Timers() != 0 {
					t.Fatalf("collapsed diff kept %d idle timers", tt.Timers())
				}
				clickCenter(t, tt, ui.RoleButton, "internal/review/view.go")
				tt.Frame()
				tt.Frame()
				reopenLine := findAccessLineContaining(t, tt, "fallback-before-revision-binding-tail-token")
				reopenTrail := findAccessLineContaining(t, tt, "trailing-line-must-stay-visible")
				reopenNext := nextHeaderBounds()
				if reopenLine.H <= beforeLine.H || reopenTrail.Y+reopenTrail.H > reopenNext.Y+0.5 {
					t.Fatalf("reopened wrapped diff clipped or lost wrap: line=%+v trail=%+v next=%+v", reopenLine, reopenTrail, reopenNext)
				}
				if tt.Timers() != 0 {
					t.Fatalf("reopened wrapped diff kept %d idle timers", tt.Timers())
				}

				// Open options menu -> Wrap lines switch is synced ON; toggling it OFF syncs toolbar button OFF
				// and shrinks FitContent back down while keeping trailing line visible.
				clickNamed(t, tt, optionsName)
				if err := tt.Click(wrapName); err != nil {
					t.Fatalf("toggle %q inside options menu: %v", wrapName, err)
				}
				tt.Frame()
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				tt.Frame()
				if prefs.WrapLines || len(events) != 2 || events[1].WrapLines {
					t.Fatalf("menu wrap toggle failed: prefs.WrapLines=%v events=%+v", prefs.WrapLines, events)
				}
				wrapBtn, _ = tt.AccessByRole(ui.RoleButton, wrapName)
				if wrapBtn.Checked {
					t.Fatal("toolbar wrap button stayed Checked after turning off in options menu")
				}
				shrunkNext := nextHeaderBounds()
				shrunkTrail := findAccessLineContaining(t, tt, "trailing-line-must-stay-visible")
				if shrunkNext.Y >= afterNext.Y || shrunkTrail.Y+shrunkTrail.H > shrunkNext.Y+0.5 {
					t.Fatalf("turning wrap off did not shrink FitContent cleanly: wrappedNextY=%.1f shrunkNextY=%.1f trail=%+v", afterNext.Y, shrunkNext.Y, shrunkTrail)
				}

				// Keyboard Space and Enter activate toolbar wrap toggle cleanly.
				tt.ClickAt(wrapBtn.Bounds.Center())
				tt.Frame()
				if !prefs.WrapLines {
					t.Fatal("second click did not re-enable WrapLines")
				}
				tt.Key(0, ui.KeySpace)
				tt.Frame()
				if prefs.WrapLines {
					t.Fatal("Space key did not toggle WrapLines off")
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				if !prefs.WrapLines {
					t.Fatal("Enter key did not toggle WrapLines back on")
				}

				// Split mode interaction at wide 860 DIP + remount retention + trailing line unclipped.
				tt.Resize(860, 680)
				tt.Frame()
				tt.Frame()
				prefs.SplitMode = changespanel.DiffSplitSideBySide
				state.Refresh()
				tt.Frame()
				tt.Frame()
				if state.DiffState.Layout != editor.DiffSplit || !prefs.WrapLines {
					t.Fatalf("expected Split + WrapLines=true at 860 DIP, got layout=%v wrap=%v", state.DiffState.Layout, prefs.WrapLines)
				}
				splitTrail := findAccessLineContaining(t, tt, "trailing-line-must-stay-visible")
				splitNext := nextHeaderBounds()
				if splitTrail.Y+splitTrail.H > splitNext.Y+0.5 {
					t.Fatalf("split wrapped diff clipped trailing line: trail=%+v next=%+v", splitTrail, splitNext)
				}

				// Unmount & remount preserves user WrapLines & SplitMode without firing OnPrefsChange.
				eventsBeforeRemount := len(events)
				mounted.Set(false)
				tt.Frame()
				mounted.Set(true)
				tt.Frame()
				tt.Frame()
				if len(events) != eventsBeforeRemount {
					t.Fatalf("remount fired unexpected OnPrefsChange: before=%d after=%d", eventsBeforeRemount, len(events))
				}
				wrapAfterRemount, ok := tt.AccessByRole(ui.RoleButton, wrapName)
				if !ok || !wrapAfterRemount.Checked || !prefs.WrapLines || state.DiffState.Layout != editor.DiffSplit {
					t.Fatalf("remount lost WrapLines/Split state: ok=%v checked=%v wrap=%v layout=%v",
						ok, wrapAfterRemount.Checked, prefs.WrapLines, state.DiffState.Layout)
				}

				// Ultra-narrow degradation: inline wrap button yields space to scope/jump/options,
				// while Wrap lines remains reachable via the options menu.
				tt.Resize(200, 680)
				tt.Frame()
				tt.Frame()
				if _, shown := tt.AccessByRole(ui.RoleButton, wrapName); shown {
					t.Fatal("expected inline wrap button to degrade at ultra-narrow 200 DIP")
				}
				optBtn, ok := tt.AccessByRole(ui.RoleMenuButton, optionsName)
				if !ok || optBtn.Bounds.X+optBtn.Bounds.W > 200.5 {
					t.Fatalf("options menu missing or clipped at 200 DIP: ok=%v bounds=%+v", ok, optBtn.Bounds)
				}
				tt.ClickAt(optBtn.Bounds.Center())
				tt.Frame()
				if err := tt.Click(wrapName); err != nil {
					t.Fatalf("wrap option unreachable in options menu at 200 DIP: %v", err)
				}
				tt.Frame()
				if prefs.WrapLines {
					t.Fatal("options menu wrap toggle at 200 DIP did not turn WrapLines off")
				}
			})
		}
	}
}

func TestChangesPanelReviewedCountResponsiveBilingual(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			wantFull0 := "Reviewed 0/4"
			wantFull1 := "Reviewed 1/4"
			markTip := "Mark as viewed: internal/core/engine.go"
			if locale == "zh-Hans" {
				wantFull0 = "已审阅 0/4"
				wantFull1 = "已审阅 1/4"
				markTip = "标记为已审阅: internal/core/engine.go"
			}

			data := sampleChangesData()
			state := &changespanel.State{}
			opts := changespanel.Options{Prefs: &changespanel.Prefs{}}
			tt := newChangesTester(t, state, &data, &opts, 360, 700, theme.AppearanceDark, locale)

			// At 360 DIP and wide 780 DIP with normal scope, visible text is full localized label
			// (exact short "0/4" must NOT appear in Texts, proving Label did not mask a false positive).
			var fullWidth float32
			for _, w := range []float32{360, 780} {
				tt.Resize(w, 700)
				tt.Frame()
				tt.Frame()
				if !tt.HasExactText(wantFull0) || tt.HasExactText("0/4") {
					t.Fatalf("width %.0f expected visible full label %q without compact '0/4', texts=%v", w, wantFull0, tt.Texts())
				}
				node, ok := tt.AccessNamed(wantFull0)
				if !ok || node.Bounds.W <= 0 {
					t.Fatalf("width %.0f missing reviewed counter node %q", w, wantFull0)
				}
				fullWidth = node.Bounds.W
			}

			// Tight width with a long branch label degrades visually to compact "0/4"
			// with strictly narrower rendered box while keeping full accessible name and tooltip.
			data.BaseLabel = "release/2026-milestone-very-long-comparison-branch"
			data.HeadLabel = ""
			data.Scope = changespanel.ScopeBranch
			state.Refresh()
			tt.Resize(340, 700)
			tt.Frame()
			tt.Frame()
			if !tt.HasExactText("0/4") {
				t.Fatalf("long scope at 340 DIP should degrade reviewed label to compact '0/4', texts=%v", tt.Texts())
			}
			revNode, ok := tt.AccessNamed(wantFull0)
			if !ok || revNode.Name != wantFull0 || revNode.Description != "" {
				t.Fatalf("unexpected compact reviewed counter announcement for %q: ok=%v node=%+v", wantFull0, ok, revNode)
			}
			tt.MoveTo(revNode.Bounds.Center())
			tt.Advance(time.Second)
			if tip, ok := tt.AccessByRole(ui.RoleTooltip, wantFull0); !ok || tip.Offscreen {
				t.Fatalf("missing compact reviewed tooltip %q", wantFull0)
			}
			tt.MoveTo(ui.Point{})
			if revNode.Bounds.W >= fullWidth {
				t.Fatalf("compact reviewed counter width %.1f was not narrower than full width %.1f", revNode.Bounds.W, fullWidth)
			}
			optBtnName := "Panel options"
			if locale == "zh-Hans" {
				optBtnName = "面板选项"
			}
			optBtn, ok := tt.AccessByRole(ui.RoleMenuButton, optBtnName)
			if !ok || optBtn.Bounds.X+optBtn.Bounds.W > 340.5 {
				t.Fatalf("top bar overflowed at 340 DIP with long scope: ok=%v bounds=%+v", ok, optBtn.Bounds)
			}

			// Existing viewed logic stays unchanged: marking viewed increments to 1/4 and updates full label when wide.
			data.BaseLabel = "main"
			data.HeadLabel = "worktree"
			data.Scope = changespanel.ScopeUncommitted
			state.Refresh()
			tt.Resize(780, 700)
			tt.Frame()
			clickCenter(t, tt, ui.RoleToggleButton, markTip)
			if !tt.HasExactText(wantFull1) || tt.HasExactText("1/4") {
				t.Fatalf("after marking viewed expected visible full %q without compact '1/4', texts=%v", wantFull1, tt.Texts())
			}
			if !state.IsViewed("internal/core/engine.go", "rev-engine-1") {
				t.Fatal("viewed state was not recorded")
			}
			// Repeated width drags reuse cached reviewed count cleanly.
			for w := float32(340); w <= 780; w += 40 {
				tt.Resize(w, 700)
				tt.Frame()
			}
			if !tt.HasExactText(wantFull1) || tt.HasExactText("1/4") {
				t.Fatalf("after width drags expected visible full %q, texts=%v", wantFull1, tt.Texts())
			}
		})
	}
}

func TestChangesPanelDisabledBlocksToolbarWrap(t *testing.T) {
	data := sampleLongDeletedChangesData()
	state := &changespanel.State{}
	prefs := &changespanel.Prefs{}
	calls := 0
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		changespanel.Panel(state, ui.NewSignal(&data), changespanel.Options{
			Prefs:         prefs,
			OnPrefsChange: func(changespanel.Prefs) { calls++ },
		}).Disabled(true)
	}, 360, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	wrapBtn, ok := tt.AccessByRole(ui.RoleButton, "Wrap lines")
	if !ok || !wrapBtn.Disabled {
		t.Fatalf("expected disabled Wrap lines toolbar button: ok=%v disabled=%v", ok, wrapBtn.Disabled)
	}
	tt.ClickAt(wrapBtn.Bounds.Center())
	tt.Frame()
	if prefs.WrapLines || calls != 0 {
		t.Fatalf("disabled panel mutated WrapLines=%v calls=%d", prefs.WrapLines, calls)
	}
	_ = fmt.Sprint(calls)
}
