package yuezhanyueyong

import "maple/combat"

const (
	ID                = "yuezhanyueyong"
	name              = "越战越勇"
	key               = "flash." + ID
	critDamagePercent = 10
	maxStacks         = 5
	durationMS        = 10_000
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, New: newCard,
	Description: "每次施放技能使搭档暴击伤害 +10%，最多 5 层，持续 10 秒。",
	Values: map[string]float64{
		"critDamagePercent": critDamagePercent,
		"maxStacks":         maxStacks,
		"durationMs":        durationMS,
	},
}
