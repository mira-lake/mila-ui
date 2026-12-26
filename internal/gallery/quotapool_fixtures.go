package gallery

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

type quotaPoolDatasetKey struct {
	locale         string
	splitAGY       bool
	customTint     bool
	expandTwelve   bool
	agyPrimary     float64
	codexPrimary   float64
	codexSecondary float64
	showAGY        bool
	showCodex      bool
	showOpenCode   bool
	showKimi       bool
	showClaude     bool
	showQwen       bool
}

type quotaPoolDatasetCache struct {
	observed time.Time
	valid    bool
	key      quotaPoolDatasetKey
	base     []quotapool.Pool
	out      []quotapool.Pool
}

func (c *quotaPoolDatasetCache) reset() {
	c.observed = time.Time{}
	c.valid = false
	c.key = quotaPoolDatasetKey{}
	c.base = nil
	c.out = nil
}

// Keep synthetic deadlines stable across settings and locale changes.
func (c *quotaPoolDatasetCache) start(ctx *ui.Context) {
	if c.observed.IsZero() {
		c.observed = ctx.Now()
		c.valid = false
	}
}

// get reuses c.out so callers can apply
// top-level Pool overrides (such as Refreshing and Updated) without
// mutating the cached base template. The returned slice is overwritten on the
// next get call, and nested Groups/Windows slices and Elapsed pointers are
// shared read-only with the cached base template.
func (c *quotaPoolDatasetCache) get(key quotaPoolDatasetKey) []quotapool.Pool {
	if !c.valid || c.key != key {
		c.base = buildQuotaPoolRailDataset(key, c.observed)
		c.key = key
		c.valid = true
	}
	if cap(c.out) < len(c.base) {
		c.out = make([]quotapool.Pool, len(c.base))
	} else {
		c.out = c.out[:len(c.base)]
	}
	copy(c.out, c.base)
	return c.out
}

func quotaPoolCopy(language, key string) string {
	return galleryText(language, "quotaPool"+key)
}

func quotaPoolBrandSVG(key string) *ui.SVG {
	switch key {
	case "openai":
		return brands.OpenAI()
	case "claude":
		return brands.Claude()
	case "kimi":
		return brands.Kimi()
	case "opencode":
		return brands.OpenCode()
	case "qwen":
		return brands.Qwen()
	default:
		return brands.Gemini()
	}
}

func quotaPoolSizeValue(key string) float32 {
	switch key {
	case "36":
		return 36
	case "64":
		return 64
	default:
		return 48
	}
}

func quotaPoolBrandAccent(id string) s.Color {
	switch id {
	case "agy", "agy-opus":
		return s.RGB(114, 154, 206)
	case "codex":
		return s.RGB(106, 170, 146)
	case "opencode":
		return s.RGB(130, 144, 204)
	case "kimi":
		return s.RGB(156, 132, 202)
	case "claude":
		return s.RGB(204, 132, 104)
	case "qwen":
		return s.RGB(136, 132, 200)
	case "volc":
		return s.RGB(102, 162, 204)
	default:
		return s.RGB(118, 158, 194)
	}
}

func quotaPoolMatrixItems(locale string) []quotapool.Pool {
	_ = locale
	return []quotapool.Pool{
		{
			ID: "agy", Label: "Antigravity", Icon: brands.Gemini(),
			Primary: 85, HasSecondary: true, Secondary: 94, Active: true,
		},
		{
			ID: "codex", Label: "Codex", Icon: brands.OpenAI(),
			Primary: 8, HasSecondary: true, Secondary: 39,
		},
		{
			ID: "opencode", Label: "OpenCode", Icon: brands.OpenCode(),
			Primary: 100, HasSecondary: true, Secondary: 54,
		},
		{
			ID: "codex-pro", Label: "Codex Pro", Icon: brands.OpenAI(),
			Primary: 68, HasSecondary: false,
		},
		{
			ID: "agy-opus", Label: "Antigravity", Badge: "Op", Icon: brands.Gemini(),
			Primary: 18, HasSecondary: true, Secondary: 60,
		},
		{
			ID: "claude", Label: "Claude", Icon: brands.Claude(),
			Primary: 0, HasSecondary: true, Secondary: 14,
		},
		{
			ID: "qwen", Label: "Qwen", Icon: brands.Qwen(),
			PrimaryUnknown: true, HasSecondary: true, SecondaryUnknown: true,
		},
	}
}

func quotaPoolRailDataset(locale string, splitAGY, customTint, expandTwelve bool, agyPrimary, codexPrimary, codexSecondary float64, show map[string]bool) []quotapool.Pool {
	key := quotaPoolDatasetKey{
		locale:         locale,
		splitAGY:       splitAGY,
		customTint:     customTint,
		expandTwelve:   expandTwelve,
		agyPrimary:     agyPrimary,
		codexPrimary:   codexPrimary,
		codexSecondary: codexSecondary,
		showAGY:        true,
		showCodex:      true,
		showOpenCode:   true,
		showKimi:       true,
		showClaude:     true,
		showQwen:       true,
	}
	if show != nil {
		key.showAGY = show["agy"]
		key.showCodex = show["codex"]
		key.showOpenCode = show["opencode"]
		key.showKimi = show["kimi"]
		key.showClaude = show["claude"]
		key.showQwen = show["qwen"]
	}
	return buildQuotaPoolRailDataset(key, time.Time{})
}

func buildQuotaPoolRailDataset(key quotaPoolDatasetKey, observed time.Time) []quotapool.Pool {
	locale := key.locale
	// Elapsed cycle percentages match each window's reset countdown:
	// 5h (300m): 2h54m left -> 42%, 48m left -> 84%, 4h10m left -> 17%, 3h20m left -> 33%.
	// 7d: 2d left -> 71%, 5d left -> 29%, 6d left -> 14%.
	// 30d: 19d left -> 37%, 7d left -> 77%.
	elapsed5h2h54m := 42.0
	elapsed5h48m := 84.0
	elapsed5h4h10m := 17.0
	elapsed5h3h20m := 33.0
	elapsed7d2d := 71.0
	elapsed7d5d := 29.0
	elapsed7d4d14h := 35.0
	elapsed7d6d := 14.0
	elapsed30d19d := 37.0
	elapsed30d7d := 77.0
	tint := func(id string) s.Color {
		if !key.customTint {
			return s.Color{}
		}
		return quotaPoolBrandAccent(id)
	}

	var out []quotapool.Pool
	if key.showAGY {
		agyGroups := []quotapool.Group{
			{
				ID:       "agy-primary",
				Title:    quotaPoolCopy(locale, "GroupGemini"),
				Subtitle: "Pro · Flash",
				Windows: []quotapool.Window{
					{
						ID: "agy-5h", Label: quotaPoolCopy(locale, "Win5h"),
						Remaining: key.agyPrimary, Elapsed: &elapsed5h2h54m,
						ResetsAt: observed.Add(174 * time.Minute),
						Color:    tint("agy"),
					},
					{
						ID: "agy-7d", Label: quotaPoolCopy(locale, "Win7d"),
						Remaining: 94, Elapsed: &elapsed7d2d,
						ResetsAt: observed.Add(2 * 24 * time.Hour),
						Color:    tint("agy"),
					},
				},
			},
		}
		agyThirdPartyGroup := quotapool.Group{
			ID:       "agy-secondary-bucket",
			Title:    quotaPoolCopy(locale, "GroupThirdParty"),
			Subtitle: quotaPoolCopy(locale, "GroupThirdPartySub"),
			Windows: []quotapool.Window{
				{
					ID: "agy-3p-5h", Label: quotaPoolCopy(locale, "Win5h"),
					Remaining: 18, Elapsed: &elapsed5h2h54m,
					Color: tint("agy-opus"),
				},
				{
					ID: "agy-3p-7d", Label: quotaPoolCopy(locale, "Win7d"),
					Remaining: 60, Elapsed: &elapsed7d4d14h,
					ResetsAt: observed.Add(110 * time.Hour),
					Color:    tint("agy-opus"),
				},
			},
		}
		if !key.splitAGY {
			agyGroups = append(agyGroups, agyThirdPartyGroup)
		}
		out = append(out, quotapool.Pool{
			ID: "agy", Label: "Antigravity", Account: "Ultra",
			Updated: quotaPoolCopy(locale, "Updated1m"), Icon: brands.Gemini(),
			Primary: key.agyPrimary, HasSecondary: true, Secondary: 94,
			Color: tint("agy"), SecondaryColor: tint("agy"), Active: true,
			Groups: agyGroups,
		})
		if key.splitAGY {
			out = append(out, quotapool.Pool{
				ID: "agy-opus", Label: "Antigravity", Account: "Claude / GPT",
				Updated: quotaPoolCopy(locale, "Updated1m"), Icon: brands.Gemini(),
				Badge: "Op", Primary: 18, HasSecondary: true, Secondary: 60,
				Color: tint("agy-opus"), SecondaryColor: tint("agy-opus"),
				Groups: []quotapool.Group{agyThirdPartyGroup},
			})
		}
	}

	if key.showCodex {
		out = append(out, quotapool.Pool{
			ID: "codex", Label: "Codex", Account: "Plus",
			Updated: quotaPoolCopy(locale, "UpdatedNow"), Icon: brands.OpenAI(),
			Primary: key.codexPrimary, HasSecondary: true, Secondary: key.codexSecondary,
			Color: tint("codex"), SecondaryColor: tint("codex"),
			Groups: []quotapool.Group{
				{
					ID: "codex-main",
					Windows: []quotapool.Window{
						{
							ID: "codex-5h", Label: quotaPoolCopy(locale, "Win5h"),
							Remaining: key.codexPrimary, Elapsed: &elapsed5h48m,
							ResetsAt: observed.Add(48 * time.Minute),
							Color:    tint("codex"),
						},
						{
							ID: "codex-7d", Label: quotaPoolCopy(locale, "WinWeekly"),
							Remaining: key.codexSecondary, Elapsed: &elapsed7d5d,
							ResetsAt: observed.Add(5 * 24 * time.Hour),
							Color:    tint("codex"),
						},
					},
				},
			},
		})
	}

	if key.showOpenCode {
		out = append(out, quotapool.Pool{
			ID: "opencode", Label: "OpenCode", Account: "Go",
			Updated: quotaPoolCopy(locale, "Updated2m"), Icon: brands.OpenCode(),
			Primary: 86, HasSecondary: true, Secondary: 54,
			Color: tint("opencode"), SecondaryColor: tint("opencode"),
			Groups: []quotapool.Group{
				{
					ID: "opencode-main",
					Windows: []quotapool.Window{
						{
							ID: "oc-5h", Label: quotaPoolCopy(locale, "Win5h"),
							Remaining: 86, Elapsed: &elapsed5h4h10m,
							ResetsAt: observed.Add(250 * time.Minute),
							Color:    tint("opencode"),
						},
						{
							ID: "oc-7d", Label: quotaPoolCopy(locale, "Win7d"),
							Remaining: 54, Elapsed: &elapsed7d6d,
							ResetsAt: observed.Add(6 * 24 * time.Hour),
							Color:    tint("opencode"),
						},
						{
							ID: "oc-30d", Label: quotaPoolCopy(locale, "WinMonthly"),
							Remaining: 42, Elapsed: &elapsed30d19d,
							ResetsAt: observed.Add(19 * 24 * time.Hour),
							Color:    tint("opencode"),
						},
					},
				},
			},
		})
	}

	if key.showKimi {
		out = append(out, quotapool.Pool{
			ID: "kimi", Label: "Kimi", Account: "Coding",
			Updated: quotaPoolCopy(locale, "Updated3m"), Icon: brands.Kimi(),
			Primary: 68, HasSecondary: true, Secondary: 39,
			Color: tint("kimi"), SecondaryColor: tint("kimi"),
			Groups: []quotapool.Group{
				{
					ID: "kimi-main",
					Windows: []quotapool.Window{
						{
							ID: "kimi-5h", Label: quotaPoolCopy(locale, "Win5h"),
							Remaining: 68, Elapsed: &elapsed5h3h20m,
							ResetsAt: observed.Add(200 * time.Minute),
							Color:    tint("kimi"),
						},
						{
							ID: "kimi-month-total", Label: quotaPoolCopy(locale, "WinMonthlyTotal"),
							Remaining: 39, Elapsed: &elapsed30d7d,
							ResetsAt: observed.Add(7 * 24 * time.Hour),
							Color:    tint("kimi"),
						},
						{
							ID: "kimi-month-code", Label: quotaPoolCopy(locale, "WinMonthlyCode"),
							Remaining: 52, Elapsed: &elapsed30d7d,
							ResetsAt: observed.Add(7 * 24 * time.Hour),
							Color:    tint("kimi"),
						},
					},
				},
			},
		})
	}

	if key.showClaude {
		out = append(out, quotapool.Pool{
			ID: "claude", Label: "Claude", Account: "Max",
			Updated: quotaPoolCopy(locale, "UpdatedSync"), Icon: brands.Claude(),
			PrimaryUnknown: true, HasSecondary: true, SecondaryUnknown: true,
			Groups: []quotapool.Group{
				{
					ID: "claude-main",
					Windows: []quotapool.Window{
						{
							ID: "claude-5h", Label: quotaPoolCopy(locale, "Win5h"),
							Unknown: true, Detail: quotaPoolCopy(locale, "SyncPending"),
						},
						{
							ID: "claude-7d", Label: quotaPoolCopy(locale, "WinWeekly"),
							Unknown: true,
						},
					},
				},
			},
		})
	}

	if key.showQwen || key.expandTwelve {
		out = append(out, quotapool.Pool{
			ID: "qwen", Label: "Qwen", Account: "Team",
			Updated: quotaPoolCopy(locale, "Updated5m"), Icon: brands.Qwen(),
			Primary: 52, HasSecondary: true, Secondary: 80,
			Color: tint("qwen"), SecondaryColor: tint("qwen"),
			Groups: []quotapool.Group{
				{
					ID: "qwen-main",
					Windows: []quotapool.Window{
						{
							ID: "qwen-5h", Label: quotaPoolCopy(locale, "Win5h"),
							Remaining: 52, Elapsed: &elapsed5h2h54m,
							ResetsAt: observed.Add(174 * time.Minute),
							Color:    tint("qwen"),
						},
						{
							ID: "qwen-7d", Label: quotaPoolCopy(locale, "Win7d"),
							Remaining: 80, Elapsed: &elapsed7d2d,
							ResetsAt: observed.Add(2 * 24 * time.Hour),
							Color:    tint("qwen"),
						},
					},
				},
			},
		})
	}

	if key.expandTwelve {
		extras := []struct {
			id, colorKey, label, account, badge string
			icon                                *ui.SVG
			primary, secondary                  float64
			hasSec                              bool
		}{
			{"codex-work", "codex", "Codex", "Work", "W1", brands.OpenAI(), 91, 78, true},
			{"agy-team", "agy", "Antigravity", "Team", "TM", brands.Gemini(), 46, 39, true},
			{"kimi-b", "kimi", "Kimi", "Backup", "B2", brands.Kimi(), 58, 44, true},
			{"claude-2", "claude", "Claude", "Studio", "ST", brands.Claude(), 63, 48, true},
			{"oc-alt", "opencode", "OpenCode", "Lab", "LB", brands.OpenCode(), 12, 34, true},
			{"volc", "volc", "Volcengine", "Coding", "VC", brands.Volcengine(), 77, 66, true},
			{"deepseek", "agy", "DeepSeek", "Pro", "DS", brands.DeepSeek(), 82, 74, true},
			{"minimax", "kimi", "MiniMax", "Coding", "MM", brands.MiniMax(), 64, 51, true},
			{"zhipu", "opencode", "Zhipu", "Max", "ZP", brands.Zhipu(), 37, 29, true},
			{"stepfun", "codex", "StepFun", "Lab", "SF", brands.StepFun(), 95, 88, true},
		}
		for _, ex := range extras {
			cTint := tint(ex.colorKey)
			wins := []quotapool.Window{
				{
					ID: ex.id + "-5h", Label: quotaPoolCopy(locale, "Win5h"),
					Remaining: ex.primary, Elapsed: &elapsed5h2h54m,
					ResetsAt: observed.Add(174 * time.Minute),
					Color:    cTint,
				},
			}
			if ex.hasSec {
				wins = append(wins, quotapool.Window{
					ID: ex.id + "-7d", Label: quotaPoolCopy(locale, "Win7d"),
					Remaining: ex.secondary, Elapsed: &elapsed7d2d,
					ResetsAt: observed.Add(2 * 24 * time.Hour),
					Color:    cTint,
				})
			}
			out = append(out, quotapool.Pool{
				ID: ex.id, Label: ex.label, Account: ex.account, Badge: ex.badge,
				Updated: quotaPoolCopy(locale, "Updated5m"), Icon: ex.icon,
				Primary: ex.primary, HasSecondary: ex.hasSec, Secondary: ex.secondary,
				Color: cTint, SecondaryColor: cTint,
				Groups: []quotapool.Group{{ID: ex.id + "-grp", Windows: wins}},
			})
		}
	}
	return out
}
