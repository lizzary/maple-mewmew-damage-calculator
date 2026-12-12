package senfufu

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/yonggan"
	"maple/kibo/public"
)

const (
	entryPercent      = 14
	critDamagePercent = 9
)

var initialCandidates = []string{
	yonggan.ID, // 勇敢
	danshi.ID,  // 胆识
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("senfufu", "森浮浮", public.ActiveSkill{Name: "荆棘领域", CooldownMS: 24_000}, "5星", map[string][]float64{
	"seedDamagePercent":          {21.9, 26.3, 32.9, 39.4, 43.8},
	"thornDamagePercent":         {49.3, 59.1, 73.9, 88.7, 98.6},
	"seedCount":                  {15},
	"selfCritDamagePercent":      {critDamagePercent},
	"entryAttackAndBreakPercent": {entryPercent},
}, newCard, initialCandidates, flashCandidates, "机灵可爱")
