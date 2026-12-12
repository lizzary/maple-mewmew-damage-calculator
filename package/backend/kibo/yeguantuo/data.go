package yeguantuo

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/buqubunao"
	"maple/kibo/factor/initial/jianren"
	"maple/kibo/public"
)

const (
	durationMS     = 10_000
	healCooldownMS = 500
)

var initialCandidates = []string{
	jianren.ID,   // 坚韧
	buqubunao.ID, // 不屈不挠
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("yeguantuo", "叶冠驼", public.ActiveSkill{Name: "治愈守护", CooldownMS: 24_000}, "2星", map[string][]float64{
	"healMaxHPPercent":                 {3.3, 3.9, 4.9, 5.9, 6.5},
	"durationMs":                       {durationMS},
	"healCooldownMs":                   {healCooldownMS},
	"fireAndThunderDamageTakenPercent": {public.FurWeaknessPercent},
	"otherDamageReductionPercent":      {public.FurReductionPercent},
}, newCard, initialCandidates, flashCandidates, "厚实毛发")
