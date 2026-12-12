package manyinhua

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
	ticks                = 5
	tickMS               = 2_000
	shieldDurationMS     = 10_000
	growthTickMS         = 1_000
	growthPerTickPercent = 0.6
	growthCapPercent     = 24
)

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

var Definition = public.Definition("manyinhua", "蔓音花", public.ActiveSkill{Name: "蔓音回响", CooldownMS: 24_000}, "2星", map[string][]float64{
	"healPerTickMaxHPPercent": {1.2, 1.4, 1.7, 2.1, 2.3},
	"shieldMaxHPPercent":      {13, 15.6, 19.5, 23.5, 26.1},
	"ticks":                   {ticks},
	"tickMs":                  {tickMS},
	"shieldDurationMs":        {shieldDurationMS},
	"growthTickMs":            {growthTickMS},
	"growthPerTickPercent":    {growthPerTickPercent},
	"growthCapPercent":        {growthCapPercent},
}, newCard, initialCandidates, flashCandidates, "光合叶片")
