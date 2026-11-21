package commandpalette

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Item is an action, object or destination supplied by the host. IDs must be
// nonempty and unique. Contiguous Group values share a heading. Shortcut is
// decorative keycap text; it does not register or execute a keyboard command.
// Detail is optional secondary text, also searched. Disabled items stay readable
// but cannot be selected or invoked. IconColor optionally conveys supplied status.
type Item struct {
	ID, Label, Group, Detail, Keywords, Meta string
	Icon                                     *ui.SVG
	IconColor                                *ui.Color
	Shortcut                                 []string
	Disabled                                 bool
}

// Options configures one standard palette. Width defaults to 640 DIP; MaxHeight
// defaults to 600 DIP, both constrained to the viewport. Loading or Error replaces
// results and prevents invocation. HostFiltered accepts Items as prepared results;
// otherwise every query word must occur in the item's label, detail, ID, metadata or keywords.
// OnChoose receives a stable ID once after explicit activation and dismissal.
// OnSearch optionally receives the current query on Tab, after dismissal; the host
// owns that separate search workflow. Nil OnSearch leaves normal native Tab focus.
// Copy defaults follow the window locale and may be overridden individually.
type Options struct {
	Appearance                                 *theme.Appearance
	Title, Placeholder, EmptyText, LoadingText string
	Error                                      string
	Width, MaxHeight                           float32
	Loading, HostFiltered                      bool
	OnChoose                                   func(string)
	OnSearch                                   func(string)
}

// Palette builds a native modal with an initially focused search editor, grouped
// scrolling results and fixed keyboard hints. Key before calling, even when
// closed. It owns no application commands, permissions or background work.
// Up/Down wrap and skip unavailable items; Enter confirms; Escape/backdrop dismiss
// without invoking. Native DialogBase traps focus and returns it to the opener.
// Appearance and locale changes preserve the editor and current query.
func Palette(c *ui.Context, s *State, items []Item, o Options) ui.Element {
	owner := ui.Box(c).Absolute().Size(0, 0).PassThrough().AccessHidden(true)
	mount.Bind(c, owner, "palette-owner", s, (*State).dismiss)
	if !s.Open || c.WindowHidden() || owner.IsDisabled() {
		s.dismiss()
		return ui.Element{}
	}
	text := func(value, key string) string {
		if value != "" {
			return value
		}
		return i18n.Text(c, key, nil)
	}
	// Deferred actions read the projection built after the editor applies input.
	var rows []row
	choose := func(id string) {
		if !s.Open || o.Loading || o.Error != "" || o.OnChoose == nil {
			return
		}
		for _, r := range rows {
			if r.heading == "" && r.item.ID == id && !r.item.Disabled {
				s.dismiss()
				o.OnChoose(id)
				return
			}
		}
	}
	w, h := c.Size()
	width, height := o.Width, o.MaxHeight
	if !(width > 0) {
		width = 640
	}
	if !(height > 0) {
		height = 600
	}
	title := text(o.Title, "paletteTitle")
	t := c.Theme()
	tok := theme.TokensFor(t)
	if o.Appearance != nil && o.Appearance.Theme == t {
		tok = theme.TokensForAppearance(o.Appearance)
	}
	panel := ui.DialogBase(c.Key(s), &s.Open, func(back, panel ui.Element) {
		// A window-sized backdrop still starts at the window origin. The
		// attachment lets native layout hide it with the owning route.
		back.Size(w, h).AttachTo(owner, ui.AnchorCenter, ui.AnchorCenter).AttachEdgeMargin(0).
			Background(tok.Surface.Scrim)
		if s.wasOpen && !back.InView() {
			s.dismiss()
		}
		tok.ApplyFloating(panel, o.Appearance).Column().MinWidth(0).
			Width(min(width, max(0, w-24))).MaxHeight(min(height, max(0, h-24))).
			Label(title)
		if tok.HighContrast || c.Preferences().HighContrast {
			panel.BorderColor(tok.Border.Base)
		}
		if tok.Mode == theme.AppearanceDark {
			panel.InsetShadow(0, 1, 0, 0, tok.Border.Hairline)
		}
	})
	if !s.Open {
		s.dismiss()
		return panel
	}
	if !s.wasOpen {
		// Observe the attachment's first committed visibility, including a
		// palette opened programmatically inside an already hidden route.
		c.Invalidate()
	}
	// Build descendants after DialogBase saves its return-focus target.
	return panel.Children(func() {
		var editor ui.Element
		ui.Row(c).Shrink(0).Height(52).Padding(0, 16).Gap(12).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Base).Children(func() {
			ui.Icon(c, icons.Command()).Size(18, 18).TextColor(tok.Text.Muted).AccessHidden(true)
			c.Key("query")
			suppressSubmit := s.compositionEnter
			s.compositionEnter = false
			editor = ui.TextInputBase(c, &s.Query).Grow(1).MinWidth(0).Height(40).FontSize(theme.FontBody).
				Label(title).Placeholder(text(o.Placeholder, "palettePlaceholder")).AutoFocus().
				Role(ui.RoleComboBox).AutoComplete(ui.AutoCompleteList).Expanded(true).Busy(o.Loading).
				OnSubmit(func() {
					if !suppressSubmit {
						choose(s.active)
					}
				})
			composing := editor.Composing()
			editor.OnTextKey(func(k ui.TextKey) bool {
				s.compositionEnter = composing && k.Key == ui.KeyEnter
				return false
			})
			keycap(c, "Esc")
		})
		// TextInputBase edits before the results are projected, preserving CJK input.
		if !o.Loading && o.Error == "" {
			rows = s.project(items, o.HostFiltered)
		}
		s.reconcile(rows, !s.wasOpen || s.query != s.Query)
		s.query, s.wasOpen = s.Query, true
		panel.OnShortcut(0, ui.KeyDown, func() { s.move(rows, 1) }).
			OnShortcut(0, ui.KeyUp, func() { s.move(rows, -1) })
		if o.OnSearch != nil {
			panel.OnShortcut(0, ui.KeyTab, func() {
				if s.Open {
					s.dismiss()
					o.OnSearch(s.Query)
				}
			})
		}
		c.Key("results")
		if len(rows) == 0 {
			message := text(o.EmptyText, "paletteEmpty")
			if o.Loading {
				message = text(o.LoadingText, "paletteLoading")
			}
			if o.Error != "" {
				message = o.Error
			}
			bodyHeight := min(float32(160), max(0, h-140))
			ui.Scroll(c).Height(bodyHeight).MinHeight(0).Shrink(1).Padding(16).Children(func() {
				ui.Column(c).FillWidth().MinWidth(0).MinHeight(max(0, bodyHeight-32)).Justify(ui.Center).Children(func() {
					ui.Text(c, message).Role(ui.RoleStatus).TextColor(tok.Text.Muted).FontSize(theme.FontBody).LineHeight(1.5)
				})
			})
		} else {
			if s.shown != s.active {
				for i, r := range rows {
					if r.heading == "" && r.item.ID == s.active {
						s.list.ScrollIntoView(i)
						break
					}
				}
				s.shown = s.active
			}
			list := ui.List(c, &s.list, len(rows)).Role(ui.RoleListBox).Label(title).MinHeight(0).Shrink(1).
				MaxHeight(max(0, min(height, h-24)-94)).Padding(6).ItemKey(func(i int) any {
				if rows[i].heading != "" {
					return struct {
						Heading string
						Index   int
					}{rows[i].heading, i}
				}
				return rows[i].item.ID
			})
			editor.Controls(list)
			list.Rows(func(r ui.ListRow) {
				entry := rows[r.Index]
				if entry.heading != "" {
					ui.Text(c, entry.heading).Height(30).Padding(8, 10, 4, 10).FontSize(theme.FontCaption).FontWeight(500).
						TextColor(tok.Text.Muted)
					return
				}
				item := entry.item
				selected := s.active == item.ID
				c.Key(item.ID)
				row := ui.ButtonBase(c).Role(ui.RoleOption).Label(item.Label).Description(item.Detail).
					AccessSelected(selected).TabStop(false).KeepFocus().Disabled(item.Disabled).
					FillWidth().MinHeight(38).Padding(8, 10).Gap(12).AlignItems(ui.Center).Radius(6).Border(1, ui.Transparent).
					OnClick(func() { choose(item.ID) })
				if selected {
					fill := tok.Selection.Surface
					switch {
					case row.Pressed():
						fill = tok.Selection.SurfacePressed
					case row.Hovered():
						fill = tok.Selection.SurfaceHover
					}
					row.Background(fill).Border(1, tok.Selection.Border).TextColor(tok.Selection.Text)
					if tok.Mode == theme.AppearanceBlack {
						rtl := c.Direction() == ui.RightToLeft
						row.Draw(func(p *ui.Painter, r ui.Rect) {
							x := r.X + 4
							if rtl {
								x = r.X + r.W - 6
							}
							p.Fill(ui.Rect{X: x, Y: r.Y + 7, W: 2, H: max(float32(4), r.H-14)}, tok.Selection.Mark, 0)
						})
					}
				} else if row.Pressed() {
					row.Background(tok.Surface.Pressed)
				} else if row.Hovered() {
					if tok.Mode == theme.AppearanceBlack {
						row.Background(tok.Surface.Canvas).BorderColor(tok.Border.Subtle)
					} else {
						row.Background(tok.Surface.Hover)
					}
				}
				if item.Disabled {
					row.TextColor(tok.Disabled.Text)
				}
				if selected {
					editor.ActiveDescendant(row)
				}
				row.Children(func() {
					color := tok.Text.Muted
					if item.IconColor != nil {
						color = *item.IconColor
					}
					ui.Box(c).Size(16, 20).Shrink(0).Center().AccessHidden(true).Children(func() {
						if item.Icon != nil {
							ui.Icon(c, item.Icon).Size(16, 16).TextColor(color)
						}
					})
					ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
						ui.Text(c, item.Label).SingleLine().FontSize(theme.FontBody)
						if item.Detail != "" {
							ui.Text(c, item.Detail).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).LineHeight(1.4)
						}
					})
					if item.Meta != "" {
						ui.Text(c, item.Meta).SingleLine().MaxWidth(120).Shrink(1).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
					}
					if len(item.Shortcut) > 0 {
						ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).AccessHidden(true).Children(func() {
							for _, k := range item.Shortcut {
								keycap(c, k)
							}
						})
					}
				})
			})
		}
		ui.Row(c).Shrink(0).MinHeight(40).Padding(8, 14).Gap(6).Wrap().AlignItems(ui.Center).
			BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Base).Children(func() {
			ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).PaddingEnd(8).Children(func() {
				keycap(c, "↑")
				keycap(c, "↓")
				ui.Text(c, i18n.Text(c, "paletteNavigate", nil)).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
			})
			ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).PaddingEnd(8).Children(func() {
				keycap(c, "↵")
				ui.Text(c, i18n.Text(c, "paletteSelect", nil)).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
			})
			if o.OnSearch != nil {
				ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
					keycap(c, "Tab")
					ui.Text(c, i18n.Text(c, "paletteSearch", nil)).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
				})
			}
		})
	})
}

func keycap(c *ui.Context, label string) {
	shortcut.Kbd(c, label, shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: true}).AccessHidden(true)
}

func (s *State) project(items []Item, prepared bool) []row {
	var words []string
	if !prepared {
		words = strings.Fields(strings.ToLower(s.Query))
	}
	var rows []row
	group := ""
	if s.seen == nil {
		s.seen = make(map[string]struct{}, len(items))
	}
	for _, item := range items {
		if item.ID == "" {
			continue
		}
		if _, duplicate := s.seen[item.ID]; duplicate {
			continue
		}
		s.seen[item.ID] = struct{}{}
		if len(words) > 0 && !matches(item, words) {
			continue
		}
		if item.Group != group {
			group = item.Group
			if group != "" {
				rows = append(rows, row{heading: group})
			}
		}
		rows = append(rows, row{item: item})
	}
	clear(s.seen)
	return rows
}

func matches(item Item, words []string) bool {
	fields := strings.ToLower(item.Label + " " + item.ID + " " + item.Detail + " " + item.Keywords + " " + item.Meta)
	for _, word := range words {
		if !strings.Contains(fields, word) {
			return false
		}
	}
	return true
}
