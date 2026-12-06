package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type keybindingsCodeKey struct {
	language          string
	mac               bool
	replaceOnConflict bool
	query             string
	itemCount         int
	modifiedCount     int
}

type keybindingsDemo struct {
	initialized       bool
	Mac               bool
	Narrow            bool
	ReplaceOnConflict bool
	Panel             keybindings.State
	Items             []*keybindingItem
	LastChange        string
	NextCustom        int

	code exampleCodeCache[keybindingsCodeKey]
}

type keybindingsFamily struct {
	Form    *keybindingsDemo
	Module  *keybindingsDemo
	Preview *keybindingsDemo
}

func newKeybindingsDemo() *keybindingsDemo {
	return &keybindingsDemo{
		initialized:       true,
		ReplaceOnConflict: true,
		Items:             defaultKeybindingItems(),
		NextCustom:        1,
	}
}

func (f *keybindingsFamily) owner(preview, moduleStage bool) *keybindingsDemo {
	var slot **keybindingsDemo
	switch {
	case preview:
		slot = &f.Preview
	case moduleStage:
		slot = &f.Module
	default:
		slot = &f.Form
	}
	if *slot == nil || !(*slot).initialized {
		*slot = newKeybindingsDemo()
	}
	return *slot
}

func keybindingsCopy(language, key string) string {
	return galleryText(language, "keybindings"+key)
}

func (d *keybindingsDemo) platform() shortcut.Platform {
	if d.Mac {
		return shortcut.PlatformMac
	}
	return shortcut.PlatformAuto
}

func (d *keybindingsDemo) modifiedCount() int {
	n := 0
	for _, item := range d.Items {
		if item.isModified() {
			n++
		}
	}
	return n
}

func (d *keybindingsDemo) findItem(id string) *keybindingItem {
	for _, item := range d.Items {
		if item.ID == id {
			return item
		}
	}
	return nil
}

func (d *keybindingsDemo) resetAll() {
	d.Panel.CancelAll()
	kept := d.Items[:0]
	for _, item := range d.Items {
		if item.Custom {
			continue
		}
		item.Chord = item.Default
		item.Scope = item.DefaultScope
		kept = append(kept, item)
	}
	clear(d.Items[len(kept):])
	d.Items = kept
	d.LastChange = ""
}

func (d *keybindingsDemo) replaceConflicts(locale, id, scope string, chord shortcut.Chord) string {
	if !d.ReplaceOnConflict {
		return ""
	}
	var titles []string
	for _, item := range d.Items {
		if item.conflictsWith(id, scope, chord) {
			item.Chord = shortcut.Chord{}
			if rec := d.Panel.Recorder(item.ID); rec != nil {
				rec.Cancel()
				rec.DismissNotice()
			}
			titles = append(titles, item.title(locale))
		}
	}
	return strings.Join(titles, ", ")
}

func (d *keybindingsDemo) applyScopeChange(locale, id, scope string) {
	item := d.findItem(id)
	if item == nil {
		return
	}
	item.Scope = scope
	d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "ScopeUpdatedFeedback"), item.title(locale), scope)
}

func (d *keybindingsDemo) applyChordChange(locale, id string, detail shortcut.ChangeDetail) {
	item := d.findItem(id)
	if item == nil {
		return
	}
	var replaced string
	if detail.Reason == shortcut.ChangeReset || detail.Reason == shortcut.ChangeUseAnyway {
		replaced = d.replaceConflicts(locale, item.ID, item.Scope, detail.Current)
	}
	item.Chord = detail.Current
	title := item.title(locale)
	switch {
	case detail.Current.IsZero():
		d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "ClearedFeedback"), title)
	case replaced != "":
		d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "ReplacedFeedback"), title, detail.Current.Format(d.platform()), replaced)
	default:
		d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "UpdatedFeedback"), title, detail.Current.Format(d.platform()))
	}
}

func (d *keybindingsDemo) addCustom(locale string, req keybindings.AddRequest) error {
	group := req.Group
	if group == "" {
		group = "navigation"
	}
	scope := req.Scope
	if scope == "" {
		scope = "Always"
	}
	id := fmt.Sprintf("custom.action_%d", d.NextCustom)
	d.NextCustom++
	replacedTitle := d.replaceConflicts(locale, "", scope, req.Chord)
	d.Items = append(d.Items, &keybindingItem{
		ID:           id,
		Group:        group,
		CustomTitle:  req.Title,
		DefaultScope: scope,
		Scope:        scope,
		Chord:        req.Chord,
		Custom:       true,
	})
	if replacedTitle != "" {
		d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "ReplacedFeedback"), req.Title, req.Chord.Format(d.platform()), replacedTitle)
	} else {
		d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "AddedFeedback"), req.Title)
	}
	return nil
}

func (d *keybindingsDemo) panelData(locale string) keybindings.Data {
	items := make([]keybindings.Item, len(d.Items))
	for i, it := range d.Items {
		items[i] = it.toPublic(locale)
	}
	return keybindings.Data{
		Groups: keybindingsGroups(locale),
		Scopes: keybindingsScopes(locale),
		Items:  items,
	}
}

func (d *keybindingsDemo) panelOptions(locale string, effectiveW float32) keybindings.Options {
	return keybindings.Options{
		Platform:          d.platform(),
		NarrowWidth:       effectiveW,
		ReplaceOnConflict: d.ReplaceOnConflict,
		ScopesOverlap:     keybindingsScopesOverlap,
		OnChordChange: func(id string, detail shortcut.ChangeDetail) {
			d.applyChordChange(locale, id, detail)
		},
		OnScopeChange: func(id, scope string) {
			d.applyScopeChange(locale, id, scope)
		},
		OnConflict: func(_ string, conflict keybindings.Item) {
			d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "ConflictRejected"), conflict.Title)
		},
		OnAdd: func(req keybindings.AddRequest) error {
			return d.addCustom(locale, req)
		},
		OnResetAll: d.resetAll,
	}
}

func renderKeybindingsPreview(c *ui.Context, d *keybindingsDemo) {
	t := c.Theme()
	tok := theme.TokensFor(t)
	locale := c.Locale()
	txt := func(k string) string { return keybindingsCopy(locale, k) }
	plat := d.platform()
	ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).
			Padding(6, 10).Radius(t.Radius).Background(tok.Surface.Inset).Border(1, tok.Border.Base).
			Children(func() {
				ui.Icon(c, icons.Search()).Size(14, 14).TextColor(tok.Text.Muted).AccessHidden(true)
				ui.Text(c, txt("SearchPlaceholder")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
			})
		ui.Column(c).FillWidth().MinWidth(0).Radius(theme.TokensOf(c).Radius.Panel).Background(tok.Surface.Base).Border(1, tok.Border.Base).Children(func() {
			limit := min(3, len(d.Items))
			for idx := range limit {
				it := d.Items[idx]
				c.Key(it.ID)
				row := ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Padding(7, 12)
				if idx > 0 {
					row.BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline)
				}
				row.Children(func() {
					ui.Row(c).Grow(1).Basis(0).MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Text(c, it.title(locale)).MinWidth(0).Shrink(1).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).SingleLine().Ellipsis("…")
						ui.Box(c).Shrink(0).Padding(1, 5).Radius(theme.TokensOf(c).Radius.Small).
							Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline).
							Tooltip(txt("WhenLabel") + ": " + it.Scope).
							Children(func() {
								ui.Text(c, it.Scope).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
							})
					})
					shortcut.Keys(c, it.Chord, shortcut.KeysOptions{Platform: plat, Size: shortcut.CapSmall})
				})
			}
		})
	})
}

func renderKeybindingsSettings(c *ui.Context, d *keybindingsDemo, availWidth float32) {
	locale := c.Locale()
	effectiveW := availWidth
	if d.Narrow && (effectiveW == 0 || effectiveW > 360) {
		effectiveW = 360
	}
	data := d.panelData(locale)
	opts := d.panelOptions(locale, effectiveW)
	if d.Narrow {
		ui.Column(c).Width(360).MaxWidthPercent(100).MinWidth(0).Children(func() {
			keybindings.Panel(c, &d.Panel, data, opts)
		})
		return
	}
	keybindings.Panel(c, &d.Panel, data, opts)
}

func (s *State) keybindingsSections() documentDetail {
	d := s.Keybindings.owner(false, s.Browser.ModuleStageOnly)
	var feedback func(*ui.Context)
	if d.LastChange != "" {
		msg := d.LastChange
		feedback = func(c *ui.Context) {
			ui.Text(c, msg).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: shortcutCopy(s.locale, "Usage"),
			Preview: func(c *ui.Context, avail float32) {
				renderKeybindingsSettings(c, d, avail)
			},
			Settings: func(c *ui.Context) {
				txt := func(k string) string { return keybindingsCopy(c.Locale(), k) }
				ui.Row(c).Wrap().AlignItems(ui.Center).Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.Mac, checkbox.Options{Label: txt("SettingMac")})
					checkbox.Checkbox(c, &d.Narrow, checkbox.Options{Label: txt("SettingNarrow")})
					checkbox.Checkbox(c, &d.ReplaceOnConflict, checkbox.Options{Label: txt("SettingReplaceConflict")})
					c.Key("reset-all-btn")
					button.Button(c, txt("ResetAll"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() {
						d.resetAll()
					})
				})
			},
			Feedback: feedback,
		}},
		Code: keybindingsCode(d, s.locale),
	}
}

func keybindingsCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            605,
		ID:               keybindingsSettingsID,
		Name:             keybindingsCopy("zh-Hans", "CatalogName"),
		ShortName:        keybindingsCopy("zh-Hans", "CatalogShortName"),
		Purpose:          keybindingsCopy("zh-Hans", "CatalogPurpose"),
		NavigationGroup:  "工作台与场景",
		NavigationModule: "快捷键设置",
		Category:         "Mila 专用组合",
		Topic:            "keybindings-settings", Guide: "keybindings-settings",
		sourceFile:  "keybindings.go",
		Measure:     MeasureWide,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.keybindingsSections() },
		render: func(s *State, c *ui.Context, size demoSize) {
			s.renderDocumentDetail(c, s.keybindingsSections(), size.ContentWidth)
		},
	}
}
