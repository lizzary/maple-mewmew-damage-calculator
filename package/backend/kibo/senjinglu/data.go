package senjinglu

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
	"maple/kibo/factor/initial/laladui"
	"maple/kibo/public"
)

const (
	baseAttackPercent        = 0.9
	bindDurationMS           = 5_000
	durationMS               = 8_000
	overlimitCritRatePercent = 7
	blessingDurationMS       = 20_000
)

var extraAttackCapPercent = []float64{4.5, 5.4, 6.8, 8.1, 9}

var initialCandidates = []string{
	kaixinguo.ID, // 开心果
	kailang.ID,   // 开朗
	laladui.ID,   // 啦啦队
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("senjinglu", "森境鹿", public.ActiveSkill{Name: "森境束缚", CooldownMS: 18_000}, "4星", map[string][]float64{
	"woodDamagePerHitPercent":        {17.8, 21.4, 26.7, 32.1, 35.6},
	"baseAttackPercent":              {baseAttackPercent},
	"extraAttackPer100AttackPercent": {0.1, 0.2, 0.2, 0.3, 0.3},
	"extraAttackCapPercent":          extraAttackCapPercent,
	"hitCount":                       {2},
	"woodMarks":                      {1},
	"bindDurationMs":                 {bindDurationMS},
	"durationMs":                     {durationMS},
	"overlimitCritRatePercent":       {overlimitCritRatePercent},
	"blessingDurationMs":             {blessingDurationMS},
}, newCard, initialCandidates, flashCandidates, "森林祝福")
