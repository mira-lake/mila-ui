package threadpanel

import (
	"github.com/egoist/mygo/ui"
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
func SessionEnvFooter(c *ui.Context, o SessionEnvFooterOptions) ui.Element {
	if o.Node == "" && o.Project == "" && o.Branch == "" {
		return ui.Box(c).Size(0, 0).Hidden(true).AccessHidden(true)
	}
	tok := theme.TokensOf(c)
	label := o.Label
	if label == "" {
		label = "Bottom environment bar"
	}
	return ui.Row(c).FillWidth().MinWidth(0).
		AlignItems(ui.Center).Padding(0, theme.SpaceMicro).Gap(theme.SpaceControl).
		Label(label).
		Children(func() {
			if o.Node != "" {
				nodeIcon := o.NodeIcon
				if nodeIcon == nil {
					nodeIcon = icons.Server()
				}
				ui.Row(c.Key("node")).MinWidth(0).Shrink(1).
					AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
					ui.Icon(c, nodeIcon).Size(theme.IconMicro, theme.IconMicro).
						TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					tok.Typography.Apply(ui.Text(c, o.Node), theme.TextCaption).
						TextColor(tok.Text.Muted).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
				})
			}

			if o.Project != "" {
				projIcon := o.ProjectIcon
				if projIcon == nil {
					projIcon = icons.Folder()
				}
				ui.Row(c.Key("project")).MinWidth(0).Shrink(1).
					AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
					ui.Icon(c, projIcon).Size(theme.IconMicro, theme.IconMicro).
						TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					tok.Typography.Apply(ui.Text(c, o.Project), theme.TextCaption).
						TextColor(tok.Text.Muted).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
				})
			}

			if o.Branch != "" {
				branchIcon := o.BranchIcon
				if branchIcon == nil {
					branchIcon = icons.GitBranch()
				}
				ui.Row(c.Key("branch")).MinWidth(0).Shrink(1).
					AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
					ui.Icon(c, branchIcon).Size(theme.IconMicro, theme.IconMicro).
						TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					tok.Typography.Apply(ui.Text(c, o.Branch), theme.TextCaption).
						TextColor(tok.Text.Muted).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
				})
			}

			ui.Box(c).Grow(1).MinWidth(0)

			if o.OnHide != nil {
				hideLabel := o.HideLabel
				if hideLabel == "" {
					hideLabel = "Hide environment bar"
				}
				c.Key("hide")
				btn := button.IconButton(c, hideLabel, icons.EyeOff(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: o.ReduceMotion,
				}).Tooltip(hideLabel).OnClick(o.OnHide)
				if !btn.Hovered() && !btn.Pressed() {
					btn.TextColor(tok.Text.Muted)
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
func SessionEnvRestoreButton(c *ui.Context, o SessionEnvRestoreOptions) ui.Element {
	tok := theme.TokensOf(c)
	label := o.Label
	if label == "" {
		label = "Show environment bar"
	}
	btn := button.IconButton(c, label, icons.Eye(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		ReduceMotion: o.ReduceMotion,
	}).Tooltip(label)
	if !btn.Hovered() && !btn.Pressed() {
		btn.TextColor(tok.Text.Muted)
	}
	if o.OnRestore != nil {
		btn.OnClick(o.OnRestore)
	}
	return btn
}
