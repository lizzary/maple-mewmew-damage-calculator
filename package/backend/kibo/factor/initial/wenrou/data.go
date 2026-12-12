package wenrou

import "maple/combat"

const (
	ID                  = "wenrou"
	name                = "温柔"
	skillID             = 532088
	key                 = "initial." + ID
	healingBonusPercent = 20
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身施放奇波特技进行治疗时，造成的治疗效果提高20%。",
	Values: map[string]float64{
		"healingBonusPercent": healingBonusPercent,
	},
}
