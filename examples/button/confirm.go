package buttonexamples

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slideconfirm"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

// SlideModel holds host-owned confirmation state for Button19.
type SlideModel struct {
	Confirmed *ui.Signal[bool]
	Running   *ui.Signal[bool]
	Deployed  *ui.Signal[bool]
	Sealed    *ui.Signal[bool]
}

// Button10 demonstrates a neutral hold-to-archive button.
//
//mila:example HoldButton-01
func Button10(confirmed *ui.Signal[bool], requestArchive func()) {
	// Keep confirmed with the original object and window; reset it after an undo or failure.
	holdbutton.Button(confirmed, "Hold to archive", holdbutton.Options{
		Style:          button.Style{Variant: button.Neutral},
		Icon:           icons.Archive,
		ConfirmedLabel: prop.Str("Archive confirmed"),
		OnConfirm:      requestArchive, // Send an intent; the host owns the actual result.
	})
}

// Button11 demonstrates a destructive hold-to-delete button.
//
//mila:example HoldButton-02
func Button11(confirmed *ui.Signal[bool], requestDelete func()) {
	// Keep confirmed with the original object and window; reset it after an undo or failure.
	holdbutton.Button(confirmed, "Hold to delete", holdbutton.Options{
		Style:          button.Style{Variant: button.Danger},
		Icon:           icons.Trash2,
		ConfirmedLabel: prop.Str("Deletion confirmed"),
		OnConfirm:      requestDelete, // Send an intent; the host owns the actual result.
	})
}

// Button12 demonstrates a hold button with a custom confirmation duration.
//
//mila:example HoldButton-03
func Button12(confirmed *ui.Signal[bool], requestRevoke func()) {
	// Keep confirmed with the original object and window; reset it after an undo or failure.
	holdbutton.Button(confirmed, "Hold to revoke access", holdbutton.Options{
		Style:          button.Style{Variant: button.Primary},
		Icon:           icons.ShieldOff,
		Duration:       1000 * time.Millisecond,
		ConfirmedLabel: prop.Str("Revocation confirmed"),
		OnConfirm:      requestRevoke, // Send an intent; the host owns the actual result.
	})
}

// Button13 demonstrates a compact icon-only copy button.
//
//mila:example Button-10
func Button13() {
	button.CopyButton("Copy reply", "Make the idea clear, then build it one step at a time.", button.CopyButtonOptions{
		Style: button.Style{Size: button.Small, Variant: button.Quiet, IconOnly: true},
	})
}

// Button14 demonstrates a labeled copy button.
//
//mila:example Button-11
func Button14() {
	button.CopyButton("Copy reply", "Make the idea clear, then build it one step at a time.", button.CopyButtonOptions{
		Style: button.Style{Size: button.Small, Variant: button.Quiet},
	})
}

// Button15 demonstrates an expanding copy button paired with an expanding icon action.
//
//mila:example Button-12
func Button15(branchFromOriginalReply func()) {
	button.ActionGroup().Style(style.Gap(6)).Children(func() {
		button.CopyButton("Copy reply", "Make the idea clear, then build it one step at a time.", button.CopyButtonOptions{
			Style:       button.Style{Size: button.Small, Variant: button.Quiet},
			ExpandLabel: true,
		})
		button.ExpandingIconButton("Branch from here", icons.GitFork(), button.Style{
			Size:    button.Small,
			Variant: button.Quiet,
		}).OnClick(branchFromOriginalReply)
	})
}

// Button16 demonstrates an icon-only reversible undo button.
//
//mila:example UndoButton-01
func Button16(undo *undobutton.State, requestArchive func(uint64)) {
	// Retain undo (*undobutton.State) with the original item/window and call Reset on teardown.
	// Submit work only from OnCommit; on its UI-thread receipt call undo.Complete(ticket, err).
	undobutton.Button(undo, "Archive", undobutton.Options{
		Style:        button.Style{Variant: button.Quiet, IconOnly: true},
		Icon:         icons.Archive,
		Duration:     2500 * time.Millisecond,
		UndoLabel:    prop.Str("Undo archive"),
		BusyLabel:    prop.Str("Archiving"),
		SuccessLabel: prop.Str("Archived"),
		FailureLabel: prop.Str("Archive failed, retry"),
		OnCommit:     requestArchive,
	})
}

// Button17 demonstrates a labeled reversible undo button.
//
//mila:example UndoButton-02
func Button17(undo *undobutton.State, requestArchive func(uint64)) {
	// Retain undo (*undobutton.State) with the original item/window and call Reset on teardown.
	// Submit work only from OnCommit; on its UI-thread receipt call undo.Complete(ticket, err).
	undobutton.Button(undo, "Archive", undobutton.Options{
		Style:        button.Style{Variant: button.Neutral},
		Icon:         icons.Archive,
		Duration:     2500 * time.Millisecond,
		UndoLabel:    prop.Str("Undo archive"),
		BusyLabel:    prop.Str("Archiving"),
		SuccessLabel: prop.Str("Archived"),
		FailureLabel: prop.Str("Archive failed, retry"),
		OnCommit:     requestArchive,
	})
}

// Button19 demonstrates destructive, primary, and neutral slide-to-confirm controls.
//
//mila:example SlideConfirm-01
func Button19(model *SlideModel, requestDeleteWorktree, triggerDeploy, sealSnapshot func()) {
	// Destructive slide confirmation; keep model.Confirmed with the original object and reset on failure/retry.
	slideconfirm.Confirm(model.Confirmed, "Slide to delete worktree", slideconfirm.Options{
		Variant:        slideconfirm.Danger,
		Size:           theme.ControlMedium,
		ArmedLabel:     prop.Str("Release to delete"),
		ConfirmedLabel: prop.Str("Deletion confirmed"),
		BusyLabel:      prop.Str("Removing worktree…"),
		Busy:           model.Running.Get,     // host-owned in-flight job
		OnConfirm:      requestDeleteWorktree, // runs once on threshold release
	})

	// Primary and neutral variants
	slideconfirm.Confirm(model.Deployed, "Slide to deploy v2.4 to production", slideconfirm.Options{
		Variant:        slideconfirm.Primary,
		Icon:           icons.Rocket,
		ArmedIcon:      icons.Zap,
		ArmedLabel:     prop.Str("Release to start deployment"),
		ConfirmedLabel: prop.Str("Deployment confirmed"),
		OnConfirm:      triggerDeploy,
	})

	slideconfirm.Confirm(model.Sealed, "Slide to seal audit snapshot", slideconfirm.Options{
		Variant:        slideconfirm.Neutral,
		Icon:           icons.Lock,
		ArmedIcon:      icons.LockOpen,
		ArmedLabel:     prop.Str("Release to seal snapshot"),
		ConfirmedLabel: prop.Str("Snapshot sealed"),
		OnConfirm:      sealSnapshot,
	})
}
