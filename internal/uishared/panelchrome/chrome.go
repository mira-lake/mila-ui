package panelchrome

import (
	"math"
	"path"
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// WideSplitThreshold is the container width in DIPs at which inspector
	// panels switch from narrow single-column drill-down to side-by-side
	// master-detail layout.
	WideSplitThreshold float32 = 520
	// SubHeaderHeight is the height in DIPs of standalone document/diff/artifact sub-headers.
	SubHeaderHeight float32 = 36
	// MinBodyHeight is the minimum body height in DIPs for standalone document/diff views.
	MinBodyHeight float32 = 160
	// DefaultBodyHeight is the fallback body height in DIPs before layout commits.
	DefaultBodyHeight float32 = 420
)

// SeamBorderColor returns a dynamic border-color attribute matching the active
// theme's flush seam divider color.
func SeamBorderColor(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.BorderColor(func() s.Color { return seamdivider.SeamColor(*tokens.Get()) })
}

// MonoFont returns a dynamic font attribute resolving to the active theme's monospace font.
func MonoFont(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Font(func() string { return tokens.Get().Typography.MonoFont })
}

// MutedMicro combines micro font sizing with muted foreground text color.
func MutedMicro(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
}

// PrimaryCaption combines caption font sizing with primary foreground text color.
func PrimaryCaption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens))
}

// TextIn resolves a localized i18n message in the given UI context.
func TextIn(c *ui.Context, key string, args map[string]any) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(c), key, args)
}

// TextLive returns a reactive prop.Text resolving key in the current UI context.
func TextLive(key string, args map[string]any) prop.Text {
	c := ui.Current()
	return func() string { return TextIn(c, key, args) }
}

// ShortcutHint selects the macOS or non-macOS keyboard shortcut display string.
func ShortcutHint(macHint, otherHint string) string {
	if runtime.GOOS == "darwin" {
		return macHint
	}
	return otherHint
}

// ResolveCodeLanguage resolves a MyGo editor syntax language from an explicit
// language name or a workspace file path (falling back to XML/HTML for SVG).
func ResolveCodeLanguage(filePath, explicit string) *editor.Language {
	if explicit != "" {
		if lang := editor.LanguageNamed(explicit); lang != nil {
			return lang
		}
	}
	if filePath != "" {
		if lang := editor.LanguageFor(filePath); lang != nil {
			return lang
		}
		if strings.EqualFold(path.Ext(pathcore.LiteralBase(filePath)), ".svg") {
			if lang := editor.LanguageNamed("xml"); lang != nil {
				return lang
			}
			return editor.LanguageNamed("html")
		}
	}
	return nil
}

// RenderEmptyState renders a centered calm empty placeholder with optional icon,
// title, and secondary detail copy.
func RenderEmptyState(icon *ui.SVG, title, detail prop.Text) {
	tokens := theme.TokensOf()
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(theme.SpaceSection),
		s.Gap(theme.SpaceMicro),
	).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(
				s.Width(theme.IconDefault),
				s.Height(theme.IconDefault),
				paintutil.MutedText(tokens),
			).AccessHidden(true)
		}
		if title != nil {
			ui.Show(func() bool { return title() != "" }, func() {
				ui.Text(title).Style(paintutil.SecondaryBody(tokens), s.FontWeight(500))
			})
		}
		if detail != nil {
			ui.Show(func() bool { return detail() != "" }, func() {
				ui.Text(detail).Style(paintutil.MutedCaption(tokens))
			})
		}
	})
}

func packFramePace(p motion.FramePace) uint64 {
	return uint64(math.Float32bits(p.FPS))<<32 | uint64(math.Float32bits(p.SoftwareFPS))
}

// RenderPromoteTabIconButton renders the compact promote-to-tab icon button
// with an optional paced ambient icon sheen sweep.
func RenderPromoteTabIconButton(
	key string,
	label, tooltip prop.Text,
	sheen bool,
	onClick func(),
) ui.Element {
	c := ui.Current()
	icon := icons.SquareArrowOutUpLeft()
	// Icon buttons default to using their label as the tooltip. Bind the
	// accessible name separately so an omitted hint stays empty.
	finish := func(b ui.Element) ui.Element {
		b.Key(key).KeepFocus().Style(s.NoShrink(true))
		mount.BindLabel(b, label)
		mount.BindTooltip(b, tooltip)
		return BindClick(b, onClick)
	}
	if !sheen {
		return finish(button.IconButton("", icon, button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		}))
	}
	iconSize := button.Compact.IconSize()
	pace := motion.PaceOf(motion.CadenceAmbient)

	return finish(button.Button("", button.Options{
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			IconOnly: true,
		},
		Content: func() {
			glyph := ui.Box().Key("glyph").Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).AccessHidden(true)
			glyphTokens := paintutil.ObserveTheme(glyph)
			paintutil.Bind(func() uint64 { return paintutil.TokenStamp(glyphTokens.Get()) }, glyph)
			gate := overlay.TrackAvailability(glyph, nil, nil)
			still := motion.Reduced()
			running := ui.NewMemo(func() bool {
				a := gate.Get()
				return a.InView && !a.Inactive && !a.Hidden && !a.Disabled && !still.Get()
			})
			// Only the sweep needs paced frames. Sleep until the next cycle between sweeps.
			timer := paintutil.NewRepaintTimer(glyph)
			var wake func()
			cancel := func() {
				timer.Cancel()
				if wake != nil {
					wake()
					wake = nil
				}
			}
			mounted := true
			ui.OnCleanup(func() {
				mounted = false
				cancel()
			})
			readers.WatchUint64(func() uint64 { return packFramePace(pace.Get()) }, func(next, prev uint64) {
				if next != prev && running.Peek() && wake == nil {
					glyph.Repaint()
				}
			})
			ui.Watch(running.Get, func(on, _ bool) {
				if !on {
					cancel()
				}
				glyph.Repaint()
			})
			glyph.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					cancel()
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), glyphTokens.Peek())
				baseInk, hiInk := paintutil.IconSheenColors(*tok)
				baseInk = paintutil.PainterColor(p, tok, baseInk)
				hiInk = paintutil.PainterColor(p, tok, hiInk)
				if !mounted || p.Disabled() || !running.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
					cancel()
					p.Icon(icon, r, baseInk)
					return
				}
				rtl := mount.PeekDirection(c, glyph) == ui.RightToLeft
				activeSweep, nextWake := paintutil.PaintIconSheen(p, icon, r, p.Now(), baseInk, hiInk, rtl)
				if activeSweep {
					timer.Request(p, motion.BoundedFrameDelay(pace.Peek().EffectiveFPS(p.Accelerated()), 0))
					return
				}
				timer.Cancel()
				if wake == nil && nextWake > 0 {
					wake = c.After(nextWake, func() {
						wake = nil
						if glyph.Valid() && running.Peek() {
							glyph.Repaint()
						}
					})
				}
			})
		},
	}))
}
