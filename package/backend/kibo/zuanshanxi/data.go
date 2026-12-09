package zuanshanxi

import "maple/kibo/public"

const baseDefensePercent = 3.6

var extraDefenseCap = []float64{18, 21.6, 27, 32.4, 36}

var Definition = public.Definition("zuanshanxi", "钻山蜥", public.ActiveSkill{Name: "钻山猛击", CooldownMS: 18_000}, "4星", map[string][]float64{
	"earthDamagePercentPerHit":   {261.3, 313.6, 392, 470.4, 522.7},
	"hits":                       {4},
	"baseDefensePercent":         {baseDefensePercent},
	"defensePer1000HPPercent":    {.4, .5, .7, .8, .9},
	"extraDefenseCapPercent":     extraDefenseCap,
	"selfDamageReductionPercent": {60},
	"selfHPThresholdPercent":     {80},
}, newCard, "积层角质")
