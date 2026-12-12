package diliugan

import "maple/combat"

const (
	ID                     = "diliugan"
	name                   = "第六感"
	skillID                = 533807
	key                    = "flash." + ID
	elementalDamagePercent = 12
	reductionPercent       = 5.5
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "友方奇波全属性伤害 +12%、受到的全属性伤害 -5.5%，同名不叠加。",
	Values: map[string]float64{
		"elementalDamagePercent": elementalDamagePercent,
		"reductionPercent":       reductionPercent,
	},
}
