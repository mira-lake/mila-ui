package menuexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// ViewPrefs holds host-owned view and filter signals for Menu-12.
type ViewPrefs struct {
	SortBy         *ui.Signal[string]
	TypeAgent      *ui.Signal[bool]
	TypeCLI        *ui.Signal[bool]
	ShowUpdated    *ui.Signal[bool]
	ShowStatus     *ui.Signal[bool]
	Compact        *ui.Signal[bool]
	HideHibernated *ui.Signal[bool]
}

// Menu09 demonstrates a workspace identity menu with an avatar trigger, header, and badge.
//
//mila:example Menu-09
func Menu09(model *Model, onAction func(string)) {
	// Initialize model.Open with ui.NewSignal(false) on the owning model.
	identity := &menu.MenuIdentity{
		Name:   "Studio team",
		Detail: "studio@example.com",
		Avatar: badge.AvatarItem{
			Monogram:   "S",
			Shape:      badge.AvatarTile,
			Background: style.Hex("#dce7f5"),
			Foreground: style.Hex("#315a88"),
		},
	}
	groups := []menu.MenuGroup{
		{
			ID: "workspace",
			Items: []menu.Entry{
				{ID: "overview", Label: "Workspace overview", Icon: icons.LayoutDashboard()},
				{ID: "projects", Label: "Projects", Icon: icons.Folder()},
				{
					ID:    "messages",
					Label: "Messages",
					Icon:  icons.MessageSquare(),
					Badge: &badge.Item{Count: 12, Tone: badge.Neutral},
				},
				{ID: "members", Label: "Members", Icon: icons.Users()},
			},
		},
		{
			ID:    "settings",
			Label: "Workspace",
			Items: []menu.Entry{
				{ID: "settings", Label: "Team settings", Icon: icons.Settings()},
				{ID: "billing", Label: "Plan & billing", Description: "Pro plan · 8 members", Icon: icons.CreditCard()},
			},
		},
	}
	menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:           prop.Str("Workspace menu"),
		TriggerIdentity: func() *menu.MenuIdentity { return identity },
		HeaderIdentity:  func() *menu.MenuIdentity { return identity },
		Width:           288,
		MaxHeight:       440,
		OnAction:        onAction,
	})
}

// Menu10 demonstrates a reactive account switcher menu with avatar entries and footer actions.
//
//mila:example Menu-10
func Menu10(model *Model, onAction func(string)) {
	// Initialize model.Open with ui.NewSignal(false) and model.AccountID with ui.NewSignal("").
	adaAvatar := badge.AvatarItem{Name: "Ada Morgan", Shape: badge.AvatarCircle, Background: style.Hex("#e9dfd5")}
	samAvatar := badge.AvatarItem{Name: "Sam Rivera", Shape: badge.AvatarCircle, Background: style.Hex("#dfebdc")}
	linAvatar := badge.AvatarItem{Name: "Lin Chen", Shape: badge.AvatarCircle, Background: style.Hex("#e8e0f2")}

	selectedAda := ui.NewMemo(func() bool { id := model.AccountID.Get(); return id == "ada" || id == "" })
	selectedSam := ui.NewMemo(func() bool { return model.AccountID.Get() == "sam" })
	selectedLin := ui.NewMemo(func() bool { return model.AccountID.Get() == "lin" })
	identity := ui.NewMemo(func() *menu.MenuIdentity {
		switch model.AccountID.Get() {
		case "sam":
			return &menu.MenuIdentity{Name: "Sam Rivera", Detail: "Personal workspace", Avatar: samAvatar}
		case "lin":
			return &menu.MenuIdentity{Name: "Lin Chen", Detail: "Personal workspace", Avatar: linAvatar}
		default:
			return &menu.MenuIdentity{Name: "Ada Morgan", Detail: "Personal workspace", Avatar: adaAvatar}
		}
	})
	groups := []menu.MenuGroup{{
		ID:    "accounts",
		Label: "Your accounts",
		Items: []menu.Entry{
			{ID: "ada", Label: "Ada Morgan", Description: "ada@example.com", Avatar: &adaAvatar, Selected: selectedAda},
			{ID: "sam", Label: "Sam Rivera", Description: "sam@example.com", Avatar: &samAvatar, Selected: selectedSam},
			{ID: "lin", Label: "Lin Chen", Description: "lin@example.com", Avatar: &linAvatar, Selected: selectedLin},
		},
	}}
	menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:           prop.Str("Switch account"),
		TriggerIdentity: identity.Get,
		HeaderIdentity:  identity.Get,
		Width:           288,
		MaxHeight:       440,
		Footer: func() []menu.MenuFooterAction {
			return []menu.MenuFooterAction{
				{ID: "add", Label: "Add account", Icon: icons.Plus()},
				{ID: "manage", Label: "Manage", Icon: icons.Settings()},
			}
		},
		OnAction: func(id string) {
			switch id {
			case "ada", "sam", "lin":
				model.AccountID.Set(id)
			}
			onAction(id)
		},
	})
}

// Menu11 demonstrates a grouped descriptive menu with inline descriptions.
//
//mila:example Menu-11
func Menu11(model *Model, onAction func(string)) {
	// Initialize model.Open with ui.NewSignal(false) on the owning model.
	groups := []menu.MenuGroup{
		{
			ID:    "add",
			Label: "Add",
			Items: []menu.Entry{
				{ID: "attachments", Label: "Files and folders", Icon: icons.Paperclip()},
				{ID: "goal", Label: "Goal", Icon: icons.Target(), Description: "Set a goal for faster results", InlineDescription: true},
				{ID: "plan", Label: "Plan mode", Icon: icons.ListChecks(), Description: "Manage complex tasks", InlineDescription: true},
			},
		},
		{
			ID:    "create",
			Label: "Creation tools",
			Items: []menu.Entry{
				{ID: "document", Label: "Document", Icon: icons.FileText(), Description: "Create and edit documents", InlineDescription: true},
				{ID: "spreadsheet", Label: "Spreadsheet", Icon: icons.Table2(), Description: "Generate a spreadsheet", InlineDescription: true},
				{ID: "slides", Label: "Presentation", Icon: icons.Presentation(), Description: "Create presentation assets", InlineDescription: true},
				{ID: "code", Label: "Code block", Icon: icons.CodeXml(), Description: "Write and edit existing code", InlineDescription: true},
			},
		},
	}
	menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:     prop.Str("Add"),
		Width:     360,
		MaxHeight: 420,
		OnAction:  onAction,
	})
}

// Menu12 demonstrates a view and filter control menu with inline switches,
// visibility toggles, searchable cascading filters, and a group reset action.
//
//mila:example Menu-12
func Menu12(model *Model, prefs *ViewPrefs, resetPrefs func(), onAction func(string)) {
	// Initialize model.Open and each *ui.Signal field in prefs on the owning model.
	sortCreated := ui.NewMemo(func() bool { return prefs.SortBy.Get() == "created" })
	sortUpdated := ui.NewMemo(func() bool { return prefs.SortBy.Get() == "updated" })
	sortSubmenu := []menu.MenuGroup{{
		ID: "sort-choices",
		Items: []menu.Entry{
			{ID: "sort-created", Label: "Created", Icon: icons.Clock(), Selected: sortCreated, KeepOpen: true},
			{ID: "sort-updated", Label: "Updated", Icon: icons.Clock(), Selected: sortUpdated, KeepOpen: true},
		},
	}}
	filterSubmenu := []menu.MenuGroup{{
		ID:    "filter-facets",
		Label: "Filter",
		Items: []menu.Entry{{
			ID:    "facet-type",
			Label: "Type",
			Icon:  icons.MessageSquare(),
			Children: []menu.MenuGroup{{
				ID:    "facet-type-opts",
				Label: "Type",
				Items: []menu.Entry{
					{ID: "type-agent", Label: "Agent", Checked: prefs.TypeAgent, Control: menu.ControlCheckbox},
					{ID: "type-cli", Label: "CLI", Checked: prefs.TypeCLI, Control: menu.ControlCheckbox},
				},
			}},
		}},
	}}
	visibilitySubmenu := []menu.MenuGroup{{
		ID:    "vis-props",
		Label: "Properties",
		Items: []menu.Entry{
			{ID: "vis-updated", Label: "Updated", Icon: icons.Clock(), Checked: prefs.ShowUpdated, Control: menu.ControlVisibility},
			{ID: "vis-status", Label: "Status", Icon: icons.CircleDot(), Checked: prefs.ShowStatus, Control: menu.ControlVisibility},
		},
	}}
	groups := func() []menu.MenuGroup {
		return []menu.MenuGroup{
			{
				ID:          "properties",
				Label:       "Properties",
				ActionLabel: "Reset",
				OnAction:    resetPrefs,
				Items: []menu.Entry{
					{ID: "sort", Label: "Sort", Icon: icons.ArrowUpDown(), Value: prefs.SortBy.Get(), Active: true, Children: sortSubmenu},
					{ID: "filter", Label: "Filter", Icon: icons.ListFilter(), SearchPlaceholder: "Search filters...", Children: filterSubmenu},
					{ID: "visibility", Label: "Display properties", Icon: icons.Eye(), Children: visibilitySubmenu},
					{ID: "compact", Label: "Compact view", Icon: icons.Minimize2(), Checked: prefs.Compact, Control: menu.ControlSwitch},
					{ID: "hide-hib", Label: "Hide hibernated", Icon: icons.Moon(), Checked: prefs.HideHibernated, Control: menu.ControlSwitch},
				},
			},
			{
				ID:    "actions",
				Label: "Actions",
				Items: []menu.Entry{
					{ID: "new-folder", Label: "New folder", Icon: icons.FolderPlus()},
				},
			},
		}
	}
	menu.DropdownMenu(model.Open, groups, menu.Options{
		Label:     prop.Str("View options"),
		Width:     264,
		MaxHeight: 480,
		OnAction: func(id string) {
			switch id {
			case "sort-created":
				prefs.SortBy.Set("created")
			case "sort-updated":
				prefs.SortBy.Set("updated")
			}
			onAction(id)
		},
	})
}
