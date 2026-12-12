package yanzongbazhu

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/jiejian"
	"maple/kibo/factor/initial/liluo"
	"maple/kibo/factor/initial/wusi"
	"maple/kibo/public"
)

const (
	breakTakenPercent = 25
	durationMS        = 16000
)

var initialCandidates = []string{
	liluo.ID,   // 利落
	wusi.ID,    // 无私
	jiejian.ID, // 节俭
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	wukongburu.ID,      // 无孔不入
	lingqiaoconghui.ID, // 灵巧聪慧
	quanneng.ID,        // 全能
	xinjirufen.ID,      // 心急如焚
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("yanzongbazhu", "炎鬃霸主", public.ActiveSkill{Name: "烈焰滚滚", CooldownMS: 18_000}, "5星", map[string][]float64{
	"fireDamagePerRollHitPercent": {274.6, 329.5, 411.8, 494.2, 549.1},
	"maxFireSlamDamagePercent":    {823.6, 988.4, 1235.6, 1482.4, 1647.2},
	"breakTakenPercent":           {breakTakenPercent},
	"kiboBurnChancePercent":       {public.BurnChancePercent},
	"kiboBurnPerSecondPercent":    {4},
	"kiboBurnDurationSeconds":     {public.BurnDurationMS / 1000},
}, newCard, initialCandidates, flashCandidates, "引火体质")
