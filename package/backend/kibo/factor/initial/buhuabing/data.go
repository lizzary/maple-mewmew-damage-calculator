package buhuabing

import "maple/combat"

const (
	ID                 = "buhuabing"
	name               = "不化冰"
	key                = "initial." + ID
	iceDamagePercent   = 20
	earthDamagePercent = 20
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "自身造成的冰与地属性伤害提高20%。",
	Values: map[string]float64{
		"iceDamagePercent":   iceDamagePercent,
		"earthDamagePercent": earthDamagePercent,
	},
}
