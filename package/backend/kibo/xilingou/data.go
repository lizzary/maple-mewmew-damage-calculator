package xilingou

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/buqubunao"
	"maple/kibo/factor/initial/jianren"
	"maple/kibo/public"
)

const (
	healingReceivedPercent = 4
	waterMarks             = 1
	ticks                  = 5
	tickMS                 = 2_000
	durationMS             = 16_000
	cleanseIntervalMS      = 20_000
	cleanseCount           = 1
)

var healPerTickMaxHPPercent = []float64{0.7, 0.8, 1, 1.2, 1.4}

var initialCandidates = []string{
	jianren.ID,   // 坚韧
	buqubunao.ID, // 不屈不挠
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var Definition = public.Definition("xilingou", "汐灵偶", public.ActiveSkill{Name: "潮汐涟漪", CooldownMS: 24_000}, "1星", map[string][]float64{
	"initialHealMaxHPPercent": {3.4, 4.1, 5.1, 6.1, 6.8},
	"healPerTickMaxHPPercent": healPerTickMaxHPPercent,
	"healingReceivedPercent":  {healingReceivedPercent},
	"waterMarks":              {waterMarks},
	"ticks":                   {ticks},
	"tickMs":                  {tickMS},
	"durationMs":              {durationMS},
	"cleanseIntervalMs":       {cleanseIntervalMS},
	"cleanseCount":            {cleanseCount},
}, newCard, initialCandidates, flashCandidates, "自清洁")
