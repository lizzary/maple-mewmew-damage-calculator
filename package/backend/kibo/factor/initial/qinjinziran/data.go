package qinjinziran

import "maple/combat"

const (
	ID             = "qinjinziran"
	name           = "亲近自然"
	key            = "initial." + ID
	defensePercent = 10
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "自身防御力提高10%。",
	Values: map[string]float64{
		"defensePercent": defensePercent,
	},
}
