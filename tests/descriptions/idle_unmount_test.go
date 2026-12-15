package descriptions_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDescriptionsZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	pathVal := ui.NewSignal("/workspace/services/gateway/config/routes.yaml")
	items := ui.NewSignalFunc([]descriptions.DescriptionItem{
		{ID: "service", Label: prop.Str("Service"), Value: prop.Str("Gateway")},
		{ID: "region", Label: prop.Str("Region"), Value: prop.Str("us-west"), Detail: prop.Str("Primary cluster")},
		{ID: "config", Label: prop.Str("Config"), Content: func() {
			descriptions.PathValue(pathVal, descriptions.PathValueOptions{Mono: true})
		}, FullWidth: true},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				descriptions.Descriptions(items, descriptions.Options{
					Label:    prop.Str("Service details"),
					Bordered: true,
				}).Key("descriptions-idle")
			})
		})
	}, testkit.WithSize(560, 320))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Update description items and path value reactively, then verify zero idle repaints.
	pathVal.Set("/workspace/services/worker/config/runtime.yaml")
	items.Set([]descriptions.DescriptionItem{
		{ID: "service", Label: prop.Str("Service"), Value: prop.Str("Worker")},
		{ID: "region", Label: prop.Str("Region"), Value: prop.Str("eu-central"), Detail: prop.Str("Failover cluster")},
		{ID: "config", Label: prop.Str("Config"), Content: func() {
			descriptions.PathValue(pathVal, descriptions.PathValueOptions{Mono: true})
		}, FullWidth: true},
	})
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
