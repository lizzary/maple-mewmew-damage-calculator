package xingyao

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/factor/initial/yukuai"
	"maple/kibo/public"
)

const (
	jets                   = 8
	largeJets              = 3
	waterMarksConsumed     = 1
	overlimitHits          = 1
	kiboWaterDamagePercent = 14
)

var initialCandidates = []string{
	lingli.ID, // 凌厉
	yukuai.ID, // 愉快
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("xingyao", "星鳐", public.ActiveSkill{Name: "水流激涌", CooldownMS: 24_000}, "4星", map[string][]float64{
	"waterDamagePerJetPercent":      {135.7, 162.9, 203.6, 244.3, 271.5},
	"maxLargeJetWaterDamagePercent": {1357.3, 1629, 2035.9, 2443.2, 2714.9},
	"jets":                          {jets},
	"largeJets":                     {largeJets},
	"waterMarksConsumed":            {waterMarksConsumed},
	"overlimitHits":                 {overlimitHits},
	"kiboWaterDamagePercent":        {kiboWaterDamagePercent},
}, newCard, initialCandidates, flashCandidates, "蓄水喉")
