package qieyingzhiyi

import "maple/kibo/public"

const baseCritRatePercent = 1.5

var extraCritCap = []float64{7.5, 9, 11.3, 13.5, 15}

var Definition = public.Definition("qieyingzhiyi", "怯影之翼", public.ActiveSkill{Name: "暗影爪袭", CooldownMS: 24_000}, "6星", map[string][]float64{
	"baseCritRatePercent":              {baseCritRatePercent},
	"extraCritRatePer100AttackPercent": {.2, .3, .4, .5, .5},
	"extraCritRateCapPercent":          extraCritCap,
	"clawDamagePercent":                {501.6, 601.8, 752.4, 903, 1003.2},
	"diveDamagePercent":                {501.6, 602, 752.4, 902.8, 1003.2},
	"selfHealAttackPercent":            {100},
	"woundDamagePerSecondPercent":      {2},
	"woundCritDamagePercent":           {22},
	"selfLifestealPercent":             {7},
}, newCard, "影舞", "野性撕咬")
