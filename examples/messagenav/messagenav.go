// Package messagenavexamples contains canonical, compilable Mila UI message navigation usage examples.
package messagenavexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

// Model holds host-owned navigator state and reading anchor signals.
type Model struct {
	Nav           messagenav.NavigatorState
	ReadingAnchor *ui.Signal[string]
	Prefs         *ui.Signal[messagenav.NavigatorPrefs]
}

// MessageNavigation01 demonstrates a wave turn rail with exact turn jumping and directory refresh/latest actions.
//
//mila:example MessageNav-01
func MessageNavigation01(model *Model, locateOriginalAnchor func(string), refreshIndex, returnToLatest func()) {
	// Retain one messagenav.NavigatorState per conversation/window on the owning model.
	anchors := []messagenav.Entry{
		{ID: "turn-1", Label: "Review the navigation layout", Detail: "Keep the wave rail synchronized with reading position.", Round: 1, Meta: "Turn 1"},
		{ID: "turn-2", Label: "Tighten spacing on narrow screens", Detail: "Preserve readable line length and jump targets.", Round: 2, Meta: "Turn 2"},
		{ID: "turn-3", Label: "Verify keyboard shortcuts", Detail: "Ensure Escape dismisses the open turn directory.", Round: 3, Meta: "Turn 3"},
	}
	messagenav.Navigator(&model.Nav, anchors, messagenav.NavigatorOptions{
		Options: messagenav.Options{
			Label:      prop.Str("Turns"),
			ActiveID:   model.ReadingAnchor.Get,
			OnNavigate: locateOriginalAnchor,
		},
		Prefs:      model.Prefs,
		TotalTurns: func() int { return len(anchors) },
		SavedTurns: func() int { return len(anchors) },
		OnRefresh:  refreshIndex,
		OnLatest:   returnToLatest,
	})
}

// MessageNavigation02 demonstrates a turn-and-chapter rail with independent chapter IDs and reverted history entries.
//
//mila:example MessageNav-02
func MessageNavigation02(model *Model, locateOriginalAnchor func(string), refreshIndex, returnToLatest func()) {
	// Retain one messagenav.NavigatorState per conversation/window on the owning model.
	anchors := []messagenav.Entry{
		{ID: "turn-1", Label: "Outline the migration plan", Detail: "Start with compiled examples.", Round: 1, Meta: "Turn 1"},
		{ID: "chapter-1", Kind: messagenav.Chapter, Round: 1, Label: "Architecture decisions", Detail: "Chapter anchors keep independent IDs.", Meta: "Chapter · Turn 1"},
		{ID: "turn-2", Label: "Audit edge cases", Detail: "Verify history toggle and scroll tracking.", Round: 2, Meta: "Turn 2"},
		{ID: "reverted-2", Round: 2, Reverted: true, Label: "Earlier draft branch", Detail: "Revealed by the panel's saved-history switch.", Meta: "Reverted · Turn 2"},
	}
	messagenav.Navigator(&model.Nav, anchors, messagenav.NavigatorOptions{
		Options: messagenav.Options{
			Label:      prop.Str("Turns & chapters"),
			ActiveID:   model.ReadingAnchor.Get,
			OnNavigate: locateOriginalAnchor,
		},
		Prefs:      model.Prefs,
		TotalTurns: func() int { return 2 },
		SavedTurns: func() int { return 3 },
		OnRefresh:  refreshIndex,
		OnLatest:   returnToLatest,
	})
	// Entry.Round supports exact numeric jumps; chapters retain independent IDs.
	// Entry.Reverted is revealed by the panel's saved-history switch.
}
