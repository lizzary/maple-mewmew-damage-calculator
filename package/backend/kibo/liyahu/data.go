package liyahu

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/kaixinguo"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/public"
)

const brokenCritDamagePercent = 32
const critPercent = 2.5

var initialCandidates = []string{
	lingli.ID,    // 凌厉
	kaixinguo.ID, // 开心果
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("liyahu", "利牙虎", public.ActiveSkill{Name: "冰牙横扫", CooldownMS: 18_000}, "5星", map[string][]float64{
	"maxSweepDamagePercent":       {1133.8, 1360.2, 1699.8, 2040, 2266.8},
	"selfCritRatePercent":         {critPercent},
	"selfBrokenCritDamagePercent": {brokenCritDamagePercent},
}, newCard, initialCandidates, flashCandidates, "獠牙")
