package filetree_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestInlineEditResolveRespectsHostFocus(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mode     string
		cancel   bool
		inDialog bool
	}{
		{name: "external-dest", mode: "dest"},
		{name: "trailing-button", mode: "trailing"},
		{name: "modal-dialog", mode: "dialog"},
		{name: "embedded-in-dialog-sibling", mode: "sibling", inDialog: true},
		{name: "no-redirect-enter", mode: "none"},
		{name: "no-redirect-in-dialog-enter", mode: "none", inDialog: true},
		{name: "no-redirect-escape", mode: "none", cancel: true},
		{name: "external-end-from-edit-button", mode: "edit-btn-end"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := filetree.State{
				Nodes: []*filetree.FileNode{
					{ID: "one", Name: "one.go"},
					{ID: "two", Name: "two.go"},
				},
			}
			dialogOpen := ui.NewSignal(tc.inDialog)
			var dest, trailingBtn, dialogBtn, siblingBtn ui.Element
			var ctx *ui.Context

			mountTree := func() {
				opts := filetree.Options{
					Label:  prop.Str("Files"),
					Height: 220,
					OnAction: func(q filetree.FileTreeActionRequest) {
						st.ResolveAction(q, "")
						switch tc.mode {
						case "dest":
							dest.Focus()
						case "trailing":
							trailingBtn.Focus()
						case "dialog":
							dialogOpen.Set(true)
							ui.Flush()
							if dialogBtn.Valid() {
								dialogBtn.Focus()
							}
						case "sibling":
							siblingBtn.Focus()
						}
					},
				}
				if tc.mode == "trailing" {
					opts.Trailing = func(item filetree.Item) {
						if item.ID == "two" {
							trailingBtn = ui.Button("RowTwoAction")
						}
					}
				}
				filetree.FileTree(&st, opts)
			}

			h := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Column().Style(s.Size(s.Fill), s.Gap(8)).Children(func() {
					dest = ui.Button("CodeEditor")
					if tc.inDialog {
						ui.DialogBase(dialogOpen, func(_, _ ui.Element) {
							ui.Column().Style(s.Width(420), s.Gap(8)).Children(func() {
								siblingBtn = ui.Button("DialogSibling")
								mountTree()
							})
						})
					} else {
						mountTree()
						ui.DialogBase(dialogOpen, func(_, _ ui.Element) {
							dialogBtn = ui.Button("DialogConfirm")
						})
					}
				})
			}, testkit.WithSize(520, 400), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeRename)
			h.Frame()
			h.Frame()

			if tc.mode == "edit-btn-end" {
				h.MustFocus("Confirm")
				h.Frame()
				st.CancelEdit()
			} else if tc.cancel {
				h.Key(0, ui.KeyEscape)
			} else {
				h.Key(0, ui.KeyEnter)
			}
			h.Frame()
			h.Frame()

			switch tc.mode {
			case "dest":
				if !dest.Focused() || h.Focused("Files") {
					t.Fatalf("applySync stole focus from host OnAction dest: destFocused=%v treeFocused=%v",
						dest.Focused(), h.Focused("Files"))
				}
			case "trailing":
				if !trailingBtn.Valid() || !trailingBtn.Focused() || h.Focused("Files") {
					t.Fatalf("applySync stole focus from host Trailing button: trailingFocused=%v treeFocused=%v",
						trailingBtn.Valid() && trailingBtn.Focused(), h.Focused("Files"))
				}
			case "dialog":
				if !dialogBtn.Valid() || !dialogBtn.Focused() || !ctx.FocusInOverlay() || h.Focused("Files") {
					t.Fatalf("applySync stole focus from modal dialog: btnFocused=%v inOverlay=%v treeFocused=%v",
						dialogBtn.Valid() && dialogBtn.Focused(), ctx.FocusInOverlay(), h.Focused("Files"))
				}
			case "sibling":
				if !siblingBtn.Focused() || h.Focused("Files") {
					t.Fatalf("applySync stole focus from DialogSibling: siblingFocused=%v treeFocused=%v",
						siblingBtn.Focused(), h.Focused("Files"))
				}
			case "none", "edit-btn-end":
				if !h.Focused("Files") {
					t.Fatalf("normal inline edit finish did not return focus to tree (inOverlay=%v rootFocus=%v)",
						ctx.FocusInOverlay(), ctx.Root().FocusWithin())
				}
			}
		})
	}
}

func TestRetryButtonHandsFocusToTree(t *testing.T) {
	for _, tc := range []struct {
		name         string
		key          ui.Key
		redirectDest bool
		programmatic bool
	}{
		{name: "enter", key: ui.KeyEnter},
		{name: "space", key: ui.KeySpace},
		{name: "read-redirects-focus", key: ui.KeyEnter, redirectDest: true},
		{name: "programmatic-begin-keeps-external-focus", programmatic: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := &filetree.FileNode{
				ID:        "src",
				Name:      "src",
				Path:      "/src",
				Directory: true,
				Error:     "load failed",
			}
			st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dir}}
			var dest ui.Element
			var ctx *ui.Context
			reads := 0

			h := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Column().Style(s.Size(s.Fill), s.Gap(8)).Children(func() {
					dest = ui.Button("Outside")
					filetree.FileTree(&st, filetree.Options{
						Label:  prop.Str("Files"),
						Height: 220,
						Read: func(filetree.FileTreeRead) {
							reads++
							if tc.redirectDest {
								dest.Focus()
							}
						},
					})
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			h.Frame()

			if tc.programmatic {
				dest.Focus()
				h.Frame()
				if !dest.Focused() {
					t.Fatal("outside button did not take focus")
				}
				st.Begin(dir)
				h.Frame()
				h.Frame()
				if !dest.Focused() {
					t.Fatal("programmatic retry transition stole focus from outside button")
				}
				return
			}

			if _, ok := h.Find("Retry"); !ok {
				t.Fatal("Retry button not mounted on error directory")
			}
			h.MustFocus("Retry")
			h.Frame()

			h.Key(0, tc.key)
			h.Frame()
			h.Frame()

			if reads != 1 {
				t.Fatalf("expected 1 Read callback, got %d", reads)
			}
			if _, ok := h.Find("Retry"); ok {
				t.Fatal("Retry button remained mounted after transitioning to Loading")
			}
			if tc.redirectDest {
				if !dest.Focused() || h.Focused("Files") {
					t.Fatalf("Retry handoff stole focus from Read redirect: destFocused=%v treeFocused=%v",
						dest.Focused(), h.Focused("Files"))
				}
				return
			}
			if !ctx.Root().FocusWithin() || !h.Focused("Files") {
				t.Fatalf("activating Retry via %s dropped focus instead of handing to tree: rootFocusWithin=%v treeFocused=%v",
					tc.name, ctx.Root().FocusWithin(), h.Focused("Files"))
			}
		})
	}
}

func TestSearchArrowDownPreventsOuterScrollJump(t *testing.T) {
	st := filetree.State{
		Nodes: []*filetree.FileNode{
			{ID: "one", Name: "one.go"},
			{ID: "two", Name: "two.go"},
			{ID: "three", Name: "three.go"},
		},
	}
	scroll := ui.NewScrollState()

	h := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Width(420), s.Height(180)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(60))
				filetree.FileTree(&st, filetree.Options{
					Label:  prop.Str("Files"),
					Search: true,
					Height: 260,
				})
				ui.Box().Style(s.Width(s.Fill), s.Height(260))
			})
		})
	}, testkit.WithSize(460, 220), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	scroll.ScrollTo(0, 60)
	h.Frame()
	beforeY := scroll.Y()
	if beforeY <= 0 {
		t.Fatalf("outer ScrollView did not scroll: y=%v", beforeY)
	}

	if err := h.Focus("Search loaded names or paths"); err != nil {
		t.Fatalf("failed to focus search input: %v", err)
	}
	h.Frame()
	scroll.ScrollTo(0, 60)
	h.Frame()
	beforeY = scroll.Y()

	h.Type("one")
	h.Frame()
	h.Key(0, ui.KeyDown)
	h.Frame()

	if !h.Focused("Files") {
		t.Fatal("ArrowDown from search did not focus Files tree")
	}
	if afterY := scroll.Y(); afterY != beforeY {
		t.Fatalf("ArrowDown from search jumped outer ScrollView: before=%v after=%v", beforeY, afterY)
	}
}

func TestRetryButtonHeldEnterDoesNotActivateSelectedFile(t *testing.T) {
	for _, inDialog := range []bool{false, true} {
		name := "main"
		if inDialog {
			name = "in-dialog"
		}
		t.Run(name, func(t *testing.T) {
			dir := &filetree.FileNode{
				ID:        "src",
				Name:      "src",
				Path:      "/src",
				Directory: true,
				Error:     "load failed",
			}
			other := &filetree.FileNode{
				ID:   "other",
				Name: "other.go",
				Path: "/other.go",
			}
			st := filetree.State{
				Ref:      fileTestRef(),
				Nodes:    []*filetree.FileNode{dir, other},
				Selected: "other",
			}
			dialogOpen := ui.NewSignal(true)
			reads := 0
			var activated []filetree.Item

			mountTree := func() {
				filetree.FileTree(&st, filetree.Options{
					Label:  prop.Str("Files"),
					Height: 220,
					Read: func(filetree.FileTreeRead) {
						reads++
					},
					OnActivate: func(item filetree.Item, permanent bool) {
						if permanent {
							activated = append(activated, item)
						}
					},
				})
			}

			h := testkit.New(t, func() {
				if inDialog {
					ui.DialogBase(dialogOpen, func(_, _ ui.Element) {
						ui.Column().Style(s.Width(420)).Children(mountTree)
					})
				} else {
					mountTree()
				}
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			h.Frame()

			if _, ok := h.Find("Retry"); !ok {
				t.Fatal("Retry button not mounted on error directory")
			}
			h.MustFocus("Retry")
			h.Frame()

			h.KeyPress(0, ui.KeyEnter)
			h.Frame()
			h.Frame()
			if reads != 1 {
				t.Fatalf("expected 1 Read callback, got %d", reads)
			}
			if !h.Focused("Files") {
				t.Fatal("tree did not take focus after Retry press")
			}

			h.KeyRepeat(0, ui.KeyEnter)
			h.Frame()
			if len(activated) != 0 {
				t.Fatalf("inherited Enter repeat after Retry activated files: %+v", activated)
			}

			h.KeyRelease(0, ui.KeyEnter)
			h.Frame()
			if !h.Focused("Files") {
				t.Fatal("tree lost focus after releasing Enter")
			}

			h.Key(0, ui.KeyEnter)
			h.Frame()
			if len(activated) != 1 || activated[0].ID != "other" {
				t.Fatalf("fresh Enter after release did not activate selected file: %+v", activated)
			}
		})
	}
}
