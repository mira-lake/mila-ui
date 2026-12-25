package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInformationListCatalogAndNativeRoutes(t *testing.T) {
	for index, id := range listIDs {
		code := fmt.Sprintf("List-%02d", index+1)
		if index == 3 {
			code = "Timeline-01"
		}
		e, ok := LookupCatalogCode(code)
		if !ok || e.ID != id || e.Index != 500+index {
			t.Fatalf("registration: %+v", e)
		}
		want := compiledExample(code)
		if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view() {\n"+want+"\n}", parser.AllErrors); err != nil {
			t.Fatal(err)
		}
		for _, language := range []string{"zh-Hans", "en"} {
			st := New()
			st.locale = language
			detail := st.listSections(index)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				st.Close()
				t.Fatalf("%s (%s): expected static compiled example", code, language)
			}
			st.Close()
			for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
				for _, width := range []int{390, 1280} {
					if mode == theme.AppearanceBlack && width == 390 {
						continue
					}
					t.Run(fmt.Sprintf("%s/%s/%s/%d", code, language, mode, width), func(t *testing.T) {
						s := New()
						defer s.Close()
						s.ComponentsOnly = true
						s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
						s.RestoreBrowserLocation("#components/" + code)
						tt := newGalleryTester(t, s.View, float32(width), 900)
						tt.SetLocale(language)
						tt.Advance(time.Second)
						if !tt.HasText(code) {
							t.Fatal("missing code")
						}
						name, ok := tt.AccessByRole(ui.RoleButton, listCopy(language, "Name0"))
						if !ok || name.Bounds.W < 40 || name.Bounds.Y > 600 || name.Bounds.X+name.Bounds.W > float32(width) {
							t.Fatalf("first viewport title: %+v", name)
						}
						if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
							if err := os.MkdirAll(dir, 0755); err != nil {
								t.Fatal(err)
							}
							shot(t, tt, fmt.Sprintf("%s-%s-%d-%s", code, language, width, mode))
						}
					})
				}
			}
		}
	}
}

func TestInformationListWindowAndIndependentInstances(t *testing.T) {
	s := New()
	defer s.Close()
	d := &s.Lists.Forms[2]
	tt := newGalleryTester(t, func() { renderInformationList(2, d, false) }, 390, 420)
	tt.SetLocale("en")
	if _, ok := tt.Find(listCopy("en", "Name7")); ok {
		t.Fatal("hidden record exposed")
	}
	mustClick(t, tt, "3 more")
	if !d.Expanded.Peek() {
		t.Fatal("expansion failed")
	}
	mustClick(t, tt, "Show less")
	if d.Expanded.Peek() {
		t.Fatal("collapse failed")
	}
	s.Lists.Modules[2].ensure()
	s.Lists.Previews[2].ensure()
	if s.Lists.Modules[2].Expanded.Peek() || s.Lists.Previews[2].Expanded.Peek() {
		t.Fatal("instances shared expansion")
	}
	// Actions and names are separate native targets.
	a := &s.Lists.Forms[1]
	tt = newGalleryTester(t, func() { renderInformationList(1, a, false) }, 390, 220)
	tt.SetLocale("en")
	mustClick(t, tt, "Pin item · Design notes")
	if a.Pinned.Peek() != "item-0" || a.Selected.Peek() != "" || a.Activated.Peek() != "" {
		t.Fatal("pin leaked into selection/activation")
	}
	name, _ := tt.AccessByRole(ui.RoleButton, "Design notes")
	tt.ClickAt(ui.Point{X: name.Bounds.X + name.Bounds.W/2, Y: name.Bounds.Y + name.Bounds.H/2})
	if a.Activated.Peek() != "item-0" || a.Selected.Peek() != "" {
		t.Fatal("primary action was not independent")
	}
	if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("Native MyGo Tester list/timeline evidence at narrow/wide widths, in English/Chinese and both themes. This is native rendering/input evidence; Web artifacts and user acceptance are separate.\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInformationListActionKeysOnRoutes(t *testing.T) {
	for _, form := range []struct {
		index int
		code  string
	}{{1, "List-02"}, {3, "Timeline-01"}} {
		t.Run(form.code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + form.code)
			d := &s.Lists.Forms[form.index]
			d.ensure()
			d.Selected.Set("item-1")
			tt := newGalleryTester(t, s.View, 1280, 900)
			tt.SetLocale("en")
			tt.Advance(time.Second)
			mustClick(t, tt, "Pin item · Design notes")
			for _, step := range []struct {
				key  ui.Key
				want string
			}{{ui.KeyEnter, ""}, {ui.KeySpace, "item-0"}} {
				tt.Key(0, step.key)
				if d.Pinned.Peek() != step.want || d.Selected.Peek() != "item-1" || d.Activated.Peek() != "" {
					t.Fatalf("key %v leaked or missed action: pinned=%q selected=%q activated=%q", step.key, d.Pinned.Peek(), d.Selected.Peek(), d.Activated.Peek())
				}
			}
		})
	}
}

func TestInformationListPinFocusAndLiveSettings(t *testing.T) {
	var d listDemo
	tt := newGalleryTester(t, func() { renderInformationList(1, &d, false) }, 700, 400)
	tt.SetLocale("en")
	mustClick(t, tt, "Pin item · Design notes")
	if a, ok := tt.AccessByRole(ui.RoleButton, "Unpin item · Design notes"); !ok || !a.Focused {
		t.Fatalf("pin changed the action target: %+v", a)
	}
	d.Wide.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if d.Pinned.Peek() != "" || d.Selected.Peek() != "" || d.Activated.Peek() != "" {
		t.Fatal("resizing lost the focused pin action")
	}
	tt.Key(0, ui.KeySpace)
	if d.Pinned.Peek() != "item-0" {
		t.Fatal("Space did not toggle the pin exactly once")
	}
	d.Renamed.Set(true)
	tt.Frame()
	if !tt.HasText(listCopy("en", "Renamed")) {
		t.Fatal("rename did not reach the live row")
	}
}

func TestInformationListInlineActivationReceiptAndSelectionSeparation(t *testing.T) {
	for _, tc := range []struct {
		index int
		code  string
	}{{0, "List-01"}, {1, "List-02"}} {
		for _, lang := range []string{"en", "zh-Hans"} {
			t.Run(tc.code+"/"+lang, func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/" + tc.code)
				tt := newGalleryTester(t, s.View, 1440, 900)
				tt.SetLocale(lang)
				tt.Advance(time.Second)

				d := &s.Lists.Forms[tc.index]
				lst, ok := tt.AccessByRole(ui.RoleList, listCopy(lang, fmt.Sprintf("Title%d", tc.index)))
				if !ok {
					t.Fatal("missing list")
				}
				settingsHdr, ok := tt.Find(galleryText(lang, "documentExample01"))
				if !ok {
					t.Fatal("missing Settings heading")
				}
				removeBtn, ok := tt.AccessByRole(ui.RoleButton, listCopy(lang, "Remove"))
				if !ok {
					t.Fatal("missing Remove selection button")
				}
				initialReceipt := listCopy(lang, "Activated") + ": " + listCopy(lang, "None")
				receiptBefore, ok := tt.Find(initialReceipt)
				if !ok {
					t.Errorf("expected fixed initial activation receipt %q below list", initialReceipt)
				} else {
					if receiptBefore.Y < lst.Bounds.Y+lst.Bounds.H || receiptBefore.Y >= settingsHdr.Y {
						t.Errorf("initial activation receipt Y=%.1f not placed between list bottom %.1f and Settings Y=%.1f",
							receiptBefore.Y, lst.Bounds.Y+lst.Bounds.H, settingsHdr.Y)
					}
				}
				if !removeBtn.Disabled {
					t.Errorf("Remove selection button should be disabled when nothing is selected")
				}

				targetTitle := listCopy(lang, "Name1")
				rowBtn, ok := tt.AccessByRole(ui.RoleButton, targetTitle)
				if !ok {
					t.Fatalf("missing row title button %q", targetTitle)
				}
				tt.ClickAt(rowBtn.Bounds.Center())
				tt.Frame()

				if d.Activated.Peek() != "item-1" || d.Selected.Peek() != "" {
					t.Fatalf("title activation should not mutate persistent selection: activated=%q selected=%q", d.Activated.Peek(), d.Selected.Peek())
				}
				removeBtnAfter, _ := tt.AccessByRole(ui.RoleButton, listCopy(lang, "Remove"))
				if !removeBtnAfter.Disabled {
					t.Errorf("Remove selection should remain disabled after activation-only click")
				}
				activeReceipt := listCopy(lang, "Activated") + ": " + targetTitle
				receiptAfter, ok := tt.Find(activeReceipt)
				settingsAfter, _ := tt.Find(galleryText(lang, "documentExample01"))
				if !ok {
					t.Errorf("missing updated activation receipt %q", activeReceipt)
				} else {
					if receiptAfter.Y < lst.Bounds.Y+lst.Bounds.H || receiptAfter.Y >= settingsAfter.Y {
						t.Errorf("updated activation receipt Y=%.1f not between list bottom %.1f and Settings Y=%.1f",
							receiptAfter.Y, lst.Bounds.Y+lst.Bounds.H, settingsAfter.Y)
					}
					if ok && !receiptBefore.Empty() {
						if diff := receiptAfter.Y - receiptBefore.Y; diff < -1 || diff > 1 {
							t.Errorf("activation receipt shifted vertically: before=%.1f after=%.1f", receiptBefore.Y, receiptAfter.Y)
						}
					}
				}
				if diff := settingsAfter.Y - settingsHdr.Y; diff < -1 || diff > 1 {
					t.Errorf("Settings shifted vertically on activation: before=%.1f after=%.1f", settingsHdr.Y, settingsAfter.Y)
				}
				// Activation receipt must not duplicate below Settings.
				receiptCount := 0
				for _, txt := range tt.Texts() {
					if txt == activeReceipt {
						receiptCount++
					}
				}
				if receiptCount != 1 {
					t.Errorf("expected exactly 1 activation receipt, got %d", receiptCount)
				}
				// Persistent selection stays separate and enables Remove selection.
				d.Selected.Set("item-2")
				tt.Frame()
				removeEnabled, _ := tt.AccessByRole(ui.RoleButton, listCopy(lang, "Remove"))
				if removeEnabled.Disabled {
					t.Errorf("Remove selection should enable once a persistent selection exists")
				}
				selectedFeedback := listCopy(lang, "Selected") + ": " + listCopy(lang, "Name2")
				if !tt.HasText(selectedFeedback) || !tt.HasText(activeReceipt) {
					t.Errorf("selection and activation receipts should stay distinct: selected=%t activated=%t",
						tt.HasText(selectedFeedback), tt.HasText(activeReceipt))
				}
				for _, action := range []string{"Remove", "Clear"} {
					if action == "Clear" {
						d.Selected.Set("item-1")
						tt.Frame()
					}
					mustClick(t, tt, listCopy(lang, action))
					remove, ok := tt.AccessByRole(ui.RoleButton, listCopy(lang, "Remove"))
					if !ok || !remove.Disabled || d.Selected.Peek() != "" {
						t.Fatalf("%s left a stale selection or enabled action: %q %+v", action, d.Selected.Peek(), remove)
					}
				}
			})
		}
	}
}

func TestInformationListWindowLocateFeedback(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.locale = lang
			s.RestoreBrowserLocation("#components/List-03")
			tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
			tt.SetLocale(lang)
			tt.Frame()

			lastName := listCopy(lang, "Name7")
			if _, ok := tt.Find(lastName); ok {
				t.Fatalf("collapsed List-03 should hide %q initially", lastName)
			}
			locateBtn, ok := tt.AccessByRole(ui.RoleButton, listCopy(lang, "Locate"))
			if !ok {
				t.Fatalf("missing locate button %q", listCopy(lang, "Locate"))
			}

			// First click (from collapsed): expands, reveals last item, shows located status.
			tt.ClickAt(ui.Point{X: locateBtn.Bounds.X + locateBtn.Bounds.W - 4, Y: locateBtn.Bounds.Center().Y})
			tt.Frame()
			if !s.Lists.Forms[2].Expanded.Peek() {
				t.Fatal("locate button did not expand collapsed list")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, lastName); !ok {
				t.Fatalf("last item %q not visible after locate", lastName)
			}
			wantFirst := listCopy(lang, "Located") + ": " + lastName
			status1, ok := tt.AccessByRole(ui.RoleStatus, wantFirst)
			if !ok {
				t.Fatalf("missing locate status %q; texts=%v", wantFirst, tt.Texts())
			}
			_ = status1

			// Second click (already expanded): updates status to note the list was already expanded.
			locateBtn2, ok := tt.AccessByRole(ui.RoleButton, listCopy(lang, "Locate"))
			if !ok {
				t.Fatalf("missing locate button on repeat click")
			}
			tt.ClickAt(ui.Point{X: locateBtn2.Bounds.X + 4, Y: locateBtn2.Bounds.Center().Y})
			tt.Frame()
			wantAlready := listCopy(lang, "Located") + ": " + lastName + " · " + listCopy(lang, "LocatedExpanded")
			if _, ok := tt.AccessByRole(ui.RoleStatus, wantAlready); !ok {
				t.Fatalf("missing already-expanded locate status %q; texts=%v", wantAlready, tt.Texts())
			}

			// Collapsing clears the locate receipt.
			collapseLabel := "Show less"
			if lang == "zh-Hans" {
				collapseLabel = "收起"
			}
			mustClick(t, tt, collapseLabel)
			if _, ok := tt.AccessByRole(ui.RoleStatus, wantAlready); ok {
				t.Fatal("collapsing list left stale locate status")
			}
		})
	}
}
