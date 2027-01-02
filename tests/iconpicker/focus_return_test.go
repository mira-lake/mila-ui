package iconpicker_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestIconPickerKeepFocusToolbarPreservesEditorFocus(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"})
	for _, action := range []string{"escape", "confirm"} {
		t.Run(action, func(t *testing.T) {
			value := ui.NewSignal("folder")
			st := iconpicker.NewState()
			text := ui.NewSignal("draft")
			var trigger, editor ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
					ui.Row().KeepFocus().Children(func() {
						trigger = iconpicker.Picker(value, st, iconpicker.Options{
							Label:   prop.Str("Icon"),
							Catalog: func() *iconpicker.Catalog { return cat },
						})
					})
					editor = ui.TextInput(text).Label("Editor").Style(s.Width(240), s.Height(32))
				})
			}, testkit.WithSize(480, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			editor.Focus()
			h.Frame()
			if !editor.Focused() {
				t.Fatal("editor did not receive initial focus")
			}

			click(t, h.Tester, ui.RolePopUpButton, "Icon")
			if !st.Open.Peek() {
				t.Fatal("icon picker did not open")
			}

			if action == "escape" {
				h.Key(0, ui.KeyEscape)
			} else {
				click(t, h.Tester, ui.RoleButton, "heart")
			}
			h.Advance(200 * time.Millisecond)

			if st.Open.Peek() {
				t.Fatalf("picker stayed open after %s", action)
			}
			if !editor.Focused() || trigger.Focused() {
				t.Fatalf("KeepFocus editor lost focus after %s: editorFocused=%t triggerFocused=%t",
					action, editor.Focused(), trigger.Focused())
			}
			if action == "confirm" && value.Peek() != "heart" {
				t.Fatalf("confirm did not update value: got %q", value.Peek())
			}
		})
	}
}

func TestIconPickerConfirmReentrancyOnTriggerFocus(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"})
	for _, mode := range []string{"disable", "unmount"} {
		t.Run(mode, func(t *testing.T) {
			value := ui.NewSignal("folder")
			st := iconpicker.NewState()
			disabled := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			changes := 0
			armed := false

			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					ui.Show(mounted, func() {
						trig := iconpicker.Picker(value, st, iconpicker.Options{
							Label:    prop.Str("Icon"),
							Catalog:  func() *iconpicker.Catalog { return cat },
							OnChange: func(string) { changes++ },
						}).Disabled(disabled)
						trig.OnFocus(func(on bool) {
							if !on || !armed {
								return
							}
							armed = false
							if mode == "disable" {
								disabled.Set(true)
							} else {
								mounted.Set(false)
							}
							ui.Flush()
						})
					})
				})
			}, testkit.WithSize(480, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			click(t, h.Tester, ui.RolePopUpButton, "Icon")
			if !st.Open.Peek() {
				t.Fatal("icon picker did not open")
			}
			armed = true

			click(t, h.Tester, ui.RoleButton, "heart")
			h.Frame()

			if st.Open.Peek() {
				t.Fatal("picker remained open")
			}
			if value.Peek() != "folder" || changes != 0 {
				t.Fatalf("confirm mutated value or fired OnChange after synchronous %s on trigger focus: value=%q changes=%d",
					mode, value.Peek(), changes)
			}
		})
	}
}

func TestIconPickerOnChangeFocusHandoff(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"})
	for _, openMode := range []string{"trigger", "programmatic"} {
		for _, handoff := range []string{"dest-focus", "dialog"} {
			t.Run(openMode+"/"+handoff, func(t *testing.T) {
				value := ui.NewSignal("folder")
				st := iconpicker.NewState()
				dialogOpen := ui.NewSignal(false)
				var ctx *ui.Context
				var trigger, dest, dialogBtn ui.Element

				h := testkit.New(t, func() {
					ctx = ui.Current()
					ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
						trigger = iconpicker.Picker(value, st, iconpicker.Options{
							Label:   prop.Str("Icon"),
							Catalog: func() *iconpicker.Catalog { return cat },
							OnChange: func(string) {
								if handoff == "dest-focus" {
									dest.Focus()
								} else {
									dialogOpen.Set(true)
								}
							},
						})
						dest = ui.Button("Destination")
						ui.Dialog(dialogOpen, func(ui.Element) {
							dialogBtn = ui.Button("Dialog Action").AutoFocus()
						})
					})
				}, testkit.WithSize(480, 480), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				if openMode == "trigger" {
					click(t, h.Tester, ui.RolePopUpButton, "Icon")
				} else {
					st.Open.Set(true)
					h.Frame()
				}
				if !st.Open.Peek() {
					t.Fatal("icon picker did not open")
				}

				click(t, h.Tester, ui.RoleButton, "heart")
				h.Advance(100 * time.Millisecond)

				if value.Peek() != "heart" || st.Open.Peek() {
					t.Fatalf("confirmation incomplete: value=%q open=%t", value.Peek(), st.Open.Peek())
				}
				if handoff == "dest-focus" {
					if !dest.Focused() || trigger.Focused() {
						t.Fatalf("OnChange dest.Focus() clobbered: destFocused=%t triggerFocused=%t",
							dest.Focused(), trigger.Focused())
					}
				} else {
					if !dialogOpen.Peek() || !dialogBtn.Focused() || !ctx.FocusInOverlay() || trigger.Focused() {
						t.Fatalf("OnChange dialog handoff clobbered: dialogOpen=%t dialogBtnFocused=%t inOverlay=%t triggerFocused=%t",
							dialogOpen.Peek(), dialogBtn.Focused(), ctx.FocusInOverlay(), trigger.Focused())
					}
				}
			})
		}
	}
}

func TestIconPickerUnfocusedProgrammaticOpenRestoresTrigger(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"})
	for _, action := range []string{"escape", "confirm", "confirm-same"} {
		t.Run(action, func(t *testing.T) {
			value := ui.NewSignal("folder")
			st := iconpicker.NewState()
			var trigger ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					trigger = iconpicker.Picker(value, st, iconpicker.Options{
						Label:   prop.Str("Icon"),
						Catalog: func() *iconpicker.Catalog { return cat },
					})
				})
			}, testkit.WithSize(480, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			st.Open.Set(true)
			h.Frame()
			if !st.Open.Peek() {
				t.Fatal("programmatic open failed")
			}

			switch action {
			case "escape":
				h.Key(0, ui.KeyEscape)
			case "confirm":
				click(t, h.Tester, ui.RoleButton, "heart")
			case "confirm-same":
				click(t, h.Tester, ui.RoleButton, "folder")
			}
			h.Advance(100 * time.Millisecond)

			if st.Open.Peek() {
				t.Fatalf("picker stayed open after %s", action)
			}
			if !trigger.Focused() {
				t.Fatalf("unfocused programmatic open did not restore trigger focus after %s", action)
			}
		})
	}
}

func TestIconPickerConfirmReentrancyAncestorHiddenOnTriggerFocus(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"})
	for _, reduce := range []bool{false, true} {
		name := "motion"
		if reduce {
			name = "reduced"
		}
		t.Run(name, func(t *testing.T) {
			value := ui.NewSignal("folder")
			st := iconpicker.NewState()
			hidden := ui.NewSignal(false)
			changes := 0
			armed := false

			h := testkit.New(t, func() {
				ui.Column().Hidden(hidden).Style(s.Padding(16)).Children(func() {
					trig := iconpicker.Picker(value, st, iconpicker.Options{
						Label:    prop.Str("Icon"),
						Catalog:  func() *iconpicker.Catalog { return cat },
						OnChange: func(string) { changes++ },
					})
					trig.OnFocus(func(on bool) {
						if !on || !armed {
							return
						}
						armed = false
						hidden.Set(true)
						ui.Flush()
					})
				})
			}, testkit.WithSize(480, 480), testkit.WithReduceMotion(reduce))
			h.SetLocale("en")

			click(t, h.Tester, ui.RolePopUpButton, "Icon")
			if !st.Open.Peek() {
				t.Fatal("icon picker did not open")
			}
			armed = true

			click(t, h.Tester, ui.RoleButton, "heart")
			h.Frame()

			if st.Open.Peek() {
				t.Fatal("picker remained open")
			}
			if value.Peek() != "folder" || changes != 0 {
				t.Fatalf("confirm mutated value or fired OnChange after ancestor Hidden(true) on trigger focus: value=%q changes=%d",
					value.Peek(), changes)
			}
		})
	}
}

func TestIconPickerProgrammaticOpenConfirmReentrancyOnTriggerFocus(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"})
	for _, reduce := range []bool{false, true} {
		motionName := "motion"
		if reduce {
			motionName = "reduced"
		}
		for _, mode := range []string{"disable", "unmount", "hide"} {
			t.Run(motionName+"/"+mode, func(t *testing.T) {
				value := ui.NewSignal("folder")
				st := iconpicker.NewState()
				disabled := ui.NewSignal(false)
				mounted := ui.NewSignal(true)
				hidden := ui.NewSignal(false)
				changes := 0
				armed := false

				h := testkit.New(t, func() {
					ui.Column().Hidden(hidden).Style(s.Padding(16)).Children(func() {
						ui.Show(mounted, func() {
							trig := iconpicker.Picker(value, st, iconpicker.Options{
								Label:    prop.Str("Icon"),
								Catalog:  func() *iconpicker.Catalog { return cat },
								OnChange: func(string) { changes++ },
							}).Disabled(disabled)
							trig.OnFocus(func(on bool) {
								if !on || !armed {
									return
								}
								armed = false
								switch mode {
								case "disable":
									disabled.Set(true)
								case "unmount":
									mounted.Set(false)
								case "hide":
									hidden.Set(true)
								}
								ui.Flush()
							})
						})
					})
				}, testkit.WithSize(480, 480), testkit.WithReduceMotion(reduce))
				h.SetLocale("en")

				st.Open.Set(true)
				h.Frame()
				if !st.Open.Peek() {
					t.Fatal("programmatic open failed")
				}
				armed = true

				click(t, h.Tester, ui.RoleButton, "heart")
				h.Frame()

				if st.Open.Peek() {
					t.Fatal("picker remained open")
				}
				if value.Peek() != "folder" || changes != 0 {
					t.Fatalf("programmatic confirm mutated value or fired OnChange after %s on trigger focus: value=%q changes=%d",
						mode, value.Peek(), changes)
				}
			})
		}
	}
}

func TestIconPickerConfirmReentrancyHostMutationOnTriggerFocus(t *testing.T) {
	full := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"}, iconpicker.Entry{Name: "star"})
	folderOnly := makeCatalog(t, iconpicker.Entry{Name: "folder"})
	equivalent := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"}, iconpicker.Entry{Name: "star"})

	for _, reduce := range []bool{false, true} {
		motionName := "motion"
		if reduce {
			motionName = "reduced"
		}
		for _, mode := range []string{"write-value", "swap-catalog-remove", "reopen", "swap-catalog-equivalent"} {
			t.Run(motionName+"/"+mode, func(t *testing.T) {
				value := ui.NewSignal("folder")
				st := iconpicker.NewState()
				catalog := ui.NewSignal(full)
				changes := 0
				armed := false

				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						trig := iconpicker.Picker(value, st, iconpicker.Options{
							Label:    prop.Str("Icon"),
							Catalog:  catalog.Get,
							OnChange: func(string) { changes++ },
						})
						trig.OnFocus(func(on bool) {
							if !on || !armed {
								return
							}
							armed = false
							switch mode {
							case "write-value":
								value.Set("star")
							case "swap-catalog-remove":
								catalog.Set(folderOnly)
							case "reopen":
								st.Open.Set(true)
							case "swap-catalog-equivalent":
								catalog.Set(equivalent)
							}
							ui.Flush()
						})
					})
				}, testkit.WithSize(480, 480), testkit.WithReduceMotion(reduce))
				h.SetLocale("en")

				click(t, h.Tester, ui.RolePopUpButton, "Icon")
				if !st.Open.Peek() {
					t.Fatal("icon picker did not open")
				}
				armed = true

				click(t, h.Tester, ui.RoleButton, "heart")
				h.Frame()

				switch mode {
				case "write-value":
					if value.Peek() != "star" || changes != 0 {
						t.Fatalf("stale confirm overwrote host value: value=%q changes=%d", value.Peek(), changes)
					}
				case "swap-catalog-remove":
					if value.Peek() != "folder" || changes != 0 {
						t.Fatalf("stale confirm committed removed catalog icon: value=%q changes=%d", value.Peek(), changes)
					}
				case "reopen":
					if value.Peek() != "folder" || changes != 0 || !st.Open.Peek() {
						t.Fatalf("stale confirm committed across reopen: value=%q changes=%d open=%t", value.Peek(), changes, st.Open.Peek())
					}
				case "swap-catalog-equivalent":
					if value.Peek() != "heart" || changes != 1 || st.Open.Peek() {
						t.Fatalf("equivalent catalog snapshot rejected valid confirm: value=%q changes=%d open=%t", value.Peek(), changes, st.Open.Peek())
					}
				}
			})
		}
	}
}
