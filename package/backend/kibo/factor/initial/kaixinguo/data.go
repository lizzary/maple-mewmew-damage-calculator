package kaixinguo

import "maple/combat"

const (
	ID              = "kaixinguo"
	name            = "开心果"
	skillID         = 532073
	key             = "initial." + ID
	critRatePercent = 5
	durationMS      = 10_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "战斗开始后，友方全体暴击率提高5%，持续10秒。",
	Values: map[string]float64{
		"critRatePercent": critRatePercent,
		"durationMs":      durationMS,
	},
}
