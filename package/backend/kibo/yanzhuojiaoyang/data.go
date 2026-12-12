package yanzhuojiaoyang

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
	kiboOverlimitPercent = 4.5
	fireMarksConsumed    = 1
	durationMS           = 16_000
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

var Definition = public.Definition("yanzhuojiaoyang", "炎灼角羊", public.ActiveSkill{Name: "爆炎踏击", CooldownMS: 18_000}, "4星", map[string][]float64{
	"maxFireDamagePercent":       {1080.5, 1296.5, 1621, 1945, 2161},
	"kiboOverlimitPercent":       {kiboOverlimitPercent},
	"fireMarksConsumed":          {fireMarksConsumed},
	"durationMs":                 {durationMS},
	"kiboElementalDamagePercent": {public.HornPercent},
}, newCard, initialCandidates, flashCandidates, "元素之角")
