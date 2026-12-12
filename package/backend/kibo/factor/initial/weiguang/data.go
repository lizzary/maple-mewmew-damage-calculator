package weiguang

import "maple/combat"

const (
	ID                     = "weiguang"
	name                   = "威光"
	skillID                = 536029
	key                    = "initial." + ID
	damagePercent          = 12
	elementalDamagePercent = 12
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身造成的伤害提高12%，全属性伤害提高12%。",
	Values: map[string]float64{
		"damagePercent":          damagePercent,
		"elementalDamagePercent": elementalDamagePercent,
	},
}
