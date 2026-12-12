package zhudong

import "maple/combat"

const (
	ID            = "zhudong"
	name          = "逐冬"
	skillID       = 536013
	key           = "initial." + ID
	damagePercent = 20
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "对已被赋予「冰冻」效果的敌方，造成的伤害提高20%。",
	Values: map[string]float64{
		"damagePercent": damagePercent,
	},
}
