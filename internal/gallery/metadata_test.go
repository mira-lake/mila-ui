package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMetadataFormsNativeEvidence(t *testing.T) {
	for index := range metadataIDs {
		for _, language := range []string{"zh-Hans", "en"} {
			for _, dark := range []bool{false, true} {
				for _, width := range []int{280, 680} {
					d := newMetadataDemo()
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(dark))
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderMetadata(index, &d) })
					}, float32(width), 500)
					tt.SetLocale(language)
					if index < 2 {
						keys := []string{"Object", "Collection", "Edition", "Directory"}
						if index == 1 {
							keys = []string{"Object", "Availability", "Directory", "Channel"}
						}
						var height float32
						for _, key := range keys {
							row, ok := tt.AccessByRole(ui.RoleListItem, metadataText(language, key))
							if !ok || (height > 0 && row.Bounds.H != height) {
								t.Fatalf("mixed value types broke the compact row rhythm: %s %v", key, row.Bounds)
							}
							height = row.Bounds.H
						}
					}
					for _, name := range []string{metadataText(language, "Object"), metadataText(language, "Directory"), metadataText(language, "Channel")} {
						if node, ok := tt.AccessNamed(name); ok && (node.Bounds.X < 12 || node.Bounds.X+node.Bounds.W > float32(width-11)) {
							t.Fatalf("form=%d language=%s width=%d: %s escaped: %v", index, language, width, name, node.Bounds)
						}
					}
					saveDescriptionsEvidence(t, tt, fmt.Sprintf("metadata-%d-%s-%d-dark-%v", index, language, width, dark))
					if index == 1 {
						mustClick(t, tt, metadataText(language, "CopyPath"))
						if tt.Clipboard() != metadataPath || d.Changes.Peek() != 0 {
							t.Fatal("rich path copy crossed native controls")
						}
					}
					if index >= 2 {
						role := ui.RolePopUpButton
						if index == 3 {
							role = ui.RoleComboBox
						}
						node, ok := tt.AccessByRole(role, metadataText(language, "Channel"))
						if !ok {
							t.Fatal("missing native select")
						}
						tt.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
						saveDescriptionsEvidence(t, tt, fmt.Sprintf("metadata-%d-popup-%s-%d-dark-%v", index, language, width, dark))
						tt.Key(0, ui.KeyEscape)
					}
					tt.Close()
				}
			}
		}
	}
}

func TestMetadataRoutesAndInstanceIsolation(t *testing.T) {
	codes := []string{"Descriptions-08", "Descriptions-09", "Select-09", "Select-10"}
	for index, code := range codes {
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.Index != 540+index || entry.ID != metadataIDs[index] {
			t.Fatalf("missing fixed identity: %s", code)
		}
		if index >= 2 && entry.Category != "输入与选择" {
			t.Fatal("minimal select left its selection category")
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			if tt.HasText(galleryText("zh-Hans", "documentExample02")) {
				t.Fatal("untouched example showed an empty feedback section")
			}
			mustClick(t, tt, metadataNarrowLabel("zh-Hans", metadataWidth(index, true, "zh-Hans")))
			d := &s.Metadata.Forms[index]
			if !d.Narrow.Peek() || s.Metadata.Previews[index].Narrow.Peek() || s.Metadata.Forms[(index+1)%4].Narrow.Peek() {
				t.Fatal("settings escaped their mounted instance")
			}
			want := compiledExample(code)
			if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(){\n"+want+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			for _, lang := range []string{"zh-Hans", "en"} {
				s.locale = lang
				detail := s.metadataSections(index)
				if detail.BuildCode != nil || detail.resolveCode() != want {
					t.Fatalf("%s (%s): expected static compiled example", code, lang)
				}
			}
			saveDescriptionsEvidence(t, tt, fmt.Sprintf("%s-page-%d", code, width))
			if index < 2 {
				mustClick(t, tt, metadataText("zh-Hans", "LongText"))
				if !d.LongText.Peek() || s.Metadata.Previews[index].LongText.Peek() || !tt.HasText(metadataText("zh-Hans", "LongNote")) {
					t.Fatal("long-text setting lost its isolated preview")
				}
				saveDescriptionsEvidence(t, tt, fmt.Sprintf("%s-long-page-%d", code, width))
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestMetadataSearchRetainsQueryAcrossLocaleAndResize(t *testing.T) {
	d := newMetadataDemo()
	appearance := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(appearance)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderMetadata(3, &d) })
	}, 680, 500)
	tt.SetLocale("en")
	node, _ := tt.AccessByRole(ui.RoleComboBox, "Channel")
	tt.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
	tt.Type("observations")
	appearance.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
	tt.Resize(280, 500)
	tt.SetLocale("zh-Hans")
	if !tt.Focused("渠道") || d.Query.Peek() != "observations" || d.Selected.Peek() != "stable" || d.Changes.Peek() != 0 {
		t.Fatal("presentation change replaced the current editor")
	}
	tt.SetLocale("en")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if d.Selected.Peek() != "preview" || d.Changes.Peek() != 1 || d.Query.Peek() != "" {
		t.Fatal("search confirmation lost original option identity")
	}
}

func TestMetadataDropdownValueAlignsWithPlainValues(t *testing.T) {
	d := newMetadataDemo()
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderMetadata(1, &d) })
	}, 680, 500)
	tt.SetLocale("en")
	tt.Frame()

	linkBounds, ok := tt.Find("Northstar Archive")
	if !ok {
		t.Fatal("missing plain link value")
	}
	selectText, ok := tt.Find(metadataText("en", "Stable"))
	if !ok {
		t.Fatal("missing select trigger text")
	}
	if diff := selectText.X - linkBounds.X; diff < -1 || diff > 1 {
		t.Fatalf("Descriptions-09 dropdown value left edge %.1f misaligned with plain value %.1f", selectText.X, linkBounds.X)
	}
}

func TestMetadataSearchKeepsCompositionWhileNarrowing(t *testing.T) {
	d := newMetadataDemo()
	tt := newGalleryTester(t, func() { renderMetadata(3, &d) }, 600, 400)
	tt.SetLocale("en")
	node, ok := tt.AccessByRole(ui.RoleComboBox, "Channel")
	if !ok {
		t.Fatal("missing search field")
	}
	tt.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
	tt.Type("p")
	tt.Compose("re", 2)
	d.Narrow.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused("Channel") || d.Query.Peek() != "p" || d.Selected.Peek() != "stable" || d.Changes.Peek() != 0 {
		t.Fatal("resizing lost the active composition or committed an option")
	}
	tt.Type("re")
	if d.Query.Peek() != "pre" {
		t.Fatalf("committed query = %q", d.Query.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if d.Selected.Peek() != "preview" || d.Changes.Peek() != 1 || d.Query.Peek() != "" {
		t.Fatal("confirmation after composition did not commit the preview option once")
	}
}

func measureMetadataLabelWidth(t *testing.T, language, text string) float32 {
	t.Helper()
	tt := newGalleryTester(t, func() {
		ui.Row().Style(style.Width(680), style.Padding(12)).Children(func() {
			ui.Text(text).Style(paintutil.LabelSize(theme.TokensOf()), style.SingleLine(true))
		})
	}, 680, 120)
	defer tt.Close()
	tt.SetLocale(language)
	tt.Frame()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("missing reference label %q", text)
	}
	return r.W
}

func TestMinimalSelectDefaultWidthFitsShortValueAndPreservesNarrowAndLong(t *testing.T) {
	if metadataWidth(0, false, "en") != 520 || metadataWidth(0, true, "en") != 280 ||
		metadataWidth(1, false, "en") != 520 || metadataWidth(1, true, "en") != 280 {
		t.Fatalf("Descriptions-08/09 widths changed: (%g,%g) (%g,%g)",
			metadataWidth(0, false, "en"), metadataWidth(0, true, "en"), metadataWidth(1, false, "en"), metadataWidth(1, true, "en"))
	}
	for _, lang := range []string{"en", "zh-Hans"} {
		stable := metadataText(lang, "Stable")
		preview := metadataText(lang, "Preview")
		naturalStable := measureMetadataLabelWidth(t, lang, stable)
		naturalPreview := measureMetadataLabelWidth(t, lang, preview)

		for _, tc := range []struct {
			index int
			code  string
			role  ui.AccessRole
		}{
			{2, "Select-09", ui.RolePopUpButton},
			{3, "Select-10", ui.RoleComboBox},
		} {
			t.Run(tc.code+"/"+lang, func(t *testing.T) {
				d := newMetadataDemo()
				tt := newGalleryTester(t, func() {
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() {
						renderMetadata(tc.index, &d)
					})
				}, 680, 400)
				defer tt.Close()
				tt.SetLocale(lang)
				tt.Frame()

				defaultRect, ok := tt.Find(stable)
				if !ok {
					t.Fatalf("%s: missing default short value %q", tc.code, stable)
				}
				if defaultRect.W < naturalStable-0.5 {
					t.Fatalf("%s: default width truncated short value %q: got %.1f, need >= %.1f", tc.code, stable, defaultRect.W, naturalStable)
				}

				trigger, ok := tt.AccessByRole(tc.role, metadataText(lang, "Channel"))
				if !ok {
					t.Fatalf("%s: missing trigger", tc.code)
				}
				tt.ClickAt(trigger.Bounds.Center())
				tt.Frame()
				tt.Key(0, ui.KeyEscape)
				tt.Frame()

				d.Narrow.Set(true)
				tt.Frame()
				narrowRect, ok := tt.Find(stable)
				if !ok {
					t.Fatalf("%s: missing narrow short value %q", tc.code, stable)
				}
				if lang == "en" && (narrowRect.W >= defaultRect.W-1 || narrowRect.W >= naturalStable-1) {
					t.Fatalf("%s: narrow column did not constrain short value: narrow=%.1f default=%.1f natural=%.1f", tc.code, narrowRect.W, defaultRect.W, naturalStable)
				}

				d.Narrow.Set(false)
				d.Selected.Set("preview")
				tt.Frame()
				previewRect, ok := tt.Find(preview)
				if !ok {
					t.Fatalf("%s: missing long preview value %q", tc.code, preview)
				}
				if previewRect.W >= naturalPreview-10 {
					t.Fatalf("%s: long preview value was not constrained for ellipsis: got %.1f natural=%.1f", tc.code, previewRect.W, naturalPreview)
				}
			})
		}
	}
}

func TestDescriptionsChannelFeedbackShowsFullSelection(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Descriptions-09")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	feedback := func(lang, key string) ui.Rect {
		t.Helper()
		tt.Frame()
		label := metadataText(lang, key)
		r, ok := tt.AccessByRole(ui.RoleStatus, label)
		if !ok || r.Offscreen || r.Bounds.W <= 0 || r.Bounds.H <= 0 {
			t.Fatalf("missing channel feedback for %q: %+v", label, r)
		}
		return r.Bounds
	}
	for _, key := range []string{"Preview", "Stable"} {
		trigger, ok := tt.AccessByRole(ui.RolePopUpButton, metadataText("en", "Channel"))
		if !ok || trigger.Offscreen {
			t.Fatal("missing channel picker")
		}
		tt.ClickAt(trigger.Bounds.Center())
		mustClick(t, tt, metadataText("en", key))
		wide := feedback("en", key)
		tt.Resize(380, 1100)
		narrow := feedback("en", key)
		if narrow.W >= wide.W || (narrow.H > 1.5*wide.H) != (key == "Preview") {
			t.Fatalf("only the long channel should wrap: %s wide=%+v narrow=%+v", key, wide, narrow)
		}
		tt.SetLocale("zh-Hans")
		feedback("zh-Hans", key)
		tt.Resize(1280, 900)
		tt.SetLocale("en")
	}
}

func TestMetadataComparisonTargets(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Descriptions-08")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(locale)
			d := &s.Metadata.Forms[0]
			label := func(key string) string { return metadataText(locale, key) }
			narrow := validationTarget(t, tt, ui.RoleCheckBox, metadataNarrowLabel(locale, descriptionsNarrowWidth))
			long := validationTarget(t, tt, ui.RoleCheckBox, label("LongText"))
			check := func(isNarrow, isLong bool) {
				t.Helper()
				if d.Narrow.Peek() != isNarrow || d.LongText.Peek() != isLong {
					t.Fatalf("narrow=%t long=%t, want %t %t", d.Narrow.Peek(), d.LongText.Peek(), isNarrow, isLong)
				}
				checkValidationTargets(t, tt, narrow, long)
				list := validationTarget(t, tt, ui.RoleList, label("Profile"))
				if tt.HasExactText(galleryText(locale, "documentExample01")) ||
					list.Bounds.Y <= max(narrow.Bounds.Y+narrow.Bounds.H, long.Bounds.Y+long.Bounds.H) {
					t.Fatal("expected comparison controls above the list without a separate settings heading")
				}
				name, note := metadataContent(d, locale)
				validationTarget(t, tt, ui.RoleText, metadataPath)
				if list.Bounds.W != metadataWidth(0, isNarrow, locale) || !tt.HasExactText(name) || !tt.HasExactText(note) {
					t.Fatalf("missing metadata or wrong width: %+v", list)
				}
				title := validationTarget(t, tt, ui.RoleListItem, label("Object"))
				notes := validationTarget(t, tt, ui.RoleListItem, label("Notes"))
				if isNarrow && isLong && notes.Bounds.H <= title.Bounds.H {
					t.Fatalf("long notes did not wrap: %v vs %v", notes.Bounds, title.Bounds)
				}
			}
			check(false, false)
			for _, step := range []struct {
				target       ui.AccessInfo
				narrow, long bool
			}{{narrow, true, false}, {long, true, true}, {narrow, false, true}, {long, false, false}} {
				b := step.target.Bounds
				tt.ClickAt(ui.Point{X: b.X + b.H/3, Y: b.Y + b.H/3})
				if !tt.Focused(step.target.Name) {
					t.Fatalf("click at original %q bounds %v missed", step.target.Name, b)
				}
				check(step.narrow, step.long)
			}
			tt.Resize(960, 810)
			tt.SetZoom(1.25)
			tt.Frame()
			long = validationTarget(t, tt, ui.RoleCheckBox, label("LongText"))
			narrow = validationTarget(t, tt, ui.RoleCheckBox, metadataNarrowLabel(locale, descriptionsNarrowWidth))
			tt.Key(ui.Shift, ui.KeyTab)
			tt.Key(0, ui.KeySpace)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeySpace)
			if !tt.Focused(long.Name) || !d.Narrow.Peek() || !d.LongText.Peek() {
				t.Fatal("comparison keyboard order or selection lost across resize")
			}
			checkValidationTargets(t, tt, narrow, long)
		})
	}
}

func TestMetadataComparisonInConstrainedStage(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	width := ui.NewSignal[float32](288)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(func() float32 { return width.Get() + 2*documentExampleInset })).Children(func() {
			s.renderDocumentStage(s.metadataSections(0).Stages[0], width.Peek())
		})
	}, 1200, 900, reducedMotionTesterOptions)
	tt.SetLocale("en")
	for _, w := range []float32{288, 460, 288} {
		width.Set(w)
		tt.Frame()
		narrow := validationTarget(t, tt, ui.RoleCheckBox, "Narrow column (280 DIP)")
		long := validationTarget(t, tt, ui.RoleCheckBox, metadataText("en", "LongText"))
		a, b := narrow.Bounds, long.Bounds
		if w == 288 && b.Y < a.Y+a.H || w == 460 && (b.Y != a.Y || b.X < a.X+a.W) {
			t.Fatalf("wrong comparison order at %v: %v, %v", w, a, b)
		}
		for _, control := range []ui.AccessInfo{narrow, long, narrow, long} {
			tt.ClickAt(control.Bounds.Center())
			checkValidationTargets(t, tt, narrow, long)
			list := validationTarget(t, tt, ui.RoleList, metadataText("en", "Profile"))
			want := min(w, metadataWidth(0, s.Metadata.Forms[0].Narrow.Peek(), "en"))
			if !tt.Focused(control.Name) || list.Bounds.W != want || list.Bounds.Y <= b.Y+b.H ||
				min(a.X, b.X) < documentExampleInset || max(a.X+a.W, b.X+b.W) > documentExampleInset+w {
				t.Fatalf("comparison controls or list escaped %v: %v, %v, %v", w, a, b, list.Bounds)
			}
		}
	}
}

func TestMetadataComparisonPreviewOwners(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	entry, _ := LookupCatalogCode("Descriptions-08")
	module := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(module.Get, func() {
			s.withModuleStage(entry.Index, func() {
				s.renderDocumentStage(entry.sections(s).Stages[0], 800)
			})
		}, func() { s.browserPreview(entry) })
	}, 1000, 720)
	tt.SetLocale("en")
	s.Metadata.Forms[0].Narrow.Set(true)
	s.Metadata.Modules[0].LongText.Set(true)
	check := func(narrow, long bool) {
		t.Helper()
		tt.Frame()
		list := validationTarget(t, tt, ui.RoleList, metadataText("en", "Profile"))
		if list.Bounds.W != metadataWidth(0, narrow, "en") || tt.HasExactText(metadataText("en", "LongNote")) != long ||
			tt.HasExactText(metadataText("en", "ShortNote")) == long {
			t.Fatal("read-only preview used a different owner's data")
		}
		for _, label := range []string{metadataNarrowLabel("en", descriptionsNarrowWidth), metadataText("en", "LongText")} {
			if _, ok := tt.AccessByRole(ui.RoleCheckBox, label); ok {
				t.Fatal("comparison settings leaked into a read-only preview")
			}
		}
	}
	check(false, true)
	module.Set(false)
	check(false, false)
	s.Metadata.Previews[0].Narrow.Set(true)
	s.Metadata.Previews[0].LongText.Set(true)
	check(true, true)
	module.Set(true)
	check(false, true)
	if s.Metadata.Forms[0].LongText.Peek() || !s.Metadata.Forms[0].Narrow.Peek() {
		t.Fatal("preview changes reached the detail stage")
	}
}

func TestMetadataNarrowSelectInteraction(t *testing.T) {
	for _, tc := range []struct{ locale, narrow, channel, query, clear string }{
		{"en", "Narrow column (180 DIP)", "Channel", "seasonal", "Clear selection"},
		{"zh-Hans", "窄栏（180 DIP）", "渠道", "季节", "清空选择"},
	} {
		for _, index := range []int{2, 3} {
			code := metadataCodes[index]
			t.Run(code+"/"+tc.locale, func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/" + code)
				tt := newGalleryTester(t, s.View, 1440, 900)
				tt.SetLocale(tc.locale)
				mustClick(t, tt, tc.narrow)
				row := validationTarget(t, tt, ui.RoleListItem, tc.channel)
				if row.Bounds.W != 180 || !tt.Focused(tc.narrow) {
					t.Fatalf("narrow row = %v, checkbox focused = %t", row.Bounds, tt.Focused(tc.narrow))
				}
				role := ui.RolePopUpButton
				if index == 3 {
					role = ui.RoleComboBox
				}
				d := &s.Metadata.Forms[index]
				tt.ClickAt(validationTarget(t, tt, role, tc.channel).Bounds.Center())
				if !validationTarget(t, tt, ui.RoleListItem, metadataText(tc.locale, "Archived")).Disabled {
					t.Fatal("archived option should stay disabled")
				}
				if index == 3 {
					tt.Type(tc.query)
					if d.Query.Peek() != tc.query || d.Selected.Peek() != "stable" {
						t.Fatalf("query = %q, selection = %q", d.Query.Peek(), d.Selected.Peek())
					}
				}
				tt.Key(0, ui.KeyDown)
				tt.Key(0, ui.KeyEnter)
				if d.Selected.Peek() != "preview" || d.Query.Peek() != "" || !tt.Focused(tc.channel) {
					t.Fatalf("after Enter: selection = %q, query = %q, focused = %t", d.Selected.Peek(), d.Query.Peek(), tt.Focused(tc.channel))
				}
				mustClick(t, tt, tc.clear)
				if d.Selected.Peek() != "" || d.Changes.Peek() != 2 {
					t.Fatalf("after clear: selection = %q, changes = %d", d.Selected.Peek(), d.Changes.Peek())
				}
			})
		}
	}
}
