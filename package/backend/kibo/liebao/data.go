package liebao

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/dalishi"
	"maple/kibo/factor/flash/quanneng"
	"maple/kibo/factor/flash/tufaqixiang"
	"maple/kibo/factor/flash/wukongburu"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/initial/danshi"
	"maple/kibo/factor/initial/lingli"
	"maple/kibo/public"
)

const (
	burnChancePercent        = public.BurnChancePercent
	burnDamagePerTickPercent = 4
	burnTickMS               = 1_000
	burnDurationMS           = public.BurnDurationMS
)

var initialCandidates = []string{
	lingli.ID, // 凌厉
	danshi.ID, // 胆识
}

var flashCandidates = []string{
	quanneng.ID,    // 全能
	wukongburu.ID,  // 无孔不入
	tufaqixiang.ID, // 突发奇想
	dalishi.ID,     // 大力士
	xingyun.ID,     // 幸运
	chaofan.ID,     // 超凡
}

var Definition = public.Definition("liebao", "烈豹", public.ActiveSkill{Name: "爆破爪", CooldownMS: 24_000}, "5星", map[string][]float64{
	"maxFireDamagePercent":     {1629, 1954.5, 2443.4, 2931.8, 3257.3},
	"burnChancePercent":        {burnChancePercent},
	"burnDamagePerTickPercent": {burnDamagePerTickPercent},
	"burnTickMs":               {burnTickMS},
	"burnDurationMs":           {burnDurationMS},
}, newCard, initialCandidates, flashCandidates, "引火体质")
