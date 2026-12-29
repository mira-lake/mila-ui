// Package markdownexamples contains canonical, compilable Mila UI Markdown reader and stream usage examples.
package markdownexamples

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// ReaderModel holds host-owned Markdown reader state for one window.
type ReaderModel struct {
	Reader markdown.State
}

// NewReaderModel initializes a Markdown reader state with host-owned link handling.
func NewReaderModel(onLink func(string)) *ReaderModel {
	m := &ReaderModel{}
	if onLink != nil {
		m.Reader.Native.OnLink = func(dest string) bool {
			onLink(dest)
			return true
		}
	}
	return m
}

// NewAnchorReaderModel initializes a reader state that scrolls to internal "#..." anchors
// and delegates external destinations to openLink.
func NewAnchorReaderModel(openLink func(string)) *ReaderModel {
	m := &ReaderModel{}
	m.Reader.Native.OnLink = func(dest string) bool {
		if strings.HasPrefix(dest, "#") {
			m.Reader.ScrollToAnchor(dest)
			return true
		}
		if openLink != nil {
			openLink(dest)
		}
		return true
	}
	return m
}

// Close releases retained reader state on permanent retirement.
func (m *ReaderModel) Close() { m.Reader.Reset() }

// MarkdownReader01 demonstrates standard headings and prose reading with original-source copy.
//
//mila:example MarkdownReader-01
func MarkdownReader01(model *ReaderModel, source string, active *ui.Signal[bool]) {
	// Outside View: retain one markdown.State per document/window, set host callbacks
	// on model.Reader.Native.OnLink (nil LoadImage performs no fetch), and call Reset() when clearing the view.
	markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
		Title:      prop.Str("README.md"),
		Height:     0,
		Controls:   true,
		CopySource: true,
		CopyCode:   false,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  prop.False,
		Paused:     func() bool { return active != nil && !active.Get() },
	})
}

// MarkdownReader02 demonstrates inline emphasis, code spans, marks, kbd, and line breaks.
//
//mila:example MarkdownReader-02
func MarkdownReader02(model *ReaderModel, source string, active *ui.Signal[bool]) {
	// Outside View: retain model.Reader (markdown.State) and call Reset() when clearing the view.
	markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
		Title:      prop.Str("README.md"),
		Height:     0,
		Controls:   true,
		CopySource: true,
		CopyCode:   false,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  prop.False,
		Paused:     func() bool { return active != nil && !active.Get() },
	})
}

// MarkdownReader03 demonstrates ordered, nested, and read-only task lists.
//
//mila:example MarkdownReader-03
func MarkdownReader03(model *ReaderModel, source string, active *ui.Signal[bool]) {
	// Outside View: retain model.Reader (markdown.State) and call Reset() when clearing the view.
	markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
		Title:      prop.Str("README.md"),
		Height:     0,
		Controls:   true,
		CopySource: true,
		CopyCode:   false,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  prop.False,
		Paused:     func() bool { return active != nil && !active.Get() },
	})
}

// MarkdownReader04 demonstrates blockquotes and alert callouts.
//
//mila:example MarkdownReader-04
func MarkdownReader04(model *ReaderModel, source string, active *ui.Signal[bool]) {
	// Outside View: retain model.Reader (markdown.State) and call Reset() when clearing the view.
	markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
		Title:      prop.Str("README.md"),
		Height:     0,
		Controls:   true,
		CopySource: true,
		CopyCode:   false,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  prop.False,
		Paused:     func() bool { return active != nil && !active.Get() },
	})
}

// MarkdownReader05 demonstrates aligned tables in a reader that grows with its content.
//
//mila:example MarkdownReader-05
func MarkdownReader05(model *ReaderModel, source string, active *ui.Signal[bool]) {
	// Outside View: retain model.Reader (markdown.State) and call Reset() when clearing the view.
	markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
		Title:      prop.Str("README.md"),
		Height:     0,
		Controls:   true,
		CopySource: true,
		CopyCode:   false,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  prop.False,
		Paused:     func() bool { return active != nil && !active.Get() },
	})
}

// MarkdownReader06 demonstrates links, footnotes, and internal anchor scrolling in a fixed-height reader with OnLink.
//
//mila:example MarkdownReader-06
func MarkdownReader06(model *ReaderModel, source string, active *ui.Signal[bool]) {
	// Outside View: retain model.Reader, route "#..." destinations to model.Reader.ScrollToAnchor,
	// delegate external links to the host, and call Reset() when clearing the view.
	markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
		Title:      prop.Str("README.md"),
		Height:     340,
		Controls:   true,
		CopySource: true,
		CopyCode:   false,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  prop.False,
		Paused:     func() bool { return active != nil && !active.Get() },
	})
}

// MarkdownReader07 demonstrates syntax-highlighted fenced code blocks with per-block copy buttons.
//
//mila:example MarkdownReader-07
func MarkdownReader07(model *ReaderModel, source string, active *ui.Signal[bool]) {
	// Outside View: retain model.Reader (markdown.State) and call Reset() when clearing the view.
	markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
		Title:      prop.Str("README.md"),
		Height:     340,
		Controls:   true,
		CopySource: true,
		CopyCode:   true,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  prop.False,
		Paused:     func() bool { return active != nil && !active.Get() },
	})
}

// MarkdownReader08 demonstrates long code lines with horizontal scrolling and toolbar wrap toggle.
//
//mila:example MarkdownReader-08
func MarkdownReader08(model *ReaderModel, source string, active *ui.Signal[bool]) {
	// Outside View: retain model.Reader (markdown.State) and call model.Reader.Reset() when
	// permanent retirement (not temporary hide); toggle wrapping via model.Reader.SetWrapCode.
	markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
		Title:      prop.Str("README.md"),
		Height:     0,
		Controls:   true,
		CopySource: true,
		CopyCode:   true,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  prop.False,
		Paused:     func() bool { return active != nil && !active.Get() },
	})
}

// MarkdownReader09 demonstrates code syntax themes, color mode override, and body size selection.
//
//mila:example MarkdownReader-09
func MarkdownReader09(model *ReaderModel, source string, active *ui.Signal[bool]) {
	// Outside View: retain model.Reader and call model.Reader.Reset() when clearing the view
	// (not temporary hide); live style/mode updates apply via SetStyle / SetColorMode.
	markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
		Title:      prop.Str("README.md"),
		Height:     340,
		Controls:   true,
		CopySource: true,
		CopyCode:   true,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  prop.False,
		Paused:     func() bool { return active != nil && !active.Get() },
	})
}
