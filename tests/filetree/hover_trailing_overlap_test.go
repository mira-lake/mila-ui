package filetree_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoverTrailingDoesNotOverlapFilenameOrShiftText(t *testing.T) {
	makeTree := func() filetree.State {
		return filetree.State{
			Ref: fileTestRef(),
			Nodes: []*filetree.FileNode{
				{ID: "readme", Name: "README.md", Path: "README.md"},
				{
					ID: "dir-internal", Name: "internal", Path: "internal", Directory: true, Loaded: true, Expanded: true,
					Children: []*filetree.FileNode{
						{
							ID: "dir-review", Name: "review", Path: "internal/review", Directory: true, Loaded: true, Expanded: true,
							Children: []*filetree.FileNode{
								{ID: "view", Name: "view.go", Path: "internal/review/view.go", Status: "M", StatusTone: filetree.FileTreeStatusWarning},
								{
									ID: "dir-inspector", Name: "inspector", Path: "internal/review/inspector", Directory: true, Loaded: true, Expanded: true,
									Children: []*filetree.FileNode{
										{
											ID: "dir-reading", Name: "reading", Path: "internal/review/inspector/reading", Directory: true, Loaded: true, Expanded: true,
											Children: []*filetree.FileNode{
												{ID: "fmt", Name: "path_formatter.go", Path: "internal/review/inspector/reading/path_formatter.go"},
											},
										},
									},
								},
							},
						},
					},
				},
				{
					ID: "dir-assets", Name: "assets", Path: "assets", Directory: true, Loaded: true, Expanded: true,
					Children: []*filetree.FileNode{
						{ID: "ro", Name: "very_long_readonly_snapshot.bin", Path: "assets/very_long_readonly_snapshot.bin", ReadOnly: true},
					},
				},
			},
		}
	}

	st := makeTree()
	st.SetCompact(true)
	var opened []string
	var activated []string

	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			Frameless:  true,
			Height:     320,
			OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item.ID) },
			HoverTrailing: func(item filetree.Item) bool {
				if st.IsDirectory(item) {
					return false
				}
				button.IconButton("Open "+item.ID, icons.SquareArrowOutUpLeft(), button.Style{
					Variant: button.Quiet,
					Size:    button.Mini,
				}).OnClick(func() {
					opened = append(opened, item.ID)
				})
				return true
			},
		})
	}, testkit.WithSize(220, 320), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()

	bgOf := func(row ui.Rect) [3]uint8 {
		// Sample neutral row canvas at far left inside the row gutter.
		px := h.Image().RGBAAt(int(row.X+2), int(row.Y+row.H/2))
		return [3]uint8{px.R, px.G, px.B}
	}

	// 1. Long filename without accessories: no pixels from the label may fall under the hover button,
	// and the label region pixels must not shift before vs during hover.
	fmtRow := h.MustAccessByRole(ui.RoleTreeItem, "path_formatter.go")
	bg := bgOf(fmtRow.Bounds)

	// Measure the button's exact slot by hovering, then leave to sample unhovered pixels at that slot.
	moveAt(h, fmtRow.Bounds.X+40, fmtRow.Bounds.Center().Y)
	h.Frame()
	openFmtBtn, ok := h.AccessByRole(ui.RoleButton, "Open fmt")
	if !ok {
		t.Fatal("hovering path_formatter.go did not reveal Open fmt button")
	}

	// Leave row so hover button disappears, then inspect the unhovered slot where the button will appear.
	moveAt(h, 5, 310)
	h.Frame()
	if _, still := h.AccessByRole(ui.RoleButton, "Open fmt"); still {
		t.Fatal("Open fmt stayed mounted after pointer left row")
	}
	unhoveredSlotPixels := ftCountDistinctFrom(h.Image(), openFmtBtn.Bounds, bg, 18)
	if unhoveredSlotPixels != 0 {
		t.Fatalf("filename text extends into hover button slot %v (%d non-bg pixels before hover)", openFmtBtn.Bounds, unhoveredSlotPixels)
	}

	labelStrip := ui.Rect{
		X: fmtRow.Bounds.X + 70,
		Y: fmtRow.Bounds.Y + 2,
		W: openFmtBtn.Bounds.X - (fmtRow.Bounds.X + 70) - 2,
		H: fmtRow.Bounds.H - 4,
	}
	beforeHoverLabel := ftCloneRect(h.Image(), labelStrip)

	moveAt(h, fmtRow.Bounds.X+40, fmtRow.Bounds.Center().Y)
	h.Frame()
	duringHoverLabel := ftCloneRect(h.Image(), labelStrip)
	if !bytes.Equal(beforeHoverLabel, duringHoverLabel) {
		t.Fatal("filename label pixels shifted or re-truncated on hover")
	}

	// 2. Protected ReadOnly row: label must not enter the hover button slot left of the lock icon.
	roRow := h.MustAccessByRole(ui.RoleTreeItem, "very_long_readonly_snapshot.bin · Read only")
	moveAt(h, roRow.Bounds.X+40, roRow.Bounds.Center().Y)
	h.Frame()
	openROBtn, ok := h.AccessByRole(ui.RoleButton, "Open ro")
	if !ok {
		t.Fatal("hovering readonly file did not reveal Open ro button")
	}
	moveAt(h, 5, 310)
	h.Frame()
	if got := ftCountDistinctFrom(h.Image(), openROBtn.Bounds, bgOf(roRow.Bounds), 18); got != 0 {
		t.Fatalf("readonly filename text extends into hover button slot %v (%d non-bg pixels)", openROBtn.Bounds, got)
	}

	// 3. Search mode (two-line file row): neither line 1 filename nor line 2 parent path enters the hover button slot.
	st.SetQuery(".go")
	h.Frame()
	h.Frame()
	searchRow := h.MustAccessByRole(ui.RoleTreeItem, "path_formatter.go")
	if searchRow.Bounds.H <= 30 {
		t.Fatalf("expected two-line search row height > 30, got %+v", searchRow.Bounds)
	}
	moveAt(h, searchRow.Bounds.X+40, searchRow.Bounds.Center().Y)
	h.Frame()
	searchBtn, ok := h.AccessByRole(ui.RoleButton, "Open fmt")
	if !ok {
		t.Fatal("hovering search result did not reveal Open fmt button")
	}
	// Check the full row height strip aligned with the button's horizontal span while unhovered.
	moveAt(h, 5, 310)
	h.Frame()
	fullHeightBtnStrip := ui.Rect{
		X: searchBtn.Bounds.X,
		Y: searchRow.Bounds.Y + 2,
		W: searchBtn.Bounds.W,
		H: searchRow.Bounds.H - 4,
	}
	if got := ftCountDistinctFrom(h.Image(), fullHeightBtnStrip, bgOf(searchRow.Bounds), 18); got != 0 {
		t.Fatalf("search two-line text extends into hover button column %v (%d non-bg pixels)", fullHeightBtnStrip, got)
	}

	// 4. Positive controls: keyboard Tab -> Enter activates hover button; clicking row activates file.
	st.SetQuery("")
	h.Frame()
	fmtRow = h.MustAccessByRole(ui.RoleTreeItem, "path_formatter.go")
	clickAt(h, fmtRow.Bounds.X+40, fmtRow.Bounds.Center().Y)
	h.Frame()
	if len(activated) == 0 || activated[len(activated)-1] != "fmt" {
		t.Fatalf("clicking path_formatter.go did not activate it: %v", activated)
	}
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("Open fmt") {
		t.Fatal("Tab did not focus Open fmt button")
	}
	// Keyboard focus on the hover button must not push text into the button's slot.
	openFocused, _ := h.AccessByRole(ui.RoleButton, "Open fmt")
	if openFocused.Bounds != openFmtBtn.Bounds {
		t.Fatalf("focused button bounds %v drifted from hover bounds %v", openFocused.Bounds, openFmtBtn.Bounds)
	}
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if len(opened) != 1 || opened[0] != "fmt" {
		t.Fatalf("Enter on focused Open fmt button failed: opened=%v", opened)
	}

	// 5. RTL parity: filename truncates before the mirrored hover button slot.
	h.Key(0, ui.KeyEscape)
	h.Frame()
	st.SetSelected("")
	h.SetDirection(ui.RightToLeft)
	h.Frame()
	h.Frame()
	rtlRow := h.MustAccessByRole(ui.RoleTreeItem, "path_formatter.go")
	moveAt(h, rtlRow.Bounds.Center().X, rtlRow.Bounds.Center().Y)
	h.Frame()
	rtlBtn, ok := h.AccessByRole(ui.RoleButton, "Open fmt")
	if !ok {
		t.Fatal("RTL hover did not reveal Open fmt button")
	}
	moveAt(h, 5, 310)
	h.Frame()
	if _, still := h.AccessByRole(ui.RoleButton, "Open fmt"); still {
		t.Fatal("RTL Open fmt stayed mounted after pointer left row")
	}
	rtlBg := h.Image().RGBAAt(int(rtlRow.Bounds.X+rtlRow.Bounds.W-2), int(rtlRow.Bounds.Y+rtlRow.Bounds.H/2))
	if got := ftCountDistinctFrom(h.Image(), rtlBtn.Bounds, [3]uint8{rtlBg.R, rtlBg.G, rtlBg.B}, 18); got != 0 {
		t.Fatalf("RTL filename text extends into hover button slot %v (%d non-bg pixels)", rtlBtn.Bounds, got)
	}
}

func TestHoverTrailingDoesNotShrinkDirectoryRows(t *testing.T) {
	renderDirStrip := func(withHover bool) ([]byte, int) {
		st := filetree.State{
			Ref: fileTestRef(),
			Nodes: []*filetree.FileNode{
				{ID: "longdir", Name: "very_long_directory_name_without_actions", Path: "very_long_directory_name_without_actions", Directory: true, Loaded: true},
				{ID: "plain", Name: "main.go", Path: "main.go"},
			},
		}
		var hover func(filetree.Item) bool
		if withHover {
			hover = func(filetree.Item) bool { return false }
		}
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{
				Label:         prop.Str("Files"),
				HideHeader:    true,
				Frameless:     true,
				Height:        140,
				HoverTrailing: hover,
			})
		}, testkit.WithSize(220, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		h.Frame()

		dirRow := h.MustAccessByRole(ui.RoleTreeItem, "very_long_directory_name_without_actions")
		strip := ui.Rect{
			X: dirRow.Bounds.X + 182,
			Y: dirRow.Bounds.Y + 2,
			W: 30,
			H: dirRow.Bounds.H - 4,
		}
		px := h.Image().RGBAAt(int(dirRow.Bounds.X+2), int(dirRow.Bounds.Y+dirRow.Bounds.H/2))
		bg := [3]uint8{px.R, px.G, px.B}
		return ftCloneRect(h.Image(), strip), ftCountDistinctFrom(h.Image(), strip, bg, 18)
	}

	withoutHover, withoutCount := renderDirStrip(false)
	withHover, withCount := renderDirStrip(true)
	if withoutCount == 0 {
		t.Fatal("expected long directory name to reach the trailing strip when HoverTrailing is nil")
	}
	if withCount != withoutCount || !bytes.Equal(withHover, withoutHover) {
		t.Fatalf("directory row trailing strip changed with HoverTrailing: withCount=%d withoutCount=%d", withCount, withoutCount)
	}
}
