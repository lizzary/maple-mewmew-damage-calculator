package helidashi

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/yonggan"
	"maple/kibo/public"
)

const (
	breakEfficiencyPercent    = 25
	durationMS                = 16_000
	kiboAttackPerStackPercent = 1
	kiboBreakPerStackPercent  = 3
	maxStacks                 = 5
)

var initialCandidates = []string{
	yonggan.ID, // 勇敢
	danshi.ID,  // 胆识
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("helidashi", "河狸大师", public.ActiveSkill{Name: "大师狸击", CooldownMS: 24_000}, "5星", map[string][]float64{
	"breakEfficiencyPercent":    {breakEfficiencyPercent},
	"maxWaterDamagePercent":     {1757.2, 2108.6, 2635.8, 3162.8, 3514.2},
	"durationMs":                {durationMS},
	"kiboAttackPerStackPercent": {kiboAttackPerStackPercent},
	"kiboBreakPerStackPercent":  {kiboBreakPerStackPercent},
	"maxStacks":                 {maxStacks},
}, newCard, initialCandidates, flashCandidates, "驭水天赋")
