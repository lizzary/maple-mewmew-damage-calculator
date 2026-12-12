package sirong

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/mengmengtianxin"
	"maple/kibo/public"
)

var initialCandidates = []string{
	mengmengtianxin.ID, // 萌萌甜心
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("sirong", "丝绒", public.ActiveSkill{Name: "绒心光线", CooldownMS: 24_000}, "9星", map[string][]float64{
	"maxLightDamagePercent":   {1759.2, 2110.8, 2638.8, 3166.4, 3518},
	"kiboAttackPerHitPercent": {1.8},
	"maxAttackStacks":         {20},
	"kiboSkillDamagePercent":  {80},
	"kiboEnergyPerMarkGain":   {1},
}, newCard, initialCandidates, flashCandidates, "温暖绒毛", "聚能花纹")
