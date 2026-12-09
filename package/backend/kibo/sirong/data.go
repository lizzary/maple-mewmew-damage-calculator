package sirong

import "maple/kibo/public"

var Definition = public.Definition("sirong", "丝绒", public.ActiveSkill{Name: "绒心光线", CooldownMS: 24_000}, "9星", map[string][]float64{
	"maxLightDamagePercent":   {1759.2, 2110.8, 2638.8, 3166.4, 3518},
	"kiboAttackPerHitPercent": {1.8},
	"maxAttackStacks":         {20},
	"kiboSkillDamagePercent":  {80},
	"kiboEnergyPerMarkGain":   {1},
}, newCard, "温暖绒毛", "聚能花纹")
