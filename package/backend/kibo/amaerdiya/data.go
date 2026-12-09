package amaerdiya

import "maple/kibo/public"

const baseDamagePercent = 2.7

var extraDamageCap = []float64{13.5, 16.2, 20.3, 24.3, 27}

var Definition = public.Definition("amaerdiya", "阿玛尔蒂亚", public.ActiveSkill{Name: "辉光甘泉", CooldownMS: 18_000}, "8星", map[string][]float64{
	"baseDamagePercent":           {baseDamagePercent},
	"extraDamagePer1000HPPercent": {.3, .4, .5, .6, .7},
	"extraDamageCapPercent":       extraDamageCap,
	"healKiboMaxHPPercent":        {3.5, 4.2, 5.3, 6.3, 7},
	"wavesDamagePercentPerHit":    {.7},
	"wavesDamageCapPercent":       {7},
}, newCard, "层浪", "远古血脉")
