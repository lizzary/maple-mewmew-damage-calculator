package jiadu

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
	"maple/kibo/public"
)

const (
	baseDefensePercent = 3.6
	durationMS         = 15_000
	earthMarks         = 1
)

var extraDefenseCapPercent = []float64{18, 21.6, 27, 32.4, 36}

var initialCandidates = []string{
	kaixinguo.ID, // 开心果
	kailang.ID,   // 开朗
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("jiadu", "加杜", public.ActiveSkill{Name: "援护之域", CooldownMS: 24_000}, "3星", map[string][]float64{
	"baseDefensePercent":               {baseDefensePercent},
	"extraDefensePer100DefensePercent": {1.8, 2.3, 2.9, 3.6, 4.1},
	"extraDefenseCapPercent":           extraDefenseCapPercent,
	"durationMs":                       {durationMS},
	"earthMarks":                       {earthMarks},
	"fireAndThunderDamageTakenPercent": {public.FurWeaknessPercent},
	"otherDamageReductionPercent":      {public.FurReductionPercent},
}, newCard, initialCandidates, flashCandidates, "厚实毛发")
