package wujuwushu

import "maple/combat"

const (
	ID                = "wujuwushu"
	name              = "无拘无束"
	skillID           = 536017
	key               = "initial." + ID
	windDamagePercent = 20
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身与搭档造成的风属性伤害提高20%。",
	Values: map[string]float64{
		"windDamagePercent": windDamagePercent,
	},
}
