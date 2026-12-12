package chiyang

import "maple/combat"

const (
	ID                = "chiyang"
	name              = "炽阳"
	skillID           = 536020
	key               = "initial." + ID
	fireDamagePercent = 5
	critRatePercent   = 5
	attackPercent     = 5
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "友方全体造成的火属性伤害提高5%，暴击率提高5%，攻击力提高5%。该效果不可叠加。",
	Values: map[string]float64{
		"fireDamagePercent": fireDamagePercent,
		"critRatePercent":   critRatePercent,
		"attackPercent":     attackPercent,
	},
}
