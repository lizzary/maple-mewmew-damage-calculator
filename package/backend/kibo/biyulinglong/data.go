package biyulinglong

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/chengcherushui"
	"maple/kibo/public"
)

const (
	breakPercent       = 25
	hpThresholdPercent = 80
	critDamagePercent  = 22
)

var initialCandidates = []string{
	chengcherushui.ID, // 澄澈如水
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("biyulinglong", "碧羽灵龙", public.ActiveSkill{Name: "碧灵激流", CooldownMS: 24_000}, "6星", map[string][]float64{
	"waterDamagePercent":     {1757, 2108.7, 2636.1, 3162.8, 3514},
	"breakEfficiencyPercent": {breakPercent},
	"hpThresholdPercent":     {hpThresholdPercent},
	"kiboCritDamagePercent":  {critDamagePercent},
	"kiboPanelPercent":       {public.DragonBloodPercent},
}, newCard, initialCandidates, flashCandidates, "心眼", "龙族血脉")
