package tingyushou

import "maple/kibo/public"

const (
	vulnerabilityPercent = 4
	affinityPercent      = 7
	durationMS           = 16000
)

var Definition = public.Definition("tingyushou", "霆羽兽", public.ActiveSkill{Name: "雷霆闪击", CooldownMS: 24_000}, "5星", map[string][]float64{
	"thunderDashDamagePercent":            {115.1, 138.1, 172.7, 207.2, 230.2},
	"dashCount":                           {3},
	"maxThunderChannelDamagePercent":      {805.9, 966.9, 1208.7, 1450.3, 1611.5},
	"vulnerabilityPercent":                {vulnerabilityPercent},
	"thunderMarks":                        {1},
	"kiboElementalDamagePercent":          {affinityPercent},
	"kiboElementalDamageReductionPercent": {affinityPercent},
}, newCard, "元素亲和")
