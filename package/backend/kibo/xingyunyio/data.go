package xingyunyio

import "maple/kibo/public"

var extraAttackCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}
var vulnerabilityPercent = []float64{0.8, 1, 1.2, 1.4, 1.6}

var Definition = public.Definition("xingyunyio", "星云伊欧", public.ActiveSkill{Name: "星云连射", CooldownMS: 18_000}, "9星", map[string][]float64{
	"missileDamagePercent":     {77.3, 92.7, 115.9, 139.1, 154.6},
	"vortexDamagePercent":      {773.1, 927, 1159.2, 1391.4, 1545.3},
	"explosionDamagePercent":   {386.4, 463.7, 579.6, 695.6, 772.9},
	"baseAttackPercent":        {1.5},
	"extraAttackPer100Percent": {0.2, 0.3, 0.4, 0.5, 0.5},
	"extraAttackCapPercent":    extraAttackCapPercent,
	"vulnerabilityPercent":     vulnerabilityPercent,
	"maxNebulaStacks":          {10},
	"partnerDarkDamagePercent": {14},
	"chaosChancePercent":       {20},
}, newCard, "幽暗氛围", "混沌星云")
