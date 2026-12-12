package yanlinglong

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
	feathers          = 7
	fireMarksConsumed = 1
	overlimitHits     = 1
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

var Definition = public.Definition("yanlinglong", "焰翎龙", public.ActiveSkill{Name: "焰翎利箭", CooldownMS: 24_000}, "4星", map[string][]float64{
	"fireDamagePerFeatherPercent":   {232.7, 279.2, 349, 418.8, 465.4},
	"feathers":                      {feathers},
	"fireMarksConsumed":             {fireMarksConsumed},
	"overlimitHits":                 {overlimitHits},
	"kiboDefensePenetrationPercent": {public.FirstFangPercent},
	"penetrationDurationMs":         {public.FirstFangDurationMS},
}, newCard, initialCandidates, flashCandidates, "先制之牙")
