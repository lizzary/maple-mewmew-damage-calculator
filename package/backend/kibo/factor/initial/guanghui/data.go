package guanghui

import "maple/combat"

const (
	ID                 = "guanghui"
	name               = "光辉"
	key                = "initial." + ID
	lightDamagePercent = 20
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "自身造成的光属性伤害提高20%。",
	Values: map[string]float64{
		"lightDamagePercent": lightDamagePercent,
	},
}
