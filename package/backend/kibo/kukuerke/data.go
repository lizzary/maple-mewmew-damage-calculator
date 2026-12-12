package kukuerke

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/weiguang"
	"maple/kibo/public"
)

const (
	windDanceMaxStacks = 15
	windDanceSeconds   = 16
	windDancePercent   = 1.2
	woundSeconds       = 30
)

var initialCandidates = []string{
	weiguang.ID, // 威光
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("kukuerke", "库库尔克", public.ActiveSkill{Name: "与风共舞", CooldownMS: 30_000}, "6星", map[string][]float64{
	"stormWindDamagePercent":    {1363.6, 1635.2, 2044, 2452.8, 2724.4},
	"windBurstDamagePercent":    {340.4, 408.8, 510.8, 613.2, 681.2},
	"kiboAttackPerStackPercent": {windDancePercent},
	"windDanceMaxStacks":        {windDanceMaxStacks},
	"windDanceSeconds":          {windDanceSeconds},
	"woundPerSecondPercent":     {2},
	"woundSeconds":              {woundSeconds},
	"woundMaxStacks":            {3},
	"kiboEnergyPerMark":         {public.MarkEnergy},
}, newCard, initialCandidates, flashCandidates, "钢尾", "聚能花纹")
