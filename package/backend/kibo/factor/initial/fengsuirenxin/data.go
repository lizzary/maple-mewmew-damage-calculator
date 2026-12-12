package fengsuirenxin

import "maple/combat"

const (
	ID                     = "fengsuirenxin"
	name                   = "丰穗仁心"
	skillID                = 536012
	key                    = "initial." + ID
	healingReceivedPercent = 20
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "友方全体受治疗效果提高20%。该效果不可叠加。",
	Values: map[string]float64{
		"healingReceivedPercent": healingReceivedPercent,
	},
}
