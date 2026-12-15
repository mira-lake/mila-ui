// Package tagexamples contains canonical, compilable Mila UI tag usage examples.
package tagexamples

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
)

// EditableTag identifies one host-owned tag entry in an editable tag list.
type EditableTag struct {
	ID, Label string
}

// Model holds host-owned state for interactive tag examples.
type Model struct {
	Intercepted *ui.Signal[int]
	Shown       *ui.Signal[bool]
	Checked     *ui.Signal[bool]
	Tags        *ui.Signal[[]EditableTag]
	Selected    *ui.Signal[[]string]
}

// Tag01 demonstrates basic static tags and external link tags.
//
//mila:example Tag-01
func Tag01() {
	tag.Tag("Tag 1", tag.Options{})
	tag.LinkTag("Link", "https://github.com/mira-lake/mila-ui", tag.LinkTagOptions{
		External: true,
	})
}

// Tag02 demonstrates host-controlled tag closing, including intercepting close requests.
//
//mila:example Tag-02
func Tag02(model *Model) {
	// Initialize model.Intercepted with ui.NewSignal(0) and model.Shown with ui.NewSignal(true).
	// OnClose lets the host decide whether to remove the tag.
	tag.Tag("Prevent Default", tag.Options{
		OnClose: func() { model.Intercepted.Set(model.Intercepted.Peek() + 1) },
	})
	ui.Show(model.Shown, func() {
		tag.Tag("Tag 2", tag.Options{
			CloseIcon: icons.CircleX,
			OnClose:   func() { model.Shown.Set(false) },
		})
	})
}

// Tag03 demonstrates semantic status tags including a spinning processing indicator.
//
//mila:example Tag-03
func Tag03() {
	tag.Tag("success", tag.Options{
		Tone: func() tag.Tone { return tag.Success },
		Icon: icons.CircleCheck,
	})
	tag.Tag("processing", tag.Options{
		Tone: func() tag.Tone { return tag.Processing },
		Icon: icons.RefreshCw,
		Spin: prop.True,
	})
	tag.Tag("error", tag.Options{
		Tone:    func() tag.Tone { return tag.Danger },
		Variant: tag.Solid,
		Icon:    icons.CircleX,
	})
}

// Tag04 demonstrates semantic-tone and custom-color tags with leading icons.
//
//mila:example Tag-04
func Tag04() {
	tag.Tag("release/v0.8", tag.Options{
		Tone:    func() tag.Tone { return tag.Brand },
		Variant: tag.Subtle,
		Icon:    icons.GitBranch,
	})
	tag.Tag("#7c3aed", tag.Options{
		Color:   func() style.Color { return style.Hex("#7c3aed") },
		Variant: tag.Subtle,
		Icon:    icons.Bookmark,
	})
}

// Tag05 demonstrates a checkable filter tag bound to a host boolean signal.
//
//mila:example Tag-05
func Tag05(model *Model) {
	// Initialize model.Checked with ui.NewSignal(true) on the owning model.
	tag.CheckableTag(model.Checked, "MyGo", tag.Options{
		Tone:    func() tag.Tone { return tag.Processing },
		Variant: tag.Subtle,
	})
}

// Tag06 demonstrates a dynamically keyed list of host-removable tags.
//
//mila:example Tag-06
func Tag06(model *Model) {
	// Initialize model.Tags with ui.NewSignalFunc([]EditableTag{{ID: "seed-1", Label: "MyGo"}, {ID: "seed-2", Label: "Design Tokens"}}, nil).
	ui.For(model.Tags, func(t EditableTag) string { return t.ID }, func(t EditableTag) {
		tag.Tag(t.Label, tag.Options{
			OnClose: func() {
				items := slices.Clone(model.Tags.Peek())
				model.Tags.Set(slices.DeleteFunc(items, func(x EditableTag) bool { return x.ID == t.ID }))
			},
		})
	})
	// Append new tags with unique IDs from the editor's OnSubmit handler.
}

// Tag07 demonstrates animated dual-zone capability transfer tags.
//
//mila:example Tag-07
func Tag07(model *Model, applyCapabilities func([]string)) {
	// Initialize model.Selected with ui.NewSignalFunc([]string{"code-search", "terminal", "git-ops"}, nil).
	items := []tag.AnimatedItem{
		{ID: "code-search", Label: "Code Search", Icon: icons.Search()},
		{ID: "terminal", Label: "Terminal", Icon: icons.Terminal()},
		{ID: "git-ops", Label: "Git Worktree", Icon: icons.GitBranch()},
		{ID: "browser", Label: "Web Browser", Icon: icons.Globe()},
		{ID: "sql-query", Label: "SQL Query", Icon: icons.Database()},
		{ID: "file-edit", Label: "Code Patch", Icon: icons.FileCode()},
		{ID: "test-runner", Label: "Test Runner", Icon: icons.Zap()},
		{ID: "diff-review", Label: "Diff Review", Icon: icons.Layers()},
		{ID: "policy-audit", Label: "Policy Audit", Icon: icons.Shield()},
		{ID: "wrap-check", Label: "Multi-line Flex Wrap Reflow Verification", Icon: icons.Sparkles()},
	}
	tag.AnimatedTags(model.Selected, items, tag.AnimatedTagsOptions{
		ShowClear: true,
		Tone:      func() tag.Tone { return tag.Neutral },
		OnChange:  applyCapabilities,
	})
}
