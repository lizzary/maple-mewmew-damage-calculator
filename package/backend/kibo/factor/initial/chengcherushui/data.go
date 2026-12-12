package chengcherushui

import "maple/combat"

const (
	ID                 = "chengcherushui"
	name               = "澄澈如水"
	skillID            = 536018
	key                = "initial." + ID
	waterDamagePercent = 20
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身造成的水属性伤害提高20%。",
	Values: map[string]float64{
		"waterDamagePercent": waterDamagePercent,
	},
}
