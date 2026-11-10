package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
	"sync/atomic"
)

type settingsMountedPage struct {
	Scroll ui.ScrollState
	build  func(*ui.Context, float32, bool)
	close  func()
}

var settingsPagesWindow atomic.Uint64

// SettingsPagesDemo composes the accepted settings consumers in one window.
// Set Update after creating that original window. View receives its actual
// available bounds and the same Appearance bundle used by the window.
// All data and replies are synthetic; the host owns persistence and execution.
type SettingsPagesDemo struct {
	window          string
	Visible         bool
	Update          func(func())
	OnReturn        func()
	AdoptAppearance func(*mila.Appearance)
	Layout          mila.SettingsLayoutState
	Location        mila.SettingsLocation
	Page, Query     string
	pages           map[string]*settingsMountedPage
	closed          bool
	appearance      *mila.Appearance
	general         *settingsGeneralDemo
	appearancePage  *settingsAppearanceDemo
	chat            *settingsChatDemo
	shortcuts       *settingsShortcutsDemo
	notifications   *settingsNotificationsDemo
	sessions        *settingsSessionsFilesGitDemo
	workspace       *settingsWorkspaceDemo
	storage         *settingsStorageDemo
	access          *settingsAccessDemo
	about           *settingsAboutDemo
	programs        *SettingsProgramsDemo
	accounts        *SettingsAccountsDemo
	config          *SettingsNativeConfigDemo
	resources       *SettingsNativeResourcesDemo
	plugins         *SettingsPluginsSyncDemo
	agents          *ManagedAgentDemo
	managed         *ManagedResourceDemo
	usage           *UsageReportDemo
	nativeTab       string
}

func NewSettingsPagesDemo() *SettingsPagesDemo {
	return &SettingsPagesDemo{window: fmt.Sprintf("settings-pages-window-%d", settingsPagesWindow.Add(1)), Visible: true, Page: "N01", pages: make(map[string]*settingsMountedPage), nativeTab: "账号"}
}

// Select is an explicit navigation intent. Unknown/unimplemented locations are
// refused instead of reporting an arrival at an unrelated page heading.
func (d *SettingsPagesDemo) Select(target mila.SettingsTarget) bool {
	if d.closed {
		return false
	}
	if target.Field != "" || target.Group != "" {
		if !settingsPagesKnownTarget(target) {
			return false
		}
		d.Page = target.Page
		d.mount(target.Page)
		d.reveal(target)
		d.Location.Begin(target)
		return true
	}
	for _, p := range settingsPageSpecs {
		if p.ID == target.Page {
			d.Page = p.ID
			if d.pages[p.ID] == nil {
				d.Location.Begin(target)
			} else {
				d.Location.Cancel()
			}
			return true
		}
	}
	return false
}

func (d *SettingsPagesDemo) locator(page string, active bool) func(mila.SettingsTarget, ui.Element, bool) {
	if !active {
		return nil
	}
	return func(target mila.SettingsTarget, element ui.Element, enabled bool) {
		if !enabled || d.closed || !d.Visible || d.Page != page || !d.targetVisible(target) {
			return
		}
		target.Page = page
		d.Location.Arrive(target, element, target.Field != "")
	}
}
func (d *SettingsPagesDemo) reveal(t mila.SettingsTarget) {
	switch t.Page {
	case "N01":
		if t.Field == "d.Model.Address" || t.Field == "d.Model.Model" || t.Field == "d.Model.Key" || t.Field == "d.Model.Prompt" {
			d.general.Model.NamingOpen = true
		}
	case "N02":
		if strings.Contains(t.Field, ".Input.") || strings.Contains(t.Field, ".Code.") || strings.Contains(t.Field, ".Terminal.") {
			d.appearancePage.Model.Advanced = true
		}
	case "N05":
		if strings.Contains(t.Field, ".Bark.") {
			d.notifications.Model.Bark.Open = true
			if strings.Contains(t.Field, "Retries") || strings.Contains(t.Field, "Delay") || strings.Contains(t.Field, "Timeout") {
				d.notifications.Model.Bark.Advanced = true
			}
		}
		if strings.Contains(t.Field, ".Mail.") {
			d.notifications.Model.Mail.Open = true
			if strings.Contains(t.Field, "Retries") || strings.Contains(t.Field, "Delay") || strings.Contains(t.Field, "Timeout") {
				d.notifications.Model.Mail.Advanced = true
			}
		}
	case "N19":
		d.plugins.Model.PluginQuery = ""
	case "N18":
		if strings.HasPrefix(t.Field, "account-") {
			d.nativeTab = "账号"
			return
		}
		if strings.HasPrefix(t.Field, "native-") || t.Group == "native/direct" {
			d.nativeTab = "原生资源与直通"
		} else {
			d.nativeTab = "配置与默认"
			if strings.HasPrefix(t.Field, "default-") || t.Field == "capacity-auto" || t.Group == "native/defaults" || t.Group == "native/continuation" || t.Group == "native/models" {
				d.config.Section = "模型与默认"
			} else {
				d.config.Section = "原生配置"
				d.config.Model.FullText = false
			}
		}
	}
}

func (d *SettingsPagesDemo) publish(fn func()) {
	if d.closed {
		return
	}
	apply := func() {
		if !d.closed {
			fn()
		}
	}
	if d.Update != nil {
		d.Update(apply)
	} else {
		apply()
	}
}

func (d *SettingsPagesDemo) host(h *settingsGeneralHost, width float32, active bool) {
	h.attach(d.window)
	h.Locate = d.locator(d.Page, active)
	h.Width = width
	h.Composed = true
	h.Active = active
	h.Update = d.publish
	h.Route = d.route
}
func (d *SettingsPagesDemo) programHost(h *ProgramNativeHost, width float32, active bool) {
	h.attach(d.window)
	h.Locate = d.locator(d.Page, active)
	h.Width = width
	h.Composed = true
	h.Active = active
	h.Update = d.publish
	h.Route = func(r mila.ManagedRequest) {
		if active && r.Operation == "settings" && r.Ref.ID == "program-0" {
			d.Select(mila.SettingsTarget{Page: "N18"})
		}
	}
}
func (d *SettingsPagesDemo) route(id string) {
	if id == "archive" {
		d.Select(mila.SettingsTarget{Page: "N06"})
		d.mount("N06")
		d.sessions.ArchiveOpen = true
		return
	}
	routes := map[string]string{"shortcuts": "N04", "shortcuts:send": "N04", "codex-config": "N18", "storage:workspaceDefault": "N12", "resources": "N10", "import-resources": "N10", "storage": "N13", "workspace": "N12", "codex": "N18", "native-config": "N18", "memory-sync": "N20", "sync": "N20"}
	if p := routes[id]; p != "" {
		d.Select(mila.SettingsTarget{Page: p})
	}
}

func (d *SettingsPagesDemo) mount(id string) *settingsMountedPage {
	if p := d.pages[id]; p != nil {
		return p
	}
	p := &settingsMountedPage{}
	switch id {
	case "N01":
		d.general = newSettingsGeneralDemo()
		x := d.general
		p.build = func(c *ui.Context, w float32, a bool) { d.host(&x.Host, w, a); x.content(c) }
		p.close = func() { x.Host.close() }
	case "N02":
		d.appearancePage = newSettingsAppearanceDemo()
		x := d.appearancePage
		if d.appearance != nil && !d.appearance.Theme.Dark {
			x.Model.Theme.Value = "浅色"
			x.Model.Theme.Stored = "浅色"
		}
		x.Host.Adopt = func(change mila.PreferenceChange) {
			before := x.Style
			x.adopt(change)
			if x.Style != before && x.Adopted && d.AdoptAppearance != nil {
				d.AdoptAppearance(x.Style)
			}
		}
		p.build = func(c *ui.Context, w float32, a bool) {
			d.host(&x.Host, w, a)
			x.PreviewAppearance = d.appearance
			x.content(c)
		}
		p.close = func() { x.Host.close(); x.Preview.Close() }
	case "N03":
		d.chat = newSettingsChatDemo()
		x := d.chat
		p.build = func(c *ui.Context, w float32, a bool) { d.host(&x.Host, w, a); x.content(c) }
		p.close = func() { x.Host.close(); x.Preview.Events = nil }
	case "N04":
		d.shortcuts = newSettingsShortcutsDemo()
		x := d.shortcuts
		p.build = func(c *ui.Context, w float32, a bool) {
			x.Width = w
			x.Composed = true
			x.Update = d.publish
			x.content(c)
		}
		p.close = func() { x.Model.Ref.Window = ""; x.Pending = nil; x.Update = nil }
	case "N05":
		d.notifications = newSettingsNotificationsDemo()
		x := d.notifications
		p.build = func(c *ui.Context, w float32, a bool) { d.host(&x.Host, w, a); x.content(c) }
		p.close = func() {
			x.Host.close()
			x.Model.Bark.URL.Ref.Window = ""
			x.Model.Mail.URL.Ref.Window = ""
			x.Connections = nil
		}
	case "N06", "N07", "N08":
		if d.sessions == nil {
			d.sessions = newSettingsSessionsFilesGitDemo()
		}
		x := d.sessions
		index := map[string]int{"N06": 0, "N07": 1, "N08": 2}[id]
		p.build = func(c *ui.Context, w float32, a bool) {
			d.host(&x.Host, w, a)
			x.content(c, index)
			x.Host.controls(c)
			if a && index == 0 {
				x.surfaces(c)
			}
		}
		p.close = func() { x.Host.close(); x.DirectoryOpen = false; x.ArchiveOpen = false }
	case "N09":
		d.agents = NewManagedAgentDemo()
		x := d.agents
		p.build = func(c *ui.Context, w float32, a bool) {
			x.Composed = true
			x.Active = a
			x.Update = d.publish
			x.Appearance = d.appearance
			x.content(c)
		}
		p.close = func() {
			for _, s := range x.Models {
				s.Operation.Close()
			}
			x.Update = nil
			x.Pending = nil
		}
	case "N10":
		d.managed = NewManagedResourceDemo()
		x := d.managed
		p.build = func(c *ui.Context, w float32, a bool) {
			x.Composed = true
			x.Active = a
			x.Update = d.publish
			x.content(c)
		}
		p.close = func() {
			for _, s := range x.Editors {
				s.Operation.Close()
			}
			x.Extract.Operation.Close()
			x.Update = nil
			x.Pending = nil
			x.Extraction = nil
		}
	case "N11":
		d.usage = NewUsageReportDemo()
		x := d.usage
		p.build = func(c *ui.Context, w float32, a bool) {
			x.Composed = true
			x.HostActive = a
			x.Publish = d.publish
			x.Appearance = d.appearance
			x.View(c)
		}
		p.close = x.Close
	case "N12":
		d.workspace = newSettingsWorkspaceDemo()
		x := d.workspace
		p.build = func(c *ui.Context, w float32, a bool) { d.host(&x.Host, w, a); x.content(c) }
		p.close = func() { x.Host.close(); x.Model.Close() }
	case "N13":
		d.storage = newSettingsStorageDemo()
		x := d.storage
		p.build = func(c *ui.Context, w float32, a bool) { d.host(&x.Host, w, a); x.content(c) }
		p.close = func() { x.Host.close(); x.Model.Close() }
	case "N14":
		d.access = newSettingsAccessDemo()
		x := d.access
		p.build = func(c *ui.Context, w float32, a bool) { d.host(&x.Host, w, a); x.content(c) }
		p.close = func() { x.Host.close(); x.Model.Close(); x.Last = mila.AccessIntent{} }
	case "N15":
		p.build = func(c *ui.Context, w float32, a bool) { mila.RemoteSettings(c) }
	case "N16":
		d.about = newSettingsAboutDemo()
		x := d.about
		p.build = func(c *ui.Context, w float32, a bool) {
			d.host(&x.Host, w, a)
			x.Appearance = d.appearance
			x.content(c)
		}
		p.close = func() { x.Host.close(); x.Model.Close(); x.Runtime.Close() }
	case "N17":
		d.programs = NewSettingsProgramsDemo()
		x := d.programs
		p.build = func(c *ui.Context, w float32, a bool) { d.programHost(&x.Host, w, a); x.content(c) }
		p.close = func() {
			x.Host.close()
			x.Model.Preview.Close()
			for _, r := range x.Model.Rows {
				r.Operation.Close()
			}
			for _, r := range x.Model.Assets {
				r.Operation.Close()
			}
		}
	case "N18":
		d.accounts = NewSettingsAccountsDemo()
		d.config = NewSettingsNativeConfigDemo()
		d.resources = NewSettingsNativeResourcesDemo()
		p.build = func(c *ui.Context, w float32, a bool) {
			mila.StyleInput(c, ui.Select(c, &d.nativeTab, []string{"账号", "配置与默认", "原生资源与直通"})).Label("Codex设置分组")
			for i, body := range []func(*ui.Context){d.accounts.content, d.config.content, d.resources.content} {
				selected := d.nativeTab == []string{"账号", "配置与默认", "原生资源与直通"}[i]
				h := []*ProgramNativeHost{&d.accounts.Host, &d.config.Host, &d.resources.Host}[i]
				d.programHost(h, w, a && selected)
				c.Key(i)
				ui.Column(c).Hidden(!selected).Gap(mila.SpaceSection).Children(func() { body(c) })
			}
		}
		p.close = d.closeNative
	case "N19", "N20":
		if d.plugins == nil {
			d.plugins = NewSettingsPluginsSyncDemo()
		}
		x := d.plugins
		p.build = func(c *ui.Context, w float32, a bool) {
			d.programHost(&x.Host, w, a)
			o := x.options(c)
			o.OpenSync = func() { d.Select(mila.SettingsTarget{Page: "N20"}) }
			o.ReturnToPlugins = func() { d.Select(mila.SettingsTarget{Page: "N19"}) }
			if id == "N19" {
				mila.WorkbenchPluginOverview(c, &x.Model, o)
			} else {
				mila.MemorySyncSettings(c, &x.Model, o)
			}
			x.Host.controls(c)
		}
		p.close = func() {
			x.Host.close()
			for _, r := range x.All {
				r.Operation.Close()
			}
		}
	}
	d.bindWindow(id)
	d.pages[id] = p
	return p
}

// View needs bounded parent dimensions, including room for the 220 DIP directory.
// Unvisited pages are not initialized. Visited native editor parents remain keyed
// and mounted, including while the narrow directory is open.
func (d *SettingsPagesDemo) View(c *ui.Context, width, height float32, appearance *mila.Appearance) {
	if d.closed {
		return
	}
	d.appearance = appearance
	d.mount(d.Page)
	ui.Column(c).Width(max(0, width)).Height(max(0, height)).MinWidth(0).Children(func() {
		mila.SettingsLayout(c, &d.Layout, mila.SettingsLayoutOptions{SuspendEscape: d.RecordingShortcut() && !(width < 720 && d.Layout.DirectoryOpen), Width: width, Current: d.Page, Query: &d.Query, Sections: settingsPagesSections(), Results: settingsPagesMatches(d.Query), SearchLabel: "搜索设置", EmptyLabel: "没有匹配的设置", DirectoryLabel: "设置目录", ReturnLabel: "返回工作台", OnSelect: func(t mila.SettingsTarget) { d.Select(t) }, OnReturn: func() {
			d.Location.Cancel()
			if d.OnReturn != nil {
				d.OnReturn()
			}
		}}, func(bodyWidth float32) {
			for _, spec := range settingsPageSpecs {
				p := d.pages[spec.ID]
				if p == nil {
					continue
				}
				active := d.Page == spec.ID
				visible := d.Visible && active && !(width < 720 && d.Layout.DirectoryOpen)
				c.Key(spec.ID)
				if spec.ID == "N11" {
					root := ui.Column(c).Hidden(!active).Grow(1).MinHeight(0).MinWidth(0).Padding(20).Gap(mila.SpaceControl).Focusable().Children(func() {
						if spec.ID == "N11" {
							ui.Text(c, "额度与用量 · Token报告").FontSize(mila.FontTitle)
							ui.Text(c, "订阅专属视图待定").FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
						}
						p.build(c, max(0, bodyWidth-40), visible)
					})
					if visible {
						d.Location.Arrive(mila.SettingsTarget{Page: spec.ID}, root, true)
					}
				} else {
					mila.SettingsPage(c, active, &p.Scroll, func() {
						title := ui.Text(c, spec.Label).FontSize(mila.FontTitle).FontWeight(600).Focusable()
						if visible {
							d.Location.Arrive(mila.SettingsTarget{Page: spec.ID}, title, true)
						}
						p.build(c, max(0, bodyWidth-40), visible)
					})
				}
			}
		}).Grow(1).MinHeight(0)
	})
}

func (d *SettingsPagesDemo) closeNative() {
	d.accounts.Host.close()
	for _, r := range d.accounts.Model.Rows {
		r.Operation.Close()
	}
	d.config.Host.close()
	d.config.Model.Operation.Close()
	d.config.Model.MemoryOperation.Close()
	d.resources.Host.close()
	for _, data := range []map[mila.NativeResourceKind][]*mila.NativeResourceRow{d.resources.Installed, d.resources.Catalog} {
		for _, rows := range data {
			for _, r := range rows {
				r.Operation.Close()
			}
		}
	}
}

// Close rejects queued publication and disposes all visited page fields/operations.
// Ordinary navigation and temporary window hiding must not call it.
func (d *SettingsPagesDemo) Close() {
	if d.closed {
		return
	}
	d.closed = true
	d.Location.Cancel()
	for _, p := range d.pages {
		if p.close != nil {
			p.close()
		}
	}
	d.Update = nil
	d.OnReturn = nil
	d.AdoptAppearance = nil
	d.pages = nil
	d.general = nil
	d.appearancePage = nil
	d.chat = nil
	d.shortcuts = nil
	d.notifications = nil
	d.sessions = nil
	d.workspace = nil
	d.storage = nil
	d.access = nil
	d.about = nil
	d.programs = nil
	d.accounts = nil
	d.config = nil
	d.resources = nil
	d.plugins = nil
	d.agents = nil
	d.managed = nil
	d.usage = nil
	d.appearance = nil
}

func (d *SettingsPagesDemo) bindWindow(id string) {
	bind := func(op *mila.ManagedOperation, ref *mila.ManagedRef) {
		op.Ref.Window = d.window
		if ref != nil {
			*ref = op.Ref
		}
	}
	switch id {
	case "N04":
		d.shortcuts.Model.Ref.Window = d.window
	case "N09":
		for i, s := range d.agents.Models {
			bind(&s.Operation, &d.agents.Rows[i].Ref)
		}
	case "N10":
		for _, s := range d.managed.Editors {
			bind(&s.Operation, nil)
		}
		bind(&d.managed.Extract.Operation, nil)
	case "N11":
		for i := range d.usage.Sources {
			s := &d.usage.Sources[i]
			ref := s.Ref
			ref.Window = d.window
			r := s.Begin(ref)
			s.Apply(r, usageSample(ref), "")
		}
		d.usage.BeforeDate = d.usage.Sources[0].Ref
	case "N12":
		d.workspace.Model.Ref.Window = d.window
	case "N13":
		d.storage.Model.Ref.Window = d.window
	case "N14":
		d.access.Model.Ref.Window = d.window
	case "N16":
		d.about.Model.Ref.Window = d.window
		d.about.Runtime.Ref.Window = d.window
	case "N17":
		for _, r := range d.programs.Model.Rows {
			bind(r.Operation, &r.Ref)
		}
		for _, r := range d.programs.Model.Assets {
			bind(r.Operation, &r.Ref)
		}
	case "N18":
		for _, r := range d.accounts.Model.Rows {
			bind(r.Operation, &r.Ref)
		}
		bind(&d.config.Model.Operation, nil)
		bind(&d.config.Model.MemoryOperation, nil)
		for _, data := range []map[mila.NativeResourceKind][]*mila.NativeResourceRow{d.resources.Installed, d.resources.Catalog} {
			for _, rows := range data {
				for _, r := range rows {
					bind(r.Operation, &r.Ref)
				}
			}
		}
	case "N19", "N20":
		for _, r := range d.plugins.All {
			bind(r.Operation, &r.Ref)
		}
	}
}

func (d *SettingsPagesDemo) targetVisible(t mila.SettingsTarget) bool {
	if d.Page == "N05" && strings.HasPrefix(t.Field, "d.Model.Mail.") {
		field := strings.TrimPrefix(t.Field, "d.Model.Mail.")
		mode := d.notifications.Model.Mail.Mode.Value
		switch field {
		case "User", "Secret", "To":
			return mode == "Gmail"
		case "Command", "Args", "Environment":
			return mode != "Gmail"
		case "Account":
			return mode == "notice"
		}
	}
	return true
}

// RecordingShortcut lets the original window suspend its ordinary shortcuts
// while this visible settings consumer owns a native shortcut capture.
func (d *SettingsPagesDemo) RecordingShortcut() bool {
	return !d.closed && d.Visible && d.Page == "N04" && d.shortcuts != nil && d.shortcuts.Model.Recording != ""
}
