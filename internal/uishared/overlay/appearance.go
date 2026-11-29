package overlay

import "github.com/egoist/mygo/ui"

// ThemeMatch describes which parts of a supplied appearance a window can adopt.
type ThemeMatch uint8

const (
	// ForeignTheme belongs to another window theme.
	ForeignTheme ThemeMatch = iota
	// MaterialOnly has no associated theme and supplies only overlay material.
	MaterialOnly
	// WindowTheme supplies the window's colors and overlay material.
	WindowTheme
)

// MatchTheme classifies an appearance's theme by pointer identity.
func MatchTheme(window, appearance *ui.Theme) ThemeMatch {
	if appearance == nil {
		return MaterialOnly
	}
	if appearance == window {
		return WindowTheme
	}
	return ForeignTheme
}
