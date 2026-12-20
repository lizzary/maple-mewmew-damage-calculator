package xinjirufen

import "maple/combat"

const (
	ID                       = "xinjirufen"
	name                     = "心急如焚"
	key                      = "flash." + ID
	cooldownReductionPercent = 21
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, New: newCard,
	Description: "自身技能冷却效率 +21%。",
	Values: map[string]float64{
		"cooldownReductionPercent": cooldownReductionPercent,
	},
}
