package gallery

import (
	"strings"

	"github.com/mira-lake/mila-ui/ui/theme"
)

// ConfigureTypeface applies a host-loaded interface family across appearances
// that have no explicit interface font.
// Call before showing the window. Empty restores the platform family.
// Code and terminal fonts retain their own monospace policies.
func (s *State) ConfigureTypeface(family string) {
	s.fontFamily = family
	if s.Appearance != nil && s.Appearance.Theme != nil && s.Appearance.Options.Typography.UIFont == "" {
		s.Appearance.Theme.Font = family
	}
}

// UpdateTypeface swaps the host interface font at runtime without mutating the
// active theme in place or committing an in-flight tint drag preview.
func (s *State) UpdateTypeface(family string) bool {
	if s == nil {
		return false
	}
	family = strings.TrimSpace(family)
	prev := strings.TrimSpace(s.fontFamily)
	if family == "" || family == prev {
		return false
	}
	s.fontFamily = family
	if s.Appearance == nil || s.Appearance.Theme == nil {
		return true
	}
	opts := s.currentAppearanceOptions()
	if opts.Typography.UIFont != "" {
		rewritten, ok := rewriteHostFontStack(opts.Typography.UIFont, prev, family)
		if !ok {
			return false
		}
		opts.Typography.UIFont = rewritten
	}
	s.adoptPreview(theme.NewAppearance(opts))
	return true
}

func hostFallbackTail(family string) string {
	_, tail, ok := strings.Cut(strings.TrimSpace(family), ",")
	if !ok {
		return ""
	}
	return strings.TrimSpace(tail)
}

func rewriteHostFontStack(current, prevHost, nextHost string) (string, bool) {
	if prevHost == "" || nextHost == "" || prevHost == nextHost {
		return current, false
	}
	if prefix, ok := strings.CutSuffix(current, ", "+prevHost); ok && prefix != "" {
		return prefix + ", " + nextHost, true
	}
	prevTail := hostFallbackTail(prevHost)
	nextTail := hostFallbackTail(nextHost)
	if prevTail != "" && nextTail != "" && prevTail != nextTail {
		if prefix, ok := strings.CutSuffix(current, ", "+prevTail); ok && prefix != "" {
			return prefix + ", " + nextTail, true
		}
	}
	return current, false
}
