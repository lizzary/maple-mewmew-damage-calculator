package congrong

import "maple/combat"

const (
	ID         = "congrong"
	name       = "从容"
	key        = "initial." + ID
	energy     = 8
	intervalMS = 20_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "开战首帧及此后每20秒，自身固定获得8点能量。",
	Values: map[string]float64{
		"energy":     energy,
		"intervalMs": intervalMS,
	},
}
