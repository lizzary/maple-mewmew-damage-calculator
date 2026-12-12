package lanyuxigeni

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/liluo"
	"maple/kibo/factor/initial/wusi"
	"maple/kibo/public"
)

const (
	breakEfficiencyPercent     = 25
	durationMS                 = 16_000
	waterDamagePerStackPercent = 2.9
	maxWaterDamagePercentBonus = 29
)

var initialCandidates = []string{
	liluo.ID, // 利落
	wusi.ID,  // 无私
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("lanyuxigeni", "蓝羽西格尼", public.ActiveSkill{Name: "羽舞旋击", CooldownMS: 24_000}, "5星", map[string][]float64{
	"breakEfficiencyPercent":     {breakEfficiencyPercent},
	"maxWaterDamagePercent":      {1757.5, 2108.5, 2636, 3162.5, 3514},
	"durationMs":                 {durationMS},
	"waterDamagePerStackPercent": {waterDamagePerStackPercent},
	"maxWaterDamagePercentBonus": {maxWaterDamagePercentBonus},
}, newCard, initialCandidates, flashCandidates, "水花四溅")
