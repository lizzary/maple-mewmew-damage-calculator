package boai

import "maple/combat"

const (
	ID               = "boai"
	name             = "博爱"
	skillID          = 532103
	key              = "initial." + ID
	healMaxHPPercent = 2
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身施放奇波特技时，恢复友方全体各自生命值上限2%的生命值。",
	Values: map[string]float64{
		"healMaxHPPercent": healMaxHPPercent,
	},
}
