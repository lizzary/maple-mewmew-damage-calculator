package leiyujiaojia

import "maple/combat"

const (
	ID                   = "leiyujiaojia"
	name                 = "雷雨交加"
	key                  = "initial." + ID
	waterDamagePercent   = 10
	thunderDamagePercent = 10
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "自身造成的水与雷属性伤害提高10%。",
	Values: map[string]float64{
		"waterDamagePercent":   waterDamagePercent,
		"thunderDamagePercent": thunderDamagePercent,
	},
}
