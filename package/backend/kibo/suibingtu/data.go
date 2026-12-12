package suibingtu

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/wujianbucui"
	"maple/kibo/public"
)

const (
	breakEfficiencyPercent = 25
	affinityPercent        = 7
	entryPercent           = 14
	durationMS             = 16000
)

var initialCandidates = []string{
	wujianbucui.ID, // 无坚不摧
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("suibingtu", "碎冰兔", public.ActiveSkill{Name: "雪律", CooldownMS: 24_000}, "6星", map[string][]float64{
	"breakEfficiencyPercent":              {breakEfficiencyPercent},
	"iceSpearDamagePercent":               {57.7, 69.3, 86.6, 103.9, 115.4},
	"spearCount":                          {7},
	"iceMarks":                            {1},
	"kiboElementalDamagePercent":          {affinityPercent},
	"kiboElementalDamageReductionPercent": {affinityPercent},
	"kiboEntryAttackPercent":              {entryPercent},
	"kiboEntryBreakEfficiencyPercent":     {entryPercent},
}, newCard, initialCandidates, flashCandidates, "元素亲和", "机灵可爱")
