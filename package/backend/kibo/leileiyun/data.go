package leileiyun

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
	baseThunderVulnerabilityPercent = 1.5
	durationMS                      = 16_000
	critDamagePercent               = 22
)

var extraThunderVulnerabilityCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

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

var Definition = public.Definition("leileiyun", "雷雷云", public.ActiveSkill{Name: "雷云种子", CooldownMS: 30_000}, "3星", map[string][]float64{
	"thunderDamagePerTickPercent":                  {387.6, 465.1, 581.4, 697.7, 775.2},
	"baseThunderVulnerabilityPercent":              {baseThunderVulnerabilityPercent},
	"extraThunderVulnerabilityPer100AttackPercent": {0.2, 0.3, 0.4, 0.5, 0.5},
	"extraThunderVulnerabilityCapPercent":          extraThunderVulnerabilityCapPercent,
	"tickMs":                                       {4_000},
	"maxTicks":                                     {5},
	"durationMs":                                   {durationMS},
	"critDamagePercent":                            {critDamagePercent},
}, newCard, initialCandidates, flashCandidates, "蓄变电芯")
