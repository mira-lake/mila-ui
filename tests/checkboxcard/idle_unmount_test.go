package checkboxcard_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCheckboxCardZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	snapshots := ui.NewSignal(true)
	replication := ui.NewSignal(false)
	audit := ui.NewSignal(false)

	options := []checkboxcard.Option{
		{ID: "snapshots", Label: "Daily snapshots", Description: "Store incremental backups", Meta: "Included", Icon: icons.Sparkles(), Checked: snapshots},
		{ID: "replication", Label: "Replica nodes", Description: "Keep a standby copy ready", Meta: "Optional", Icon: icons.Terminal(), Checked: replication},
		{ID: "audit", Label: "Audit trail", Description: "Log administrative actions", Checked: audit, Disabled: true, DisabledReason: "Requires policy"},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				checkboxcard.CheckboxCards(options, checkboxcard.Options{
					Label:        prop.Str("Storage capabilities"),
					Layout:       checkboxcard.Grid,
					MinCardWidth: 200,
					OnChange: func(id string, checked bool) {
						switch id {
						case "snapshots":
							snapshots.Set(checked)
						case "replication":
							replication.Set(checked)
						}
					},
				}).Key("checkboxcard-idle")
			})
		})
	}, testkit.WithSize(560, 360))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Toggle a card and verify animated check/border state settles cleanly.
	h.MustClick("Replica nodes")
	testkit.Settle(t, h, 120)
	if !replication.Peek() {
		t.Fatal("CheckboxCard click did not toggle replication option")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
