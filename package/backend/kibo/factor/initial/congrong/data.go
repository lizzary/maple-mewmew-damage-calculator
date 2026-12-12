package congrong

import "maple/combat"

const (
	ID         = "congrong"
	name       = "从容"
	skillID    = 532079
	key        = "initial." + ID
	energy     = 8
	intervalMS = 20_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身每20秒获得8点能量。",
	Values: map[string]float64{
		"energy":     energy,
		"intervalMs": intervalMS,
	},
}
