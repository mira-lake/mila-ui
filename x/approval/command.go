package approval

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const commandMaxHeight float32 = 240

// A file path and a command's working directory must remain readable and
// selectable in full, even without natural line break opportunities.
func pathStyle(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(s.Width(s.Fill), s.MinWidth(0), s.BreakAll(true), s.LineHeight(1.4),
		paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens),
		s.Font(func() string { return tokens.Get().Typography.MonoFont }))
}

func copyOptions() button.CopyButtonOptions {
	return button.CopyButtonOptions{
		RetainFocus: true, Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
	}
}

func mountCommandSection(c *ui.Context, st *State, cmd *Command, style codeblock.CodeStyle, tokens ui.Reader[*theme.Tokens], attention, failed func() bool) {
	ui.Column().Key("approval-command").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
		workingDirectory(c, cmd.CWD, tokens, attention, failed)
		if strings.TrimSpace(cmd.Text) == "" {
			mountAlertBanner(func() string { return copyCommandMissing(c) }, failed)
			return
		}
		if st.command == nil {
			st.command = &codeblock.State{}
			st.command.SetWrap(true)
		}
		label := func() string { return copyCommandLabel(c) }
		codeblock.CodeBlock(st.command, cmd.Text, codeblock.Options{
			Title: label, Language: prop.Str("sh"), Style: style, Label: label,
			Copy: true, Compact: true, Embedded: true, MaxHeight: commandMaxHeight,
		}).Key("approval-command-body").Style(s.Width(s.Fill), s.MinWidth(0))
	})
}

func workingDirectory(c *ui.Context, cwd string, tokens ui.Reader[*theme.Tokens], attention, failed func() bool) {
	missing := strings.TrimSpace(cwd) == ""
	tone := func() theme.Tone {
		t := tokens.Get()
		if failed() {
			return t.Status.Danger
		}
		if missing || attention() {
			return t.Status.Warning
		}
		return theme.Tone{Surface: t.Surface.Subtle, Border: t.Border.Subtle, Mark: t.Text.Tertiary, Text: t.Text.Secondary}
	}
	textColor := s.TextColor(func() s.Color { return tone().Text })
	ui.Column().Key("approval-command-cwd").Style(
		s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceTight, theme.SpaceControl),
		s.Gap(theme.SpaceMicro), s.BorderWidth(theme.BorderWidthBase),
		s.Dynamic(func() s.Attr {
			t, ink := tokens.Get(), tone()
			fill := ink.Surface
			if missing || attention() || failed() {
				fill = t.RestingSurface(theme.Composite(fill, t.Surface.Inset))
			}
			return s.Of(s.Background(fill), s.BorderColor(ink.Border), s.Radius(t.Radius.Control))
		}),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
			glyph := icons.Folder()
			if missing {
				glyph = icons.TriangleAlert()
			}
			ui.Icon(glyph).AccessHidden(true).Style(s.Size(theme.IconSmall), s.NoShrink(true),
				s.TextColor(func() s.Color { return tone().Mark }))
			ui.Text(func() string { return copyWorkingDirectoryLabel(c) }).Style(
				s.FontWeight(s.Medium), s.Grow(1), s.MinWidth(0), paintutil.CaptionSize(tokens), textColor,
			)
			if !missing {
				button.CopyButton(func() string { return copyCopyCWDLabel(c) }, cwd, copyOptions()).Key("approval-command-copy-cwd")
			}
		})
		if missing {
			ui.Text(func() string { return copyWorkingDirectoryMissing(c) }).Role(ui.RoleAlert).Style(
				s.Width(s.Fill), s.MinWidth(0), s.LineHeight(1.4), paintutil.CaptionSize(tokens), textColor,
			)
			return
		}
		ui.Text(cwd).Selectable().Key("approval-command-cwd-value").Style(pathStyle(tokens))
	})
}
