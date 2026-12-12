package rongyishu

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
	orbs                   = 5
	orbDurationMS          = 10_000
	thunderMarksConsumed   = 1
	overlimitHits          = 1
	kiboSkillDamagePercent = 80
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

var Definition = public.Definition("rongyishu", "绒翼鼠", public.ActiveSkill{Name: "过载放电", CooldownMS: 24_000}, "4星", map[string][]float64{
	"maxThunderDamagePercent":       {651.7, 781.9, 977.1, 1172.4, 1303.4},
	"maxThunderDamagePerOrbPercent": {855.4, 1026.2, 1282.4, 1539.2, 1710.2},
	"orbs":                          {orbs},
	"orbDurationMs":                 {orbDurationMS},
	"thunderMarksConsumed":          {thunderMarksConsumed},
	"overlimitHits":                 {overlimitHits},
	"kiboSkillDamagePercent":        {kiboSkillDamagePercent},
}, newCard, initialCandidates, flashCandidates, "温暖绒毛")
