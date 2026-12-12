package yuehua

import "maple/combat"

const (
	ID                 = "yuehua"
	name               = "月华"
	skillID            = 536022
	key                = "initial." + ID
	lightDamagePercent = 20
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "友方全体造成的光属性伤害提高20%。该效果不可叠加。",
	Values: map[string]float64{
		"lightDamagePercent": lightDamagePercent,
	},
}
