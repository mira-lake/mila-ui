package machineview

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func cloneMachines(src []Machine) []Machine {
	if len(src) == 0 {
		return nil
	}
	out := make([]Machine, len(src))
	for i, m := range src {
		m.SummarySegments = slices.Clone(m.SummarySegments)
		if len(m.Services) > 0 {
			svcs := make([]Service, len(m.Services))
			for j, svc := range m.Services {
				svc.Segments = slices.Clone(svc.Segments)
				svcs[j] = svc
			}
			m.Services = svcs
		}
		out[i] = m
	}
	return out
}

func machineSource(static []Machine, fn func() []Machine) func() []Machine {
	if fn == nil {
		return readers.Fixed(cloneMachines(static))
	}
	data := ui.NewMemoFunc(func() *[]Machine {
		ms := cloneMachines(fn())
		return &ms
	}, nil)
	return func() []Machine { return *data.Get() }
}
