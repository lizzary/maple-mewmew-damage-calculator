package chaodaoti

import "maple/combat"

const (
	ID                      = "chaodaoti"
	name                    = "超导体"
	skillID                 = 536031
	key                     = "initial." + ID
	overlimitFlat           = 110
	woodReductionPercent    = 10
	thunderReductionPercent = 10
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身超限强度提高110点，受到的木属性伤害与雷属性伤害降低10%。",
	Values: map[string]float64{
		"overlimitFlat":           overlimitFlat,
		"woodReductionPercent":    woodReductionPercent,
		"thunderReductionPercent": thunderReductionPercent,
	},
}
