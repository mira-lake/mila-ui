package keybindings

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderHeaderAndToolbar(env *panelEnv, st *State, filteredMemo *ui.Memo[*filteredSnapshot]) {
	c := env.c

	headingMemo := ui.NewMemo(func() string {
		if h := prop.ReadText(env.o.Heading); h != "" {
			return h
		}
		return kbTextIn(c, "PageHeading")
	})

	summaryMemo := ui.NewMemo(func() string {
		meta := env.meta.Get()
		f := filteredMemo.Get()
		loc := i18n.ResolveLocaleIn(c)
		var summary string
		if strings.TrimSpace(st.Query()) != "" {
			summary = i18n.TextFor(loc, "keybindingsFilteredCount", map[string]any{
				"matched": f.matchedTotal,
				"total":   len(meta.data.Items),
			})
		} else {
			summary = i18n.TextFor(loc, "keybindingsTotalCount", map[string]any{
				"count": len(meta.data.Items),
			})
		}
		if meta.modifiedCount > 0 {
			summary += " · " + i18n.TextFor(loc, "keybindingsModifiedCount", map[string]any{
				"count": meta.modifiedCount,
			})
		}
		return summary
	})

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Justify(s.SpaceBetween),
		s.Align(s.Center),
		s.Gap(8),
	).Children(func() {
		ui.Text(headingMemo).Style(
			s.FontSize(func() float32 { return env.tokens.Get().Typography.Section }),
			s.FontWeight(600),
			paintutil.PrimaryText(env.tokens),
		)
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(summaryMemo).Style(
				s.SingleLine(true),
				paintutil.Caption(env.tokens),
			)
			ui.Show(func() bool {
				return env.o.OnResetAll != nil && env.meta.Get().modifiedCount > 0
			}, func() {
				mount.KeyedBool(env.isNarrow.Get, func(narrow bool) {
					resetLabel := kbText(c, "ResetModified")
					resetBtn := button.Button(resetLabel, button.Options{
						Icon: icons.RotateCcw,
						Style: button.Style{
							Variant:  button.Quiet,
							Size:     button.Small,
							IconOnly: narrow,
						},
					})
					if narrow {
						resetBtn.Style(s.Width(28), s.Height(28)).Tooltip(resetLabel)
					}
					bindButtonClick(resetBtn, env, nil, func() {
						if env.o.OnResetAll == nil {
							return
						}
						st.CancelAll()
						env.o.OnResetAll()
						if st.searchEl.Valid() {
							st.searchEl.Focus()
						}
					})
				})
			})
		})
	})

	showAdd := env.o.OnAdd != nil && !env.o.HideAddButton
	showJSON := !env.o.HideJSONButton

	ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(10, 12),
		s.Gap(8),
		kbCardSurface(env.tokens),
	).Children(func() {
		// Keep a single flex container that flips axis at narrowBreakpoint so
		// SearchInput never remounts or loses focus/IME state across resizes.
		ui.Box().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(8),
			s.Dynamic(func() s.Attr {
				if env.isNarrow.Get() {
					return s.Of(s.Direction(s.Vertical), s.Align(s.Stretch))
				}
				return s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
			}),
		).Children(func() {
			ui.Row().Style(
				s.MinWidth(0),
				s.Align(s.Center),
				s.Dynamic(func() s.Attr {
					if env.isNarrow.Get() {
						return s.Of(s.Width(s.Fill), s.Grow(0))
					}
					return s.Of(s.Width(s.Auto), s.Grow(1))
				}),
			).Children(func() {
				ed := input.SearchInput(st.QuerySignal(), input.SearchOptions{
					Label:       kbText(c, "SearchLabel"),
					Placeholder: kbText(c, "SearchPlaceholder"),
					ClearLabel:  kbText(c, "ClearSearch"),
				})
				st.searchEl = ed.Element
			})

			if showAdd || showJSON {
				ui.Row().Style(
					s.NoShrink(true),
					s.Wrap(true),
					s.Align(s.Center),
					s.Gap(8),
					s.Dynamic(func() s.Attr {
						if env.isNarrow.Get() {
							return s.Of(s.Width(s.Fill), s.Justify(s.SpaceBetween))
						}
						return s.Of(s.Width(s.Auto), s.Justify(s.Start))
					}),
				).Children(func() {
					if showAdd {
						addBtn := button.Button(kbText(c, "AddKeybinding"), button.Options{
							Icon: icons.Plus,
							Style: button.Style{
								Variant: button.Neutral,
							},
						})
						bindButtonClick(addBtn, env, nil, func() {
							d := env.data.Peek()
							st.OpenAddDialog(effectiveAddGroup("", d.Groups), effectiveAddScope("", d.Scopes))
						})
					}

					if showJSON {
						jsonLabel := kbText(c, "OpenJSON")
						jsonBtn := button.Button(jsonLabel, button.Options{
							Icon: icons.Braces,
							Style: button.Style{
								Variant:  button.Neutral,
								IconOnly: true,
							},
						}).Tooltip(jsonLabel)
						jsonBtn.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(
								s.Background(tok.Surface.Base),
								s.BorderColor(tok.Border.Base),
								s.Hover(s.Background(tok.Surface.Hover), s.BorderColor(tok.Border.Base)),
								s.Pressed(s.Background(tok.Surface.Pressed), s.BorderColor(tok.Border.Base)),
								s.Focused(s.Background(tok.Surface.Hover), s.BorderColor(tok.Border.Base)),
							)
						}))
						bindButtonClick(jsonBtn, env, nil, func() {
							st.OpenJSONDialog()
						})
					}
				})
			}
		})
	})
}
