package approval

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

func sharedText(c *ui.Context, key string) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
}

func copyFileCount(c *ui.Context, n int) string {
	key := "approvalFileCount"
	if n == 1 {
		key = "approvalSingleFile"
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), key, map[string]any{"count": n})
}

func copyActionScope(c *ui.Context, count int) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "approvalActionScope", map[string]any{"count": count})
}

func copyFilesRegionLabel(c *ui.Context) string {
	return sharedText(c, "approvalFilesRegionLabel")
}

func copyUnnamedFile(c *ui.Context) string {
	return sharedText(c, "approvalUnnamedFile")
}

func copyRawTab(c *ui.Context) string {
	return sharedText(c, "approvalRawTab")
}

func copyViewModeLabel(c *ui.Context) string {
	return sharedText(c, "approvalViewModeLabel")
}

func copyCopyDiffLabel(c *ui.Context) string {
	return sharedText(c, "approvalCopyDiffLabel")
}

func copyCopyCWDLabel(c *ui.Context) string {
	return sharedText(c, "approvalCopyCWDLabel")
}

func copyWorkingDirectoryLabel(c *ui.Context) string {
	return sharedText(c, "approvalWorkingDirectoryLabel")
}

func copyWorkingDirectoryMissing(c *ui.Context) string {
	return sharedText(c, "approvalWorkingDirectoryMissing")
}

func copyCommandLabel(c *ui.Context) string {
	return sharedText(c, "approvalCommandLabel")
}

func copyCommandMissing(c *ui.Context) string {
	return sharedText(c, "approvalCommandMissing")
}

func copyMissingDetailDefault(c *ui.Context) string {
	return sharedText(c, "approvalMissingDetailDefault")
}

func copyMissingFileContent(c *ui.Context) string {
	return sharedText(c, "approvalMissingFileContent")
}

func copyBinaryPatchNotice(c *ui.Context) string {
	return sharedText(c, "approvalBinaryPatchNotice")
}

func copyOtherLabel(c *ui.Context) string {
	return sharedText(c, "approvalOtherLabel")
}

func copyOtherDescription(c *ui.Context) string {
	return sharedText(c, "approvalOtherDescription")
}

func copyOtherInputLabel(c *ui.Context) string {
	return sharedText(c, "approvalOtherInputLabel")
}

func copyOtherPlaceholder(c *ui.Context) string {
	return sharedText(c, "approvalOtherPlaceholder")
}

func copyQuestionAnswerLabel(c *ui.Context) string {
	return sharedText(c, "approvalQuestionAnswerLabel")
}

func copyClearSelection(c *ui.Context) string {
	return sharedText(c, "selectionBarClear")
}

func copyQuestionMissing(c *ui.Context) string {
	return sharedText(c, "approvalQuestionMissing")
}

func copyActionsLabel(c *ui.Context) string {
	return sharedText(c, "approvalActionsLabel")
}

// formatBytes renders a non-negative byte size compactly using IEC/SI-style
// short labels for desktop file inspection.
func formatBytes(n int) string {
	if n <= 0 {
		return ""
	}
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case n < kb:
		return strconv.Itoa(n) + " B"
	case n < mb:
		return fmt.Sprintf("%.1f KB", float64(n)/kb)
	case n < gb:
		return fmt.Sprintf("%.1f MB", float64(n)/mb)
	default:
		return fmt.Sprintf("%.1f GB", float64(n)/gb)
	}
}

// Preserve rename and mode headers, escaping and missing-final-newline markers.
func formatFilePatch(p editor.FilePatch, fallbackName string) string {
	if p.OldName == "" && p.NewName == "" {
		p.OldName, p.NewName = fallbackName, fallbackName
	}
	return p.Format()
}
