package workbench

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

// Only these settings are shared with the standalone file viewers. Tree
// layout, including the preview width during a drag, belongs to FilesPanel.
type panelEditorPrefs struct {
	autoSave, disablePreview bool
	editor                   threadpanel.FilesEditorPrefs
}

func sharedEditorPrefs(p threadpanel.FilesPrefs) panelEditorPrefs {
	return panelEditorPrefs{p.AutoSave, p.DisablePreview, p.Editor}
}

type panelFileSource struct {
	prefs     panelEditorPrefs
	reveal    uint64
	highlight bool
}

func (s *State) renderFilesPanel(locale string, width ui.Reader[float32], reduced ui.Reader[bool]) {
	p := &s.c1
	source := ui.NewMemo(func() panelFileSource {
		s.observeWorkspace()
		return panelFileSource{
			prefs:     sharedEditorPrefs(p.filesPrefs),
			reveal:    p.filesRevealSeq,
			highlight: s.nav.prefs.RevealHighlight(),
		}
	})
	opts := threadpanel.FilesOptions{
		Prefs:        &p.filesPrefs,
		OnSelectFile: func(path string) { p.openFile(path) },
		OnCloseFile:  p.closeFile,
		OnCloseFiles: p.closeFiles,
		OnCopyPath: func(value string) {
			p.filesFeedback.Set(fmt.Sprintf(wbText(locale, "已复制 %s", "Copied %s"), value))
		},
		OnOpenInTab: func(path string) {
			s.openFileInB1Tab(locale, path)
			s.workspaceChanged()
		},
		OnSave: func(path, content string) {
			if s.closed {
				return
			}
			p.saveFile(path, content)
			p.filesFeedback.Set(fmt.Sprintf(wbText(locale, "已保存 %s", "Saved %s"), path))
			s.workspaceChanged()
		},
	}
	threadpanel.FilesPanel(&p.filesPanel, threadpanel.FilesData{}, threadpanel.FilesOptions{
		Snapshot: func() (threadpanel.FilesData, threadpanel.FilesOptions) {
			view := source.Get()
			next := opts
			next.Width = width.Get()
			next.ReduceMotion = reduced.Get()
			next.RevealSeq = view.reveal
			next.RevealHighlight = view.highlight
			next.OnPrefsChange = func(prefs threadpanel.FilesPrefs) {
				p.filesPrefs = prefs
				if sharedEditorPrefs(prefs) != view.prefs {
					s.workspaceChanged()
				}
			}
			return p.filesData(locale), next
		},
	}).Key("wb-c1-files-panel").Style(style.Grow(1), style.MinHeight(0))
	panelFeedback("wb-c1-files-feedback", locale, p.filesFeedback)
}

func (p *c1PanelsState) renderSampleHTMLPreview(locale string, rec *wbFileRecord) {
	tokens := theme.TokensOf()
	muted := style.TextColor(func() style.Color { return tokens.Get().Text.Muted })
	ui.Column().Key("html-preview-stage").Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0),
		style.Padding(theme.SpacePanel), style.Gap(theme.SpaceControl),
		style.Background(func() style.Color { return tokens.Get().Surface.Inset })).Children(func() {
		ui.Column().Key("html-preview-card").Style(style.Width(style.Fill), style.MaxWidth(520), style.AlignSelf(style.Center),
			style.Padding(theme.SpacePanel), style.Gap(theme.SpaceTight), style.Dynamic(func() style.Attr {
				tok := tokens.Get()
				bg := tok.Surface.Raised
				if tok.Mode == theme.AppearanceBlack {
					bg = tok.Surface.Canvas
				}
				return style.Of(style.Radius(tok.Radius.Card), style.BorderWidth(theme.BorderWidthBase),
					style.BorderColor(tok.Border.Base), style.Background(bg))
			})).Children(func() {
			ui.Row().Key("preview-head").Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.SpaceMicro)).Children(func() {
				ui.Icon(icons.Globe()).Style(style.Size(theme.IconSmall), muted).AccessHidden(true)
				ui.Text(rec.path).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Micro }), muted,
					style.Grow(1), style.SingleLine(true), style.Ellipsis("…"))
				badge.Badge(badge.Options{Text: "HTML", Tone: badge.BadgeAccent, Size: badge.BadgeSmall, Decorative: true}).Key("tag")
			})
			ui.Text(wbText(locale, "Workspace 概览", "Workspace Overview")).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Title }),
				style.FontWeight(600), style.TextColor(func() style.Color { return tokens.Get().Text.Primary }))
			ui.Text(wbText(locale, "嵌入文件查看器中渲染的 HTML 示例预览页面。",
				"Sample HTML preview rendered inside the embedded file viewer.")).Style(
				style.FontSize(func() float32 { return tokens.Get().Typography.Body }), style.TextColor(func() style.Color { return tokens.Get().Text.Secondary }))
			ui.Row().Key("metrics").Style(style.Wrap(true), style.Gap(theme.SpaceTight), style.Padding(theme.SpaceMicro, 0, 0, 0)).Children(func() {
				badge.Badge(badge.Options{Text: wbText(locale, "示例预览", "Sample preview"), Tone: badge.BadgeSuccess, Size: badge.BadgeSmall}).Key("passed")
				badge.Badge(badge.Options{Text: "340 / 760 DIP", Tone: badge.BadgeNeutral, Size: badge.BadgeSmall}).Key("widths")
			})
		})
	})
}
