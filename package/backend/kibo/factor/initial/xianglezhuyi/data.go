package xianglezhuyi

import "maple/combat"

const (
	ID             = "xianglezhuyi"
	name           = "享乐主义"
	skillID        = 536002
	key            = "initial." + ID
	defensePercent = -4.2
	damagePercent  = 25
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身防御力降低4.2%，造成的伤害提高25%。",
	Values: map[string]float64{
		"defensePercent": defensePercent,
		"damagePercent":  damagePercent,
	},
}
