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

func (s *State) renderFilesPanel(locale string, _ ui.Reader[float32], reduced ui.Reader[bool]) {
	p := &s.c1
	var data *ui.Signal[*threadpanel.FilesData]
	ui.Watch(p.observeFiles, func(_, _ uint64) {
		next := new(p.filesData(locale))
		if data == nil {
			data = ui.NewSignal(next)
		} else {
			data.Set(next)
		}
	})
	lastShared := sharedEditorPrefs(p.filesPrefs)
	prefs := ui.NewMemoFunc(func() *panelEditorPrefs {
		s.observeWorkspace()
		cur := sharedEditorPrefs(p.filesPrefs)
		lastShared = cur
		return new(cur)
	}, func(a, b *panelEditorPrefs) bool { return *a == *b })
	firstPrefs := true
	ui.Watch(prefs.Get, func(_, _ *panelEditorPrefs) {
		if firstPrefs {
			firstPrefs = false
			return
		}
		p.filesPanel.Refresh()
	})
	opts := threadpanel.FilesOptions{
		Prefs: &p.filesPrefs,
		OnPrefsChange: func(next threadpanel.FilesPrefs) {
			prev := *prefs.Peek()
			cur := sharedEditorPrefs(next)
			p.filesPrefs = next
			if cur != prev || cur != lastShared {
				lastShared = cur
				s.workspaceChanged()
			}
		},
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
	render := func() {
		threadpanel.FilesPanel(&p.filesPanel, data, opts).Key("wb-c1-files-panel").Style(style.Grow(1), style.MinHeight(0))
	}
	if reduced != nil {
		theme.WithReducedMotion(reduced, render).Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0))
	} else {
		render()
	}
	firstReveal := true
	ui.Watch(p.observeFilesReveal, func(seq, _ uint64) {
		if firstReveal {
			firstReveal = false
			return
		}
		if seq > 0 {
			p.filesPanel.RevealActive(s.nav.prefs.RevealHighlight())
		}
	})
	panelFeedback("wb-c1-files-feedback", locale, p.filesFeedback)
}

func (p *c1PanelsState) renderSampleHTMLPreview(locale string, rec *wbFileRecord) {
	tokens := theme.TokensOf()
	muted := wbMutedText(tokens)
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
				badge.Text("HTML", badge.Options{Tone: func() badge.Tone { return badge.BadgeAccent }, Size: badge.BadgeSmall, Decorative: true}).Key("tag")
			})
			ui.Text(wbText(locale, "Workspace 概览", "Workspace Overview")).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Title }),
				style.FontWeight(600), wbPrimaryText(tokens))
			ui.Text(wbText(locale, "嵌入文件查看器中渲染的 HTML 示例预览页面。",
				"Sample HTML preview rendered inside the embedded file viewer.")).Style(
				wbBodySize(tokens), wbSecondaryText(tokens))
			ui.Row().Key("metrics").Style(style.Wrap(true), style.Gap(theme.SpaceTight), style.Padding(theme.SpaceMicro, 0, 0, 0)).Children(func() {
				badge.Text(wbText(locale, "示例预览", "Sample preview"), badge.Options{Tone: func() badge.Tone { return badge.BadgeSuccess }, Size: badge.BadgeSmall}).Key("passed")
				badge.Text("340 / 760 DIP", badge.Options{Tone: func() badge.Tone { return badge.BadgeNeutral }, Size: badge.BadgeSmall}).Key("widths")
			})
		})
	})
}
