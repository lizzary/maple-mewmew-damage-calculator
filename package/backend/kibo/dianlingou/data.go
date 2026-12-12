package dianlingou

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/jiejian"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/public"
)

const (
	maxHits              = 8
	thunderMarksConsumed = 1
	shockStacks          = 10
	paralysisIntervalMS  = 3_000
	paralysisDurationMS  = 9_000
)

var initialCandidates = []string{
	lingli.ID,  // 凌厉
	jiejian.ID, // 节俭
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("dianlingou", "电灵偶", public.ActiveSkill{Name: "惊骇雷环", CooldownMS: 24_000}, "1星", map[string][]float64{
	"thunderDamagePerHitPercent": {223.6, 268.3, 335.4, 402.4, 447.2},
	"maxHits":                    {maxHits},
	"thunderMarksConsumed":       {thunderMarksConsumed},
	"shockStacks":                {shockStacks},
	"paralysisIntervalMs":        {paralysisIntervalMS},
	"paralysisDurationMs":        {paralysisDurationMS},
	"energyRechargePercent":      {public.EnergyBodyPercent},
}, newCard, initialCandidates, flashCandidates, "能量体")
