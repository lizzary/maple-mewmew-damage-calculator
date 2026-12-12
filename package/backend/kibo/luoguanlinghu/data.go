package luoguanlinghu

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
	baseCritRatePercent      = 0.9
	durationMS               = 16_000
	critDamagePercent        = 6.5
	overlimitCritRatePercent = 6.5
	furDurationMS            = 15_000
)

var extraCritRateCapPercent = []float64{4.5, 5.4, 6.8, 8.1, 9}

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

var Definition = public.Definition("luoguanlinghu", "萝冠灵狐", public.ActiveSkill{Name: "萝冠之息", CooldownMS: 24_000}, "5星", map[string][]float64{
	"woodBeamDamagePercent":             {24.3, 29.1, 36.4, 43.7, 48.6},
	"baseCritRatePercent":               {baseCritRatePercent},
	"extraCritRatePer10CritRatePercent": {0.5, 0.6, 0.8, 1, 1.2},
	"extraCritRateCapPercent":           extraCritRateCapPercent,
	"beamCount":                         {3},
	"woodMarks":                         {1},
	"durationMs":                        {durationMS},
	"critDamagePercent":                 {critDamagePercent},
	"overlimitCritRatePercent":          {overlimitCritRatePercent},
	"furDurationMs":                     {furDurationMS},
	"kiboControlImmunity":               {1},
}, newCard, initialCandidates, flashCandidates, "华贵皮毛")
