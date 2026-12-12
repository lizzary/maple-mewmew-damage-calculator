package shuangrenlang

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

var Definition = public.Definition("shuangrenlang", "霜刃狼", public.ActiveSkill{Name: "霜刃横扫", CooldownMS: 18_000}, "4星", map[string][]float64{
	"maxIceDamagePercent":           {1152.3, 1382.7, 1728.3, 2074.2, 2304.6},
	"kiboDefensePenetrationPercent": {public.FirstFangPercent},
	"penetrationDurationMs":         {public.FirstFangDurationMS},
}, newCard, initialCandidates, flashCandidates, "先制之牙")
