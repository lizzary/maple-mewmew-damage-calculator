package jianren

import "maple/combat"

const (
	ID                     = "jianren"
	name                   = "坚韧"
	key                    = "initial." + ID
	healingReceivedPercent = 3.2
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "友方全体受治疗效果提高3.2%。",
	Values: map[string]float64{
		"healingReceivedPercent": healingReceivedPercent,
	},
}
