package biyulinglong

import "maple/kibo/public"

var Definition = public.Definition("biyulinglong", "碧羽灵龙", public.ActiveSkill{Name: "碧灵激流", CooldownMS: 24_000}, "6星", map[string][]float64{
	"waterDamagePercent":     {1757, 2108.7, 2636.1, 3162.8, 3514},
	"breakEfficiencyPercent": {25},
	"hpThresholdPercent":     {80},
	"kiboCritDamagePercent":  {22},
	"kiboPanelPercent":       {4.7},
}, newCard, "心眼", "龙族血脉")
