package gallery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTagGalleryFormsBilingualBoundsAndInteractions(t *testing.T) {
	codes := []string{"Tag-01", "Tag-02", "Tag-03", "Tag-04", "Tag-05", "Tag-06", "Tag-07"}
	englishTitles := []string{
		"Basic and Link Tag",
		"Closable Tag",
		"Status and Animated Tag",
		"Icon and Colored Tag",
		"Checkable Tag",
		"Dynamic Editable Tags",
		"Animated Transfer Tags",
	}

	for i, code := range codes {
		entry, ok := LookupCatalogCode(code)
		wantIndex := 187 + i
		if i == 6 {
			wantIndex = 791
		}
		if !ok || entry.ID != tagIDs[i] || entry.Index != wantIndex {
			t.Fatalf("unexpected registration for %s: %+v (ok=%v)", code, entry, ok)
		}
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation("#components/" + code)
				tt := ui.NewTester(s.View, width, 844)
				if !tt.HasText(code) {
					t.Fatalf("%s missing code at width=%d dark=%v", code, width, dark)
				}
				tt.SetLocale("en")
				if !tt.HasText(englishTitles[i]) || !tt.HasText("Interactive example") {
					t.Fatalf("%s missing English copy at width=%d dark=%v", code, width, dark)
				}
				if tt.HasText("交互示例") {
					t.Fatalf("%s leaked Chinese heading in English locale", code)
				}
				s.Close()
			}
		}
	}
}

func TestTagClosablePreventDefaultCheckableAndDynamicEditing(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true

	// Tag-02: Prevent Default keeps tag while Tag 2 closes and restores.
	s.RestoreBrowserLocation("#components/Tag-02")
	tt := ui.NewTester(s.View, 1280, 844)
	tt.SetLocale("en")
	mustClick(t, tt, "Remove Prevent Default")
	if s.Tags.Forms[1].Intercepted != 1 || !tt.HasText("Prevent Default") {
		t.Fatalf("Prevent Default failed: intercepted=%d", s.Tags.Forms[1].Intercepted)
	}
	mustClick(t, tt, "Remove Tag 2")
	if s.Tags.Forms[1].ShowTag2 {
		t.Fatal("Tag 2 did not close")
	}
	mustClick(t, tt, "Restore closed tags")
	if !s.Tags.Forms[1].ShowTag2 || !s.Tags.Forms[1].ShowTag3 {
		t.Fatal("Restore closed tags did not restore Tag 2/3")
	}

	// Tag-05: CheckableTag toggles filter state.
	s.RestoreBrowserLocation("#components/Tag-05")
	tt.Frame()
	if s.Tags.Forms[4].Checked[1] {
		t.Fatal("expected Design Tokens initially unchecked")
	}
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "Design Tokens")
	if !ok {
		t.Fatal("missing Design Tokens CheckableTag")
	}
	tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	if !s.Tags.Forms[4].Checked[1] {
		t.Fatal("clicking Design Tokens CheckableTag did not toggle state")
	}

	// Tag-06: + New Tag inline input commits on Enter, deduplicates, and preserves draft across navigation.
	s.RestoreBrowserLocation("#components/Tag-06")
	tt.Frame()
	mustClick(t, tt, "New Tag")
	if !s.Tags.Forms[5].Editing || !tt.Focused("New tag name") {
		t.Fatal("clicking New Tag did not open and focus inline input")
	}
	tt.Type("GraphQL")
	tt.Key(0, ui.KeyEnter)
	if s.Tags.Forms[5].Editing || !tt.HasText("GraphQL") {
		t.Fatal("Enter did not commit new GraphQL tag")
	}

	// Duplicate submission leaves count unchanged and surfaces notice.
	countBefore := len(s.Tags.Forms[5].Items)
	mustClick(t, tt, "New Tag")
	tt.Type("graphql")
	tt.Key(0, ui.KeyEnter)
	if len(s.Tags.Forms[5].Items) != countBefore || !tt.HasText(`Tag "GraphQL" already exists.`) {
		t.Fatal("duplicate tag was not rejected with notice")
	}

	// Navigating away and back preserves in-progress draft and Escape cancels cleanly.
	mustClick(t, tt, "New Tag")
	tt.Type("InProgressDraft")
	s.browserNavigate(-1, "~")
	tt.Frame()
	s.RestoreBrowserLocation("#components/Tag-06")
	tt.Frame()
	if s.Tags.Forms[5].Draft != "InProgressDraft" || !s.Tags.Forms[5].Editing {
		t.Fatalf("draft lost across catalog navigation: draft=%q editing=%v", s.Tags.Forms[5].Draft, s.Tags.Forms[5].Editing)
	}
	mustClick(t, tt, "New tag name")
	tt.Key(0, ui.KeyEscape)
	if s.Tags.Forms[5].Editing || s.Tags.Forms[5].Draft != "" {
		t.Fatal("Escape did not cancel inline tag editing")
	}
}

func TestTagCodeCacheZeroAllocOnInteractiveMutations(t *testing.T) {
	for i := range 7 {
		d := newTagDemo(i)
		before := tagCode(i, &d, "en")
		// Mutate interactive fields that do not belong to demo settings.
		d.Intercepted += 3
		d.ShowTag2 = false
		d.Checked[1] = !d.Checked[1]
		d.Draft = fmt.Sprintf("draft-%d", i)
		d.TransferSelected = append(d.TransferSelected, "browser")
		if allocs := testing.AllocsPerRun(50, func() { tagCode(i, &d, "en") }); allocs != 0 {
			t.Fatalf("tagCode(%d) allocated on interactive state change: %g", i, allocs)
		}
		d.Disabled = true
		after := tagCode(i, &d, "en")
		if i != 2 && (after == before || !strings.Contains(after, "Disabled: true")) {
			t.Fatalf("tagCode(%d) did not invalidate on Disabled setting change: %s", i, after)
		}
		if i == 2 {
			d.Spin = false
			if afterSpin := tagCode(i, &d, "en"); afterSpin == before || !strings.Contains(afterSpin, "Spin: false") {
				t.Fatalf("tagCode(2) did not invalidate on Spin setting change: %s", afterSpin)
			}
		}
	}
}

func TestTagEditableNarrowCloseAndLocalizedDuplicate(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tag-06")
	tt := ui.NewTester(s.View, 390, 844)
	tt.SetLocale("en")
	mustClick(t, tt, "New Tag")
	tt.Type("design tokens")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText(`Tag "Design Tokens" already exists.`) {
		t.Fatal("missing English duplicate notice")
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText("标签“Design Tokens”已存在，未重复添加。") {
		t.Error("duplicate notice did not follow the active locale")
	}
	tt.SetLocale("en")
	mustClick(t, tt, "New Tag")
	tt.Type(strings.Repeat("Long classification ", 8))
	tt.Key(0, ui.KeyEnter)
	label := strings.TrimSpace(strings.Repeat("Long classification ", 8))
	closeName := "Remove " + label
	info, ok := tt.AccessByRole(ui.RoleButton, closeName)
	if !ok || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > 390 {
		t.Fatalf("new tag close does not fit narrow gallery: %+v (found=%v)", info.Bounds, ok)
	}
	mustClick(t, tt, closeName)
	if !tt.HasText("MyGo") || tt.HasText(label) {
		t.Fatal("closing the new tag did not remove just the intended entry")
	}
}

func TestTagEditableEscapeFromConfirm(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tag-06")
	tt := ui.NewTester(s.View, 390, 844)
	tt.SetLocale("en")
	mustClick(t, tt, "New Tag")
	tt.Type("Pending tag")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Add") {
		t.Fatal("Tab did not focus the inline Add button")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.HasText("New Tag") || tt.HasText("Pending tag") || s.Tags.Forms[5].Editing || s.Tags.Forms[5].Draft != "" {
		t.Fatal("Escape on Add did not cancel the inline edit")
	}
}
