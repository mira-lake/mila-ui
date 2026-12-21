package approval

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

func isChinese(c *ui.Context) bool {
	return i18n.IsChineseLocale(i18n.ResolveLocaleIn(c))
}

func localizedText(c *ui.Context, zh, en string) string {
	if isChinese(c) {
		return zh
	}
	return en
}

func sharedText(c *ui.Context, key string) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
}

func copyFileCount(c *ui.Context, n int) string {
	if isChinese(c) {
		return strconv.Itoa(n) + " 个文件"
	}
	if n == 1 {
		return "1 file"
	}
	return strconv.Itoa(n) + " files"
}

func copyFilesRegionLabel(c *ui.Context) string {
	return localizedText(c, "待核对文件", "Files to review")
}

func copyUnnamedFile(c *ui.Context) string {
	return localizedText(c, "未命名文件", "Unnamed file")
}

func copyRawTab(c *ui.Context) string {
	return localizedText(c, "原文", "Source")
}

func copyViewModeLabel(c *ui.Context) string {
	return localizedText(c, "文件视图模式", "File view mode")
}

func copyCopyDiffLabel(c *ui.Context) string {
	return localizedText(c, "复制 Diff", "Copy diff")
}

func copyCopyCWDLabel(c *ui.Context) string {
	return localizedText(c, "复制目录", "Copy directory")
}

func copyWorkingDirectoryLabel(c *ui.Context) string {
	return localizedText(c, "工作目录", "Working directory")
}

func copyWorkingDirectoryMissing(c *ui.Context) string {
	return localizedText(c, "未提供工作目录，请核对执行范围。", "Working directory not specified. Verify execution scope.")
}

func copyCommandLabel(c *ui.Context) string {
	return localizedText(c, "执行命令", "Command")
}

func copyCommandMissing(c *ui.Context) string {
	return localizedText(c, "缺少完整命令内容，请核对后再继续。", "Command text is missing. Verify full scope before continuing.")
}

func copyMissingDetailDefault(c *ui.Context) string {
	return localizedText(c, "缺少审批详情，请核对完整范围后再决定。", "Details are unavailable. Verify full scope before deciding.")
}

func copyMissingFileContent(c *ui.Context) string {
	return localizedText(c, "该文件缺少 Diff 与原文内容。", "No diff or file text is available for this file.")
}

func copyBinaryPatchNotice(c *ui.Context) string {
	return localizedText(c, "二进制文件变更（无文本 Diff）。", "Binary file change (line diff unavailable).")
}

func copyOtherLabel(c *ui.Context) string {
	return localizedText(c, "其他", "Other")
}

func copyOtherDescription(c *ui.Context) string {
	return localizedText(c, "输入自定义回答", "Enter a custom answer")
}

func copyOtherInputLabel(c *ui.Context) string {
	return localizedText(c, "自定义回答", "Custom answer")
}

func copyOtherPlaceholder(c *ui.Context) string {
	return localizedText(c, "输入回答…", "Type your answer…")
}

func copyQuestionAnswerLabel(c *ui.Context) string {
	return localizedText(c, "回答", "Answer")
}

func copyQuestionMissing(c *ui.Context) string {
	return localizedText(c, "缺少提问详情。", "Question details are unavailable.")
}

func copyActionsLabel(c *ui.Context) string {
	return localizedText(c, "审批操作", "Approval actions")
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
