package pathpicker

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// A system click count describes presses. Require the first click to have
// actually selected this mounted row, and consume the pair only on release.
func bindBrowserRow(h *binding, btn ui.Element, pressed *ui.Signal[bool], item rankedItem, act rowActions, disabled bool) {
	if disabled {
		return
	}
	var selected, pair bool
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pair = ev.Button == 0 && ev.Clicks == 2 && selected
			selected = false
		case ui.PointerCancel:
			pair = false
		}
	})
	h.activation(btn, pressed, func(clicks int) {
		twice := pair && clicks == 2 && h.state.activeRowPath == item.Entry.Path
		pair = false
		if !act.available() {
			return
		}
		switch {
		case !twice:
			selected = clicks == 1
			act.onSelect(item)
		case item.Entry.IsDir:
			act.onDrill(item)
		default:
			act.onConfirm(item)
		}
	})
}

func renderBrowserEntry(o Options, tok theme.Tokens, palette icons.FileTypePalette, item rankedItem, active ui.Reader[bool], disabled bool) {
	entry := item.Entry
	tint := o.IconTint
	if disabled {
		tint = theme.TintPercent(0)
	}
	if entry.IsDir {
		icons.DrawFolder(func() bool { return active.Get() && !disabled }, 17, tint)
	} else {
		palette.DrawFile(entry.Name, 17, tint)
	}
	renderHighlightedName(tok, entry.Name, item.Spans, false, disabled).Style(s.FontSize(tok.Typography.Body), s.Grow(1))
	if entry.IsDir && (entry.GitRepo || entry.GitBranch != "") {
		renderBranchChip(o.host, tok, entry.GitBranch, active, disabled)
	}
	if item.ContextRow {
		ui.Text(i18n.TextFor(i18n.ResolveLocaleIn(o.host.c), "pathPickerContextFileHint", nil)).Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Tertiary), s.SingleLine(true), s.Shrink(0)).AccessHidden(true)
	}
}

func renderBrowserActions(v *view, item rankedItem, active, hover ui.Reader[bool], act rowActions) {
	h, tok := v.host, v.tok
	// Reserve the same space on every row. Neither hover nor selecting a
	// folder can then move a different action underneath the next press.
	if v.OnToggleFavorite != nil {
		star := renderFavoriteButton(v.Options, h.c, item.Entry.Name, item.Favorite, v.reduced, func() {
			if act.available() {
				act.onFavorite(item)
			}
		}).Style(s.Size(button.Small.Height()), s.Background(s.Transparent))
		if item.Favorite {
			star.Style(s.TextColor(tok.Accent.Amber.Text))
		} else {
			hide := func() bool { return !active.Get() && !hover.Get() }
			star.Style(s.When(hide, s.Opacity(0))).IgnoreInput(hide).AccessHidden(hide)
		}
	}
	label := i18n.TextFor(i18n.ResolveLocaleIn(h.c), "pathPickerOpenFolder", nil)
	drill := button.IconButton(label, forwardChevron(ui.Untrack(h.c.Direction)), button.Style{
		Variant: button.Quiet, Size: button.Small, ReduceMotion: v.reduced,
	}).Style(s.When(active.Get, s.Background(tok.Accent.Blue.Surface), s.TextColor(tok.Accent.Blue.Text))).KeepFocus().TabStop(false)
	h.click(drill, func() {
		if act.available() {
			act.onDrill(item)
		}
	})
}

var branchTransition = motion.ColorTransition(theme.DurationFast)

func renderBranchChip(h *binding, tok theme.Tokens, branch string, active ui.Reader[bool], disabled bool) {
	label := strings.TrimSpace(branch)
	if label == "" {
		label = "git"
	}
	tone := tok.Accent.Teal
	icon := tone.Mark
	if disabled {
		icon = tok.Disabled.Icon
	}
	chip := ui.Row().Style(s.Height(21), s.MaxWidth(s.Percent(38)), s.MinWidth(0), s.Padding(0, 7), s.Gap(4), s.Align(s.Center),
		s.Radius(tok.Radius.Pill), s.Background(tok.RestingSurface(tok.Surface.Hover)), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle),
		s.When(active.Get, s.Background(tone.SurfaceHover), s.BorderColor(tone.Border))).AccessHidden(true)
	instant := func() bool {
		v := h.view.Get()
		return v.reduced || v.Disabled || h.gate.probe.Size().Get().Width > 0 || h.c.WindowHidden().Get() || !h.c.WindowActive().Get()
	}
	transition := motion.Animate(branchTransition, instant)
	chip.Style(transition).Children(func() {
		ui.Icon(icons.GitBranch()).Style(s.Size(12), s.Shrink(0), s.TextColor(icon))
		ui.Text(label).Style(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Muted),
			s.When(active.Get, s.TextColor(tone.Text)), transition, s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
	})
}
