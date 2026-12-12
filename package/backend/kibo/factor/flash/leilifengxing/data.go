package leilifengxing

import "maple/combat"

const (
	ID                       = "leilifengxing"
	name                     = "雷厉风行"
	skillID                  = 533816
	key                      = "flash." + ID
	attackPercent            = 9
	cooldownReductionPercent = 10
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身攻击力 +9%、技能冷却效率 +10%。",
	Values: map[string]float64{
		"attackPercent":            attackPercent,
		"cooldownReductionPercent": cooldownReductionPercent,
	},
}
