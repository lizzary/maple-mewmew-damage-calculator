package kaixinguo

import "maple/combat"

const (
	ID              = "kaixinguo"
	name            = "开心果"
	key             = "initial." + ID
	critRatePercent = 5
	durationMS      = 10_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "战斗开始后，友方全体角色和奇波暴击率提高5%，持续10秒。同名效果不叠加。",
	Values: map[string]float64{
		"critRatePercent": critRatePercent,
		"durationMs":      durationMS,
	},
}
