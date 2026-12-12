package murongtu

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
	"maple/kibo/public"
)

const (
	ticks  = 5
	tickMS = 1_000
)

var initialCandidates = []string{
	kaixinguo.ID, // 开心果
	kailang.ID,   // 开朗
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var Definition = public.Definition("murongtu", "目绒兔", public.ActiveSkill{Name: "紧急治疗", CooldownMS: 24_000}, "3星", map[string][]float64{
	"healPerTickAttackPercent": {16.3, 19.5, 24.4, 29.3, 32.6},
	"healingReceivedPercent":   {public.WarmthPercent},
	"ticks":                    {ticks},
	"tickMs":                   {tickMS},
}, newCard, initialCandidates, flashCandidates, "暖绒绒")
