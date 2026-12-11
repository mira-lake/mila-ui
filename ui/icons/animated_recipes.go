package icons

import (
	"slices"
	"sync"
	"time"
)

// Native keyframe recipes aligned to the static Lucide 1.66.0 path groups.

func keyRest(at float32, ease easeKind) animatedKey {
	return animatedKey{at: at, ease: ease, pose: restPose()}
}

func keyPose(at float32, ease easeKind, fn func(*layerPose)) animatedKey {
	p := restPose()
	fn(&p)
	return animatedKey{at: at, ease: ease, pose: p}
}

var animatedRegistry = []*Animated{
	// 1. book-open-text — Recap / reading open pages.
	{
		name:          "book-open-text",
		loopPeriod:    1350 * time.Millisecond,
		hoverDuration: 420 * time.Millisecond,
		layers: []animatedLayer{
			{
				paths: []string{
					"M12 5v16",
					"M20.001 19A2 2 0 0022 17V5a2 2 0 00-1.999-2L16 3.002A5 5 0 0012 5a5 5 0 00-4-2H4a2 2 0 00-2 2v12a2 2 0 001.999 2H8a5 5 0 014 2 5 5 0 014-2z",
				},
			},
			{
				paths: []string{"M6 9h2"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.18, easeInOut, func(p *layerPose) { p.trimEnd = .22; p.alpha = .45 }),
					keyRest(.42, easeInOut),
					keyRest(1, easeLinear),
				},
			},
			{
				paths: []string{"M6 13h2"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyRest(.12, easeLinear),
					keyPose(.32, easeInOut, func(p *layerPose) { p.trimEnd = .22; p.alpha = .45 }),
					keyRest(.56, easeInOut),
					keyRest(1, easeLinear),
				},
			},
			{
				paths: []string{"M16 9h2"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyRest(.26, easeLinear),
					keyPose(.46, easeInOut, func(p *layerPose) { p.trimEnd = .22; p.alpha = .45 }),
					keyRest(.70, easeInOut),
					keyRest(1, easeLinear),
				},
			},
			{
				paths: []string{"M16 13h2"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyRest(.40, easeLinear),
					keyPose(.62, easeInOut, func(p *layerPose) { p.trimEnd = .22; p.alpha = .45 }),
					keyRest(.88, easeInOut),
					keyRest(1, easeLinear),
				},
			},
		},
	},

	// 2. file-pen-line — Edit / write file.
	{
		name:          "file-pen-line",
		loopPeriod:    1200 * time.Millisecond,
		hoverDuration: 420 * time.Millisecond,
		layers: []animatedLayer{
			{
				paths: []string{
					"M20 19.645V20a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l2.516 2.516",
					"M14.487 7.858A1 1 0 0 1 14 7V2",
				},
			},
			{
				kind: layerPenLine,
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.45, easeInOut, func(p *layerPose) { p.param = 3.0 }),
					keyPose(.70, easeInOut, func(p *layerPose) { p.param = 3.0 }),
					keyRest(1, easeInOut),
				},
			},
			{
				paths:  []string{"M14.364 13.634a2 2 0 0 0-.506.854l-.837 2.87a.5.5 0 0 0 .62.62l2.87-.837a2 2 0 0 0 .854-.506l4.013-4.009a1 1 0 0 0-3.004-3.004z"},
				pivotX: 15,
				pivotY: 16,
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.22, easeInOut, func(p *layerPose) { p.tx = -.55; p.ty = .55; p.rot = -5.5 }),
					keyPose(.48, easeInOut, func(p *layerPose) { p.tx = .75; p.ty = -.45; p.rot = 4.5 }),
					keyPose(.74, easeInOut, func(p *layerPose) { p.tx = -.35; p.ty = .35; p.rot = -3.5 }),
					keyRest(1, easeInOut),
				},
			},
		},
	},

	// 3. file-text — Read file.
	{
		name:          "file-text",
		loopPeriod:    1350 * time.Millisecond,
		hoverDuration: 420 * time.Millisecond,
		layers: []animatedLayer{
			{
				paths: []string{
					"M6 22a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8v12a2 2 0 0 1-2 2z",
					"M14 2v5a1 1 0 0 0 1 1h5",
				},
			},
			{
				paths: []string{"M8 9h2"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.16, easeInOut, func(p *layerPose) { p.trimEnd = .15; p.alpha = .35 }),
					keyRest(.40, easeInOut),
					keyRest(1, easeLinear),
				},
			},
			{
				paths: []string{"M8 13h8"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyRest(.16, easeLinear),
					keyPose(.38, easeInOut, func(p *layerPose) { p.trimEnd = .18; p.alpha = .35 }),
					keyRest(.66, easeInOut),
					keyRest(1, easeLinear),
				},
			},
			{
				paths: []string{"M8 17h8"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyRest(.34, easeLinear),
					keyPose(.58, easeInOut, func(p *layerPose) { p.trimEnd = .18; p.alpha = .35 }),
					keyRest(.88, easeInOut),
					keyRest(1, easeLinear),
				},
			},
		},
	},

	// 4. globe — Web search / browser.
	{
		name:          "globe",
		loopPeriod:    1450 * time.Millisecond,
		hoverDuration: 440 * time.Millisecond,
		layers: []animatedLayer{
			{
				circles: []circleSpec{{cx: 12, cy: 12, r: 10}},
				paths:   []string{"M2 12h20"},
			},
			{
				kind:  layerMeridian,
				paths: []string{"M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.50, easeInOut, func(p *layerPose) { p.param = .50 }),
					keyPose(1, easeInOut, func(p *layerPose) { p.param = 1.0 }),
				},
			},
		},
	},

	// 5. layers — Context compaction & ToolGroup stack.
	{
		name:          "layers",
		loopPeriod:    1250 * time.Millisecond,
		hoverDuration: 400 * time.Millisecond,
		layers: []animatedLayer{
			{
				paths: []string{"M12.83 2.18a2 2 0 0 0-1.66 0L2.6 6.08a1 1 0 0 0 0 1.83l8.58 3.91a2 2 0 0 0 1.66 0l8.58-3.9a1 1 0 0 0 0-1.83z"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.45, easeInOut, func(p *layerPose) { p.ty = 2.8 }),
					keyPose(.55, easeInOut, func(p *layerPose) { p.ty = 2.8 }),
					keyRest(1, easeInOut),
				},
			},
			{
				paths: []string{"M2 12a1 1 0 0 0 .58.91l8.6 3.91a2 2 0 0 0 1.65 0l8.58-3.9A1 1 0 0 0 22 12"},
			},
			{
				paths: []string{"M2 17a1 1 0 0 0 .58.91l8.6 3.91a2 2 0 0 0 1.65 0l8.58-3.9A1 1 0 0 0 22 17"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.45, easeInOut, func(p *layerPose) { p.ty = -2.8 }),
					keyPose(.55, easeInOut, func(p *layerPose) { p.ty = -2.8 }),
					keyRest(1, easeInOut),
				},
			},
		},
	},

	// 6. list-todo — Plan / checklist updates.
	{
		name:          "list-todo",
		loopPeriod:    1400 * time.Millisecond,
		hoverDuration: 440 * time.Millisecond,
		layers: []animatedLayer{
			{
				paths:  []string{"M4 4h4a1 1 0 0 1 1 1v4a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1z"},
				pivotX: 6,
				pivotY: 7,
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.24, easeInOut, func(p *layerPose) { p.rot = -8.5 }),
					keyPose(.52, easeInOut, func(p *layerPose) { p.rot = 5.5 }),
					keyPose(.76, easeInOut, func(p *layerPose) { p.rot = -2.0 }),
					keyRest(1, easeInOut),
				},
			},
			{
				paths:  []string{"m3 17 2 2 4-4"},
				pivotX: 6,
				pivotY: 17,
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.20, easeInOut, func(p *layerPose) { p.trimEnd = .12; p.alpha = .35 }),
					keyPose(.58, easeOut, func(p *layerPose) { p.trimEnd = 1; p.alpha = 1 }),
					keyRest(1, easeLinear),
				},
			},
			{
				paths: []string{"M13 5h8"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.22, easeInOut, func(p *layerPose) { p.trimEnd = .48 }),
					keyRest(.48, easeInOut),
					keyRest(1, easeLinear),
				},
			},
			{
				paths: []string{"M13 12h8"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyRest(.14, easeLinear),
					keyPose(.38, easeInOut, func(p *layerPose) { p.trimEnd = .48 }),
					keyRest(.66, easeInOut),
					keyRest(1, easeLinear),
				},
			},
			{
				paths: []string{"M13 19h8"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyRest(.28, easeLinear),
					keyPose(.54, easeInOut, func(p *layerPose) { p.trimEnd = .48 }),
					keyRest(.84, easeInOut),
					keyRest(1, easeLinear),
				},
			},
		},
	},

	// 7. message-circle — Question / user prompt.
	{
		name:          "message-circle",
		loopPeriod:    1300 * time.Millisecond,
		hoverDuration: 400 * time.Millisecond,
		layers: []animatedLayer{
			{
				paths:  []string{"M2.992 16.342a2 2 0 0 1 .094 1.167l-1.065 3.29a1 1 0 0 0 1.236 1.168l3.413-.998a2 2 0 0 1 1.099.092 10 10 0 1 0-4.777-4.719"},
				pivotX: 4,
				pivotY: 20,
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.32, easeInOut, func(p *layerPose) { p.sx = .88; p.sy = .88; p.rot = -4.5 }),
					keyPose(.68, easeInOut, func(p *layerPose) { p.sx = 1.04; p.sy = 1.04; p.rot = 2.5 }),
					keyRest(1, easeInOut),
				},
			},
		},
	},

	// 8. plug — MCP / tool connection.
	{
		name:          "plug",
		loopPeriod:    1200 * time.Millisecond,
		hoverDuration: 400 * time.Millisecond,
		layers: []animatedLayer{
			{
				kind: layerPlugCord,
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.40, easeInOut, func(p *layerPose) { p.param = 2.6 }),
					keyPose(.74, easeInOut, func(p *layerPose) { p.param = -.9 }),
					keyRest(1, easeInOut),
				},
			},
			{
				paths: []string{
					"M15 8V2",
					"M17 8a1 1 0 0 1 1 1v4a4 4 0 0 1-4 4h-4a4 4 0 0 1-4-4V9a1 1 0 0 1 1-1z",
					"M9 8V2",
				},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.40, easeInOut, func(p *layerPose) { p.ty = 2.6 }),
					keyPose(.74, easeInOut, func(p *layerPose) { p.ty = -.9 }),
					keyRest(1, easeInOut),
				},
			},
		},
	},

	// 9. refresh-cw — Refresh / sync.
	{
		name:          "refresh-cw",
		loopPeriod:    1150 * time.Millisecond,
		hoverDuration: 400 * time.Millisecond,
		spinMod:       180,
		layers: []animatedLayer{
			{
				paths: []string{
					"M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8",
					"M21 3v5h-5",
					"M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16",
					"M8 16H3v5",
				},
				pivotX: 12,
				pivotY: 12,
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.25, easeLinear, func(p *layerPose) { p.rot = 45; p.sx = .86; p.sy = .86 }),
					keyPose(.50, easeLinear, func(p *layerPose) { p.rot = 90; p.sx = .94; p.sy = .94 }),
					keyPose(.75, easeLinear, func(p *layerPose) { p.rot = 135; p.sx = .86; p.sy = .86 }),
					keyPose(1, easeLinear, func(p *layerPose) { p.rot = 180; p.sx = 1; p.sy = 1 }),
				},
				hoverKeys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.25, easeInOut, func(p *layerPose) { p.rot = 45; p.sx = .86; p.sy = .86 }),
					keyPose(.50, easeInOut, func(p *layerPose) { p.rot = 90; p.sx = .94; p.sy = .94 }),
					keyPose(.75, easeInOut, func(p *layerPose) { p.rot = 135; p.sx = .86; p.sy = .86 }),
					keyPose(1, easeInOut, func(p *layerPose) { p.rot = 180; p.sx = 1; p.sy = 1 }),
				},
			},
		},
	},

	// 10. rotate-cw — Retry / re-run.
	{
		name:          "rotate-cw",
		loopPeriod:    1200 * time.Millisecond,
		hoverDuration: 420 * time.Millisecond,
		spinMod:       360,
		layers: []animatedLayer{
			{
				paths: []string{
					"M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8",
					"M21 3v5h-5",
				},
				pivotX: 12,
				pivotY: 12,
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.25, easeLinear, func(p *layerPose) { p.rot = 90; p.sx = .92; p.sy = .92 }),
					keyPose(.50, easeLinear, func(p *layerPose) { p.rot = 180; p.sx = .92; p.sy = .92 }),
					keyPose(.75, easeLinear, func(p *layerPose) { p.rot = 270; p.sx = .92; p.sy = .92 }),
					keyPose(1, easeLinear, func(p *layerPose) { p.rot = 360; p.sx = 1; p.sy = 1 }),
				},
				hoverKeys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.50, easeInOut, func(p *layerPose) { p.rot = 180; p.sx = .91; p.sy = .91 }),
					keyPose(1, easeInOut, func(p *layerPose) { p.rot = 360; p.sx = 1; p.sy = 1 }),
				},
			},
		},
	},

	// 11. search — Lookup / workspace search.
	{
		name:          "search",
		loopPeriod:    1350 * time.Millisecond,
		hoverDuration: 420 * time.Millisecond,
		layers: []animatedLayer{
			{
				circles: []circleSpec{{cx: 11, cy: 11, r: 8}},
				paths:   []string{"m21 21-4.34-4.34"},
				pivotX:  11,
				pivotY:  11,
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.25, easeInOut, func(p *layerPose) { p.tx = 1.1; p.ty = -.85; p.rot = 5.0 }),
					keyPose(.55, easeInOut, func(p *layerPose) { p.tx = -1.2; p.ty = 1.0; p.rot = -5.0 }),
					keyPose(.80, easeInOut, func(p *layerPose) { p.tx = .55; p.ty = -.45; p.rot = 2.5 }),
					keyRest(1, easeInOut),
				},
			},
		},
	},

	// 12. shield — Approval / permission guard.
	{
		name:          "shield",
		loopPeriod:    1350 * time.Millisecond,
		hoverDuration: 420 * time.Millisecond,
		layers: []animatedLayer{
			{
				paths:  []string{"M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"},
				pivotX: 12,
				pivotY: 22,
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.25, easeInOut, func(p *layerPose) { p.rot = -6.0; p.tx = -.45 }),
					keyPose(.55, easeInOut, func(p *layerPose) { p.rot = 3.8; p.tx = .22 }),
					keyPose(.78, easeInOut, func(p *layerPose) { p.rot = -1.4; p.tx = -.08 }),
					keyRest(1, easeInOut),
				},
			},
		},
	},

	// 13. terminal — Command execution.
	{
		name:          "terminal",
		loopPeriod:    1100 * time.Millisecond,
		hoverDuration: 420 * time.Millisecond,
		layers: []animatedLayer{
			{
				paths: []string{"m4 17 6-6-6-6"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.26, easeInOut, func(p *layerPose) { p.tx = 1.5 }),
					keyPose(.54, easeInOut, func(p *layerPose) { p.tx = -.3 }),
					keyRest(.78, easeInOut),
					keyRest(1, easeLinear),
				},
			},
			{
				paths: []string{"M12 19h8"},
				keys: []animatedKey{
					keyRest(0, easeLinear),
					keyPose(.25, easeInOut, func(p *layerPose) { p.alpha = .12 }),
					keyPose(.50, easeInOut, func(p *layerPose) { p.alpha = 1 }),
					keyPose(.75, easeInOut, func(p *layerPose) { p.alpha = .12 }),
					keyRest(1, easeInOut),
				},
			},
		},
	},
}

var (
	animatedIndexOnce sync.Once
	animatedByName    map[string]*Animated
	animatedNames     []string
)

func ensureAnimatedIndex() {
	animatedIndexOnce.Do(func() {
		animatedByName = make(map[string]*Animated, len(animatedRegistry))
		animatedNames = make([]string, 0, len(animatedRegistry))
		for _, anim := range animatedRegistry {
			animatedByName[anim.name] = anim
			animatedNames = append(animatedNames, anim.name)
		}
		slices.Sort(animatedNames)
	})
}
