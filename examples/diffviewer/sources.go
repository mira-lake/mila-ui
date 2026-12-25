package diffviewerexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DiffViewer13 demonstrates parsing a partial unified diff patch while handling invalid or binary inputs.
//
//mila:example DiffViewer-13
func DiffViewer13(
	comparison *editor.DiffState,
	rawPatch string,
	showPatchError func(error),
	showNonTextPatchMetadata func([]editor.FilePatch),
) {
	// Retain rawPatch separately for exact byte copy. Parse once per host snapshot so
	// original hunk line coordinates are preserved.
	if comparison.Old == nil && comparison.New == nil {
		patches, err := editor.ParsePatch(rawPatch)
		if err != nil {
			showPatchError(err)
			return
		}
		if len(patches) != 1 || patches[0].Binary || len(patches[0].Hunks) == 0 {
			showNonTextPatchMetadata(patches)
			return
		}
		comparison.SetPatch(patches[0])
		comparison.Old.SetLanguage(editor.LanguageNamed("go"))
		comparison.New.SetLanguage(editor.LanguageNamed("go"))
	}
	diffviewer.DiffViewer(comparison, diffviewer.Options{
		Title:     prop.Str("config.go"),
		OldTitle:  prop.Str("a/config.go"),
		NewTitle:  prop.Str("b/config.go"),
		Controls:  true,
		CopyNew:   true,
		Height:    340,
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
	})
}

// DiffViewer14 demonstrates added (empty Old) and deleted (empty New) file diffs as separate retained states.
//
//mila:example DiffViewer-14
func DiffViewer14(added, deleted *editor.DiffState) {
	// Outside View: construct one retained *editor.DiffState per file—empty Old for an added file
	// and empty New for a deleted file.
	ui.Column().Style(style.Width(style.Fill), style.Gap(16)).Children(func() {
		diffviewer.DiffViewer(added, diffviewer.Options{
			Title:    prop.Str("added.go"),
			Height:   200,
			Controls: true,
			CopyNew:  true,
		}).Key("added")
		diffviewer.DiffViewer(deleted, diffviewer.Options{
			Title:    prop.Str("deleted.go"),
			Height:   200,
			Controls: true,
			CopyNew:  true,
		}).Key("deleted")
	})
}

// DiffViewer15 demonstrates unchanged identical buffers alongside two empty buffers.
//
//mila:example DiffViewer-15
func DiffViewer15(unchanged, empty *editor.DiffState) {
	// Outside View: equal nonempty text remains readable; two empty buffers report an honest
	// no-difference state. Keep binary or unavailable inputs as a separate host state.
	ui.Column().Style(style.Width(style.Fill), style.Gap(16)).Children(func() {
		diffviewer.DiffViewer(unchanged, diffviewer.Options{
			Title:    prop.Str("unchanged.go"),
			Height:   200,
			Controls: true,
			CopyNew:  true,
		}).Key("unchanged")
		diffviewer.DiffViewer(empty, diffviewer.Options{
			Title:    prop.Str("empty.go"),
			Height:   200,
			Controls: true,
			CopyNew:  true,
		}).Key("empty")
	})
}

// DiffViewer16 demonstrates a large virtualized diff with an explicit jump-to-final-hunk action.
//
//mila:example DiffViewer-16
func DiffViewer16(comparison *editor.DiffState) {
	// Outside View: construct the 10,000-line fixture once, not during rendering.
	// Native scrolling virtualizes the visible rows, not the diff computation.
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
		diffviewer.DiffViewer(comparison, diffviewer.Options{
			Title:     prop.Str("config.go"),
			OldTitle:  prop.Str("base"),
			NewTitle:  prop.Str("working"),
			Controls:  true,
			CopyNew:   true,
			Height:    340,
			Style:     codeblock.CodeStyleMila,
			ColorMode: codeblock.CodeColorAuto,
		})
		// The buffers request a redraw on completion. If layout consumed the
		// result without notifying bindings, publish it after that frame.
		ui.Watch(comparison.Comparing, func(pending, _ bool) {
			if pending {
				ui.AfterFrame(func() {
					if !comparison.Comparing() {
						comparison.Refresh()
					}
				})
			}
		})
		jump := button.Button("Jump to last hunk", button.Options{}).Disabled(func() bool {
			if comparison.Comparing() {
				return true
			}
			added, deleted := comparison.Stats()
			return added == 0 && deleted == 0
		})
		button.BindClick(jump, func() func() bool {
			if comparison.Comparing() {
				return prop.False
			}
			old, next := comparison.Old, comparison.New
			oldVersion, newVersion := old.Version(), next.Version()
			return func() bool {
				return old == comparison.Old && next == comparison.New &&
					old.Version() == oldVersion && next.Version() == newVersion
			}
		}, func() {
			if comparison.Comparing() {
				return
			}
			if n := len(comparison.Hunks()); n > 0 {
				comparison.GoToHunk(n - 1)
			}
		})
	})
}
