package heibaiwuan

import "maple/kibo/public"

const (
	baseCritDamagePercent = 1.5
	teamCritRatePercent   = 9.5
)

var extraCritDamageCap = []float64{7.5, 9, 11.3, 13.5, 15}

var Definition = public.Definition("heibaiwuan", "黑白无安", public.ActiveSkill{Name: "摄灵领域", CooldownMS: 24_000}, "4星", map[string][]float64{
	"maxDomainDamagePercent":              {88.5, 106.2, 133, 159.3, 177},
	"baseCritDamagePercent":               {baseCritDamagePercent},
	"extraCritDamagePer10CritRatePercent": {.9, 1.1, 1.4, 1.7, 1.9},
	"extraCritDamageCapPercent":           extraCritDamageCap,
	"teamCritRatePercent":                 {teamCritRatePercent},
	"darkMarks":                           {1},
}, newCard, "幽火")
