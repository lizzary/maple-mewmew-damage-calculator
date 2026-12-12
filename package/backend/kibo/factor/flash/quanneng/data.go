package quanneng

import "maple/combat"

const (
	ID                     = "quanneng"
	name                   = "全能"
	skillID                = 533821
	key                    = "flash." + ID
	elementalDamagePercent = 12.5
	reductionPercent       = 12.5
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身全属性伤害 +12.5%、受到的全属性伤害 -12.5%。",
	Values: map[string]float64{
		"elementalDamagePercent": elementalDamagePercent,
		"reductionPercent":       reductionPercent,
	},
}
