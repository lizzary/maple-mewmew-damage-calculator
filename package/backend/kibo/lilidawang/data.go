package lilidawang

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
	seeds                 = 5
	ripenMS               = 5_000
	traitHealMaxHPPercent = 15
	critRatePercent       = 4
	traitDurationMS       = 5_000
)

var ripeEnergyPercent = []float64{2, 2.4, 3, 3.6, 4}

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

var Definition = public.Definition("lilidawang", "粒粒大王", public.ActiveSkill{Name: "播种季节", CooldownMS: 30_000}, "5星", map[string][]float64{
	"unripeEnergyPercent":    {1, 1.2, 1.5, 1.8, 2},
	"unripeHealMaxHPPercent": {0.7, 0.9, 1.1, 1.3, 1.4},
	"ripeEnergyPercent":      ripeEnergyPercent,
	"ripeHealMaxHPPercent":   {0.9, 1.1, 1.4, 1.7, 1.9},
	"seeds":                  {seeds},
	"ripenMs":                {ripenMS},
	"traitHealMaxHPPercent":  {traitHealMaxHPPercent},
	"critRatePercent":        {critRatePercent},
	"traitDurationMs":        {traitDurationMS},
}, newCard, initialCandidates, flashCandidates, "振奋谷粒")
