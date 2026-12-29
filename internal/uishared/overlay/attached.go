package overlay

import "github.com/egoist/mygo/ui"

// AttachedPanels lists independent layers opened by an interactive card.
type AttachedPanels map[ui.Element]struct{}

type cardContent struct {
	context  *ui.Context
	register func(ui.Element)
}

var currentCard *cardContent

// WithCardPanels scopes registration to synchronous content construction.
// A child captures its owner here even if it opens its own layer much later.
func WithCardPanels(register func(ui.Element), content func()) {
	prev := currentCard
	currentCard = &cardContent{context: ui.Current(), register: register}
	defer func() { currentCard = prev }()
	content()
}

// Register pairs each panel with its own reactive lifetime.
func (p *AttachedPanels) Register(panel ui.Element) {
	if *p == nil {
		*p = make(AttachedPanels)
	}
	(*p)[panel] = struct{}{}
	ui.OnCleanup(func() { delete(*p, panel) })
}

// CardPanelRegistration returns nil outside a card's content.
func CardPanelRegistration() func(ui.Element) {
	if currentCard != nil && currentCard.context == ui.Current() {
		return currentCard.register
	}
	return nil
}

func (p AttachedPanels) FocusWithin() bool {
	for panel := range p {
		if ui.Untrack(panel.FocusWithin) {
			return true
		}
	}
	return false
}
