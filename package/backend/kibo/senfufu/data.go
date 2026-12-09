package senfufu

import "maple/kibo/public"

const (
	entryPercent      = 14
	critDamagePercent = 9
)

var Definition = public.Definition("senfufu", "森浮浮", public.ActiveSkill{Name: "荆棘领域", CooldownMS: 24_000}, "5星", map[string][]float64{
	"seedDamagePercent":          {21.9, 26.3, 32.9, 39.4, 43.8},
	"thornDamagePercent":         {49.3, 59.1, 73.9, 88.7, 98.6},
	"seedCount":                  {15},
	"selfCritDamagePercent":      {critDamagePercent},
	"entryAttackAndBreakPercent": {entryPercent},
}, newCard, "机灵可爱")
