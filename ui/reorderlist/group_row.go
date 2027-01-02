package reorderlist

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (ctrl *listController) mountGroupHeaderRow(rec *rowRecord) {
	c := ui.Current()
	tokens := ctrl.tokens
	dirReader := ctrl.dirReader
	opts := ctrl.opts
	flatSurface := opts.Surface == SurfaceInset || opts.Surface == SurfaceFlush

	wrap := ui.Column().Style(
		ui.LivePose(ui.AnimatedPose{Y: rec.poseY}),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(4),
		s.Origin(0.5, 0.5),
		s.Radius(func() float32 { return theme.NestedRadius(tokens.Get().Radius.Panel, 2) }),
		s.Background(func() s.Color {
			st := rec.get()
			tok := tokens.Get()
			if st.isTargetGroup {
				return reorderSelection(tok, opts.Accent).SurfaceHover
			}
			if st.isDisallowedGroup {
				return tok.Status.Danger.Surface
			}
			return s.Transparent
		}),
		s.Dynamic(func() s.Attr {
			padTop := float32(6)
			if rec.get().index > 0 && flatSurface {
				padTop = 10
			}
			return s.Padding(padTop, 10, 4, 10)
		}),
	)
	rec.rowEl = wrap

	wrap.Children(func() {
		if flatSurface {
			showDiv := ui.NewMemo(func() bool {
				st := rec.get()
				return !st.isTargetGroup && !st.isDisallowedGroup && st.index > 0
			})
			ui.Show(showDiv, func() {
				divider.Divider(divider.Options{Hairline: true, Decorative: true}).
					Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0)).
					IgnoreInput(true)
			})
		}

		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(24), s.Gap(6), s.Align(s.Center)).Children(func() {
			if ctrl.onToggleCollapse != nil {
				var activeToggleBtn ui.Element
				hostMovedFocus := func(prev ui.Element) bool {
					if prev.Valid() && ui.Untrack(prev.Focused) {
						return false
					}
					return ui.Untrack(c.FocusInOverlay) || ui.Untrack(c.Root().FocusWithin)
				}
				mount.KeyedUint64(func() uint64 {
					var bits uint64
					if rec.get().header.collapsed {
						bits |= 1 << 0
					}
					if dirReader.Get() == ui.RightToLeft {
						bits |= 1 << 1
					}
					return bits
				}, func(bits uint64) {
					collapsed := bits&(1<<0) != 0
					rtl := bits&(1<<1) != 0
					glyph := icons.ChevronDown()
					if collapsed {
						glyph = icons.ChevronRight()
						if rtl {
							glyph = icons.ChevronLeft()
						}
					}
					toggleLabel := func() string {
						st := rec.get()
						if st.header.collapsed {
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListGroupExpand", map[string]any{"title": st.header.title})
						}
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListGroupCollapse", map[string]any{"title": st.header.title})
					}
					btn := button.IconButton(toggleLabel, glyph, button.Style{
						Size:    button.Mini,
						Variant: button.Quiet,
					}).Expanded(func() bool { return !rec.get().header.collapsed }).
						Style(s.Cursor(s.CursorPointer))
					activeToggleBtn = btn
					ui.OnCleanup(func() {
						if activeToggleBtn == btn {
							activeToggleBtn = ui.Element{}
						}
					})
					checkClick := bindClickReleaseCheck(btn)
					btn.OnClick(func() {
						if !checkClick() || !ctrl.checkAvailableSync() {
							return
						}
						wasFocused := btn.Valid() && ui.Untrack(btn.Focused)
						st := rec.peek()
						if ctrl.onToggleCollapse != nil {
							ctrl.onToggleCollapse(st.header.id, !st.header.collapsed)
							ui.Flush()
							if wasFocused && activeToggleBtn != btn && activeToggleBtn.Valid() &&
								ctrl.checkAvailableSync() && !hostMovedFocus(btn) {
								activeToggleBtn.Focus(ui.FocusOptions{PreventScroll: true})
							}
						}
					})
				})
			}

			ui.DynamicOn(func() *ui.SVG { return rec.get().header.icon }, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(
					s.Width(13),
					s.Height(13),
					s.NoShrink(true),
					s.TextColor(func() s.Color {
						st := rec.get()
						tok := tokens.Get()
						if st.isTargetGroup {
							return reorderSelection(tok, opts.Accent).Mark
						}
						return tok.Text.Muted
					}),
				).AccessHidden(true)
			})

			ui.Row().
				Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).
				Role(ui.RoleHeading).
				Label(func() string { return rec.get().item.Title }).
				Description(func() string {
					if rec.get().header.rejectIncoming {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListGroupRejectIncoming", nil)
					}
					return ""
				}).
				Children(func() {
					ui.Text(func() string { return rec.get().header.title }).
						Tooltip(func() string { return rec.get().header.title }).
						Style(
							s.FontWeight(s.Semibold),
							s.SingleLine(true),
							s.MinWidth(0),
							paintutil.CaptionSize(tokens),
							s.TextColor(func() s.Color {
								st := rec.get()
								tok := tokens.Get()
								if st.isTargetGroup {
									selection := reorderSelection(tok, opts.Accent)
									trayBg := resolveTrayBg(tok, opts.Surface)
									targetBg := theme.Composite(paintutil.Color(tok.Native, selection.SurfaceHover), paintutil.Color(tok.Native, trayBg))
									return selectionSupportingInk(tok, selection, selection.Text, targetBg)
								}
								if st.isDisallowedGroup {
									return tok.Status.Danger.Text
								}
								return tok.Text.Muted
							}),
						)

					countLabel := func() string { return strconv.Itoa(rec.get().header.count) }
					tag.Tag(countLabel, tag.Options{
						Size:       tag.Micro,
						Pill:       true,
						Borderless: true,
						Tone: func() tag.Tone {
							if rec.get().isDisallowedGroup {
								return tag.Danger
							}
							return tag.Neutral
						},
						Color: func() s.Color {
							if rec.get().isTargetGroup {
								return reorderSelection(tokens.Get(), opts.Accent).Mark
							}
							return s.Color{}
						},
					}).Style(
						s.FontFeatures("tnum"),
						s.Dynamic(func() s.Attr {
							st := rec.get()
							tok := tokens.Get()
							if st.isTargetGroup {
								return s.Background(reorderSelection(tok, opts.Accent).SurfacePressed)
							}
							if !st.isDisallowedGroup {
								return s.Background(tok.Surface.Inset)
							}
							return s.Of()
						}),
					)

					showBan := ui.NewMemo(func() bool { return rec.get().header.rejectIncoming })
					ui.Show(showBan, func() {
						ui.Icon(icons.Ban()).
							Tooltip(func() string {
								return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListGroupRejectIncoming", nil)
							}).
							Style(
								s.Width(12),
								s.Height(12),
								s.NoShrink(true),
								s.TextColor(func() s.Color {
									tok := tokens.Get()
									if rec.get().isDisallowedGroup {
										return tok.Status.Danger.Mark
									}
									return tok.Text.Secondary
								}),
							).AccessHidden(true)
					})

					showDesc := ui.NewMemo(func() bool { return rec.get().header.description != "" })
					ui.Show(showDesc, func() {
						ui.Text(func() string { return rec.get().header.description }).
							Tooltip(func() string { return rec.get().header.description }).
							Style(
								s.SingleLine(true),
								s.MinWidth(0),
								paintutil.MicroSize(tokens),
								s.TextColor(func() s.Color {
									st := rec.get()
									tok := tokens.Get()
									supporting := tok.Text.Muted
									if st.isTargetGroup {
										selection := reorderSelection(tok, opts.Accent)
										trayBg := resolveTrayBg(tok, opts.Surface)
										targetBg := theme.Composite(paintutil.Color(tok.Native, selection.SurfaceHover), paintutil.Color(tok.Native, trayBg))
										supporting = selectionSupportingInk(tok, selection, supporting, targetBg)
									}
									return supporting
								}),
							)
					})
				})

			mount.KeyedUint64(func() uint64 {
				st := rec.get()
				if !st.hasHdrAct {
					return 0
				}
				return st.hdrActVer
			}, func(ver uint64) {
				if ver == 0 {
					return
				}
				ui.Row().Style(s.NoShrink(true), s.Gap(4), s.Align(s.Center)).Children(func() {
					if fn := rec.peek().header.headerActions; fn != nil {
						fn()
					}
				})
			})
		})

		showEmptyHint := ui.NewMemo(func() bool {
			h := rec.get().header
			return h.count == 0 && !h.collapsed && h.emptyMessage != ""
		})
		ui.Show(showEmptyHint, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(38),
				s.Padding(8, 12),
				s.BorderWidth(1),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Radius(func() float32 { return theme.NestedRadius(tokens.Get().Radius.Panel, 2) }),
				s.BorderColor(func() s.Color {
					st := rec.get()
					tok := tokens.Get()
					if st.isTargetGroup {
						selection := reorderSelection(tok, opts.Accent)
						trayBg := resolveTrayBg(tok, opts.Surface)
						targetBg := theme.Composite(paintutil.Color(tok.Native, selection.SurfaceHover), paintutil.Color(tok.Native, trayBg))
						bg := theme.Composite(paintutil.Color(tok.Native, selection.SurfaceHover), targetBg)
						return selectionEdge(tok, selection, opts.Accent, bg)
					}
					if st.isDisallowedGroup {
						return tok.Status.Danger.Border
					}
					return tok.Border.Subtle
				}),
				s.Background(func() s.Color {
					st := rec.get()
					tok := tokens.Get()
					if st.isTargetGroup {
						return reorderSelection(tok, opts.Accent).SurfaceHover
					}
					return tok.Surface.Inset
				}),
			).Children(func() {
				ui.Text(func() string { return rec.get().header.emptyMessage }).
					Tooltip(func() string { return rec.get().header.emptyMessage }).
					Style(
						s.SingleLine(true),
						paintutil.CaptionSize(tokens),
						s.TextColor(func() s.Color {
							st := rec.get()
							tok := tokens.Get()
							if st.isTargetGroup {
								selection := reorderSelection(tok, opts.Accent)
								trayBg := resolveTrayBg(tok, opts.Surface)
								targetBg := theme.Composite(paintutil.Color(tok.Native, selection.SurfaceHover), paintutil.Color(tok.Native, trayBg))
								bg := theme.Composite(paintutil.Color(tok.Native, selection.SurfaceHover), targetBg)
								return selectionSupportingInk(tok, selection, selection.Text, bg)
							}
							return tok.Text.Muted
						}),
					)
			})
		})
	})
}
