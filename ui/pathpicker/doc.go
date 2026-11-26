// Package pathpicker provides filesystem-agnostic directory and file path
// selection controls driven by asynchronous host directory loaders.
//
// The package ships two coordinated forms backed by a shared path kernel:
//   - [PathPickerDialog] and [Browser]: full directory and file navigation with
//     an editable path omnibar, interactive breadcrumbs, places rail (Quick
//     Access, Favorites, Recent), live fuzzy filtering, dotfiles control,
//     inline folder creation, and three configurable creation policies.
//   - [PathInput]: a single-line form input with an anchored path completion
//     popover and a joined browse button that launches [PathPickerDialog].
//
// Hosts retain one zero-ready [State] per picker instance, supply directory
// entries asynchronously through [Options.OnLoadDirectory] and
// [State.ApplyDirectoryResult], and own all filesystem I/O, directory
// creation, favorites persistence, and confirmation effects. Call [State.Close]
// when permanently retiring a picker instance.
package pathpicker
