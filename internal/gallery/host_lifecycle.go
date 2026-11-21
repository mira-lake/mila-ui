package gallery

// ConfigureHost binds asynchronous UI callbacks to the owning window once.
func (s *State) ConfigureHost(update func(func())) {
	if s.closed || s.update != nil {
		return
	}
	s.update = update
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

func (s *State) closeImageViewers() {
	s.ImageViewers.close()
	s.MessageImages.close()
}

// Close permanently disposes this gallery's constructed consumers.
func (s *State) Close() {
	if s.closed {
		return
	}
	s.closed = true
	s.closeImageViewers()
	s.Dropzones.close()
	s.Composers.close()
	s.ModelSelectors.close()
	s.QuotaPools.close()
	s.Recorders.stopMicrophones()
	s.Switches.close()
	s.toolCallModule = nil
	s.ContextWindows.Module = nil
	clear(s.Selects.Modules[:])
	clear(s.Sliders.Modules[:])
	clear(s.Tabs.Modules[:])
	clear(s.Menus.Modules[:])
	clear(s.Layouts.ModuleSplits[:])
	s.Browser.ModuleDocuments = nil
	s.TreeTables.close()
	s.Timers = timerFamily{}
	s.CodeEditors.close()
	s.SearchResults.close()
	s.Browser.Images = nil
	s.Browser.History = nil
	s.Browser.navNodes = nil
	s.Browser.VisitedCatalogCards = nil
	s.Browser.InteractedCatalogCards = nil
	s.Browser.CatalogCardHandles = nil
	s.Browser.CatalogRowHeights = nil
	s.Browser.CatalogMountedRows = nil
	s.Browser.catalogPlan = catalogLayoutPlan{}
	s.Browser.CatalogTitleOverflow = nil
	s.Browser.CatalogFilterGroups = nil
	s.Browser.CatalogFilterReady = false
	s.Browser.CatalogFilterEntries = nil
	s.Browser.CatalogFilterSubsections = nil
}
