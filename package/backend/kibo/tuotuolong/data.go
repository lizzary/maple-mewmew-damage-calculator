package tuotuolong

import (
	"maple/kibo/factor/flash/chaofan"
	"maple/kibo/factor/flash/gancuililuo"
	"maple/kibo/factor/flash/lingqiaoconghui"
	"maple/kibo/factor/flash/xingyun"
	"maple/kibo/factor/flash/xinjirufen"
	"maple/kibo/factor/initial/boai"
	"maple/kibo/factor/initial/wenrou"
	"maple/kibo/public"
)

const (
	baseAttackPercent           = 0.9
	lightOverlimitDamagePercent = 22
	durationMS                  = 8000
)

// 震地回响的生命换算部分在本版本按每级上限结算。表内百分数采用显示值。
var extraAttackCap = []float64{4.5, 5.4, 6.8, 8.1, 9}

var initialCandidates = []string{
	wenrou.ID, // 温柔
	boai.ID,   // 博爱
}

var flashCandidates = []string{
	gancuililuo.ID,     // 干脆利落
	lingqiaoconghui.ID, // 灵巧聪慧
	xinjirufen.ID,      // 心急如焚
	xingyun.ID,         // 幸运
	chaofan.ID,         // 超凡
}

var Definition = public.Definition("tuotuolong", "驮驮龙", public.ActiveSkill{Name: "震地回响", CooldownMS: 24_000}, "3星", map[string][]float64{
	"maxLightDamagePercent":       {157.2, 188.7, 235.8, 282.9, 314.4},
	"baseAttackPercent":           {baseAttackPercent},
	"attackPer1000HPPercent":      {0.1, 0.1, 0.2, 0.2, 0.2},
	"extraAttackCapPercent":       extraAttackCap,
	"lightOverlimitDamagePercent": {lightOverlimitDamagePercent},
}, newCard, initialCandidates, flashCandidates, "折光表皮")
