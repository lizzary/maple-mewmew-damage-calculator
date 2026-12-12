package guore

import "maple/combat"

const (
	ID                = "guore"
	name              = "过热"
	skillID           = 536024
	key               = "initial." + ID
	fireDamagePercent = 10
	critDamagePercent = 15
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身造成的火属性伤害提高10%，暴击伤害提高15%。",
	Values: map[string]float64{
		"fireDamagePercent": fireDamagePercent,
		"critDamagePercent": critDamagePercent,
	},
}
