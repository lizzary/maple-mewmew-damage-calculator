package lierankuangsha

import "maple/kibo/public"

const (
	lowHeatPercent  = 5
	highHeatPercent = 10
)

var Definition = public.Definition("lierankuangsha", "猎燃狂鲨", public.ActiveSkill{Name: "潜行狂鲨", CooldownMS: 16_000}, "5星", map[string][]float64{
	"maxSlashDamagePercent":   {543, 651.6, 814.4, 977.2, 1085.8},
	"maxImpactDamagePercent":  {814.2, 977.4, 1221.6, 1465.8, 1629},
	"waterMarks":              {1},
	"lowHeatCritRatePercent":  {lowHeatPercent},
	"highHeatCritRatePercent": {highHeatPercent},
}, newCard, "蓄力燃烧")
