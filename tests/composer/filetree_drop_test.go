package composer_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func dragBetween(tt *testkit.Harness, from, to ui.Rect) {
	fx, fy := from.X+min(from.W/2, 60), from.Y+from.H/2
	tx, ty := to.X+to.W/2, to.Y+to.H/2
	tt.Press(ui.Point{X: fx, Y: fy}, 0)
	tt.MoveTo(ui.Point{X: fx + 12, Y: fy})
	tt.MoveTo(ui.Point{X: tx, Y: ty})
	tt.Release(ui.Point{X: tx, Y: ty})
}

func TestFileTreeDropYieldsToAttachmentCallback(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	snippet := state.AddPastedSnippet("original paste")
	state.InsertAttachmentAnchor(snippet.ID, "paste", snippet.Preview, "[Paste]", "Paste", 0, 0)
	tree := filetree.State{Nodes: []*filetree.FileNode{{ID: "file", Name: "main.go", Path: "main.go"}}}
	const replacement = "@host keep the caret at the end"
	var selected []string
	opts := composer.Options{
		Attachments: composer.AttachmentOptions{
			Enabled: prop.True, InlineAnchors: prop.True,
			OnAttachmentsChange: func() {
				state.ReplaceDraftWithReferences(replacement, []composer.Reference{{
					ID: "host", Trigger: composer.TriggerMention, Token: "@host", RuneEnd: len("@host"),
				}})
			},
		},
		Completion: composer.CompletionOptions{
			OnSelect: func(ref composer.Reference) { selected = append(selected, ref.ID) },
		},
	}
	tt := newComposerTester(t, 720, 360, false, func() {
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(200)).Children(func() {
				filetree.FileTree(&tree, filetree.Options{Height: 180, ReadOnly: prop.True, AllowExternalDrag: prop.True})
			})
			ui.Column().Style(s.Grow(1)).Children(func() { composer.Composer(state, opts) })
		})
	})
	click(t, tt, "Message composer")
	tt.Key(ui.Cmd, ui.KeyA)
	from, fileOK := tt.Find("main.go")
	to, editorOK := tt.Find("Message composer")
	if !fileOK || !editorOK {
		t.Fatal("missing file row or composer")
	}
	dragBetween(tt, from, to)
	if state.Text != replacement || len(state.PastedSnippets()) != 0 {
		t.Fatalf("draft after drop = %q, pasted snippets = %v", state.Text, state.PastedSnippets())
	}
	if start, end := state.TextSelection(); start != len(replacement) || end != start || len(selected) != 0 {
		t.Fatalf("caret = (%d, %d), selections reported by drop = %q", start, end, selected)
	}
}

func TestFileTreeDragToComposerStructuredMentions(t *testing.T) {
	ref := func(p string) filetree.FileRef {
		return filetree.FileRef{
			Server:  "local",
			Session: "sess-1",
			Root:    "/repo",
			Source:  "workspace",
			Window:  "win-1",
			Path:    p,
		}
	}

	tree := filetree.State{
		Ref: filetree.FileRef{Server: "local", Session: "sess-1", Root: "/repo", Source: "workspace", Window: "win-1"},
		Nodes: []*filetree.FileNode{
			{
				ID: "dir-alpha", Name: "alpha", Path: "pkg/alpha", Ref: ref("pkg/alpha"), Directory: true, Loaded: true, Expanded: true,
				Children: []*filetree.FileNode{
					{ID: "alpha-config", Name: "config.go", Path: "pkg/alpha/config.go", Ref: ref("pkg/alpha/config.go")},
					{ID: "alpha-retry", Name: "retry.go", Path: "pkg/alpha/retry.go", Ref: ref("pkg/alpha/retry.go")},
				},
			},
			{
				ID: "dir-beta", Name: "beta", Path: "pkg/beta", Ref: ref("pkg/beta"), Directory: true, Loaded: true, Expanded: true,
				Children: []*filetree.FileNode{
					{ID: "beta-config", Name: "config.go", Path: "pkg/beta/config.go", Ref: ref("pkg/beta/config.go")},
				},
			},
		},
	}

	comp := composer.NewState()
	t.Cleanup(comp.Close)
	comp.ReplaceDraft("Compare")

	var moved []filetree.FileTreeActionRequest
	var submitted []composer.SubmitEvent
	var selected []composer.Reference
	readOnly := ui.NewSignal(true)

	tt := newTester(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Gap(16), s.Align(s.Start)).Children(func() {
			ui.Box().Style(s.Width(240), s.NoShrink(true)).Children(func() {
				var action func(filetree.FileTreeActionRequest)
				action = func(req filetree.FileTreeActionRequest) {
					if !readOnly.Peek() {
						moved = append(moved, req)
					}
				}
				filetree.FileTree(&tree, filetree.Options{
					Label:             prop.Str("Files"),
					Height:            260,
					HideHeader:        true,
					Multiple:          true,
					ReadOnly:          readOnly.Get,
					AllowExternalDrag: prop.True,
					OnAction:          action,
				})
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				composer.Composer(comp, composer.Options{
					Label: prop.Str("Prompt"),
					Completion: composer.CompletionOptions{
						OnSelect: func(ref composer.Reference) {
							selected = append(selected, ref)
						},
					},
					OnSubmit: func(ev composer.SubmitEvent) {
						submitted = append(submitted, ev)
					},
				})
			})
		})
	}, 860, 420)
	tt.SetLocale("en")

	// Locate both identically named config.go rows by vertical order (alpha first, beta second).
	alphaDir, ok := tt.Find("alpha")
	if !ok {
		t.Fatal("missing alpha folder row")
	}
	betaDir, ok := tt.Find("beta")
	if !ok {
		t.Fatal("missing beta folder row")
	}
	promptRect, ok := tt.Find("Prompt")
	if !ok {
		t.Fatal("missing composer prompt")
	}

	// Each child row sits directly below its expanded directory row (24 DIP height).
	alphaConfigRect := ui.Rect{X: alphaDir.X, Y: alphaDir.Y + alphaDir.H + 2, W: alphaDir.W, H: alphaDir.H}
	betaConfigRect := ui.Rect{X: betaDir.X, Y: betaDir.Y + betaDir.H + 2, W: betaDir.W, H: betaDir.H}

	// 1. Drag pkg/alpha/config.go into Composer while ReadOnly + AllowExternalDrag.
	// Short inline refs display the basename by default while preserving full path metadata.
	dragBetween(tt, alphaConfigRect, promptRect)
	if !strings.Contains(comp.Text, "Compare") || !strings.Contains(comp.Text, "@config.go") {
		t.Fatalf("first drag did not preserve draft and insert alpha config mention: %q", comp.Text)
	}

	// 2. Drag pkg/beta/config.go (same basename, different directory) into Composer.
	// Both references automatically expand to their shortest distinguishing suffix.
	dragBetween(tt, betaConfigRect, promptRect)
	if !strings.Contains(comp.Text, "@alpha/config.go") || !strings.Contains(comp.Text, "@beta/config.go") {
		t.Fatalf("second drag did not disambiguate colliding config mentions: %q", comp.Text)
	}

	// 3. Drag the alpha folder itself into Composer.
	dragBetween(tt, alphaDir, promptRect)
	if !strings.Contains(comp.Text, "@alpha/") {
		t.Fatalf("folder drag did not insert directory mention: %q", comp.Text)
	}

	// 4. Submit manually and verify full FileRef provenance and FullToken distinguish both config.go files and folder.
	click(t, tt, "Prompt")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(submitted) != 1 {
		t.Fatalf("expected 1 submission, got %d", len(submitted))
	}
	refs := submitted[0].References
	if len(refs) != 3 {
		t.Fatalf("expected 3 structured references, got %d: %+v", len(refs), refs)
	}
	if refs[0].ID != "alpha-config" || refs[0].Token != "@alpha/config.go" || refs[0].FullToken != "@pkg/alpha/config.go" ||
		refs[0].Meta["path"] != "pkg/alpha/config.go" || refs[0].Meta["root"] != "/repo" || refs[0].Meta["server"] != "local" {
		t.Fatalf("unexpected ref[0]: %+v", refs[0])
	}
	if refs[1].ID != "beta-config" || refs[1].Token != "@beta/config.go" || refs[1].FullToken != "@pkg/beta/config.go" ||
		refs[1].Meta["path"] != "pkg/beta/config.go" || refs[1].Meta["source"] != "workspace" {
		t.Fatalf("unexpected ref[1]: %+v", refs[1])
	}
	if refs[2].ID != "dir-alpha" || refs[2].Token != "@alpha/" || refs[2].FullToken != "@pkg/alpha/" ||
		refs[2].Category != "folder" || refs[2].Meta["directory"] != "true" {
		t.Fatalf("unexpected folder ref[2]: %+v", refs[2])
	}

	// 5. Multi-selected files drag inserts all selected files in one drop.
	comp.ClearDraft()
	tt.Frame()
	if err := tt.Click("retry.go"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyUp)
	retryRect, ok := tt.Find("retry.go")
	if !ok {
		t.Fatal("missing retry.go row")
	}
	dragBetween(tt, retryRect, promptRect)
	if !strings.Contains(comp.Text, "@config.go") || !strings.Contains(comp.Text, "@retry.go") {
		t.Fatalf("multi-select drag did not insert both selected files: %q", comp.Text)
	}
	if multiRefs := comp.References(); len(multiRefs) != 2 ||
		multiRefs[0].FullToken != "@pkg/alpha/config.go" || multiRefs[1].FullToken != "@pkg/alpha/retry.go" {
		t.Fatalf("multi-select drag lost full path tokens: %+v", multiRefs)
	}

	// 6. Dropping onto an intra-tree folder while writable still dispatches FileTreeMove
	// (carrying both selected items from the multi-selection above).
	readOnly.Set(false)
	tt.Frame()
	dragBetween(tt, alphaConfigRect, betaDir)
	if len(moved) != 1 || moved[0].Action != filetree.FileTreeMove || moved[0].Target.ID != "dir-beta" ||
		len(moved[0].Items) != 2 || moved[0].Items[0].ID != "alpha-config" || moved[0].Items[1].ID != "alpha-retry" {
		t.Fatalf("intra-tree move broken after filedrag refactor: %+v", moved)
	}

	// 7. Dragging the exact same file a second time reports the second occurrence's
	// RuneStart/RuneEnd in OnSelect rather than re-reporting the first occurrence.
	readOnly.Set(true)
	comp.ClearDraft()
	selected = nil
	tt.ClickAt(ui.Point{X: alphaConfigRect.X + alphaConfigRect.W/2, Y: alphaConfigRect.Y + alphaConfigRect.H/2})
	tt.Frame()
	dragBetween(tt, alphaConfigRect, promptRect)
	dragBetween(tt, alphaConfigRect, promptRect)
	if len(selected) != 2 || selected[0].RuneStart == selected[1].RuneStart || selected[1].RuneStart <= selected[0].RuneEnd {
		t.Fatalf("second drop of same file reported wrong OnSelect spans: %+v (text=%q)", selected, comp.Text)
	}
}

func TestFileTreeDropPrunesOverwrittenAnchorAndChecksLiveSource(t *testing.T) {
	tree := &filetree.State{
		Ref: filetree.FileRef{Server: "local", Root: "/a", Source: "workspace"},
		Nodes: []*filetree.FileNode{
			{ID: "f1", Name: "main.go", Path: "main.go"},
		},
	}
	comp := composer.NewState()
	t.Cleanup(comp.Close)

	allowDrag := ui.NewSignal(true)
	tt := newTester(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(12)).Children(func() {
			ui.Column().Style(s.Width(240), s.Height(s.Fill)).Children(func() {
				filetree.FileTree(tree, filetree.Options{
					Label:             prop.Str("Tree"),
					Height:            300,
					ReadOnly:          prop.True,
					AllowExternalDrag: allowDrag.Get,
				})
			})
			ui.Column().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
				composer.Composer(comp, composer.Options{
					Label: prop.Str("Prompt"),
					Attachments: composer.AttachmentOptions{
						Enabled:       prop.True,
						InlineAnchors: prop.True,
					},
				})
			})
		})
	}, 900, 420)
	tt.SetLocale("en")
	tt.Frame()

	// 1. Overwriting a selected [Paste 1] anchor via file drop prunes its backing pasted snippet.
	sn := comp.AddPastedSnippet("secret long paste\nline 2\nline 3")
	comp.QueueAttachmentAnchor(sn.ID, "paste", sn.Preview)
	tt.Frame()
	if !strings.Contains(comp.Text, "[Paste 1]") || len(comp.PastedSnippets()) != 1 {
		t.Fatalf("expected [Paste 1] anchor and 1 snippet, got text=%q snippets=%d", comp.Text, len(comp.PastedSnippets()))
	}
	click(t, tt, "Prompt")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Frame()

	fileRect, ok := tt.Find("main.go")
	if !ok {
		t.Fatal("missing main.go row")
	}
	promptRect, ok := tt.Find("Prompt")
	if !ok {
		t.Fatal("missing Prompt")
	}
	dragBetween(tt, fileRect, promptRect)
	if len(comp.PastedSnippets()) != 0 {
		t.Fatalf("overwriting [Paste 1] via file drop left orphaned pasted snippet: %+v", comp.PastedSnippets())
	}

	// 2. Revoking AllowExternalDrag mid-drag rejects release cleanly.
	comp.ClearDraft()
	tt.Frame()
	fromX, fromY := fileRect.X+fileRect.W/2, fileRect.Y+fileRect.H/2
	toX, toY := promptRect.X+promptRect.W/2, promptRect.Y+promptRect.H/2
	t.Run("export revoked", func(t *testing.T) {
		tt.Press(ui.Point{X: fromX, Y: fromY}, 0)
		tt.MoveTo(ui.Point{X: fromX + 16, Y: fromY})
		tt.MoveTo(ui.Point{X: toX, Y: toY})
		allowDrag.Set(false)
		tt.Frame()
		tt.Release(ui.Point{X: toX, Y: toY})
		tt.Frame()
		if comp.Text != "" {
			t.Fatalf("revoking AllowExternalDrag mid-drag still inserted mention: %q", comp.Text)
		}
	})

	// 3. Replacing tree nodes mid-drag rejects stale source release.
	t.Run("nodes removed", func(t *testing.T) {
		comp.ClearDraft()
		allowDrag.Set(true)
		tt.Frame()
		tt.Press(ui.Point{X: fromX, Y: fromY}, 0)
		tt.MoveTo(ui.Point{X: fromX + 16, Y: fromY})
		tt.MoveTo(ui.Point{X: toX, Y: toY})
		tree.Replace(nil)
		tt.Frame()
		tt.Release(ui.Point{X: toX, Y: toY})
		tt.Frame()
		if comp.Text != "" {
			t.Fatalf("tree.Replace(nil) mid-drag still inserted stale mention: %q", comp.Text)
		}
	})
}
