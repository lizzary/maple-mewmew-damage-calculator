package mokongqiu

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/lixing"
	"maple/kibo/factor/initial/naixin"
	"maple/kibo/public"
)

const (
	baseOverlimitPercent = 1.5
	windDamagePercent    = 9
)

var extraOverlimitCap = []float64{7.5, 9, 11.3, 13.5, 15}

var initialCandidates = []string{
	lixing.ID, // 理性
	naixin.ID, // 耐心
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("mokongqiu", "摩空球", public.ActiveSkill{Name: "摩空速运", CooldownMS: 24_000}, "3星", map[string][]float64{
	"healKiboMaxHPPercent":            {4.2, 5, 6.3, 7.5, 8.4},
	"baseOverlimitPercent":            {baseOverlimitPercent},
	"overlimitPer100OverlimitPercent": {.4, .5, .7, .8, .9},
	"extraOverlimitCapPercent":        extraOverlimitCap,
	"windDamagePercent":               {windDamagePercent},
}, newCard, initialCandidates, flashCandidates, "风压")
