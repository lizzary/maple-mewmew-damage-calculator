package xingyun

import "maple/combat"

const (
	ID                = "xingyun"
	name              = "幸运"
	skillID           = 533824
	key               = "flash." + ID
	chancePercent     = 30
	overlimitPercent  = 55
	critDamagePercent = 55
	durationMS        = 10_000
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "施放特技或奇波技能时，有 30% 概率使自身超限强度和暴击伤害各提高 55%，持续 10 秒。",
	Values: map[string]float64{
		"chancePercent":     chancePercent,
		"overlimitPercent":  overlimitPercent,
		"critDamagePercent": critDamagePercent,
		"durationMs":        durationMS,
	},
}
