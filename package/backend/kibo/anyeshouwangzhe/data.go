package anyeshouwangzhe

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/fenfa"
	"maple/kibo/factor/initial/zhuanzhu"
	"maple/kibo/public"
)

const (
	leapsBeforeFinal              = 2
	darkMarksConsumed             = 1
	overlimitHits                 = 1
	kiboDefensePenetrationPercent = 12
)

var initialCandidates = []string{
	zhuanzhu.ID, // 专注
	fenfa.ID,    // 奋发
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("anyeshouwangzhe", "暗夜守望者", public.ActiveSkill{Name: "暗影收割", CooldownMS: 24_000}, "4星", map[string][]float64{
	"maxRushDarkDamagePercent":      {513.8, 616.5, 770.7, 924.8, 1027.5},
	"maxLeapDarkDamagePercent":      {266.3, 319.5, 399.4, 479.3, 532.5},
	"maxFinalDarkDamagePercent":     {307, 368.4, 460.5, 552.6, 614},
	"lostHPDamagePercent":           {16, 20, 24, 28, 32},
	"lostHPDamageCapPercent":        {244.3, 293.2, 366.5, 439.8, 488.6},
	"leapsBeforeFinal":              {leapsBeforeFinal},
	"darkMarksConsumed":             {darkMarksConsumed},
	"overlimitHits":                 {overlimitHits},
	"kiboDefensePenetrationPercent": {kiboDefensePenetrationPercent},
}, newCard, initialCandidates, flashCandidates, "锋芒毕露")
