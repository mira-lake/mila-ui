package threadpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SessionEnvFooterOptions configures a quiet single-line execution-environment
// strip rendered beneath a session composer inside SessionCanvas.BottomDock.
// Omit empty fields to hide individual segments; supply OnHide to expose the
// trailing eye-off toggle.
type SessionEnvFooterOptions struct {
	Label        string
	Node         string
	NodeIcon     *ui.SVG
	Project      string
	ProjectIcon  *ui.SVG
	Branch       string
	BranchIcon   *ui.SVG
	HideLabel    string
	OnHide       func()
	ReduceMotion bool
}

// SessionEnvFooter renders a subtle single-line bar displaying active node,
// project/worktree, and Git branch metadata with an optional trailing hide
// button. Returns a zero-height hidden placeholder when all segments are empty.
func SessionEnvFooter(o SessionEnvFooterOptions) ui.Element {
	if o.Node == "" && o.Project == "" && o.Branch == "" {
		return ui.Box().Style(s.Width(0), s.Height(0)).Hidden(true).AccessHidden(true)
	}
	muted := theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Muted })
	primary := theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Primary })
	tokens := theme.TokensOf()
	caption := s.Dynamic(func() s.Attr { return tokens.Get().Typography.Style(theme.TextCaption).Attr() })
	label := o.Label
	if label == "" {
		label = "Bottom environment bar"
	}
	return ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Padding(0, theme.SpaceMicro), s.Gap(theme.SpaceControl)).
		Label(label).
		Children(func() {
			if o.Node != "" {
				nodeIcon := o.NodeIcon
				if nodeIcon == nil {
					nodeIcon = icons.Server()
				}
				ui.Row().Key("node").Style(s.MinWidth(0), s.Shrink(1), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
					ui.Icon(nodeIcon).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(muted), s.NoShrink(true)).AccessHidden(true)
					ui.Text(o.Node).Style(caption).Style(s.TextColor(muted)).Style(s.MinWidth(0)).Style(s.Shrink(1)).Style(s.SingleLine(true)).Style(s.Ellipsis("…"))
				})
			}

			if o.Project != "" {
				projIcon := o.ProjectIcon
				if projIcon == nil {
					projIcon = icons.Folder()
				}
				ui.Row().Key("project").Style(s.MinWidth(0), s.Shrink(1), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
					ui.Icon(projIcon).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(muted), s.NoShrink(true)).AccessHidden(true)
					ui.Text(o.Project).Style(caption).Style(s.TextColor(muted)).Style(s.MinWidth(0)).Style(s.Shrink(1)).Style(s.SingleLine(true)).Style(s.Ellipsis("…"))
				})
			}

			if o.Branch != "" {
				branchIcon := o.BranchIcon
				if branchIcon == nil {
					branchIcon = icons.GitBranch()
				}
				ui.Row().Key("branch").Style(s.MinWidth(0), s.Shrink(1), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
					ui.Icon(branchIcon).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(muted), s.NoShrink(true)).AccessHidden(true)
					ui.Text(o.Branch).Style(caption).Style(s.TextColor(muted)).Style(s.MinWidth(0)).Style(s.Shrink(1)).Style(s.SingleLine(true)).Style(s.Ellipsis("…"))
				})
			}

			ui.Box().Style(s.Grow(1), s.MinWidth(0))

			if o.OnHide != nil {
				hideLabel := o.HideLabel
				if hideLabel == "" {
					hideLabel = "Hide environment bar"
				}
				mountHide := func() {
					btn := onPanelClick(button.IconButton(hideLabel, icons.EyeOff(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).Key("hide").Tooltip(hideLabel), o.OnHide)
					btn.Style(s.TextColor(muted), s.Dynamic(func() s.Attr { hot := s.TextColor(primary()); return s.Of(s.Hover(hot), s.FocusVisible(hot)) }))
				}
				if o.ReduceMotion {
					theme.WithReducedMotion(mount.Reduced(o.ReduceMotion, nil), mountHide)
				} else {
					mountHide()
				}
			}
		})
}

// SessionEnvRestoreOptions configures SessionEnvRestoreButton, the quiet
// compact eye icon paired with a hidden SessionEnvFooter.
type SessionEnvRestoreOptions struct {
	Label        string
	ReduceMotion bool
	OnRestore    func()
}

// SessionEnvRestoreButton renders a compact muted eye button for restoring a
// hidden SessionEnvFooter (typically placed in a workspace tab or header bar).
func SessionEnvRestoreButton(o SessionEnvRestoreOptions) ui.Element {
	muted := theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Muted })
	primary := theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Primary })
	label := o.Label
	if label == "" {
		label = "Show environment bar"
	}
	var btn ui.Element
	mountRestore := func() {
		btn = button.IconButton(label, icons.Eye(), button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		}).Tooltip(label)
		btn.Style(s.TextColor(muted), s.Dynamic(func() s.Attr { hot := s.TextColor(primary()); return s.Of(s.Hover(hot), s.FocusVisible(hot)) }))
		if o.OnRestore != nil {
			onPanelClick(btn, o.OnRestore)
		}
	}
	if o.ReduceMotion {
		theme.WithReducedMotion(mount.Reduced(o.ReduceMotion, nil), mountRestore)
	} else {
		mountRestore()
	}
	return btn
}
