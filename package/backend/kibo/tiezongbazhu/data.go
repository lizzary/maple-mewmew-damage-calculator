package tiezongbazhu

import "maple/kibo/public"

const (
	baseThunderPercent = 2.1
	elementalPercent   = 14
	durationMS         = 16000
)

var extraThunderCap = []float64{10.5, 12.6, 15.8, 18.9, 21}

var Definition = public.Definition("tiezongbazhu", "铁鬃霸主", public.ActiveSkill{Name: "霸主奔袭", CooldownMS: 18_000}, "5星", map[string][]float64{
	"thunderBoltDamagePercent":                 {232, 278.3, 347.9, 417.5, 463.9},
	"maxThunderChargeDamagePercent":            {1160, 1391.5, 1739.5, 2087.5, 2319.5},
	"baseThunderDamagePercent":                 {baseThunderPercent},
	"extraThunderDamagePer100OverlimitPercent": {0.6, 0.7, 0.9, 1.1, 1.3},
	"extraThunderDamageCapPercent":             extraThunderCap,
	"kiboElementalDamagePercent":               {elementalPercent},
}, newCard, "元素之角")
