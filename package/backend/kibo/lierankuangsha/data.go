package lierankuangsha

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/fenfa"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/public"
)

const (
	lowHeatPercent  = 5
	highHeatPercent = 10
)

var initialCandidates = []string{
	lingli.ID, // 凌厉
	fenfa.ID,  // 奋发
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("lierankuangsha", "猎燃狂鲨", public.ActiveSkill{Name: "潜行狂鲨", CooldownMS: 16_000}, "5星", map[string][]float64{
	"maxSlashDamagePercent":   {543, 651.6, 814.4, 977.2, 1085.8},
	"maxImpactDamagePercent":  {814.2, 977.4, 1221.6, 1465.8, 1629},
	"waterMarks":              {1},
	"lowHeatCritRatePercent":  {lowHeatPercent},
	"highHeatCritRatePercent": {highHeatPercent},
}, newCard, initialCandidates, flashCandidates, "蓄力燃烧")
