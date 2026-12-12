package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func documentCodeButton(icon func() *ui.SVG, label func() string, positive func() bool) ui.Element {
	return button.Button(label, button.Options{IconFunc: icon, Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true}}).Style(
		style.Height(26), style.Padding(0, 9), style.Gap(4), style.FontWeight(500), style.BorderWidth(theme.BorderWidthBase),
		theme.Style(func(t *theme.Tokens) style.Attr {
			fg, edge, bg, hover := t.Text.Secondary, t.Border.Subtle, t.Surface.Base.Alpha(.55), t.Text.Primary
			if positive != nil && positive() {
				fg, edge, bg = t.Status.Success.Text, t.Status.Success.Border, t.Status.Success.Surface
				hover = fg
			}
			return style.Of(style.FontSize(t.Typography.Caption), style.Radius(t.Radius.Control), style.Background(bg), style.TextColor(fg), style.BorderColor(edge),
				style.Hover(style.Background(t.Surface.Hover), style.TextColor(hover)),
				style.Pressed(style.Background(t.Surface.Pressed), style.TextColor(t.Text.Primary)))
		}))
}

func (s *State) renderDocumentFooterRow(spec documentFooterRowSpec) {
	c := ui.Current()
	locale := func() string {
		if s.window == nil && s.locale != "" {
			return s.locale
		}
		return c.Locale()
	}
	title := func() string {
		if spec.TitleKey != "" {
			return galleryText(locale(), spec.TitleKey)
		}
		return spec.Title
	}
	d := s.documentState()
	saved := d.collapsed(spec.ID)
	collapsed := ui.NewSignal(*saved)
	actionLabel := func(text string) string {
		example := spec.ExampleLabel
		if spec.TitleKey != "" {
			example += " · " + title()
		}
		return galleryText(locale(), "codeAction", map[string]any{"action": text, "example": example})
	}
	caption := theme.Style(func(t *theme.Tokens) style.Attr {
		return style.Of(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Tertiary))
	})
	ui.Column().Key("footer-row:"+spec.ID).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
		ui.Row().Key("header:"+spec.ID).Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Text(title).Style(caption, style.FontWeight(500))
			if spec.Subtitle != "" {
				ui.Text("·").Style(caption)
				ui.Text(spec.Subtitle).Style(caption)
			}
			ui.Spacer()
			if spec.Trailing != nil {
				spec.Trailing()
				return
			}
			if spec.CopyPayload != nil {
				key := ui.NewSignal(spec.CopyLabelKey)
				ui.Watch(func() string {
					d.receipt.Get()
					if d.copyID != spec.ID {
						return spec.CopyLabelKey
					}
					target := spec.CopyTarget
					if target == "" {
						target = spec.CopyPayload()
					}
					if target != d.copyTarget {
						return ""
					}
					if d.copyResultKey != "" {
						return d.copyResultKey
					}
					return spec.CopyLabelKey
				}, func(label, _ string) {
					if label == "" {
						// Release the source subscription on the first edit, even
						// if the next edit restores the exact copied text.
						d.copyID, d.copyTarget, d.copyResultKey = "", "", ""
						d.copyAttempt++
						d.receipt.Update(func(n uint64) uint64 { return n + 1 })
						label = spec.CopyLabelKey
					}
					key.Set(label)
				})
				icon := func() *ui.SVG {
					switch key.Get() {
					case "documentCodeCopied":
						return icons.Check()
					case "documentCodeCopyFailed":
						return icons.TriangleAlert()
					}
					return icons.Copy()
				}
				text := func() string { return galleryText(locale(), key.Get()) }
				copyButton := documentCodeButton(icon, text, func() bool { return key.Get() == "documentCodeCopied" }).Key("copy").Label(func() string { return actionLabel(text()) })
				copyButton.OnClick(func() {
					payload := spec.CopyPayload()
					target := spec.CopyTarget
					if target == "" {
						target = payload
					}
					d.copyAttempt++
					s.Browser.copyEpoch++
					attempt, epoch := d.copyAttempt, s.Browser.copyEpoch
					d.copyID, d.copyTarget, d.copyResultKey = spec.ID, target, ""
					d.receipt.Update(func(n uint64) uint64 { return n + 1 })
					c.WriteClipboardThen(payload, func(err error) {
						if s.closed || !copyButton.Valid() || d.copyAttempt != attempt || s.Browser.copyEpoch != epoch {
							return
						}
						d.copyResultKey = "documentCodeCopied"
						if err != nil {
							d.copyResultKey = "documentCodeCopyFailed"
						}
						d.receipt.Update(func(n uint64) uint64 { return n + 1 })
					})
				})
			}
			if spec.ExpandedBody != nil {
				icon := func() *ui.SVG {
					if collapsed.Get() {
						return icons.ChevronDown()
					}
					return icons.ChevronUp()
				}
				text := func() string {
					if collapsed.Get() {
						return galleryText(locale(), spec.ExpandLabelKey)
					}
					return galleryText(locale(), spec.CollapseKey)
				}
				documentCodeButton(icon, text, nil).Key("toggle").Expanded(func() bool { return !collapsed.Get() }).Label(func() string { return actionLabel(text()) }).OnClick(func() {
					*saved = !collapsed.Peek()
					collapsed.Set(*saved)
				})
			}
		})
		if spec.ExpandedBody != nil {
			ui.Show(func() bool { return !collapsed.Get() }, spec.ExpandedBody)
		}
	})
}
