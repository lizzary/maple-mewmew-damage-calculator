package leiguanmao

import "maple/kibo/public"

const elementalPercent = 14

var Definition = public.Definition("leiguanmao", "雷冠牦", public.ActiveSkill{Name: "雷冠之力", CooldownMS: 24_000}, "5星", map[string][]float64{
	"maxThunderStompDamagePercent": {798, 957.6, 1197.3, 1436.7, 1596.3},
	"thunderOrbDamagePercent":      {399.1, 478.9, 598.6, 718.3, 798.1},
	"kiboElementalDamagePercent":   {elementalPercent},
}, newCard, "元素之角")
