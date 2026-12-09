package yanzongbazhu

import "maple/kibo/public"

const (
	breakTakenPercent = 25
	durationMS        = 16000
)

var Definition = public.Definition("yanzongbazhu", "炎鬃霸主", public.ActiveSkill{Name: "烈焰滚滚", CooldownMS: 18_000}, "5星", map[string][]float64{
	"fireDamagePerRollHitPercent": {274.6, 329.5, 411.8, 494.2, 549.1},
	"maxFireSlamDamagePercent":    {823.6, 988.4, 1235.6, 1482.4, 1647.2},
	"breakTakenPercent":           {breakTakenPercent},
	"kiboBurnChancePercent":       {10},
	"kiboBurnPerSecondPercent":    {4},
	"kiboBurnDurationSeconds":     {16},
}, newCard, "引火体质")
