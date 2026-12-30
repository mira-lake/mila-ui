package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	// Inline distinguishes PathInput completion from its attached browser.
	Inline bool
	// Done closes on completion, replacement, unmount or Close. Hosts may stop pending reads when it closes.
	Done <-chan struct{}
	// RequestID uniquely identifies this directory load attempt for stale-response rejection.
	RequestID uint64
	// Path is the target directory path to read.
	Path string
	// IncludeHidden reports whether hidden entries should be included in the result.
	IncludeHidden bool
	// Refresh reports that the user explicitly requested bypassing cached entries.
	Refresh bool
}

// DirectoryResult delivers the asynchronous outcome of a [LoadRequest] to
// [State.ApplyDirectoryResult].
type DirectoryResult struct {
	// RequestID echoes the originating LoadRequest.RequestID.
	RequestID uint64
	// Path is the resolved directory path for Entries.
	Path string
	// Status reports the asynchronous loading outcome for Path.
	Status LoadStatus
	// Entries lists child directories and files loaded for Path.
	Entries []Entry
	// ErrorMessage supplies an optional host error string when Status is LoadError.
	ErrorMessage string
}

// CreateRequest carries an explicit host folder creation triggered from the
// inline creation row. Echo RequestID back in [CreateResult].
type CreateRequest struct {
	// Inline identifies a creation started from PathInput completion.
	Inline bool
	// RequestID uniquely identifies this creation attempt for stale-response rejection.
	RequestID uint64
	// ParentPath is the existing parent directory receiving the new folder.
	ParentPath string
	// Name is the requested leaf folder name.
	Name string
	// FullPath is the joined target path of the folder to create.
	FullPath string
}

// CreateResult delivers the asynchronous outcome of a [CreateRequest] to
// [State.ApplyCreateResult].
type CreateResult struct {
	// RequestID echoes the originating CreateRequest.RequestID.
	RequestID uint64
	// ParentPath is the parent directory where creation was attempted.
	ParentPath string
	// CreatedPath is the resulting created directory path on success.
	CreatedPath string
	// Entry optionally supplies the created directory's Entry metadata on success.
	Entry *Entry
	// ErrorMessage reports why creation failed; empty indicates success.
	ErrorMessage string
}

// ConfirmEvent reports confirmation by Enter, the primary confirmation
// button, a file double-click in the browser, or a single click on a
// [PathInput] completion that matches the selection mode.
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
// Chain native Element.Disabled on the returned element or an ancestor to
// disable the picker, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
type Options struct {
	// Mode selects directory picking (ModeDirectory) or single-file picking (ModeFile).
	Mode Mode
	// ShowFilesInDirectoryMode displays non-selectable file rows for context in ModeDirectory.
	ShowFilesInDirectoryMode bool
	// AllowedExtensions restricts selectable files in ModeFile to the listed extensions.
	AllowedExtensions []string
	// CreatePolicy controls inline folder creation and confirming nonexistent paths.
	CreatePolicy CreatePolicy
	// PathStyle selects automatic, POSIX, or Windows path syntax handling.
	PathStyle PathStyle

	// Title sets the primary browser or dialog heading.
	Title prop.Text
	// ContextSubtitle optionally displays secondary context beneath Title.
	ContextSubtitle prop.Text
	// Placeholder sets the path input placeholder text.
	Placeholder prop.Text
	// ConfirmLabel overrides the primary confirmation button label.
	ConfirmLabel prop.Text

	// HomePath sets the default directory, Home shortcut and breadcrumb prefix.
	// Paths beginning with ~ are passed to the host without expansion.
	HomePath prop.Text
	// Shortcuts returns host-supplied quick-access locations shown in the navigation rail.
	Shortcuts func() []Place
	// Favorites returns starred locations shown in the navigation rail and empty-query suggestions.
	Favorites func() []Place
	// Recent returns recently used locations shown in the navigation rail and suggestions.
	Recent func() []Place

	// OnLoadDirectory dispatches an asynchronous directory read for the given LoadRequest.
	OnLoadDirectory func(LoadRequest)
	// OnCreateDirectory dispatches an asynchronous folder creation for the given CreateRequest.
	OnCreateDirectory func(CreateRequest)
	// OnToggleFavorite reports user intent to star or unstar path.
	OnToggleFavorite func(path string, favorite bool)
	// OnConfirm reports an explicit user path confirmation.
	OnConfirm func(ConfirmEvent)
	// OnCancel runs when the user cancels browsing or closes the dialog.
	OnCancel func()

	// Width sets the preferred picker width in DIPs when positive.
	Width float32
	// Height sets the preferred height of a standalone [Browser] in DIPs.
	// For [PathPickerDialog], use [DialogOptions.MaxHeight].
	Height float32
	// HideFooter omits the footer of a standalone [Browser]. Dialogs always
	// keep their status and confirmation controls.
	HideFooter bool
	// IconTint scales the semantic color concentration of directory and file
	// entry icons from 0% neutral monochrome to 100% vivid semantic tint.
	// The zero value uses theme.DefaultTintPercent (40%). Disabled and
	// non-selectable context rows remain monochrome.
	IconTint theme.Tint
}

// DialogOptions configures [PathPickerDialog]. Width defaults to 720 DIP and
// MaxHeight defaults to 520 DIP, both clamped to the viewport.
type DialogOptions struct {
	Options
	// MaxHeight caps the dialog height in DIPs (defaults to 520, clamped to viewport).
	MaxHeight float32
}

// InputOptions configures the inline [PathInput] form field and its anchored
// completion popover and browse dialog.
type InputOptions struct {
	Options
	// Label sets the accessible name for the path input control.
	Label prop.Text
	// DialogTitle overrides the title of the browse dialog opened from the input.
	DialogTitle prop.Text
	// Compact uses compact input height and density.
	Compact bool
	// ReadOnly prevents editing while keeping the current value readable and focusable.
	ReadOnly prop.Bool
	// Invalid styles the input frame with error emphasis.
	Invalid prop.Bool
	// HideBrowseButton omits the trailing button that opens the browse dialog.
	HideBrowseButton bool
	// MaxSuggestions caps the number of rows displayed in the completion popover (defaults to 7).
	MaxSuggestions int
	// OnChange reports edits and committed path updates from the inline input.
	OnChange func(path string)
}

func readPlaces(fn func() []Place) []Place {
	if fn == nil {
		return nil
	}
	return fn()
}
