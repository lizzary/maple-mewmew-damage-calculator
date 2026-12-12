package kailang

import "maple/combat"

const (
	ID                = "kailang"
	name              = "开朗"
	skillID           = 532082
	key               = "initial." + ID
	attackPercent     = 2
	critRatePercent   = 2
	critDamagePercent = 3
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "友方全体攻击力提高2%，暴击率提高2%，造成暴击伤害提高3%。",
	Values: map[string]float64{
		"attackPercent":     attackPercent,
		"critRatePercent":   critRatePercent,
		"critDamagePercent": critDamagePercent,
	},
}
