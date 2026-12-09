package sanjiaoxi

import "maple/kibo/public"

var Definition = public.Definition("sanjiaoxi", "三角蜥", public.ActiveSkill{Name: "砸地锤击", CooldownMS: 24_000}, "5星", map[string][]float64{
	"maxEarthDamagePercent":          {1628.7, 1954.5, 2443.2, 2931.9, 3257.7},
	"kiboAttackAgainstBrokenPercent": {15},
}, newCard, "资深猎手")
