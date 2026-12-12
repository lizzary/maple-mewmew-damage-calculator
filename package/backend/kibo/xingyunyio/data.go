package xingyunyio

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/xingguangyinli"
	"maple/kibo/public"
)

const (
	maxNebulaStacks          = 10
	nebulaDurationMS         = 12_000
	chaosChancePercent       = 20
	baseAttackPercent        = 1.5
	partnerDarkDamagePercent = 14
)

var extraAttackCapPercent = []float64{7.5, 9, 11.3, 13.5, 15}
var vulnerabilityPercent = []float64{0.8, 1, 1.2, 1.4, 1.6}

var initialCandidates = []string{
	xingguangyinli.ID, // 星光引力
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("xingyunyio", "星云伊欧", public.ActiveSkill{Name: "星云连射", CooldownMS: 18_000}, "9星", map[string][]float64{
	"missileDamagePercent":     {77.3, 92.7, 115.9, 139.1, 154.6},
	"vortexDamagePercent":      {773.1, 927, 1159.2, 1391.4, 1545.3},
	"explosionDamagePercent":   {386.4, 463.7, 579.6, 695.6, 772.9},
	"baseAttackPercent":        {baseAttackPercent},
	"extraAttackPer100Percent": {0.2, 0.3, 0.4, 0.5, 0.5},
	"extraAttackCapPercent":    extraAttackCapPercent,
	"vulnerabilityPercent":     vulnerabilityPercent,
	"maxNebulaStacks":          {maxNebulaStacks},
	"partnerDarkDamagePercent": {partnerDarkDamagePercent},
	"chaosChancePercent":       {chaosChancePercent},
}, newCard, initialCandidates, flashCandidates, "幽暗氛围", "混沌星云")
