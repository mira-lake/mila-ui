package diffviewer

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type turnChangesFontKey struct {
	font     string
	fontSize float32
	zoom     float32
}

func currentTurnChangesFontKey(c *ui.Context) turnChangesFontKey {
	tok := theme.TokensOf(c)
	return turnChangesFontKey{
		font:     tok.Typography.UIFont,
		fontSize: tok.Typography.Body,
		zoom:     c.Zoom(),
	}
}

// splitChangePath splits a repository-relative or platform path into its base
// filename and normalized slash-separated parent directory.
func splitChangePath(raw string) (name, dir string) {
	return pathcore.SplitDisplayPath(raw)
}

// measureCaptionText returns the rounded width in DIPs for a single-line caption.
func measureCaptionText(c *ui.Context, text string, weight int, features string) float32 {
	if text == "" {
		return 0
	}
	w, _ := c.MeasureText(0, ui.Span{
		Text:     text,
		Size:     theme.TokensOf(c).Typography.Caption,
		Weight:   weight,
		Features: features,
	})
	return float32(math.Ceil(float64(w)))
}

// measureLabelText returns the rounded width in DIPs for a single-line row label.
func measureLabelText(c *ui.Context, text string, weight int) float32 {
	if text == "" {
		return 0
	}
	w, _ := c.MeasureText(0, ui.Span{
		Text:   text,
		Size:   theme.TokensOf(c).Typography.Label,
		Weight: weight,
	})
	return float32(math.Ceil(float64(w)))
}

// compactDirectoryPath shortens a long slash-separated directory path to fit
// within maxWidth DIPs while preserving trailing parent segments so narrow
// conversation columns keep the nearest folder context legible. It also reports
// whether the directory exceeds maxWidth (including single-segment directories
// or zero-width budgets that rely on text ellipsis).
func compactDirectoryPath(c *ui.Context, dir string, fullWidth, maxWidth float32) (display string, truncated bool) {
	if dir == "" || math.IsInf(float64(maxWidth), 0) || math.IsNaN(float64(maxWidth)) {
		return dir, false
	}
	if maxWidth <= 0 {
		return dir, fullWidth > 0
	}
	if fullWidth <= maxWidth {
		return dir, false
	}
	measure := func(s string) float32 {
		if s == dir {
			return fullWidth
		}
		return measureCaptionText(c, s, 400, "")
	}
	return pathcore.CompactDirectory(dir, maxWidth, measure), true
}
