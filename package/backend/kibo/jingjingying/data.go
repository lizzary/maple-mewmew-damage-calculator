package jingjingying

import "maple/kibo/public"

var Definition = public.Definition("jingjingying", "晶晶萤", public.ActiveSkill{Name: "晶萤之舞", CooldownMS: 24_000}, "3星", map[string][]float64{
	"shieldKiboMaxHPPercent":      {5},
	"healKiboMaxHPPercentPerTick": {.3, .3, .4, .5, .6},
	"finalHealKiboMaxHPPercent":   {.5, .6, .7, .9, 1},
	"traitHealKiboAttackPercent":  {27},
}, newCard, "治愈微光")
