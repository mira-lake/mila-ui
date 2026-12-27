package sessioncanvas

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// EnvFooterOptions configures a quiet single-line execution-environment
// strip rendered beneath a session composer inside Options.BottomDock.
// Omit empty fields to hide individual segments; supply OnHide to expose the
// trailing eye-off toggle. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type EnvFooterOptions struct {
	// Label sets the accessible label for the bottom environment strip; empty defaults to "Bottom environment bar".
	Label prop.Text
	// Node is the optional host or server label segment; nil or empty omits the segment.
	Node prop.Text
	// NodeIcon optionally overrides the default server icon beside Node.
	NodeIcon func() *ui.SVG
	// Project is the optional project or worktree label segment; nil or empty omits the segment.
	Project prop.Text
	// ProjectIcon optionally overrides the default folder icon beside Project.
	ProjectIcon func() *ui.SVG
	// Branch is the optional Git branch label segment; nil or empty omits the segment.
	Branch prop.Text
	// BranchIcon optionally overrides the default Git branch icon beside Branch.
	BranchIcon func() *ui.SVG
	// HideLabel optionally overrides the accessible label and tooltip for the trailing hide button.
	HideLabel prop.Text
	// OnHide is invoked when the user clicks the trailing eye-off hide toggle; nil hides the button.
	OnHide func()
}

// EnvFooter renders a subtle single-line bar displaying active node,
// project/worktree, and Git branch metadata with an optional trailing hide
// button. It hides cleanly to zero layout footprint when all segments are empty.
func EnvFooter(o EnvFooterOptions) ui.Element {
	if o.Node == nil && o.Project == nil && o.Branch == nil {
		return ui.Box().Style(s.Width(0), s.Height(0)).Hidden(true).AccessHidden(true)
	}
	tokens := theme.TokensOf()
	muted := theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Muted })
	label := panelchrome.PropTextOr(o.Label, "Bottom environment bar")
	empty := ui.NewMemo(func() bool {
		return prop.ReadText(o.Node) == "" && prop.ReadText(o.Project) == "" && prop.ReadText(o.Branch) == ""
	})

	renderSegment := func(key string, text prop.Text, iconFn func() *ui.SVG, fallbackIcon func() *ui.SVG) {
		if text == nil {
			return
		}
		has := ui.NewMemo(func() bool { return text() != "" })
		ui.Show(has, func() {
			ui.Row().Key(key).Style(s.MinWidth(0), s.Shrink(1), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				if iconFn != nil {
					ui.Icon(func() *ui.SVG {
						if g := iconFn(); g != nil {
							return g
						}
						return fallbackIcon()
					}).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(muted), s.NoShrink(true)).AccessHidden(true)
				} else {
					ui.Icon(fallbackIcon()).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(muted), s.NoShrink(true)).AccessHidden(true)
				}
				ui.Text(text).Style(
					paintutil.MutedCaption(tokens),
					s.MinWidth(0),
					s.Shrink(1),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
			})
		})
	}

	return ui.Row().
		Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Padding(0, theme.SpaceMicro), s.Gap(theme.SpaceControl)).
		Label(label).
		Hidden(empty).
		AccessHidden(empty).
		Children(func() {
			renderSegment("node", o.Node, o.NodeIcon, icons.Server)
			renderSegment("project", o.Project, o.ProjectIcon, icons.Folder)
			renderSegment("branch", o.Branch, o.BranchIcon, icons.GitBranch)

			ui.Box().Style(s.Grow(1), s.MinWidth(0))

			if o.OnHide != nil {
				ui.Show(func() bool { return !empty.Get() }, func() {
					hideLabel := panelchrome.PropTextOr(o.HideLabel, "Hide environment bar")
					btn := panelchrome.BindClick(button.IconButton(hideLabel, icons.EyeOff(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).Key("hide").Tooltip(hideLabel), o.OnHide)
					btn.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
						hot := s.TextColor(tok.Text.Primary)
						return s.Of(s.TextColor(tok.Text.Muted), s.Hover(hot), s.FocusVisible(hot))
					}))
				})
			}
		})
}

// EnvRestoreOptions configures EnvRestoreButton, the quiet compact eye icon
// paired with a hidden EnvFooter. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type EnvRestoreOptions struct {
	// Label optionally overrides the accessible label and tooltip; empty defaults to "Show environment bar".
	Label prop.Text
	// OnRestore is invoked when the user clicks the restore eye button.
	OnRestore func()
}

// EnvRestoreButton renders a compact muted eye button for restoring a hidden
// EnvFooter (typically placed in a workspace tab or header bar).
func EnvRestoreButton(o EnvRestoreOptions) ui.Element {
	label := panelchrome.PropTextOr(o.Label, "Show environment bar")
	btn := button.IconButton(label, icons.Eye(), button.Style{
		Variant: button.Quiet,
		Size:    button.Compact,
	}).Tooltip(label)
	btn.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		hot := s.TextColor(tok.Text.Primary)
		return s.Of(s.TextColor(tok.Text.Muted), s.Hover(hot), s.FocusVisible(hot))
	}))
	if o.OnRestore != nil {
		gate := overlay.TrackAvailability(btn, nil, nil)
		mount.BindRootGuardedClick(btn, func() bool { return !gate.Peek().Hidden }, o.OnRestore)
	}
	return btn
}
