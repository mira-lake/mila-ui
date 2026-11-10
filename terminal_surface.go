package mila

import (
	"fmt"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

// TerminalSurface adopts one host-initialized official Terminal. New/Load,
// resource lookup and transport I/O never occur in View. Close releases this
// terminal/Conn; stopping the actual remote process remains a host operation.
type TerminalSurface struct {
	Session TerminalSession
	term    *terminal.Terminal
}

func NewTerminalSurface(ref TerminalRef, term *terminal.Terminal) *TerminalSurface {
	return &TerminalSurface{Session: TerminalSession{Ref: ref}, term: term}
}
func (s *TerminalSurface) Close() error {
	s.Session.Close()
	if s.term != nil {
		err := s.term.Close()
		s.term = nil
		return err
	}
	return nil
}

// TerminalTheme maps the single Mila semantic palette into official VT roles.
// Shell hosts may deliberately use Theme(true) while the surrounding UI is light.
func TerminalTheme(t *ui.Theme) *terminal.Theme {
	p := Colors(t.Dark)
	return &terminal.Theme{Foreground: t.Text, Background: t.Background, Cursor: t.Focus, CursorText: t.Background, Selection: t.Selection, SelectionText: t.Text, Search: t.Warning, SearchText: t.Background, SearchSelected: t.Accent, SearchSelectedText: t.AccentText,
		Palette: [16]ui.Color{p.Inset, t.Danger, t.Success, t.Warning, t.Accent, p.Brand, t.Focus, t.TextMuted, t.Border, t.Danger, t.Success, t.Warning, t.AccentHover, p.Brand, t.Focus, t.Text}}
}

// SetTheme is an explicit host adoption action, outside the render path.
func (s *TerminalSurface) SetTheme(t *ui.Theme) {
	if s.term != nil {
		th := TerminalTheme(t)
		s.term.SetTheme(th, th)
	}
}

type TerminalSurfaceOptions struct {
	Ref                TerminalRef
	Title, Unavailable string
	// Header carries the owning panel's presentation actions. Title is the
	// fallback when Header.Title is empty; input and connection actions stay below.
	Header PanelHeaderOptions
	// Actions capture the original Ref, never a current-tab lookup.
	Fit, Reconnect, Release func(TerminalRef)
}

// View requires a bounded parent. The official View grows into remaining space.
// Hidden retains VT, scrollback and selection; host controls read suspension.
func (s *TerminalSurface) View(c *ui.Context, o TerminalSurfaceOptions) ui.Element {
	return ui.Column(c).FillWidth().Grow(1).MinHeight(0).MinWidth(0).Children(func() {
		if o.Ref != s.Session.Ref {
			ui.Text(c, "终端来源与原窗口不匹配").Role(ui.RoleStatus)
			return
		}
		header := o.Header
		if header.Title == "" {
			header.Title = o.Title
		}
		PanelHeader(c, header)
		f := s.Session.Facts
		ui.Column(c).FillWidth().MinWidth(0).Padding(SpaceControl).Gap(SpaceMicro).Children(func() {
			ui.Text(c, o.Ref.CoreOrShell+" · "+o.Ref.Source+" · "+o.Ref.Version).FontWeight(600).Selectable()
			ui.Text(c, "cwd · "+f.Cwd).FontSize(FontCaption).Selectable()
			ui.Text(c, f.Connection+" · "+f.Screen).FontSize(FontCaption).Role(ui.RoleStatus)
			ui.Text(c, fmt.Sprintf("画面 %d×%d · 源确认 %t", f.Requested.Cols, f.Requested.Rows, f.Requested == f.Confirmed && f.Confirmed.Sequence != 0)).FontSize(FontCaption)
			if f.ProcessExited {
				StableValue(c, ValueOptions{Label: "进程已退出 · 退出码", Known: f.ExitKnown, Value: commandExitLabel(f.ExitCode), Missing: "未知"})
			}
			inputStatus := "输入就绪"
			if !s.Session.InputReady() {
				inputStatus = "输入暂停：等待源确认"
			}
			ui.Text(c, inputStatus).FontSize(FontCaption).Role(ui.RoleStatus)
			if f.Error != "" {
				ui.Text(c, f.Error).TextColor(c.Theme().Danger).Selectable()
			}
			QueryBar(c, func() {
				for _, a := range []struct {
					key, label string
					fn         func(TerminalRef)
				}{{"fit", "适配尺寸", o.Fit}, {"reconnect", "重连", o.Reconnect}, {"release", "释放连接", o.Release}} {
					if a.fn != nil {
						c.Key(a.key)
						StyleButton(c, ui.Button(c, a.label), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { a.fn(o.Ref) })
					}
				}
			})
		})
		switch {
		case s.Session.closed:
			ui.Text(c, "终端资源已释放；进程状态以源回执为准").Role(ui.RoleStatus)
		case s.Session.Hidden:
			ui.Text(c, "终端画面已收起").Role(ui.RoleStatus)
		case s.term == nil:
			ui.Text(c, o.Unavailable).Role(ui.RoleStatus)
		default:
			c.Key(s.Session.Ref)
			terminal.View(c, s.term).Disabled(!s.Session.InputReady()).FillWidth().Grow(1).MinHeight(0).Label(header.Title)
		}
	})
}
