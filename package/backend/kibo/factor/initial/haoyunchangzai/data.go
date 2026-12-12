package haoyunchangzai

import "maple/combat"

const (
	ID                = "haoyunchangzai"
	name              = "好运常在"
	skillID           = 536006
	key               = "initial." + ID
	critDamagePercent = 30
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "友方全体造成的暴击伤害提高30%。该效果不可叠加。",
	Values: map[string]float64{
		"critDamagePercent": critDamagePercent,
	},
}
