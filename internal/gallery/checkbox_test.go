package gallery

import (
	"go/parser"
	"go/token"
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func choiceValues(values [5]*ui.Signal[bool]) (result [5]bool) {
	for i, v := range values {
		result[i] = v.Peek()
	}
	return result
}

func TestCheckboxCatalogIndependentExamplesAndMatchingCode(t *testing.T) {
	for index, id := range checkboxIDs {
		entry, ok := lookupCatalogKeyForTest(id)
		if !ok || entry.Legacy {
			t.Fatalf("missing %s", id)
		}
		group := "选择与日期"

		if navigationGroup(entry) != group {
			t.Fatal("classification")
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
			tt := newGalleryTester(t, s.View, float32(width), 844)
			if !tt.HasText(galleryText("zh-Hans", "checkUsage")) {
				t.Fatalf("%s not visible", id)
			}
			d := &s.Checkboxes.Forms[index]
			before := choiceValues(d.Values)
			if err := tt.Click(galleryText("zh-Hans", "checkDisable")); err != nil {
				t.Fatal(err)
			}
			if !d.Disabled.Peek() || choiceValues(d.Values) != before || s.Checkboxes.Forms[(index+1)%6].Disabled.Peek() {
				t.Fatal("disabled setting reset/leaked")
			}
			detail := s.checkboxDetail(index)
			code := detail.resolveCode()
			want := compiledExample(checkboxCodes[index])
			if detail.BuildCode != nil || code != want {
				t.Fatalf("%s expected static compiled example, dynamic=%v\ngot:\n%s\nwant:\n%s", checkboxCodes[index], detail.BuildCode != nil, code, want)
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			s.locale = "en"
			tt.SetLocale("en")
			tt.Frame()
			if choiceValues(d.Values) != before {
				t.Fatal("locale reset choices")
			}
			if got := s.checkboxDetail(index).resolveCode(); got != want {
				t.Fatalf("%s snippet changed under English locale", checkboxCodes[index])
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestCheckboxDirectoryPreviewsFitTheirSlots(t *testing.T) {
	s := New()
	defer s.Close()
	for _, width := range []int{208, 310} {
		for _, id := range checkboxIDs {
			e, _ := lookupCatalogKeyForTest(id)
			tt := newGalleryTester(t, func() {
				ui.Column().Style(style.Width(float32(width)), style.Height(152), style.Overflow(style.Clip)).Children(func() { s.browserPreview(e) })
			}, float32(width), 152)
			for _, label := range []string{"checkLabel", "checkDescriptionLabel", "checkFavorite", "checkBookmark", "checkColor0", "checkColor1", "checkColor2", "checkColor3", "checkColor4", "checkAllLabel", "checkParentLabel", "checkDelivery", "checkMail", "checkDesktop"} {
				if a, ok := tt.AccessByRole(ui.RoleCheckBox, galleryText("zh-Hans", label)); ok {
					if a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width)+.1 || a.Bounds.Y+a.Bounds.H > 152.1 {
						t.Fatalf("%s at%d clipped %s %+v", id, width, label, a.Bounds)
					}
				}
			}
			tt.Close()
		}
	}
}

func TestCheckboxGroupChildrenShareDesktopRow(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CheckboxGroup-01")
	tt := newGalleryTester(t, s.View, 1440, 900)
	for _, locale := range []string{"zh-Hans", "en"} {
		tt.SetLocale(locale)
		tt.Frame()
		var prev ui.Rect
		for _, key := range []string{"checkMail", "checkDesktop", "checkLocked"} {
			_, r := requireControlInViewport(t, tt, ui.RoleCheckBox, galleryText(locale, key), 1440, 900)
			if prev.W > 0 && (r.Y != prev.Y || r.X < prev.X+prev.W) {
				t.Fatalf("%s: %s wrapped or overlapped its neighbor: %v then %v", locale, key, prev, r)
			}
			prev = r
		}
	}
}

func TestCheckboxNestedReorderKeepsLockedLeafAndIndependentModels(t *testing.T) {
	family := new(checkboxFamily).ensure()
	d := &family.Forms[5]
	tt := newGalleryTester(t, func() { renderCheckbox(5, d) }, 480, 360)
	d.Reversed.Set(true)
	tt.Frame()
	parent := galleryText("zh-Hans", "checkParentLabel")
	for _, want := range []bool{true, false} {
		mustClick(t, tt, parent)
		if got := choiceValues(d.Values); got != [5]bool{want, want, want, true, false} {
			t.Fatalf("parent changed a locked leaf or missed a child: %v", got)
		}
		if a, ok := tt.AccessByRole(ui.RoleCheckBox, galleryText("zh-Hans", "checkLocked")); !ok || !a.Checked || !a.Disabled {
			t.Fatalf("locked leaf lost its semantics: %+v", a)
		}
	}
	if choiceValues(family.Modules[5].Values) != checkboxDefaults(5) || choiceValues(family.Previews[5].Values) != checkboxDefaults(5) {
		t.Fatal("nested changes crossed presentation boundaries")
	}
}

func TestCheckboxBasicAlignsInteractiveAndLockedBoxes(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			name := locale + "-ltr"
			if dir == ui.RightToLeft {
				name = locale + "-rtl"
			}
			t.Run(name, func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.locale = locale
				s.RestoreBrowserLocation("#components/Checkbox-01")
				tt := newGalleryTester(t, s.View, 1440, 900)
				tt.SetLocale(locale)
				tt.SetDirection(dir)
				tt.Frame()

				mainBox, ok := tt.AccessByRole(ui.RoleCheckBox, galleryText(locale, "checkLabel"))
				if !ok {
					t.Fatal("missing primary checkbox")
				}
				lockedOn, ok := tt.AccessByRole(ui.RoleCheckBox, galleryText(locale, "checkDisabledOn"))
				if !ok || !lockedOn.Checked || !lockedOn.Disabled {
					t.Fatalf("unexpected locked-on checkbox: ok=%v %+v", ok, lockedOn)
				}
				lockedOff, ok := tt.AccessByRole(ui.RoleCheckBox, galleryText(locale, "checkDisabledOff"))
				if !ok || lockedOff.Checked || !lockedOff.Disabled {
					t.Fatalf("unexpected locked-off checkbox: ok=%v %+v", ok, lockedOff)
				}
				if !tt.HasText(galleryText(locale, "checkStates")) {
					t.Fatal("missing disabled-states heading")
				}
				leading := func(r ui.Rect) float32 {
					if dir == ui.RightToLeft {
						return r.X + r.W
					}
					return r.X
				}
				mEdge, onEdge, offEdge := leading(mainBox.Bounds), leading(lockedOn.Bounds), leading(lockedOff.Bounds)
				t.Logf("leading edges: main=%.2f lockedOn=%.2f lockedOff=%.2f (y: %.2f, %.2f, %.2f)",
					mEdge, onEdge, offEdge, mainBox.Bounds.Y, lockedOn.Bounds.Y, lockedOff.Bounds.Y)
				if math.Abs(float64(mEdge-onEdge)) > 0.5 || math.Abs(float64(mEdge-offEdge)) > 0.5 {
					t.Fatalf("checkboxes do not share leading edge: main=%.2f lockedOn=%.2f lockedOff=%.2f",
						mEdge, onEdge, offEdge)
				}
				if !(mainBox.Bounds.Y < lockedOn.Bounds.Y && lockedOn.Bounds.Y < lockedOff.Bounds.Y) {
					t.Fatalf("unexpected vertical order: main=%.2f lockedOn=%.2f lockedOff=%.2f",
						mainBox.Bounds.Y, lockedOn.Bounds.Y, lockedOff.Bounds.Y)
				}
				// Interactive checkbox still toggles independently without affecting locked samples.
				mustClick(t, tt, galleryText(locale, "checkLabel"))
				if s.Checkboxes.Forms[0].Values[0].Peek() {
					t.Fatal("primary checkbox did not toggle off")
				}
				if a, ok := tt.AccessByRole(ui.RoleCheckBox, galleryText(locale, "checkDisabledOn")); !ok || !a.Checked || !a.Disabled {
					t.Fatalf("locked-on checkbox changed after primary toggle: %+v", a)
				}
			})
		}
	}
}

func requireControlInViewport(t *testing.T, tt *ui.Tester, role ui.AccessRole, label string, viewportW, viewportH float32) (ui.AccessInfo, ui.Rect) {
	t.Helper()
	info, ok := tt.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q at %.0fx%.0f", role, label, viewportW, viewportH)
	}
	full, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing full bounds for %q at %.0fx%.0f", label, viewportW, viewportH)
	}
	if full.W <= 0 || full.H <= 0 {
		t.Fatalf("%q has empty full bounds at %.0fx%.0f: %+v", label, viewportW, viewportH, full)
	}
	if full.X < 0 || full.Y < 0 || full.X+full.W > viewportW+0.5 || full.Y+full.H > viewportH+0.5 {
		t.Fatalf("%q overflowed viewport %.0fx%.0f: full=%+v visible=%+v", label, viewportW, viewportH, full, info.Bounds)
	}
	if info.Offscreen ||
		math.Abs(float64(info.Bounds.X-full.X)) > 0.5 ||
		math.Abs(float64(info.Bounds.Y-full.Y)) > 0.5 ||
		math.Abs(float64(info.Bounds.W-full.W)) > 0.5 ||
		math.Abs(float64(info.Bounds.H-full.H)) > 0.5 {
		t.Fatalf("%q was clipped at %.0fx%.0f: offscreen=%t full=%+v visible=%+v", label, viewportW, viewportH, info.Offscreen, full, info.Bounds)
	}
	return info, full
}

func TestCheckboxColoredSingleRowOnDesktopAndWrapsWhenNarrow(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = locale
			s.RestoreBrowserLocation("#components/Checkbox-03")
			tt := newGalleryTester(t, s.View, 1024, 900)
			tt.SetLocale(locale)

			var labels [5]string
			for i := range labels {
				labels[i] = galleryText(locale, "checkColor"+string(rune('0'+i)))
			}

			for _, width := range []float32{1024, 1280, 1440} {
				tt.Resize(width, 900)
				tt.Frame()

				var boxes [5]ui.Rect
				for i, label := range labels {
					_, full := requireControlInViewport(t, tt, ui.RoleCheckBox, label, width, 900)
					boxes[i] = full
					if i > 0 {
						if math.Abs(float64(full.Y-boxes[0].Y)) > 1 {
							t.Fatalf("color %d wrapped onto a second row at width %.0f: firstY=%.2f y=%.2f", i, width, boxes[0].Y, full.Y)
						}
						if full.X <= boxes[i-1].X+boxes[i-1].W-0.5 {
							t.Fatalf("color %d overlapped previous checkbox at width %.0f: prev=%+v cur=%+v", i, width, boxes[i-1], full)
						}
					}
				}
				t.Logf("width=%.0f span=%.2f (x=%.2f..%.2f y=%.2f)", width, boxes[4].X+boxes[4].W-boxes[0].X, boxes[0].X, boxes[4].X+boxes[4].W, boxes[0].Y)
			}

			// Narrow viewport must wrap naturally without overflowing or clipping.
			const narrowWidth, narrowHeight = float32(390), float32(844)
			tt.Resize(narrowWidth, narrowHeight)
			tt.Frame()

			_, first := requireControlInViewport(t, tt, ui.RoleCheckBox, labels[0], narrowWidth, narrowHeight)
			wrapped := false
			for i := 1; i < len(labels); i++ {
				_, full := requireControlInViewport(t, tt, ui.RoleCheckBox, labels[i], narrowWidth, narrowHeight)
				if full.Y > first.Y+4 {
					wrapped = true
				}
			}
			if !wrapped {
				t.Fatalf("expected colored checkboxes to wrap at width %.0f in locale %s", narrowWidth, locale)
			}
		})
	}
}
