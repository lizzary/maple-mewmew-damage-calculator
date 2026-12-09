package kukuerke

import "maple/kibo/public"

var Definition = public.Definition("kukuerke", "库库尔克", public.ActiveSkill{Name: "与风共舞", CooldownMS: 30_000}, "6星", map[string][]float64{
	"stormWindDamagePercent":    {1363.6, 1635.2, 2044, 2452.8, 2724.4},
	"windBurstDamagePercent":    {340.4, 408.8, 510.8, 613.2, 681.2},
	"kiboAttackPerStackPercent": {1.2},
	"windDanceMaxStacks":        {15},
	"windDanceSeconds":          {16},
	"woundPerSecondPercent":     {2},
	"woundSeconds":              {30},
	"woundMaxStacks":            {3},
	"kiboEnergyPerMark":         {1},
}, newCard, "钢尾", "聚能花纹")
