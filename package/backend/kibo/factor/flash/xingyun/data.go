package xingyun

import "maple/combat"

const (
	ID   = "xingyun"
	name = "幸运"
	key  = "flash." + ID
	// 533824001 uses formula 200001: RANDOM > Z, sampled in [0, 10000).
	rollRange         = 10_000
	threshold         = 9_000
	chancePercent     = (rollRange - threshold - 1) * 100.0 / rollRange
	overlimitPercent  = 30
	critDamagePercent = 30
	durationMS        = 10_000
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, New: newCard,
	Description: "施放特技或奇波技能时，有 9.99% 概率使自身超限强度和暴击伤害各提高 30%，持续 10 秒。",
	Values: map[string]float64{
		"chancePercent":     chancePercent,
		"overlimitPercent":  overlimitPercent,
		"critDamagePercent": critDamagePercent,
		"durationMs":        durationMS,
	},
}
