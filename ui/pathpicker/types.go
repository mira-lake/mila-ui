package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Mode selects whether the picker targets a directory or a single file.
// The zero value is ModeDirectory.
type Mode uint8

const (
	// ModeDirectory selects a single directory.
	ModeDirectory Mode = iota
	// ModeFile selects a single file, optionally filtered by AllowedExtensions.
	ModeFile
)

// CreatePolicy controls how new directories may be created within the picker.
// The zero value is CreateExplicit.
type CreatePolicy uint8

const (
	// CreateExplicit exposes an explicit inline "New Folder" button while
	// refusing to auto-create typed nonexistent paths on confirm.
	CreateExplicit CreatePolicy = iota
	// CreateForbidden hides folder creation controls and disables confirmation
	// when the typed path does not exist.
	CreateForbidden
	// CreateAuto exposes inline folder creation and also allows confirming a
	// typed nonexistent directory path with an explicit "Create & Select" action.
	CreateAuto
)

func (p CreatePolicy) toCore() pathcore.CreatePolicy {
	switch p {
	case CreateForbidden:
		return pathcore.CreateForbidden
	case CreateAuto:
		return pathcore.CreateAuto
	default:
		return pathcore.CreateExplicit
	}
}

// PathStyle selects POSIX or Windows path syntax rules. The zero value
// (PathStyleAuto) infers the style from the active path and host hints.
type PathStyle uint8

const (
	// PathStyleAuto detects POSIX or Windows syntax from supplied paths.
	PathStyleAuto PathStyle = iota
	// PathStylePOSIX enforces '/' separators and POSIX roots ('/' and '~').
	PathStylePOSIX
	// PathStyleWindows enforces '\' separators and Windows drive/UNC roots.
	PathStyleWindows
)

func (s PathStyle) toCore() pathcore.Style {
	switch s {
	case PathStylePOSIX:
		return pathcore.StylePOSIX
	case PathStyleWindows:
		return pathcore.StyleWindows
	default:
		return pathcore.StyleAuto
	}
}

// LoadStatus reports the host's asynchronous loading outcome for a directory.
type LoadStatus uint8

const (
	// LoadIdle indicates no directory load has been started yet.
	LoadIdle LoadStatus = iota
	// LoadLoading indicates an asynchronous directory read is in flight.
	LoadLoading
	// LoadReady indicates directory entries are available.
	LoadReady
	// LoadPermissionDenied indicates the host cannot read the directory due to permissions.
	LoadPermissionDenied
	// LoadNotFound indicates the requested directory path does not exist.
	LoadNotFound
	// LoadError indicates an unexpected host or transport failure while loading.
	LoadError
)

func (s LoadStatus) toCore() pathcore.LoadStatus {
	switch s {
	case LoadLoading:
		return pathcore.LoadLoading
	case LoadReady:
		return pathcore.LoadReady
	case LoadPermissionDenied:
		return pathcore.LoadPermissionDenied
	case LoadNotFound:
		return pathcore.LoadNotFound
	case LoadError:
		return pathcore.LoadError
	default:
		return pathcore.LoadIdle
	}
}

// Entry describes one child directory or file supplied by the host.
type Entry struct {
	// Name is the entry's base name (for example "mila-ui" or "go.mod").
	Name string
	// Path is the full normalized path; when empty, it is joined from the parent directory and Name.
	Path string
	// IsDir marks a directory entry.
	IsDir bool
	// Hidden marks an entry as hidden; names starting with '.' are also treated as hidden.
	Hidden bool
	// GitRepo marks a directory as a Git repository root.
	GitRepo bool
	// GitBranch optionally names the repository's current branch.
	GitBranch string
	// Favorite marks a starred path (also merged with Options.Favorites).
	Favorite bool
	// Size holds the file size in bytes shown in ModeFile when positive or when SizeKnown is true.
	Size int64
	// SizeKnown allows displaying "0 B" for empty files in ModeFile.
	SizeKnown bool
	// Disabled marks an entry unavailable for selection.
	Disabled bool
}

// Place describes a quick-access shortcut, favorite, or recent location shown
// in the navigation rail and empty-query suggestions.
type Place struct {
	// Label is the display name; when empty, the path's base name is used.
	Label string
	// Path is the destination directory path.
	Path string
	// Icon optionally overrides the section's default glyph.
	Icon *ui.SVG
	// GitBranch optionally annotates a repository place with its branch name.
	GitBranch string
}

// LoadRequest carries one host directory read triggered by navigation or refresh.
// Echo RequestID back in [DirectoryResult] so stale out-of-order responses are
// ignored automatically.
type LoadRequest struct {
	// Done closes on completion, replacement, unmount or Close. Hosts may stop pending reads when it closes.
	Done          <-chan struct{}
	RequestID     uint64
	Path          string
	IncludeHidden bool
	Refresh       bool
}

// DirectoryResult delivers the asynchronous outcome of a [LoadRequest] to
// [State.ApplyDirectoryResult].
type DirectoryResult struct {
	RequestID    uint64
	Path         string
	Status       LoadStatus
	Entries      []Entry
	ErrorMessage string
}

// CreateRequest carries an explicit host folder creation triggered from the
// inline creation row. Echo RequestID back in [CreateResult].
type CreateRequest struct {
	RequestID  uint64
	ParentPath string
	Name       string
	FullPath   string
}

// CreateResult delivers the asynchronous outcome of a [CreateRequest] to
// [State.ApplyCreateResult].
type CreateResult struct {
	RequestID    uint64
	ParentPath   string
	CreatedPath  string
	Entry        *Entry
	ErrorMessage string
}

// ConfirmEvent reports an explicit user confirmation from Enter, file
// double-click, or the primary confirmation button.
type ConfirmEvent struct {
	// Path is the normalized selected path.
	Path string
	// Name is the leaf segment of Path.
	Name string
	// IsDir reports whether the target is a directory.
	IsDir bool
	// WillCreate is true under CreateAuto when Path does not yet exist and the
	// host should create it before adopting it.
	WillCreate bool
}

// Options configures directory browsing, filtering, creation policy, places,
// and host callbacks shared by [Browser], [PathPickerDialog], and [PathInput].
// Zero values resolve to ModeDirectory, CreateExplicit, and PathStyleAuto.
// Each non-nil Func field supplies the current value in place of its static
// counterpart. Use signal reads in these functions to follow live changes.
type Options struct {
	host *binding
	// StateFunc selects the live state, including nil, ahead of the constructor argument.
	StateFunc                func() *State
	Mode                     Mode
	ShowFilesInDirectoryMode bool
	AllowedExtensions        []string
	CreatePolicy             CreatePolicy
	PathStyle                PathStyle

	Title           string
	ContextSubtitle string
	Placeholder     string
	ConfirmLabel    string

	HomePath  string
	Shortcuts []Place
	Favorites []Place
	Recent    []Place

	OnLoadDirectory   func(LoadRequest)
	OnCreateDirectory func(CreateRequest)
	OnToggleFavorite  func(path string, favorite bool)
	OnConfirm         func(ConfirmEvent)
	OnCancel          func()

	Width        float32
	Height       float32
	HideFooter   bool
	Disabled     bool
	ReduceMotion bool
	// IconTint scales the semantic color concentration of directory and file
	// entry icons from 0% neutral monochrome to 100% vivid semantic tint.
	// The zero value uses theme.DefaultTintPercent (40%). Disabled and
	// non-selectable context rows remain monochrome.
	IconTint theme.Tint

	// Reactive overrides take precedence over their static counterparts.
	ModeFunc                     func() Mode
	ShowFilesInDirectoryModeFunc func() bool
	AllowedExtensionsFunc        func() []string
	CreatePolicyFunc             func() CreatePolicy
	PathStyleFunc                func() PathStyle
	TitleFunc                    func() string
	ContextSubtitleFunc          func() string
	PlaceholderFunc              func() string
	ConfirmLabelFunc             func() string
	HomePathFunc                 func() string
	ShortcutsFunc                func() []Place
	FavoritesFunc                func() []Place
	RecentFunc                   func() []Place
	WidthFunc                    func() float32
	HeightFunc                   func() float32
	HideFooterFunc               func() bool
	DisabledFunc                 func() bool
	ReduceMotionFunc             func() bool
	IconTintFunc                 func() theme.Tint
}

// DialogOptions configures [PathPickerDialog]. Width defaults to 720 DIP and
// MaxHeight defaults to 520 DIP, both clamped to the viewport.
type DialogOptions struct {
	Options
	MaxHeight float32

	// Reactive overrides take precedence over their static counterparts.
	OpenFunc      func() *ui.Signal[bool]
	MaxHeightFunc func() float32
}

// InputOptions configures the inline [PathInput] form field and its anchored
// completion popover and browse dialog.
type InputOptions struct {
	Options
	Label            string
	DialogTitle      string
	Compact          bool
	ReadOnly         bool
	Invalid          bool
	HideBrowseButton bool
	MaxSuggestions   int
	OnChange         func(path string)

	// Reactive overrides take precedence over their static counterparts.
	ValueFunc            func() *ui.Signal[string]
	LabelFunc            func() string
	DialogTitleFunc      func() string
	CompactFunc          func() bool
	ReadOnlyFunc         func() bool
	InvalidFunc          func() bool
	HideBrowseButtonFunc func() bool
	MaxSuggestionsFunc   func() int
}

func (o Options) resolve() Options {
	o.Mode = readers.Resolve(o.Mode, o.ModeFunc)
	o.ShowFilesInDirectoryMode = readers.Resolve(o.ShowFilesInDirectoryMode, o.ShowFilesInDirectoryModeFunc)
	o.AllowedExtensions = readers.Resolve(o.AllowedExtensions, o.AllowedExtensionsFunc)
	o.CreatePolicy = readers.Resolve(o.CreatePolicy, o.CreatePolicyFunc)
	o.PathStyle = readers.Resolve(o.PathStyle, o.PathStyleFunc)
	o.Title = readers.Resolve(o.Title, o.TitleFunc)
	o.ContextSubtitle = readers.Resolve(o.ContextSubtitle, o.ContextSubtitleFunc)
	o.Placeholder = readers.Resolve(o.Placeholder, o.PlaceholderFunc)
	o.ConfirmLabel = readers.Resolve(o.ConfirmLabel, o.ConfirmLabelFunc)
	o.HomePath = readers.Resolve(o.HomePath, o.HomePathFunc)
	o.Shortcuts = readers.Resolve(o.Shortcuts, o.ShortcutsFunc)
	o.Favorites = readers.Resolve(o.Favorites, o.FavoritesFunc)
	o.Recent = readers.Resolve(o.Recent, o.RecentFunc)
	o.Width = readers.Resolve(o.Width, o.WidthFunc)
	o.Height = readers.Resolve(o.Height, o.HeightFunc)
	o.HideFooter = readers.Resolve(o.HideFooter, o.HideFooterFunc)
	o.Disabled = readers.Resolve(o.Disabled, o.DisabledFunc)
	o.ReduceMotion = readers.Resolve(o.ReduceMotion, o.ReduceMotionFunc)
	o.IconTint = readers.Resolve(o.IconTint, o.IconTintFunc)
	return o
}

func (o InputOptions) resolve() InputOptions {
	o.Options = o.Options.resolve()
	o.Label = readers.Resolve(o.Label, o.LabelFunc)
	o.DialogTitle = readers.Resolve(o.DialogTitle, o.DialogTitleFunc)
	o.Compact = readers.Resolve(o.Compact, o.CompactFunc)
	o.ReadOnly = readers.Resolve(o.ReadOnly, o.ReadOnlyFunc)
	o.Invalid = readers.Resolve(o.Invalid, o.InvalidFunc)
	o.HideBrowseButton = readers.Resolve(o.HideBrowseButton, o.HideBrowseButtonFunc)
	o.MaxSuggestions = readers.Resolve(o.MaxSuggestions, o.MaxSuggestionsFunc)
	return o
}
