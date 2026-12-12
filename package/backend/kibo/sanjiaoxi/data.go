package sanjiaoxi

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/wanqiangdouzhi"
	"maple/kibo/public"
)

var initialCandidates = []string{
	wanqiangdouzhi.ID, // 顽强斗志
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("sanjiaoxi", "三角蜥", public.ActiveSkill{Name: "砸地锤击", CooldownMS: 24_000}, "5星", map[string][]float64{
	"maxEarthDamagePercent":          {1628.7, 1954.5, 2443.2, 2931.9, 3257.7},
	"kiboAttackAgainstBrokenPercent": {public.HunterAttackPercent},
}, newCard, initialCandidates, flashCandidates, "资深猎手")
