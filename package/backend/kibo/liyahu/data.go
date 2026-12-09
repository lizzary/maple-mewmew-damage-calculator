package liyahu

import "maple/kibo/public"

const critPercent = 2.5

var Definition = public.Definition("liyahu", "利牙虎", public.ActiveSkill{Name: "冰牙横扫", CooldownMS: 18_000}, "5星", map[string][]float64{
	"maxSweepDamagePercent":       {1133.8, 1360.2, 1699.8, 2040, 2266.8},
	"selfCritRatePercent":         {critPercent},
	"selfBrokenCritDamagePercent": {32},
}, newCard, "獠牙")
