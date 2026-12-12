package luoxingmao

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

var Definition = public.Definition("luoxingmao", "落星猫", public.ActiveSkill{Name: "星光璀璨", CooldownMS: 18_000}, "4星", map[string][]float64{
	"boltDamagePercent":      {40.7, 48.9, 61.1, 73.3, 81.4},
	"finalBoltDamagePercent": {488.6, 586.4, 733, 879.6, 977.3},
	"baseBoltCount":          {6}, "extraBoltsPerStack": {6}, "maxStarlightStacks": {2},
}, newCard, initialCandidates, flashCandidates, "星光")
