package xingyunxing

import "maple/combat"

const (
	ID            = "xingyunxing"
	name          = "幸运星"
	skillID       = 533813
	key           = "flash." + ID
	chancePercent = 100
	overlimitFlat = 59
	durationMS    = 10_000
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "施放特技时必定使自身超限强度 +59 点，持续 10 秒。",
	Values: map[string]float64{
		"chancePercent": chancePercent,
		"overlimitFlat": overlimitFlat,
		"durationMs":    durationMS,
	},
}
