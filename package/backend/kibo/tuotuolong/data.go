package tuotuolong

import "maple/kibo/public"

const (
	baseAttackPercent           = 1.8
	lightOverlimitDamagePercent = 22
	durationMS                  = 8000
)

// 震地回响的生命换算部分在本版本按每级上限结算。表内百分数采用显示值。
var extraAttackCap = []float64{12, 14.4, 18, 21.6, 24}

var Definition = public.Definition("tuotuolong", "驮驮龙", public.ActiveSkill{Name: "震地回响", CooldownMS: 24_000}, "3星", map[string][]float64{
	"maxLightDamagePercent":       {157.2, 188.7, 235.8, 282.9, 314.4},
	"baseAttackPercent":           {baseAttackPercent},
	"attackPer1000HPPercent":      {0.6, 0.8, 1, 1.2, 1.4},
	"extraAttackCapPercent":       extraAttackCap,
	"lightOverlimitDamagePercent": {lightOverlimitDamagePercent},
}, newCard, "折光表皮")
