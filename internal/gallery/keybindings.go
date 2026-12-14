package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type keybindingsCodeKey struct {
	language          string
	mac, narrow       bool
	replaceOnConflict bool
	query             string
	itemCount         int
	modifiedCount     int
}

type keybindingsDemo struct {
	initialized       bool
	Mac               *ui.Signal[bool]
	Narrow            *ui.Signal[bool]
	ReplaceOnConflict *ui.Signal[bool]
	Panel             keybindings.State
	Items             *ui.Signal[*[]*keybindingItem]
	LastChange        *ui.Signal[string]
	NextCustom        int

	code exampleCodeCache
}

type keybindingsFamily struct {
	Form    *keybindingsDemo
	Module  *keybindingsDemo
	Preview *keybindingsDemo
}

func newKeybindingsDemo() *keybindingsDemo {
	return &keybindingsDemo{
		initialized:       true,
		Mac:               ui.NewSignal(false),
		Narrow:            ui.NewSignal(false),
		LastChange:        ui.NewSignal(""),
		ReplaceOnConflict: ui.NewSignal(true),
		Items:             ui.NewSignal(new(defaultKeybindingItems())),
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
	if d.Mac.Get() {
		return shortcut.PlatformMac
	}
	return shortcut.PlatformAuto
}

func (d *keybindingsDemo) modifiedCount() int {
	n := 0
	for _, item := range *d.Items.Get() {
		if item.isModified() {
			n++
		}
	}
	return n
}

func (d *keybindingsDemo) findItem(id string) *keybindingItem {
	for _, item := range *d.Items.Get() {
		if item.ID == id {
			return item
		}
	}
	return nil
}

func (d *keybindingsDemo) resetAll() {
	d.Panel.CancelAll()
	items := *d.Items.Peek()
	kept := items[:0]
	for _, item := range items {
		if item.Custom {
			continue
		}
		item.Chord = item.Default
		item.Scope = item.DefaultScope
		kept = append(kept, item)
	}
	clear(items[len(kept):])
	d.Items.Set(new(kept))
	d.LastChange.Set("")
}

func (d *keybindingsDemo) replaceConflicts(locale, id, scope string, chord shortcut.Chord) string {
	if !d.ReplaceOnConflict.Peek() {
		return ""
	}
	var titles []string
	for _, item := range *d.Items.Get() {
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
	d.Items.Notify()
	d.LastChange.Set(fmt.Sprintf(keybindingsCopy(locale, "ScopeUpdatedFeedback"), item.title(locale), scope))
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
	d.Items.Notify()
	title := item.title(locale)
	switch {
	case detail.Current.IsZero():
		d.LastChange.Set(fmt.Sprintf(keybindingsCopy(locale, "ClearedFeedback"), title))
	case replaced != "":
		d.LastChange.Set(fmt.Sprintf(keybindingsCopy(locale, "ReplacedFeedback"), title, detail.Current.Format(d.platform()), replaced))
	default:
		d.LastChange.Set(fmt.Sprintf(keybindingsCopy(locale, "UpdatedFeedback"), title, detail.Current.Format(d.platform())))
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
	d.Items.Set(new(append(*d.Items.Peek(), &keybindingItem{
		ID:           id,
		Group:        group,
		CustomTitle:  req.Title,
		DefaultScope: scope,
		Scope:        scope,
		Chord:        req.Chord,
		Custom:       true,
	})))
	if replacedTitle != "" {
		d.LastChange.Set(fmt.Sprintf(keybindingsCopy(locale, "ReplacedFeedback"), req.Title, req.Chord.Format(d.platform()), replacedTitle))
	} else {
		d.LastChange.Set(fmt.Sprintf(keybindingsCopy(locale, "AddedFeedback"), req.Title))
	}
	return nil
}

func (d *keybindingsDemo) panelData(locale string) keybindings.Data {
	rows := *d.Items.Get()
	items := make([]keybindings.Item, len(rows))
	for i, it := range rows {
		items[i] = it.toPublic(locale)
	}
	return keybindings.Data{
		Groups: keybindingsGroups(locale),
		Scopes: keybindingsScopes(locale),
		Items:  items,
	}
}

func (d *keybindingsDemo) panelOptions(locale func() string, widthOverride float32) keybindings.Options {
	return keybindings.Options{
		Platform:          ui.Untrack(d.platform),
		NarrowWidth:       widthOverride,
		ReplaceOnConflict: d.ReplaceOnConflict.Peek(),
		ScopesOverlap:     keybindingsScopesOverlap,
		OnChordChange: func(id string, detail shortcut.ChangeDetail) {
			d.applyChordChange(locale(), id, detail)
		},
		OnScopeChange: func(id, scope string) {
			d.applyScopeChange(locale(), id, scope)
		},
		OnConflict: func(_ string, conflict keybindings.Item) {
			d.LastChange.Set(fmt.Sprintf(keybindingsCopy(locale(), "ConflictRejected"), conflict.Title))
		},
		OnAdd: func(req keybindings.AddRequest) error {
			return d.addCustom(locale(), req)
		},
		OnResetAll: d.resetAll,
	}
}

func renderKeybindingsPreview(d *keybindingsDemo) {
	c := ui.Current()
	tok := theme.TokensOf()
	items := *d.Items.Peek()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(8), style.Padding(6, 10), style.Radius(func() float32 { return c.Theme().Radius }), style.Background(func() style.Color { return tok.Get().Surface.Inset }), style.BorderWidth(1), style.BorderColor(func() style.Color { return tok.Get().Border.Base })).
			Children(func() {
				ui.Icon(icons.Search()).Style(style.Width(14), style.Height(14), paintutil.MutedText(tok)).AccessHidden(true)
				ui.Text(func() string { return keybindingsCopy(c.Locale(), "SearchPlaceholder") }).Style(paintutil.CaptionSize(tok), paintutil.MutedText(tok), style.SingleLine(true))
			})
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Radius(func() float32 { return tok.Get().Radius.Panel }), style.Background(func() style.Color { return tok.Get().Surface.Base }), style.BorderWidth(1), style.BorderColor(func() style.Color { return tok.Get().Border.Base })).Children(func() {
			limit := min(3, len(items))
			for idx := range limit {
				it := items[idx]
				row := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Justify(style.SpaceBetween), style.Align(style.Center), style.Gap(8), style.Padding(7, 12))
				if idx > 0 {
					row.Style(style.BorderWidth(1, 0, 0, 0), style.BorderColor(func() style.Color { return tok.Get().Border.Hairline }))
				}
				row.Children(func() {
					ui.Row().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Align(style.Center), style.Gap(6)).Children(func() {
						ui.Text(func() string { return it.title(c.Locale()) }).Style(style.MinWidth(0), style.Shrink(1), paintutil.CaptionSize(tok), style.FontWeight(500), style.SingleLine(true), style.Ellipsis("…"))
						ui.Box().Style(style.NoShrink(true), style.Padding(1, 5), style.Radius(func() float32 { return tok.Get().Radius.Small }), style.Background(func() style.Color { return tok.Get().Surface.Inset }), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(func() style.Color { return tok.Get().Border.Hairline })).
							Tooltip(func() string { return keybindingsCopy(c.Locale(), "WhenLabel") + ": " + it.Scope }).
							Children(func() {
								ui.Text(it.Scope).Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), paintutil.MicroSize(tok), paintutil.MutedText(tok), style.SingleLine(true))
							})
					})
					ui.DynamicOn(d.platform, func(p shortcut.Platform) {
						shortcut.Keys(it.Chord, shortcut.KeysOptions{Platform: p, Size: shortcut.CapSmall})
					})
				})
			}
		})
	})
}

func renderKeybindingsSettings(d *keybindingsDemo) {
	c := ui.Current()
	type kbModeKey struct {
		platform shortcut.Platform
		replace  bool
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Dynamic(func() style.Attr {
		if d.Narrow.Get() {
			return style.MaxWidth(360)
		}
		return style.MaxWidth(style.Percent(100))
	})).Children(func() {
		ui.DynamicOn(func() kbModeKey {
			return kbModeKey{platform: d.platform(), replace: d.ReplaceOnConflict.Get()}
		}, func(k kbModeKey) {
			opts := d.panelOptions(c.Locale, 0)
			opts.Platform = k.platform
			opts.ReplaceOnConflict = k.replace
			keybindings.Panel(&d.Panel, func() keybindings.Data { return d.panelData(c.Locale()) }, opts)
		})
	})
}

func (s *State) keybindingsSections() documentDetail {
	d := s.Keybindings.owner(false, s.Browser.ModuleStageOnly)
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   shortcutCopy(s.locale, "Usage"),
			Preview: func(float32) { renderKeybindingsSettings(d) },
			Settings: func() {
				c := ui.Current()
				txt := func(k string) string { return keybindingsCopy(c.Locale(), k) }
				ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Mac, checkbox.Options{Label: func() string { return txt("SettingMac") }})
					checkbox.Checkbox(d.Narrow, checkbox.Options{Label: func() string { return txt("SettingNarrow") }})
					checkbox.Checkbox(d.ReplaceOnConflict, checkbox.Options{Label: func() string { return txt("SettingReplaceConflict") }})
					button.Button(func() string { return txt("ResetAll") }, button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(d.resetAll)
				})
			},
			Feedback: func() { shortcutFeedback(d.LastChange) },
		}},
		BuildCode: func() string { return keybindingsCode(d, s.locale) },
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
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.keybindingsSections(), size.ContentWidth)
		},
	}
}
