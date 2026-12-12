package xinjirufen

import "maple/combat"

const (
	ID                       = "xinjirufen"
	name                     = "心急如焚"
	skillID                  = 533823
	key                      = "flash." + ID
	cooldownReductionPercent = 21
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身技能冷却效率 +21%。",
	Values: map[string]float64{
		"cooldownReductionPercent": cooldownReductionPercent,
	},
}
