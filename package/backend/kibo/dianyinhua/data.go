package dianyinhua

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
	baseThunderDamagePercent = 1.5
	durationMS               = 16_000
)

var extraThunderDamageCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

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

var Definition = public.Definition("dianyinhua", "电音花", public.ActiveSkill{Name: "雷音乐章", CooldownMS: 24_000}, "2星", map[string][]float64{
	"baseThunderDamagePercent":                 {baseThunderDamagePercent},
	"extraThunderDamagePer100OverlimitPercent": {0.4, 0.5, 0.7, 0.8, 0.9},
	"extraThunderDamageCapPercent":             extraThunderDamageCapPercent,
	"thunderMarks":                             {1},
	"durationMs":                               {durationMS},
	"kiboCritDamagePercent":                    {public.FlowerCritDamagePercent},
	"overlimitPercent":                         {public.FlowerOverlimitPercent},
}, newCard, initialCandidates, flashCandidates, "花灵")
