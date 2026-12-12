package huoyanwei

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
	fireMarks          = 1
	kiboDefensePercent = 28
)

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

var Definition = public.Definition("huoyanwei", "火岩卫", public.ActiveSkill{Name: "爆岩护盾", CooldownMS: 24_000}, "5星", map[string][]float64{
	"maxFireDamagePercent":     {291.9, 350.1, 437.7, 525.3, 583.5},
	"counterFireDamagePercent": {194.5, 233.4, 291.8, 350.1, 389},
	"fireMarks":                {fireMarks},
	"kiboDefensePercent":       {kiboDefensePercent},
}, newCard, initialCandidates, flashCandidates, "岩甲")
