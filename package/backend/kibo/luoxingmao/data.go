package luoxingmao

import "maple/kibo/public"

var Definition = public.Definition("luoxingmao", "落星猫", public.ActiveSkill{Name: "星光璀璨", CooldownMS: 18_000}, "4星", map[string][]float64{
	"boltDamagePercent":      {40.7, 48.9, 61.1, 73.3, 81.4},
	"finalBoltDamagePercent": {488.6, 586.4, 733, 879.6, 977.3},
	"baseBoltCount":          {6}, "extraBoltsPerStack": {6}, "maxStarlightStacks": {2},
}, newCard, "星光")
