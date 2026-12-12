package keruixia

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/fengsuirenxin"
	"maple/kibo/public"
)

const (
	baseAttackPercent  = 1.5
	baseDefensePercent = 3.6
	tickMS             = 500
	ticks              = 15
)

var (
	extraAttackCap  = []float64{7.5, 9, 11.3, 13.5, 15}
	extraDefenseCap = []float64{18, 21.6, 27, 32.4, 36}
)

var initialCandidates = []string{
	fengsuirenxin.ID, // 丰穗仁心
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var Definition = public.Definition("keruixia", "柯瑞夏", public.ActiveSkill{Name: "丰收领域", CooldownMS: 24_000}, "8星", map[string][]float64{
	"baseAttackPercent":            {baseAttackPercent},
	"extraAttackCapPercent":        extraAttackCap,
	"extraAttackPer1000HPPercent":  {.2, .2, .3, .3, .4},
	"baseDefensePercent":           {baseDefensePercent},
	"extraDefenseCapPercent":       extraDefenseCap,
	"extraDefensePer1000HPPercent": {.4, .5, .7, .8, .9},
	"healKiboMaxHPPercentPerTick":  {.5, .6, .8, 1, 1.1},
	"reviveKiboBaseHPPercent":      {30},
	"selfGrowthPercentPerSecond":   {public.GrowthPerTickPercent},
	"selfGrowthCapPercent":         {public.GrowthCapPercent},
}, newCard, initialCandidates, flashCandidates, "黄金永恒", "光合叶片")
