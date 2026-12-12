package caiji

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
	kiboHealMaxHPPercent = 14
	kiboAttackPercent    = 20
	durationMS           = 6_000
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

var Definition = public.Definition("caiji", "菜鸡", public.ActiveSkill{Name: "鸡飞叶跳", CooldownMS: 18_000}, "3星", map[string][]float64{
	"maxWoodDamagePercent": {364.8, 437.7, 547.2, 656.4, 729.3},
	"woodMarks":            {1},
	"kiboHealMaxHPPercent": {kiboHealMaxHPPercent},
	"kiboAttackPercent":    {kiboAttackPercent},
	"durationMs":           {durationMS},
}, newCard, initialCandidates, flashCandidates, "大叶植物")
