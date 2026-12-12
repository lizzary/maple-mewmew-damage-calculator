package jingjingying

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/yuanqimanman"
	"maple/kibo/factor/initial/boai"
	"maple/kibo/factor/initial/wenrou"
	"maple/kibo/public"
)

var initialCandidates = []string{
	wenrou.ID, // 温柔
	boai.ID,   // 博爱
}

var flashCandidates = []string{
	yuanqimanman.ID, // 元气满满
	gancuililuo.ID,  // 干脆利落
	tufaqixiang.ID,  // 突发奇想
	dalishi.ID,      // 大力士
	chaofan.ID,      // 超凡
}

var Definition = public.Definition("jingjingying", "晶晶萤", public.ActiveSkill{Name: "晶萤之舞", CooldownMS: 24_000}, "3星", map[string][]float64{
	"shieldKiboMaxHPPercent":      {5},
	"healKiboMaxHPPercentPerTick": {.3, .3, .4, .5, .6},
	"finalHealKiboMaxHPPercent":   {.5, .6, .7, .9, 1},
	"traitHealKiboAttackPercent":  {27},
}, newCard, initialCandidates, flashCandidates, "治愈微光")
