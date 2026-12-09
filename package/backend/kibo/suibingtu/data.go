package suibingtu

import "maple/kibo/public"

const (
	breakEfficiencyPercent = 25
	affinityPercent        = 7
	entryPercent           = 14
	durationMS             = 16000
)

var Definition = public.Definition("suibingtu", "碎冰兔", public.ActiveSkill{Name: "雪律", CooldownMS: 24_000}, "6星", map[string][]float64{
	"breakEfficiencyPercent":              {breakEfficiencyPercent},
	"iceSpearDamagePercent":               {57.7, 69.3, 86.6, 103.9, 115.4},
	"spearCount":                          {7},
	"iceMarks":                            {1},
	"kiboElementalDamagePercent":          {affinityPercent},
	"kiboElementalDamageReductionPercent": {affinityPercent},
	"kiboEntryAttackPercent":              {entryPercent},
	"kiboEntryBreakEfficiencyPercent":     {entryPercent},
}, newCard, "元素亲和", "机灵可爱")
