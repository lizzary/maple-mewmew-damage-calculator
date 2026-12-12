package leiguanmao

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/congrong"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/public"
)

const elementalPercent = 14

var initialCandidates = []string{
	lingli.ID,   // 凌厉
	congrong.ID, // 从容
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("leiguanmao", "雷冠牦", public.ActiveSkill{Name: "雷冠之力", CooldownMS: 24_000}, "5星", map[string][]float64{
	"maxThunderStompDamagePercent": {798, 957.6, 1197.3, 1436.7, 1596.3},
	"thunderOrbDamagePercent":      {399.1, 478.9, 598.6, 718.3, 798.1},
	"kiboElementalDamagePercent":   {elementalPercent},
}, newCard, initialCandidates, flashCandidates, "元素之角")
