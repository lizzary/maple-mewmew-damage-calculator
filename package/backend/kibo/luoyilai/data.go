package luoyilai

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/public"
)

const (
	vulnerabilityPerHitPercent = 1.4
	maxStacks                  = 10
	durationMS                 = 24000
)

var initialCandidates = []string{
	danshi.ID, // 胆识
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("luoyilai", "洛伊莱", public.ActiveSkill{Name: "光耀连袭", CooldownMS: 24_000}, "5星", map[string][]float64{
	"maxLightDamagePercent":           {410.4, 494.8, 619.6, 740.4, 824.8},
	"lightVulnerabilityPerHitPercent": {vulnerabilityPerHitPercent},
	"maxVulnerabilityStacks":          {maxStacks},
}, newCard, initialCandidates, flashCandidates, "神圣惩戒")
