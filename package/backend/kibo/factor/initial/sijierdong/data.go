package sijierdong

import "maple/combat"

const (
	ID            = "sijierdong"
	name          = "伺机而动"
	skillID       = 536019
	key           = "initial." + ID
	damagePercent = 20
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身对已被赋予持续伤害效果的敌方，造成的伤害提高20%。",
	Values: map[string]float64{
		"damagePercent": damagePercent,
	},
}
