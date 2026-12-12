package lanyinhua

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
	baseWindDamagePercent = 0.5
	ticks                 = 4
	tickMS                = 2_000
	maxStacks             = 3
	durationMS            = 4_000
)

// 500125001 的三级上限为 377 基点，图鉴显示 3.8%。
var extraWindDamageCapPercent = []float64{2.5, 3, 3.77, 4.5, 5}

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

var Definition = public.Definition("lanyinhua", "岚音花", public.ActiveSkill{Name: "飞绒漫舞", CooldownMS: 24_000}, "2星", map[string][]float64{
	"baseWindDamagePercent":                 {baseWindDamagePercent},
	"extraWindDamagePer100OverlimitPercent": {0.1, 0.2, 0.2, 0.3, 0.3},
	"extraWindDamageCapPercent":             extraWindDamageCapPercent,
	"ticks":                                 {ticks},
	"tickMs":                                {tickMS},
	"maxStacks":                             {maxStacks},
	"durationMs":                            {durationMS},
	"kiboCritDamagePercent":                 {public.FlowerCritDamagePercent},
	"overlimitPercent":                      {public.FlowerOverlimitPercent},
}, newCard, initialCandidates, flashCandidates, "花灵")
