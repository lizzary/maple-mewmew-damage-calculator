package lanjingci

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/kailang"
	"maple/kibo/factor/initial/kaixinguo"
	"maple/kibo/factor/initial/laladui"
	"maple/kibo/public"
)

const (
	baseAttackReductionPercent = 1.5
	spikeDurationMS            = 5_000
	durationMS                 = 16_000
	overlimitPerStackPercent   = 1.3
	crystalDurationMS          = 30_000
	maxStacks                  = 10
)

var extraAttackReductionCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}

var initialCandidates = []string{
	kaixinguo.ID, // 开心果
	kailang.ID,   // 开朗
	laladui.ID,   // 啦啦队
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("lanjingci", "蓝晶刺", public.ActiveSkill{Name: "蓝晶旋转", CooldownMS: 24_000}, "4星", map[string][]float64{
	"maxIceDamagePercent":                     {424.8, 509.6, 637.2, 764.4, 849.2},
	"explosionIceDamagePercent":               {121.3, 145.6, 182, 218.4, 242.7},
	"iceDamagePerSpikePercent":                {133.5, 160.2, 200.2, 240.2, 266.9},
	"baseAttackReductionPercent":              {baseAttackReductionPercent},
	"extraAttackReductionPer100AttackPercent": {0.2, 0.3, 0.4, 0.5, 0.5},
	"extraAttackReductionCapPercent":          extraAttackReductionCapPercent,
	"spikeDurationMs":                         {spikeDurationMS},
	"durationMs":                              {durationMS},
	"overlimitPerStackPercent":                {overlimitPerStackPercent},
	"crystalDurationMs":                       {crystalDurationMS},
	"maxStacks":                               {maxStacks},
}, newCard, initialCandidates, flashCandidates, "蓄能结晶")
