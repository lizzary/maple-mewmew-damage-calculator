package yuezhanyueyong

import "maple/combat"

const (
	ID                = "yuezhanyueyong"
	name              = "越战越勇"
	skillID           = 533820
	key               = "flash." + ID
	critDamagePercent = 10
	maxStacks         = 5
	durationMS        = 10_000
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "每次施放技能使搭档暴击伤害 +10%，最多 5 层，持续 10 秒。",
	Values: map[string]float64{
		"critDamagePercent": critDamagePercent,
		"maxStacks":         maxStacks,
		"durationMs":        durationMS,
	},
}
