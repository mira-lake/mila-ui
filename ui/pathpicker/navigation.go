package pathpicker

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func peekDirection(c *ui.Context) (dir ui.Direction) {
	readers.Untrack(func() { dir = c.Direction() })
	return dir
}

func renderOmnibar(h *binding, autoFocus bool, kind listingKind, nav ui.Reader[*view]) {
	c, state := h.c, h.state
	bar := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6))
	if kind == browserList {
		bar.Style(s.Grow(1), s.Gap(8))
	}
	bar.Children(func() {
		ui.DynamicOn(nav.Get, func(v *view) {
			o, sess, reduced := v.Options, &v.sess, v.reduced
			parentPath, canGoUp := pathcore.Parent(sess.parts.Dir, sess.style)
			hasHome := o.HomePath != "" && !pathcore.EqualPath(sess.parts.Dir, o.HomePath, sess.style)

			// Up to parent directory.

			up := button.IconButton(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerUp", nil), icons.ArrowUp(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				Disabled:     o.Disabled || !canGoUp,
				ReduceMotion: reduced,
			}).Tooltip(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerUp", nil))
			o.host.click(up, func() {
				if canGoUp {
					state.navigateUp(parentPath, sess.parts.Dir, sess.style, true, o.OnLoadDirectory)
					o.host.focus()
				}
			})

			// Home shortcut when configured.
			if o.HomePath != "" {
				home := button.IconButton(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerHome", nil), icons.Home(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					Disabled:     o.Disabled || !hasHome,
					ReduceMotion: reduced,
				}).Tooltip(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerHome", nil))
				o.host.click(home, func() {
					state.navigateTo(o.HomePath, sess.style, true, false, o.OnLoadDirectory)
					o.host.focus()
				})
			}
		})
		frame := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(theme.ControlHeightMedium), s.Padding(0, 6, 0, 10), s.Align(s.Center), s.Gap(8))
		h.control(frame)
		frame.Children(func() {
			ui.DynamicOn(h.view.Get, func(v *view) {
				tok, sess := v.tok, &v.sess
				leadIcon := icons.FolderOpen()
				leadColor := tok.Text.Muted
				if kind == browserList {
					leadIcon = icons.Terminal()
				}
				if sess.target.WillCreate {
					leadIcon = icons.FolderPlus()
					leadColor = tok.Status.Info.Mark
				} else if sess.target.NotFound {
					leadIcon = icons.FolderX()
					leadColor = tok.Status.Warning.Mark
				} else if sess.parts.Query != "" {
					leadIcon = icons.Search()
					leadColor = tok.Selection.Mark
				}
				ui.Icon(leadIcon).Style(s.Width(15), s.Height(15), s.TextColor(leadColor), s.Shrink(0)).AccessHidden(true)
			})
			h.mountEditor(autoFocus)
			ui.DynamicOn(nav.Get, func(v *view) {
				o, sess, reduced := v.Options, &v.sess, v.reduced
				// Clear only the query tail. Escape belongs to the enclosing picker.
				if sess.parts.Query != "" && !o.Disabled {
					clearBtn := button.IconButton(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerClearFilter", nil), icons.X(), button.Style{
						Variant: button.Quiet, Size: button.Mini, ReduceMotion: reduced,
					}).KeepFocus().TabStop(false)
					o.host.click(clearBtn, func() {
						next := pathcore.WithTrailingSep(sess.parts.Dir, sess.style)
						state.relativeBaseDir = ""
						state.inputText = next
						state.lastInputText = next
						state.activeRowPath = ""
						state.activeRowManual = false
						state.setCaretToEnd(next)
						o.host.focus()
					})
				}
			})
		})
	})
}

func renderBreadcrumbBar(h *binding, v *view, kind listingKind) {
	c, state, o, tok, sess, reduced := h.c, h.state, v.Options, *v.tok, &v.sess, v.reduced
	// A full prefix for every segment can cost quadratic space on long
	// paths. Resolve only the visible tail above the normal depth limit.
	segs := visibleBreadcrumbs(sess.parts.Dir, o.HomePath, sess.style)
	bar := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6), s.Padding(4, 0, 2, 0))
	if kind == browserList {
		bar.Style(s.Height(40), s.Shrink(0), s.Padding(0, 10, 0, 6), s.BorderWidth(0, 0, theme.BorderWidthBase, 0), s.BorderColor(dividerColor(tok, v.high)))
	}
	bar.Children(func() {
		// Horizontal scrollable interactive breadcrumb trail.

		sc := ui.ScrollView().Style(s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0)).Scrollbars(false).TrackScroll(o.host.crumbs)
		sc.Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(2)).
				Role(ui.RoleNavigation).Label(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerBreadcrumbLabel", nil)).Children(func() {
				// Fold very deep paths (> 5 segments) keeping root/home + last 3 segments.
				display := segs
				folded := false
				if len(segs) > 5 {
					display = append([]pathcore.Segment{segs[0]}, segs[len(segs)-3:]...)
					folded = true
				}
				for i, seg := range display {
					segCopy := seg
					isLast := i == len(display)-1
					if i > 0 {
						ui.Icon(forwardChevron(peekDirection(c))).Style(s.Width(11), s.Height(11), s.TextColor(tok.Text.Tertiary), s.Shrink(0)).AccessHidden(true)
					}
					if folded && i == 1 {
						parentTarget := segs[len(segs)-4].Path
						elBtn := button.IconButton("…", icons.Ellipsis(), button.Style{
							Variant: button.Quiet, Size: button.Compact, Disabled: o.Disabled, ReduceMotion: reduced,
						}).Tooltip(parentTarget).KeepFocus().TabStop(false)
						o.host.click(elBtn, func() {
							state.navigateTo(parentTarget, sess.style, true, false, o.OnLoadDirectory)
							o.host.focus()
						})
						ui.Icon(forwardChevron(peekDirection(c))).Style(s.Width(11), s.Height(11), s.TextColor(tok.Text.Tertiary), s.Shrink(0)).AccessHidden(true)
					}

					var glyph *ui.SVG
					if segCopy.IsHome {
						glyph = icons.Home()
					}
					btn := button.Button(segCopy.Label, button.Options{Icon: glyph, Style: button.Style{
						Variant: button.Quiet, Size: button.Compact, Disabled: o.Disabled || isLast, ReduceMotion: reduced,
					}}).Tooltip(segCopy.Path).KeepFocus().TabStop(false)
					if kind == browserList {
						btn.Style(s.Padding(0, 6), s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Muted))
					}
					if isLast {
						btn.Current(ui.CurrentPage).Style(s.TextColor(tok.Text.Primary), s.FontWeight(600))
						if kind == browserList && !o.Disabled {
							btn.Style(s.Disabled(s.TextColor(tok.Text.Primary)))
						}
					}
					if !isLast {
						o.host.click(btn, func() {
							state.navigateTo(segCopy.Path, sess.style, true, false, o.OnLoadDirectory)
							o.host.focus()
						})
					}
				}
			})
		})

		if kind == draftList {
			renderDirectoryTools(h, v, kind, false)
		} else if state.dir.Status == pathcore.LoadReady {
			ui.DynamicOn(h.view.Get, func(current *view) { renderDirectorySummary(h, current) })
		}
	})
}

func renderDirectorySummary(h *binding, v *view) {
	tok, sess := v.tok, &v.sess
	if folder := sess.activeFolder(); folder != "" {
		name := sess.items[sess.activeIdx].Entry.Name
		label := i18n.TextFor(i18n.ResolveLocaleIn(h.c), "pathPickerOpenFolder", nil)
		btn := button.Button(label+" "+name, button.Options{
			Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: v.Disabled || h.state.create.Pending, ReduceMotion: v.reduced},
			Content: func() {
				arrow := icons.CornerDownRight()
				if peekDirection(h.c) == ui.RightToLeft {
					arrow = icons.CornerDownLeft()
				}
				ui.Icon(arrow).Style(s.Size(14), s.Shrink(0), s.TextColor(tok.Accent.Blue.Text)).AccessHidden(true)
				ui.Text(name).Style(s.FontSize(tok.Typography.Label), s.FontWeight(500), s.TextColor(tok.Accent.Blue.Text), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
				shortcut.Kbd("Tab", shortcut.KbdOptions{Size: shortcut.CapSmall})
			},
		}).Style(s.MaxWidth(s.Percent(50)), s.MinWidth(0), s.Padding(0, 6), s.Gap(6)).Tooltip(folder).KeepFocus().TabStop(false)
		h.click(btn, func() {
			if h.state.create.Pending || h.state.activeRowPath != folder {
				return
			}
			h.state.navigateTo(folder, sess.style, true, false, v.OnLoadDirectory)
			h.focus()
		})
		return
	}
	ui.Text(strconv.Itoa(len(sess.items))).Style(s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Shrink(0))
}

func renderDirectoryTools(h *binding, v *view, kind listingKind, narrow bool) {
	c, state, o, tok, sess, reduced := h.c, h.state, v.Options, *v.tok, &v.sess, v.reduced
	autoRevealed := !state.showHidden && pathcore.ShouldRevealHidden(false, sess.parts.Query)
	ui.Row().Style(s.Shrink(0), s.Align(s.Center), s.Gap(4)).Children(func() {
		// Dotfiles visibility toggle.

		hBtn := renderDotfilesToggle(c, state, tok, autoRevealed, reduced, o.Disabled, false)
		o.host.click(hBtn, func() {
			state.showHidden = !state.showHidden
		})

		// Explicit "New Folder" button (present under CreateExplicit and CreateAuto;
		// omitted completely under CreateForbidden).
		if o.CreatePolicy != CreateForbidden {
			canNew := !o.Disabled && state.dir.Status == pathcore.LoadReady && o.OnCreateDirectory != nil

			label := i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNewFolder", nil)
			style := button.Style{Variant: button.Quiet, Size: button.Compact, Selected: state.create.Open, Disabled: !canNew, ReduceMotion: reduced}
			if kind == browserList {
				style.Variant, style.Size, style.IconOnly = button.Neutral, button.Small, narrow
			}
			nfBtn := button.Button(label, button.Options{Icon: icons.FolderPlus(), Style: style}).Tooltip(label).KeepFocus().TabStop(false)
			o.host.click(nfBtn, func() {
				if state.create.Open {
					state.CancelCreateFolder()
					o.host.focus()
				} else {
					state.BeginCreateFolder("")
				}
			})
		}

		// Refresh button when host provides a loader.
		if o.OnLoadDirectory != nil {
			refresh := button.IconButton(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerRefresh", nil), icons.RefreshCw(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				Disabled:     o.Disabled || state.dir.Status == pathcore.LoadLoading,
				ReduceMotion: reduced,
			}).Style(s.Width(24), s.Height(24)).Tooltip(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerRefresh", nil))
			o.host.click(refresh, func() {
				state.requestDirectory(sess.parts.Dir, sess.style, state.showHidden, true, o.OnLoadDirectory)
			})
		}

	})
}

func renderPathPickerHelpTip(
	c *ui.Context,
	state *State,
	o Options,
	reduced bool,
	triggerSize float32,
) ui.Element {
	state.ensureHelpContent(c)
	return helptip.HelpTip(helptip.Options{
		Variant:     helptip.VariantHelp,
		Trigger:     helptip.TriggerClick,
		Placement:   helptip.PlacementBelowEnd,
		Label:       state.helpTitle,
		Tooltip:     state.helpTitle,
		Title:       state.helpTitle,
		Markdown:    state.helpSummary,
		TriggerSize: triggerSize,
		Width:       268,
		KeepFocus:   true,
		Open:        o.host.help,
		Sections:    state.helpSections,

		DisabledFunc: func() bool { return o.host.view.Get().Disabled },
		ReduceMotion: reduced,
		OnOpenChange: func(open bool) { state.helpOpen = open },
	})
}

func renderDotfilesToggle(c *ui.Context, state *State, tok theme.Tokens, autoRevealed, reduced, disabled, compact bool) ui.Element {
	size := button.Compact
	if compact {
		size = button.Mini
	}
	hiddenIcon := icons.EyeOff()
	hiddenTip := i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerShowHidden", nil)
	if state.showHidden {
		hiddenIcon = icons.Eye()
		hiddenTip = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerHideHidden", nil)
	} else if autoRevealed {
		hiddenIcon = icons.Eye()
		hiddenTip = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerHiddenAuto", nil)
	}
	hBtn := button.Button(".", button.Options{Icon: hiddenIcon, Style: button.Style{
		Variant: button.Quiet, Size: size, Selected: state.showHidden, Disabled: disabled, ReduceMotion: reduced,
	}}).AccessSelected(state.showHidden).Label(hiddenTip).Tooltip(hiddenTip).KeepFocus().TabStop(false)
	if autoRevealed {
		hBtn.Style(s.TextColor(tok.Status.Info.Text), s.Background(tok.Status.Info.Surface), s.BorderColor(tok.Status.Info.Border))
	}
	return hBtn
}

func visibleBreadcrumbs(dir, home string, style pathcore.Style) []pathcore.Segment {
	const depthLimit = 128
	sep := pathcore.Separator(style)
	if strings.Count(dir, sep) <= depthLimit {
		return pathcore.Breadcrumbs(dir, home, style)
	}
	var tail [4]pathcore.Segment
	for i := len(tail) - 1; i >= 0; i-- {
		tail[i] = pathcore.Segment{Path: dir, Label: pathcore.BaseName(dir, style)}
		parent, ok := pathcore.Parent(dir, style)
		if !ok {
			return tail[i:]
		}
		dir = parent
	}
	root := dir
	if home != "" && strings.HasPrefix(pathcore.CompactHome(dir, home, style), "~") {
		root = home
	} else {
		// Preserve an absolute drive or share root without walking each parent.
		if style == pathcore.StyleWindows && strings.HasPrefix(dir, sep+sep) {
			parts := strings.SplitN(dir[2:], sep, 3)
			if len(parts) < 2 {
				return tail[:]
			}
			root = sep + sep + parts[0] + sep + parts[1]
		} else if i := strings.Index(dir, sep); i >= 0 {
			root = dir[:i+1]
		}
	}
	first := pathcore.Breadcrumbs(root, home, style)
	if len(first) == 0 {
		return tail[:]
	}
	return append([]pathcore.Segment{first[0], {}}, tail[:]...)
}
