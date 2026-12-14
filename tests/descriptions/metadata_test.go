package descriptions_test

import (
	"bytes"
	"fmt"
	"image/png"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func testFolderSVG(t *testing.T) *ui.SVG {
	t.Helper()
	svg, err := ui.ParseSVG([]byte(`<svg viewBox="0 0 16 16"><path fill="currentColor" d="M2 3h5l2 2h5v8H2z"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	return svg
}

func TestCompactIconsAndSingleLineRetainReadingEdges(t *testing.T) {
	folderIcon := testFolderSVG(t)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []float32{280, 720} {
			for _, vertical := range []bool{false, true} {
				for _, bordered := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/width=%.0f/vertical=%v/bordered=%v", mode, width, vertical, bordered), func(t *testing.T) {
						long := "长中文元信息名称与 English metadata containing a very long value"
						h := testkit.New(t, func() {
							ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
								descriptions.Descriptions([]descriptions.DescriptionItem{
									{ID: "icon", Label: prop.Str("图标"), Icon: func() *ui.SVG { return folderIcon }, Value: prop.Str(long), SingleLine: true},
									{ID: "plain", Label: prop.Str("无图"), Value: prop.Str("Available"), SingleLine: true},
									{ID: "wrap", Label: prop.Str("正文"), Value: prop.Str(long + long)},
								}, descriptions.Options{
									Compact:  true,
									Vertical: vertical,
									Bordered: bordered,
								})
							})
						}, testkit.WithSize(width, 700), testkit.WithMode(mode))

						icon := h.MustAccessByRole(ui.RoleText, "图标")
						plain := h.MustAccessByRole(ui.RoleText, "无图")
						if math.Abs(float64(icon.Bounds.X-plain.Bounds.X)) > .5 {
							t.Fatal("icon-free label lost shared text edge")
						}
						value := h.MustAccessByRole(ui.RoleText, long)
						wrap := h.MustFind(long + long)
						if value.Bounds.H > 21 || value.Bounds.X+value.Bounds.W > width-11 || wrap.H <= value.Bounds.H {
							t.Fatalf("single-line/wrapping contract: single=%v prose=%v", value.Bounds, wrap)
						}
						for range 3 {
							h.ClickAt(ui.Point{X: value.Bounds.X + 5, Y: value.Bounds.Y + value.Bounds.H/2})
						}
						h.Key(ui.Cmd, ui.KeyA)
						h.Key(ui.Cmd, ui.KeyC)
						if h.Clipboard() != long {
							t.Fatalf("copied display instead of original: %q", h.Clipboard())
						}
					})
				}
			}
		}
	}
}

func TestPathValuePaintsTailAndKeepsOriginalName(t *testing.T) {
	cases := []struct{ path, tail string }{
		{"/collections/observations/reference-index.md", "…reference-index.md"},
		{"/collections/observations/reference-index.md", "…/reference-index.md"},
		{`C:\collections\observations\reference-index.md`, `…\reference-index.md`},
		{"/资料/季节观测/参考目录.md", "…/参考目录.md"},
	}
	for _, tc := range cases {
		path, tail := tc.path, tc.tail
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			tok := theme.Resolve(mode, false)
			var width float32
			view := func(expected bool) func() {
				return func() {
					c := ui.Current()
					textAttr := s.FontSize(tok.Typography.Label)
					if tok.Typography.UIFont != "" {
						textAttr = s.Of(s.Font(tok.Typography.UIFont), textAttr)
					}
					width = c.ShapeText(tail, textAttr, 0).Width
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						if !expected {
							descriptions.PathValue(path, descriptions.PathValueOptions{Compact: true}).Style(s.Width(width))
						} else {
							col := tok.Text.Primary
							ui.Box().Style(s.Width(width), s.Height(tok.Typography.Label*1.5), s.Overflow(s.Clip)).Draw(func(p *ui.Painter, r ui.Rect) {
								layout := p.ShapeText(tail, textAttr, 0)
								p.Text(layout, r.X, r.Y+(r.H-layout.Height)/2, col)
							})
						}
					})
				}
			}
			actual := testkit.New(t, view(false), testkit.WithSize(240, 50), testkit.WithMode(mode))
			expected := testkit.New(t, view(true), testkit.WithSize(240, 50), testkit.WithMode(mode))
			actual.MustAccessByRole(ui.RoleText, path)

			var a, b bytes.Buffer
			if err := png.Encode(&a, actual.Image()); err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(&b, expected.Image()); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(a.Bytes(), b.Bytes()) {
				t.Fatalf("%s: ending not preserved at suffix-sized width: %q", mode, path)
			}
		}
	}
}

func TestRichValuesKeepIndependentNativeActionsThroughReordersAndRemounts(t *testing.T) {
	pathSig := ui.NewSignal("/collections/field-notes/reference-index.md")
	selectedSig := ui.NewSignal("Alpha")
	visibleSig := ui.NewSignal(true)
	changes := 0
	var copyEl ui.Element

	makeItems := func() []descriptions.DescriptionItem {
		return []descriptions.DescriptionItem{
			{ID: "link", Label: prop.Str("Object"), Content: func() {
				ui.Link("Northstar", "https://example.com/northstar")
			}},
			{ID: "path", Label: prop.Str("Path"), SingleLine: true, Content: func() {
				ui.Row().Style(s.MinWidth(0), s.Width(s.Fill), s.Gap(4)).Children(func() {
					descriptions.PathValue(pathSig, descriptions.PathValueOptions{Compact: true}).Style(s.Grow(1))
					ui.Button("Copy original").Key("copy").Ref(&copyEl).Style(s.NoShrink(true)).OnClick(func() {
						ui.Current().WriteClipboard(pathSig.Peek())
					})
				})
			}},
			{ID: "select", Label: prop.Str("Channel"), SingleLine: true, Content: func() {
				ui.Select(selectedSig, []string{"Alpha", "Beta"}).Label("Choose channel").OnChange(func() { changes++ })
			}},
		}
	}
	baseItems := makeItems()
	itemsSig := ui.NewSignalFunc(baseItems, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			ui.Show(visibleSig, func() {
				descriptions.Descriptions(itemsSig, descriptions.Options{
					Label:   prop.Str("Metadata"),
					Compact: true,
				})
			})
		})
	}, testkit.WithSize(320, 400), testkit.WithMode(theme.AppearanceDark))

	h.MustClick("Path")
	if h.Clipboard() != "" || changes != 0 || len(h.OpenedURLs()) != 0 {
		t.Fatal("read-only row invoked an action")
	}
	h.MustClick("Copy original")
	if h.Clipboard() != pathSig.Peek() || changes != 0 || len(h.OpenedURLs()) != 0 {
		t.Fatal("copy action crossed control boundaries")
	}

	// Reorder items with stable IDs and update path reactively.
	reordered := []descriptions.DescriptionItem{baseItems[2], baseItems[0], baseItems[1]}
	itemsSig.Set(reordered)
	updatedPath := "/collections/updated/修订\u2028目录.md"
	pathSig.Set(updatedPath)
	h.Frame()

	if !h.Focused("Copy original") || !ui.Untrack(copyEl.Focused) {
		t.Fatal("reordering stable item IDs lost action focus")
	}
	h.Key(0, ui.KeyEnter)
	if h.Clipboard() != updatedPath {
		t.Fatalf("copy retained old original after refresh: got %q, want %q", h.Clipboard(), updatedPath)
	}

	h.MustClick("Northstar")
	if len(h.OpenedURLs()) != 1 || changes != 0 {
		t.Fatal("link did not remain independent")
	}

	node := h.MustAccessByRole(ui.RolePopUpButton, "Choose channel")
	h.ClickAt(ui.Point{X: node.Bounds.X + 10, Y: node.Bounds.Y + node.Bounds.H/2})
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if selectedSig.Peek() != "Beta" || changes != 1 {
		t.Fatalf("embedded select lost native confirmation: selected=%q changes=%d", selectedSig.Peek(), changes)
	}

	visibleSig.Set(false)
	h.SettleFrames(3)
	visibleSig.Set(true)
	h.SettleFrames(3)
	if selectedSig.Peek() != "Beta" || changes != 1 {
		t.Fatal("remount changed host-owned data")
	}
}

func TestReactiveRowSwitchesBetweenContentAndValueAndReplacesActions(t *testing.T) {
	var log []string
	var focusEl ui.Element

	makeAction := func(label, tag string) func() {
		return func() {
			ui.Button(label).Ref(&focusEl).OnClick(func() {
				log = append(log, tag)
			})
		}
	}
	renderCancel := func() {
		ui.Button("Cancel").OnClick(func() {
			log = append(log, "cancel")
		})
	}

	itemsSig := ui.NewSignalFunc([]descriptions.DescriptionItem{
		{ID: "job", Label: prop.Str("Job"), Content: makeAction("Retry", "retry-v1"), ContentKey: "v1"},
		{ID: "note", Label: prop.Str("Note"), Value: prop.Str("Initial")},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320)).Children(func() {
			descriptions.Descriptions(itemsSig, descriptions.Options{
				Compact: true,
			})
		})
	}, testkit.WithSize(340, 260), testkit.WithMode(theme.AppearanceLight))

	// Initial Content works and holds focus.
	h.MustClick("Retry")
	if len(log) != 1 || log[0] != "retry-v1" || !ui.Untrack(focusEl.Focused) {
		t.Fatalf("initial Retry click: log=%v focused=%v", log, ui.Untrack(focusEl.Focused))
	}

	// Reordering with same closure factory & unchanged ContentKey preserves focus.
	itemsSig.Set([]descriptions.DescriptionItem{
		{ID: "note", Label: prop.Str("Note"), Value: prop.Str("Reordered")},
		{ID: "job", Label: prop.Str("Job"), Content: makeAction("Retry", "retry-v1"), ContentKey: "v1"},
	})
	h.Frame()
	if !h.Focused("Retry") || !ui.Untrack(focusEl.Focused) {
		t.Fatal("reordering with unchanged ContentKey lost focus on Content control")
	}

	// Same-ID Content replacement via bumped ContentKey replaces closure action.
	itemsSig.Set([]descriptions.DescriptionItem{
		{ID: "note", Label: prop.Str("Note"), Value: prop.Str("Reordered")},
		{ID: "job", Label: prop.Str("Job"), Content: makeAction("Retry now", "retry-v2"), ContentKey: "v2"},
	})
	h.Frame()
	if _, ok := h.Find("Retry"); ok {
		t.Fatal("old Content button remained after ContentKey update")
	}
	h.MustClick("Retry now")
	if len(log) != 2 || log[1] != "retry-v2" {
		t.Fatalf("updated ContentKey action log = %v, want [retry-v1 retry-v2]", log)
	}

	// Same-ID Content replacement via distinct function updates automatically without ContentKey.
	itemsSig.Set([]descriptions.DescriptionItem{
		{ID: "note", Label: prop.Str("Note"), Value: prop.Str("Reordered")},
		{ID: "job", Label: prop.Str("Job"), Content: renderCancel},
	})
	h.Frame()
	if _, ok := h.Find("Retry now"); ok {
		t.Fatal("previous Content button remained after swapping to distinct function")
	}
	h.MustClick("Cancel")
	if len(log) != 3 || log[2] != "cancel" {
		t.Fatalf("swapped function action log = %v, want [retry-v1 retry-v2 cancel]", log)
	}

	// Same-ID Content -> Value switches to plain read-only text and removes button.
	itemsSig.Set([]descriptions.DescriptionItem{
		{ID: "note", Label: prop.Str("Note"), Value: prop.Str("Reordered")},
		{ID: "job", Label: prop.Str("Job"), Value: prop.Str("Completed")},
	})
	h.Frame()
	if _, ok := h.Find("Cancel"); ok {
		t.Fatal("Cancel button remained after switching row to plain Value")
	}
	if !h.HasText("Completed") {
		t.Fatal("plain Value did not render after switching from Content")
	}

	// Same-ID Value -> Content mounts new control cleanly.
	itemsSig.Set([]descriptions.DescriptionItem{
		{ID: "note", Label: prop.Str("Note"), Value: prop.Str("Reordered")},
		{ID: "job", Label: prop.Str("Job"), Content: makeAction("Rerun", "rerun"), ContentKey: "v3"},
	})
	h.Frame()
	if h.HasText("Completed") {
		t.Fatal("stale plain Value remained after switching back to Content")
	}
	h.MustClick("Rerun")
	if len(log) != 4 || log[3] != "rerun" {
		t.Fatalf("Value -> Content action log = %v, want [retry-v1 retry-v2 cancel rerun]", log)
	}
}

func TestDynamicIconReaderCollapsesIconColumnWhenAllNil(t *testing.T) {
	folderIcon := testFolderSVG(t)

	for _, reactiveList := range []bool{false, true} {
		name := "static-items"
		if reactiveList {
			name = "items-reader"
		}
		t.Run(name, func(t *testing.T) {
			// Reference list with no icons at all.
			ref := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
					descriptions.Descriptions([]descriptions.DescriptionItem{
						{ID: "a", Label: prop.Str("First"), Value: prop.Str("One")},
						{ID: "b", Label: prop.Str("Second"), Value: prop.Str("Two")},
					}, descriptions.Options{Compact: true})
				})
			}, testkit.WithSize(320, 200), testkit.WithMode(theme.AppearanceLight))
			noIconX := ref.MustAccessByRole(ui.RoleText, "First").Bounds.X

			iconA := ui.NewSignal[*ui.SVG](nil)
			iconB := ui.NewSignal[*ui.SVG](nil)
			base := []descriptions.DescriptionItem{
				{ID: "a", Label: prop.Str("First"), Icon: iconA.Get, Value: prop.Str("One")},
				{ID: "b", Label: prop.Str("Second"), Icon: iconB.Get, Value: prop.Str("Two")},
			}
			itemsSig := ui.NewSignalFunc(base, nil)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
					opts := descriptions.Options{Compact: true}
					if reactiveList {
						descriptions.Descriptions(itemsSig, opts)
					} else {
						descriptions.Descriptions(base, opts)
					}
				})
			}, testkit.WithSize(320, 200), testkit.WithMode(theme.AppearanceLight))

			// 1. Initial all-nil dynamic icons reserve zero icon column width or gap.
			aX := h.MustAccessByRole(ui.RoleText, "First").Bounds.X
			bX := h.MustAccessByRole(ui.RoleText, "Second").Bounds.X
			if math.Abs(float64(aX-noIconX)) > 0.5 || math.Abs(float64(bX-noIconX)) > 0.5 {
				t.Fatalf("all-nil dynamic icons reserved space: got X=(%.1f, %.1f), want %.1f", aX, bX, noIconX)
			}

			// 2. First icon appearing reserves aligned icon column + gap on all rows.
			iconA.Set(folderIcon)
			h.Frame()
			aWithIcon := h.MustAccessByRole(ui.RoleText, "First").Bounds.X
			bWithIcon := h.MustAccessByRole(ui.RoleText, "Second").Bounds.X
			wantMinShift := float64(theme.IconSmall + theme.SpaceInline - 1)
			if float64(aWithIcon-noIconX) < wantMinShift || math.Abs(float64(aWithIcon-bWithIcon)) > 0.5 {
				t.Fatalf("appearing icon did not align shared column: got X=(%.1f, %.1f), noIconX=%.1f", aWithIcon, bWithIcon, noIconX)
			}

			// 3. Last icon disappearing collapses icon slot and gap back to noIconX.
			iconA.Set(nil)
			h.Frame()
			aCollapsed := h.MustAccessByRole(ui.RoleText, "First").Bounds.X
			bCollapsed := h.MustAccessByRole(ui.RoleText, "Second").Bounds.X
			if math.Abs(float64(aCollapsed-noIconX)) > 0.5 || math.Abs(float64(bCollapsed-noIconX)) > 0.5 {
				t.Fatalf("clearing last dynamic icon did not collapse column: got X=(%.1f, %.1f), want %.1f", aCollapsed, bCollapsed, noIconX)
			}
		})
	}
}
