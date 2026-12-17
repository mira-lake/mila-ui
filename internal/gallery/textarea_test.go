package gallery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTextAreaSampleFillAndGrowingTopPinned(t *testing.T) {
	for _, tc := range []struct {
		code, id string
		grows    bool
	}{
		{"TextArea-01", "textarea-fixed", false},
		{"TextArea-02", "textarea-auto", true},
	} {
		for _, width := range []float32{1440, 390} {
			for _, lang := range []string{"en", "zh-Hans"} {
				t.Run(fmt.Sprintf("%s/%s/%.0f", tc.code, lang, width), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly = true
					s.RestoreBrowserLocation("#components/" + tc.code)
					tt := newGalleryTester(t, s.View, width, 960)
					tt.SetLocale(lang)

					fieldLabel := galleryText(lang, "textAreaLabel")
					fillLabel := floatInputCopy(lang, "Prefill")
					clearLabel := floatInputCopy(lang, "Clear")
					disableLabel := galleryText(lang, "inputSections01")

					beforeField, ok := tt.AccessByRole(ui.RoleTextField, fieldLabel)
					if !ok || beforeField.Bounds.H <= 0 {
						t.Fatalf("missing textarea %q", fieldLabel)
					}
					beforeSettings, ok := tt.AccessByRole(ui.RoleCheckBox, disableLabel)
					if !ok {
						t.Fatalf("missing settings checkbox %q", disableLabel)
					}
					clearBtn, ok := tt.AccessByRole(ui.RoleButton, clearLabel)
					if !ok || !clearBtn.Disabled {
						t.Fatalf("clear button should start disabled when empty: ok=%v acc=%+v", ok, clearBtn)
					}

					mustClick(t, tt, fillLabel)
					d := inputExampleState(&s.InputFamily.Examples, tc.id)
					wantSample := galleryText(lang, "textDiffSample2Before")
					if d.Value.Peek() != wantSample || strings.Count(d.Value.Peek(), "\n") != 5 {
						t.Fatalf("sample value = %q (newlines=%d), want 6-line %q", d.Value.Peek(), strings.Count(d.Value.Peek(), "\n"), wantSample)
					}

					filledField, _ := tt.AccessByRole(ui.RoleTextField, fieldLabel)
					filledSettings, _ := tt.AccessByRole(ui.RoleCheckBox, disableLabel)
					assertStableY(t, tc.code+" top edge on fill", beforeField.Bounds.Y, filledField.Bounds.Y)
					assertStableY(t, tc.code+" settings on fill", beforeSettings.Bounds.Y, filledSettings.Bounds.Y)
					if tc.grows {
						if filledField.Bounds.H <= beforeField.Bounds.H+20 {
							t.Fatalf("growing textarea did not grow on 6-line fill: before=%g after=%g", beforeField.Bounds.H, filledField.Bounds.H)
						}
					} else {
						if diff := filledField.Bounds.H - beforeField.Bounds.H; diff < -0.5 || diff > 0.5 {
							t.Fatalf("fixed textarea changed height on 6-line fill: before=%g after=%g", beforeField.Bounds.H, filledField.Bounds.H)
						}
					}

					other := "en"
					if lang == "en" {
						other = "zh-Hans"
					}
					tt.SetLocale(other)
					if d.Value.Peek() != wantSample {
						t.Fatalf("locale switch altered existing draft: got %q", d.Value.Peek())
					}
					if _, ok := tt.AccessByRole(ui.RoleButton, floatInputCopy(other, "Prefill")); !ok {
						t.Fatalf("fill button did not translate to %s", other)
					}
					clearBtn, ok = tt.AccessByRole(ui.RoleButton, floatInputCopy(other, "Clear"))
					if !ok || clearBtn.Disabled {
						t.Fatalf("clear button should be enabled after fill: ok=%v acc=%+v", ok, clearBtn)
					}
					switchedField, _ := tt.AccessByRole(ui.RoleTextField, galleryText(other, "textAreaLabel"))
					switchedSettings, _ := tt.AccessByRole(ui.RoleCheckBox, galleryText(other, "inputSections01"))

					mustClick(t, tt, floatInputCopy(other, "Clear"))
					if d.Value.Peek() != "" {
						t.Fatalf("clear button did not empty textarea: %q", d.Value.Peek())
					}
					clearedField, _ := tt.AccessByRole(ui.RoleTextField, galleryText(other, "textAreaLabel"))
					clearedSettings, _ := tt.AccessByRole(ui.RoleCheckBox, galleryText(other, "inputSections01"))
					assertStableY(t, tc.code+" top edge after clear in "+other, switchedField.Bounds.Y, clearedField.Bounds.Y)
					assertStableY(t, tc.code+" settings after clear in "+other, switchedSettings.Bounds.Y, clearedSettings.Bounds.Y)

					if tc.grows {
						// Typing 8 lines should also keep the top edge and settings pinned.
						mustClick(t, tt, galleryText(other, "textAreaLabel"))
						tt.Type("One\nTwo\nThree\nFour\nFive\nSix\nSeven\nEight")
						eightField, _ := tt.AccessByRole(ui.RoleTextField, galleryText(other, "textAreaLabel"))
						eightSettings, _ := tt.AccessByRole(ui.RoleCheckBox, galleryText(other, "inputSections01"))
						assertStableY(t, tc.code+" top edge at 8 lines in "+other, switchedField.Bounds.Y, eightField.Bounds.Y)
						assertStableY(t, tc.code+" settings at 8 lines in "+other, switchedSettings.Bounds.Y, eightSettings.Bounds.Y)
						if eightField.Bounds.H <= filledField.Bounds.H {
							t.Fatalf("growing textarea did not expand past 6 lines: 6L=%g 8L=%g", filledField.Bounds.H, eightField.Bounds.H)
						}
					}
				})
			}
		}
	}
}
