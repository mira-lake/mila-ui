package gallery

import mila "github.com/mira-lake/mila-ui"

// ConfigureHost binds asynchronous examples to the original window exactly once.
// A nil factory never searches for, downloads, or starts a terminal runtime.
func (s *State) ConfigureHost(factory TerminalFactory, update func(func())) {
	if s.closed || s.update != nil {
		return
	}
	s.update = update
	s.ConfigureTerminals(factory, s.publish)
	if !s.ComponentsOnly {
		s.Workbench = NewWorkbenchScenesDemo(factory, s.publish)
		s.Workbench.SetAppearance(s.Appearance)
	}
	if s.FullSettings != nil {
		s.FullSettings.Update = s.publish
	}
	for _, h := range s.preferenceHosts() {
		h.Update = s.publish
	}
	for _, h := range s.programHosts() {
		h.Update = s.publish
	}
	s.SettingsShortcuts.Update = s.publish
	s.Usage.Publish = s.publish
	s.ManagedAgents.Update = s.publish
	s.ManagedResources.Update = s.publish
}

// publish checks closure on the owning UI thread after the queued boundary.
func (s *State) publish(fn func()) {
	if s.update != nil {
		s.update(func() {
			if !s.closed {
				fn()
			}
		})
	}
}

// Close permanently disposes this gallery's constructed consumers. Hiding a
// page never calls Close. The window owns this one explicit teardown path.
func (s *State) Close() {
	if s.closed {
		return
	}
	s.closed = true
	s.Switches.close()
	s.TreeTables.close()
	if s.FullSettings != nil {
		s.FullSettings.Close()
	}
	if s.Workbench != nil {
		s.Workbench.Close()
	}
	s.CommandOutput.Close()
	s.Terminal.Close()
	for _, h := range s.preferenceHosts() {
		h.close()
	}
	for _, h := range s.programHosts() {
		h.close()
	}
	s.SettingsAppearance.Preview.Close()
	s.SettingsShortcuts.Model.Ref.Window = ""
	s.SettingsShortcuts.Pending = nil
	s.SettingsShortcuts.Update = nil
	s.SettingsWorkspace.Model.Close()
	s.SettingsStorage.Model.Close()
	s.SettingsAccess.Model.Close()
	s.SettingsAbout.Model.Close()
	s.SettingsAbout.Runtime.Close()
	s.SettingsPrograms.Model.Preview.Close()
	for _, r := range s.SettingsPrograms.Model.Rows {
		r.Operation.Close()
	}
	for _, r := range s.SettingsPrograms.Model.Assets {
		r.Operation.Close()
	}
	for _, r := range s.SettingsAccounts.Model.Rows {
		r.Operation.Close()
	}
	s.SettingsNativeConfig.Model.Operation.Close()
	s.SettingsNativeConfig.Model.MemoryOperation.Close()
	for _, data := range []map[mila.NativeResourceKind][]*mila.NativeResourceRow{s.SettingsNativeResources.Installed, s.SettingsNativeResources.Catalog} {
		for _, rows := range data {
			for _, r := range rows {
				r.Operation.Close()
			}
		}
	}
	for _, r := range s.SettingsPluginsSync.All {
		r.Operation.Close()
	}
	for _, r := range s.ManagedAgents.Models {
		r.Operation.Close()
	}
	s.ManagedAgents.Pending = nil
	s.ManagedAgents.Update = nil
	for _, r := range s.ManagedResources.Editors {
		r.Operation.Close()
	}
	s.ManagedResources.Extract.Operation.Close()
	s.ManagedResources.Pending = nil
	s.ManagedResources.Extraction = nil
	s.ManagedResources.Update = nil
	s.Usage.Close()
	s.Goals.State.Dispose()
	for _, r := range s.Sidechat.States {
		r.Dispose()
	}
	for _, r := range s.ContextReader.Objects {
		r.Close()
	}
	for _, r := range s.Proposal.Objects {
		r.Dispose()
	}
	for _, r := range s.ContextCapacity.Objects {
		r.Close()
	}
	for _, r := range s.GitPanel.States {
		r.Close()
	}
	s.GitDiff.State.Close()
	s.GitHistory.State.Close()
	for i := range s.Files.Workspaces {
		w := &s.Files.Workspaces[i]
		w.SuspendReads()
		for _, r := range w.Items {
			r.Close()
		}
	}
	for i := range s.Files.Trees {
		s.Files.Trees[i].CancelReads()
	}
	s.TaskPanel.Panel.Close()
	s.Runtime.State.Close()
	s.Notifications.State.Close()
	s.OperationFeedback.State.Close()
	if s.MessageHistory != nil {
		s.MessageHistory.State.CloseRequests()
		for _, r := range s.MessageHistory.Flow.Flows {
			r.Close()
		}
	}
	if s.MessageFlow != nil {
		for _, r := range s.MessageFlow.Flows {
			r.Close()
		}
	}
	s.RequestReader.Reader.Close()
	for _, r := range s.Activity.Cards {
		r.Close()
	}
	for _, r := range s.Compression.Cards {
		r.Close()
	}
	for _, r := range s.Approvals.Models {
		r.Card.Close()
		r.Details.Close()
	}
	for _, rows := range s.Elicitation.Models {
		for _, r := range rows {
			r.Close()
		}
	}
	s.RoundError.Card.Close()
	s.RoundError.Unknown.Close()
	s.Media.Preview.Close()
	// Release remaining local-only editor buffers, drafts and callback histories.
	s.Browser.Images = nil
	s.Browser.History = nil
	s.Browser.navNodes = nil
	s.Reading = nil
	s.Tasks.Reading = nil
	s.Tasks.Details = nil
	s.Tasks.Questions = nil
	s.TaskPanel.Tasks.Reading = nil
	s.TaskPanel.Tasks.Details = nil
	s.TaskPanel.Tasks.Questions = nil
	s.Navigation = navigationState{}
	s.Media.closed = true
	s.Media.Items = nil
	// Keep the original dispatcher immutable: a terminal worker can still enqueue
	// its final callback, which the closed UI-thread guard rejects.
}

// Each standalone host is listed once for dispatch, activity and disposal.
func (s *State) preferenceHosts() []*settingsGeneralHost {
	return []*settingsGeneralHost{&s.SettingsGeneral.Host, &s.SettingsAppearance.Host, &s.SettingsChat.Host, &s.SettingsNotifications.Host, &s.SettingsSessionsFilesGit.Host, &s.SettingsWorkspace.Host, &s.SettingsStorage.Host, &s.SettingsAccess.Host, &s.SettingsAbout.Host}
}
func (s *State) programHosts() []*ProgramNativeHost {
	return []*ProgramNativeHost{&s.SettingsPrograms.Host, &s.SettingsAccounts.Host, &s.SettingsNativeConfig.Host, &s.SettingsNativeResources.Host, &s.SettingsPluginsSync.Host}
}
func (s *State) componentActivity(active bool) {
	for _, h := range s.preferenceHosts() {
		h.Inactive = !active
	}
	for _, h := range s.programHosts() {
		h.Inactive = !active
	}
}
