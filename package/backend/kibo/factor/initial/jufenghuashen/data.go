package jufenghuashen

import "maple/combat"

const (
	ID                = "jufenghuashen"
	name              = "飓风化身"
	skillID           = 536007
	key               = "initial." + ID
	windDamagePercent = 20
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身造成的风属性伤害提高20%。",
	Values: map[string]float64{
		"windDamagePercent": windDamagePercent,
	},
}
