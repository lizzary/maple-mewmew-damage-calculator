package suanniao

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/liluo"
	"maple/kibo/factor/initial/wusi"
	"maple/kibo/public"
)

const (
	vulnerabilityPercent            = 2
	breakEfficiencyPercent          = 7.5
	jumpsBeforeFinal                = 2
	smokeDurationMS                 = 5_000
	poisonChancePercent             = 15
	poisonDamagePerTickPercent      = 0.4
	poisonDefensePenetrationPercent = 100
	poisonTickMS                    = 1_000
	poisonMaxStacks                 = 9
	poisonDurationMS                = 30_000
)

var extraBreakCapPercent = []float64{37.5, 45, 56.3, 67.5, 75}

var initialCandidates = []string{
	liluo.ID, // 利落
	wusi.ID,  // 无私
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("suanniao", "蒜鸟", public.ActiveSkill{Name: "充分入味", CooldownMS: 18_000}, "3星", map[string][]float64{
	"woodDamagePerJumpPercent":          {83.1, 99.7, 124.6, 149.5, 166.1},
	"finalWoodDamagePercent":            {110.8, 132.9, 166.1, 199.4, 221.5},
	"vulnerabilityPercent":              {vulnerabilityPercent},
	"breakEfficiencyPercent":            {breakEfficiencyPercent},
	"extraBreakPer100BreakPowerPercent": {2.5, 3.1, 4.1, 5, 5.6},
	"extraBreakCapPercent":              extraBreakCapPercent,
	"jumpsBeforeFinal":                  {jumpsBeforeFinal},
	"smokeDurationMs":                   {smokeDurationMS},
	"poisonChancePercent":               {poisonChancePercent},
	"poisonDamagePerTickPercent":        {poisonDamagePerTickPercent},
	"poisonDefensePenetrationPercent":   {poisonDefensePenetrationPercent},
	"poisonTickMs":                      {poisonTickMS},
	"poisonMaxStacks":                   {poisonMaxStacks},
	"poisonDurationMs":                  {poisonDurationMS},
}, newCard, initialCandidates, flashCandidates, "植物毒素")
