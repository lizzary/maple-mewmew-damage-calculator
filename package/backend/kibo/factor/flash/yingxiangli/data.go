package yingxiangli

import "maple/combat"

const (
	ID                       = "yingxiangli"
	name                     = "影响力"
	skillID                  = 533805
	key                      = "flash." + ID
	cooldownReductionPercent = 10
	signatureDamagePercent   = 20
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "友方奇波技能冷却效率 +10%、特技伤害 +20%，同名不叠加。",
	Values: map[string]float64{
		"cooldownReductionPercent": cooldownReductionPercent,
		"signatureDamagePercent":   signatureDamagePercent,
	},
}
